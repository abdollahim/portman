// Package report builds the traffic report, sends it to the bot, and serves
// this server's counters to the other side over mutual TLS.
package report

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
	"strings"
	"time"

	"portman/internal/config"
	"portman/internal/logging"
	"portman/internal/schedule"
	"portman/internal/stats"
	"portman/internal/tunnel"
)

const gib = 1024 * 1024 * 1024

// Payload is one server's numbers. It goes into the report and is served at /stats.
type Payload struct {
	Label     string         `json:"label"`
	Version   string         `json:"version,omitempty"`
	LimitGB   float64        `json:"monthly_limit_gb"`
	CountMode string         `json:"count_mode"`
	Snapshot  stats.Snapshot `json:"snapshot"`
	Devices   []DeviceInfo   `json:"devices,omitempty"`
}

// DeviceInfo describes one device label for the report: its group and its client note.
type DeviceInfo struct {
	Group  string `json:"group"`
	Label  string `json:"label"`
	Client string `json:"client,omitempty"`
}

// LocalPayload samples this server's interface and returns its numbers.
// version is the binary's version string, shown in the report.
func LocalPayload(cfg config.Config, store *stats.Store, now time.Time, version string) Payload {
	if err := store.Sample(now); err != nil {
		logging.Logf("warn", "stats sample failed: %v", err)
	}
	return Payload{
		Label:     cfg.Stats.Label,
		Version:   version,
		LimitGB:   cfg.Stats.MonthlyLimitGB,
		CountMode: cfg.Stats.Mode(),
		Snapshot:  store.Snapshot(now),
		Devices:   devicesOf(cfg),
	}
}

// devicesOf lists the configured devices, so the report can show each label's
// group and client note in a stable order.
func devicesOf(cfg config.Config) []DeviceInfo {
	if cfg.Stats.Categories == nil || !cfg.Stats.Categories.Enabled {
		return nil
	}
	var out []DeviceInfo
	for _, g := range cfg.Stats.Categories.Groups {
		for _, d := range g.Devices {
			out = append(out, DeviceInfo{Group: g.Name, Label: d.Label, Client: d.Client})
		}
	}
	return out
}

// ServeStats answers GET /stats over TLS on ln. tlsCfg must require client certificates.
func ServeStats(ln net.Listener, tlsCfg *tls.Config, provide func(time.Time) Payload) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(provide(time.Now()))
	})
	srv := &http.Server{
		Handler:           mux,
		TLSConfig:         tlsCfg,
		ReadHeaderTimeout: 10 * time.Second,
	}
	return srv.ServeTLS(ln, "", "")
}

// FetchForeign asks the foreign server for its numbers over mutual TLS.
func FetchForeign(cfg config.Config, timeout time.Duration) (Payload, error) {
	tc, err := tunnel.NewClientTLSConfig(cfg)
	if err != nil {
		return Payload{}, err
	}
	client := &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			TLSClientConfig:   tc,
			DisableKeepAlives: true,
		},
	}
	resp, err := client.Get("https://" + cfg.Notify.ForeignStatsAddr + "/stats")
	if err != nil {
		return Payload{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Payload{}, fmt.Errorf("stats endpoint returned HTTP %d", resp.StatusCode)
	}
	var p Payload
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&p); err != nil {
		return Payload{}, fmt.Errorf("decode stats: %w", err)
	}
	return p, nil
}

// BuildMessage formats the report as a short plain-text summary.
func BuildMessage(stamp, zone string, local Payload, foreign *Payload, foreignErr error) string {
	var b strings.Builder
	fmt.Fprintf(&b, "portman report %s (%s)\n", stamp, zone)
	writeSection(&b, local)
	switch {
	case foreign != nil:
		writeSection(&b, *foreign)
	case foreignErr != nil:
		fmt.Fprintf(&b, "\nFOREIGN: not reachable (%v)\n", foreignErr)
	}
	return b.String()
}

// writeSection prints one server: today, yesterday, the billing cycle, and,
// when devices are configured, each device label's share of the bridge.
func writeSection(b *strings.Builder, p Payload) {
	s := p.Snapshot
	header := strings.ToUpper(p.Label)
	if p.Version != "" {
		header += " " + p.Version
	}
	fmt.Fprintf(b, "\n%s (%s)\n", header, s.Interface)
	writeDayLine(b, "Today", s.Today)
	writeDayLine(b, "Yesterday", s.Yesterday)

	used := s.Month.Billable(p.CountMode)
	if p.LimitGB > 0 {
		pct := float64(used) / (p.LimitGB * gib) * 100
		fmt.Fprintf(b, "  Cycle from %s: %s of %.0f GiB (%.0f%%)\n",
			s.CycleStart, fmtSize(used), p.LimitGB, pct)
	} else {
		fmt.Fprintf(b, "  Cycle from %s: %s (no limit)\n", s.CycleStart, fmtSize(used))
	}
	writeDevices(b, s.Today, p.Devices)
}

