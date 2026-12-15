package checks

import (
	"fmt"
	"net/http"
	"time"

	"portman/internal/config"
	"portman/internal/logging"
	"portman/internal/report"
	"portman/internal/schedule"
	"portman/internal/tunnel"
)

// RunOnce probes every target, checks the bridge's TLS handshake, builds the
// report, and sends it to the bot. The target file is read on every run.
func RunOnce(cfg config.Config, now time.Time) error {
	tf, err := LoadTargets(cfg.Checks.TargetsFile)
	if err != nil {
		return err
	}
	loc, err := cfg.Checks.Location()
	if err != nil {
		return err
	}

	results := RunProbes(tf, DefaultProber(), 8)

	label := cfg.Stats.Label
	if label == "" {
		label = "portman"
	}
	msg := BuildReport(label, now.In(loc), loc.String(), results)

	if cfg.RemoteAddr != "" {
		tc, err := tunnel.NewClientTLSConfig(cfg)
		if err != nil {
			msg += "\nbridge TLS handshake: config error (" + err.Error() + ")\n"
		} else {
			hs := CheckHandshake(cfg.RemoteAddr, cfg.ServerName, tc, 15*time.Second)
			msg += "\n" + HandshakeLine(hs) + "\n"
		}
	}

	bot := report.Bale{
		BaseURL:  cfg.Notify.BaleBase(),
		Token:    cfg.Notify.BotToken,
		ChatID:   cfg.Notify.ChatID,
		HTTP:     &http.Client{Timeout: 20 * time.Second},
		Attempts: 3,
		Backoff:  5 * time.Second,
	}
	if err := bot.Send(msg); err != nil {
		return fmt.Errorf("send connectivity report: %w", err)
	}
	logging.Logf("info", "connectivity report sent: %d targets", len(results))
	return nil
}

// RunScheduled sends the report on each configured weekday at each time in checks.send_at.
func RunScheduled(cfg config.Config) {
	days, err := cfg.Checks.Weekdays()
	if err != nil {
		logging.Logf("error", "connectivity checks disabled: %v", err)
		return
	}
	clocks, err := cfg.Checks.Clocks()
	if err != nil {
		logging.Logf("error", "connectivity checks disabled: %v", err)
		return
	}
	loc, err := cfg.Checks.Location()
	if err != nil {
		logging.Logf("error", "connectivity checks disabled: %v", err)
		return
	}

	for {
		next := schedule.NextAt(time.Now(), days, clocks, loc)
		logging.Logf("info", "next connectivity check at %s", next.Format(time.RFC3339))
		time.Sleep(time.Until(next))
		if err := RunOnce(cfg, time.Now()); err != nil {
			logging.Logf("error", "connectivity check failed: %v", err)
		}
	}
}

// NextCheck returns the first time after now on one of days at hour:minute in loc.
func NextCheck(now time.Time, days []time.Weekday, hour, minute int, loc *time.Location) time.Time {
	return schedule.NextAt(now, days, []schedule.Clock{{Hour: hour, Minute: minute}}, loc)
}