// writeDayLine prints one period on one line: the whole-server total,
// then the bridge and other shares in brackets.
func writeDayLine(b *strings.Builder, label string, d stats.Day) {
	server := d.NICRx + d.NICTx
	bridge := d.BridgeUp + d.BridgeDown
	other := server - bridge
	if other < 0 {
		other = 0
	}
	fmt.Fprintf(b, "  %s: %s (bridge %s, other %s)\n",
		label, fmtSize(server), fmtSize(bridge), fmtSize(other))
}

// writeDevices prints today's per-device bridge traffic. Devices with no traffic
// are listed as zero, so the report shows every configured device.
func writeDevices(b *strings.Builder, d stats.Day, devices []DeviceInfo) {
	if len(devices) == 0 && len(d.Labels) == 0 {
		return
	}
	fmt.Fprintf(b, "  Devices today:\n")
	seen := map[string]bool{}
	for _, dev := range devices {
		seen[dev.Label] = true
		l := d.Labels[dev.Label]
		name := dev.Label
		if dev.Group != "" {
			name = dev.Group + " / " + dev.Label
		}
		if dev.Client != "" {
			name += " (" + dev.Client + ")"
		}
		fmt.Fprintf(b, "    %s: %s\n", name, fmtSize(l.Up+l.Down))
	}
	var extra []string
	for name := range d.Labels {
		if !seen[name] {
			extra = append(extra, name)
		}
	}
	sort.Strings(extra)
	for _, name := range extra {
		l := d.Labels[name]
		fmt.Fprintf(b, "    %s: %s\n", name, fmtSize(l.Up+l.Down))
	}
}

// fmtSize shows GiB from 1 GiB up, and smaller values in MiB or KiB.
func fmtSize(n int64) string {
	if n >= gib {
		return fmt.Sprintf("%.1f GiB", float64(n)/gib)
	}
	return HumanBytes(n)
}

// HumanBytes formats n with binary units, for example 1.5 KiB.
func HumanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for n/div >= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

// SendDaily collects both servers and sends one report to the bot.
// It doesn't save the state file: the sample loop owns that file.
func SendDaily(cfg config.Config, store *stats.Store, now time.Time, version string) error {
	if !cfg.Notify.Enabled {
		return errors.New("notify is disabled in the config")
	}
	loc, err := cfg.Stats.Location()
	if err != nil {
		return err
	}

	local := LocalPayload(cfg, store, now, version)

	var foreign *Payload
	var foreignErr error
	if cfg.Notify.ForeignStatsAddr != "" {
		p, err := FetchForeign(cfg, 20*time.Second)
		if err != nil {
			foreignErr = err
			logging.Logf("warn", "foreign stats unavailable: %v", err)
		} else {
			foreign = &p
		}
	}

	stamp := now.In(loc).Format("2006-01-02 15:04")
	msg := BuildMessage(stamp, loc.String(), local, foreign, foreignErr)

	bale := Bale{
		BaseURL:  cfg.Notify.BaleBase(),
		Token:    cfg.Notify.BotToken,
		ChatID:   cfg.Notify.ChatID,
		HTTP:     &http.Client{Timeout: 20 * time.Second},
		Attempts: 3,
		Backoff:  5 * time.Second,
	}
	if err := bale.Send(msg); err != nil {
		return fmt.Errorf("send report: %w", err)
	}
	logging.Logf("info", "report sent for %s", stamp)
	return nil
}

// RunDaily sends the report at each time in notify.send_at, in the stats timezone.
func RunDaily(cfg config.Config, store *stats.Store, version string) {
	loc, err := cfg.Stats.Location()
	if err != nil {
		logging.Logf("error", "report disabled: %v", err)
		return
	}
	clocks, err := cfg.Notify.Clocks()
	if err != nil {
		logging.Logf("error", "report disabled: %v", err)
		return
	}
	for {
		next := schedule.NextAt(time.Now(), nil, clocks, loc)
		logging.Logf("info", "next report at %s", next.Format(time.RFC3339))
		time.Sleep(time.Until(next))
		if err := SendDaily(cfg, store, time.Now(), version); err != nil {
			logging.Logf("error", "report failed: %v", err)
		}
	}
}

// NextRun returns the first hour:minute in loc after now.
func NextRun(now time.Time, hour, minute int, loc *time.Location) time.Time {
	return schedule.NextAt(now, nil, []schedule.Clock{{Hour: hour, Minute: minute}}, loc)
}
