package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
	_ "time/tzdata" // embeds the timezone database so zones work on any machine

	"portman/internal/schedule"
)

type Config struct {
	Mode           string `json:"mode"`
	ListenAddr     string `json:"listen_addr"`
	RemoteAddr     string `json:"remote_addr,omitempty"`
	BackendAddr    string `json:"backend_addr,omitempty"`
	CertFile       string `json:"cert_file,omitempty"`
	KeyFile        string `json:"key_file,omitempty"`
	ServerName     string `json:"server_name,omitempty"`
	ClientCAFile   string `json:"client_ca_file,omitempty"`
	ClientCertFile string `json:"client_cert_file,omitempty"`
	ClientKeyFile  string `json:"client_key_file,omitempty"`
	MaxConnections int    `json:"max_connections,omitempty"`
	IdleTimeout    string `json:"idle_timeout,omitempty"`
	Pool           Pool   `json:"pool"`
	LogLevel       string `json:"log_level"`
	LogPath        string `json:"log_path"`
	Stats          Stats  `json:"stats"`
	Notify         Notify `json:"notify"`
	Checks         Checks `json:"checks"`
}

// Times is a list of HH:MM send times. In JSON it accepts one string or an array.
type Times []string

// UnmarshalJSON accepts "23:55" or ["07:00", "23:55"].
func (t *Times) UnmarshalJSON(data []byte) error {
	var one string
	if err := json.Unmarshal(data, &one); err == nil {
		*t = Times{one}
		return nil
	}
	var many []string
	if err := json.Unmarshal(data, &many); err != nil {
		return errors.New(`send time must be "HH:MM" or a list such as ["07:00", "23:55"]`)
	}
	*t = many
	return nil
}

// Stats controls traffic counting. Either server can enable it.
type Stats struct {
	Enabled        bool        `json:"enabled"`
	Label          string      `json:"label,omitempty"`
	StatePath      string      `json:"state_path,omitempty"`
	Interface      string      `json:"interface,omitempty"`
	Timezone       string      `json:"timezone,omitempty"`
	BillingDay     int         `json:"billing_day,omitempty"`
	MonthlyLimitGB float64     `json:"monthly_limit_gb,omitempty"`
	CountMode      string      `json:"count_mode,omitempty"`
	SampleInterval string      `json:"sample_interval,omitempty"`
	ListenAddr     string      `json:"listen_addr,omitempty"`
	Categories     *Categories `json:"categories,omitempty"`
}

// Categories maps device VLESS UUIDs to labels, grouped under a bridge.
// Only the client server reads the VLESS header, so this is used there.
type Categories struct {
	Enabled      bool    `json:"enabled"`
	Groups       []Group `json:"groups"`
	UnknownLabel string  `json:"unknown_label,omitempty"`
}

// Group is one bridge and the devices behind it.
type Group struct {
	Name    string   `json:"name"`
	Devices []Device `json:"devices"`
}

// Device is one client UUID. Client is optional: the Xray version you observed on it,
// shown in the report. Portman cannot read it from the traffic.
type Device struct {
	UUID   string `json:"uuid"`
	Label  string `json:"label"`
	Client string `json:"client,omitempty"`
}

// Notify controls the traffic report. It runs on the inside (client) server only.
type Notify struct {
	Enabled          bool   `json:"enabled"`
	Provider         string `json:"provider,omitempty"`
	APIBase          string `json:"api_base,omitempty"`
	BotToken         string `json:"bot_token,omitempty"`
	ChatID           string `json:"chat_id,omitempty"`
	SendAt           Times  `json:"send_at,omitempty"`
	ForeignStatsAddr string `json:"foreign_stats_addr,omitempty"`
}

// Checks runs connectivity probes from the inside (client) server and sends the result.
// The bot settings come from the notify section.
type Checks struct {
	Enabled     bool     `json:"enabled"`
	SendDays    []string `json:"send_days,omitempty"`
	SendAt      Times    `json:"send_at,omitempty"`
	Timezone    string   `json:"timezone,omitempty"`
	TargetsFile string   `json:"targets_file,omitempty"`
}

// Pool controls the client's warm TLS connections to the bridge. It is off by
// default, and when off the client dials per connection, as before.
type Pool struct {
	Enabled     bool   `json:"enabled"`
	Size        int    `json:"size,omitempty"`
	IdleTimeout string `json:"idle_timeout,omitempty"`
}

const (
	defaultPoolSize = 4
	defaultPoolIdle = 60 * time.Second
)

// PoolSize returns the number of warm connections to keep, with a default.
func (p Pool) PoolSize() int {
	if p.Size <= 0 {
		return defaultPoolSize
	}
	return p.Size
}

// PoolIdle returns how long an unused warm connection stays open.
func (p Pool) PoolIdle() time.Duration {
	d, err := time.ParseDuration(p.IdleTimeout)
	if err != nil || d <= 0 {
		return defaultPoolIdle
	}
	return d
}

const (
	defaultMaxConnections = 256
	defaultIdleTimeout    = 5 * time.Minute
	defaultSampleEvery    = time.Minute
	minSampleEvery        = 10 * time.Second
	defaultBaleAPI        = "https://tapi.bale.ai"
	defaultTelegramAPI    = "https://api.telegram.org"
)

var weekdayNames = map[string]time.Weekday{
	"sunday":    time.Sunday,
	"monday":    time.Monday,
	"tuesday":   time.Tuesday,
	"wednesday": time.Wednesday,
	"thursday":  time.Thursday,
	"friday":    time.Friday,
	"saturday":  time.Saturday,
}

// MaxConn returns the connection limit, using the default when unset.
func (c Config) MaxConn() int {
	if c.MaxConnections <= 0 {
		return defaultMaxConnections
	}
	return c.MaxConnections
}

// IdleDuration returns the idle timeout, using the default when unset or invalid.
func (c Config) IdleDuration() time.Duration {
	d, err := time.ParseDuration(c.IdleTimeout)
	if err != nil || d <= 0 {
		return defaultIdleTimeout
	}
	return d
}

// Location returns the timezone that sets day and month boundaries.
func (s Stats) Location() (*time.Location, error) {
	name := s.Timezone
	if name == "" {
		name = "UTC"
	}
	return time.LoadLocation(name)
}

// Every returns how often interface counters are sampled.
func (s Stats) Every() time.Duration {
	d, err := time.ParseDuration(s.SampleInterval)
	if err != nil || d < minSampleEvery {
		return defaultSampleEvery
	}
	return d
}

// Mode returns the monthly counting rule: "sum" (in + out) or "max" (the larger one).
func (s Stats) Mode() string {
	if s.CountMode == "max" {
		return "max"
	}
	return "sum"
}

// Unknown returns the label for connections whose UUID is not listed.
func (c Categories) Unknown() string {
	if c.UnknownLabel == "" {
		return "unknown"
	}
	return c.UnknownLabel
}

// BaleBase returns the bot API base URL without a trailing slash.
func (n Notify) BaleBase() string {
	if n.APIBase != "" {
		return strings.TrimRight(n.APIBase, "/")
	}
	if n.Provider == "telegram" {
		return defaultTelegramAPI
	}
	return defaultBaleAPI
}

// Clocks returns the traffic report send times.
func (n Notify) Clocks() ([]schedule.Clock, error) {
	return schedule.ParseClocks(n.SendAt)
}

// Clocks returns the connectivity check send times.
func (c Checks) Clocks() ([]schedule.Clock, error) {
	return schedule.ParseClocks(c.SendAt)
}

// Weekdays returns the connectivity check send days as time.Weekday values.
func (c Checks) Weekdays() ([]time.Weekday, error) {
	var out []time.Weekday
	for _, name := range c.SendDays {
		wd, ok := weekdayNames[strings.ToLower(strings.TrimSpace(name))]
		if !ok {
			return nil, fmt.Errorf("checks.send_days: unknown day %q (use English names such as \"friday\")", name)
		}
		out = append(out, wd)
	}
	return out, nil
}

// Location returns the timezone for the connectivity check schedule (default UTC).
func (c Checks) Location() (*time.Location, error) {
	name := c.Timezone
	if name == "" {
		name = "UTC"
	}
	return time.LoadLocation(name)
}

// Load reads and validates a config file.
func Load(path string) (Config, error) {
	var cfg Config
	f, err := os.Open(path)
	if err != nil {
		return cfg, fmt.Errorf("open config: %w", err)
	}
	defer f.Close()

	if err := json.NewDecoder(f).Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("decode config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return cfg, fmt.Errorf("invalid config: %w", err)
	}
	return cfg, nil
}

func (c Config) IsServer() bool {
	if c.Mode != "" {
		return c.Mode == "server"
	}
	return c.CertFile != ""
}

func (c Config) Validate() error {
	if c.ListenAddr == "" {
		return errors.New("listen_addr is required")
	}
	if c.LogPath == "" {
		return errors.New("log_path is required")
	}
	if c.MaxConnections < 0 {
		return errors.New("max_connections cannot be negative")
	}
	if c.IdleTimeout != "" {
		d, err := time.ParseDuration(c.IdleTimeout)
		if err != nil || d <= 0 {
			return errors.New("idle_timeout must be a positive duration such as 5m")
		}
	}

	if c.IsServer() {
		if c.CertFile == "" || c.KeyFile == "" {
			return errors.New("server mode needs cert_file and key_file")
		}
		if c.BackendAddr == "" {
			return errors.New("server mode needs backend_addr")
		}
		if c.ClientCertFile != "" || c.ClientKeyFile != "" {
			return errors.New("client_cert_file and client_key_file are for client mode only")
		}
		if c.Checks.Enabled {
			return errors.New("checks run on the inside (client) server only")
		}
		if c.Notify.Enabled {
			return errors.New("notify is for the inside (client) server only")
		}
		if c.Stats.Categories != nil && c.Stats.Categories.Enabled {
			return errors.New("stats.categories is for the inside (client) server only")
		}
		return c.Stats.validate(true, c.ClientCAFile)
	}

	if c.RemoteAddr == "" {
		return errors.New("client mode needs remote_addr")
	}
	if c.ClientCAFile != "" {
		return errors.New("client_ca_file is for server mode only")
	}
	if (c.ClientCertFile == "") != (c.ClientKeyFile == "") {
		return errors.New("client_cert_file and client_key_file must be set together")
	}
	if err := c.Stats.validate(false, ""); err != nil {
		return err
	}
	if err := c.Stats.Categories.validate(c.Stats); err != nil {
		return err
	}
	if err := c.Notify.validate(c.Stats, c.ClientCertFile, c.ClientKeyFile, c.ServerName); err != nil {
		return err
	}
	if c.Pool.Enabled && c.Pool.Size < 0 {
		return errors.New("pool.size cannot be negative")
	}
	if c.Pool.Enabled && c.Pool.IdleTimeout != "" {
		d, err := time.ParseDuration(c.Pool.IdleTimeout)
		if err != nil || d <= 0 {
			return errors.New("pool.idle_timeout must be a positive duration such as 60s")
		}
	}
	if c.Pool.Enabled && c.IsServer() {
		return errors.New("pool is for the inside (client) server only")
	}
	return c.Checks.validate(c.Notify)
}

func (s Stats) validate(server bool, clientCA string) error {
	if !s.Enabled {
		if s.ListenAddr != "" {
			return errors.New("stats.listen_addr needs stats.enabled = true")
		}
		return nil
	}
	if s.Label == "" {
		return errors.New("stats.label is required when stats is enabled")
	}
	if s.StatePath == "" {
		return errors.New("stats.state_path is required when stats is enabled")
	}
	if s.Interface == "" {
		return errors.New("stats.interface is required, for example eth0")
	}
	if _, err := s.Location(); err != nil {
		return fmt.Errorf("stats.timezone: %w", err)
	}
	if s.CountMode != "" && s.CountMode != "sum" && s.CountMode != "max" {
		return errors.New(`stats.count_mode must be "sum" or "max"`)
	}
	if s.MonthlyLimitGB < 0 {
		return errors.New("stats.monthly_limit_gb cannot be negative")
	}
	if s.BillingDay != 0 && (s.BillingDay < 1 || s.BillingDay > 31) {
		return errors.New("stats.billing_day must be between 1 and 31")
	}
	if s.SampleInterval != "" {
		d, err := time.ParseDuration(s.SampleInterval)
		if err != nil || d < minSampleEvery {
			return errors.New("stats.sample_interval must be at least 10s, such as 1m")
		}
	}
	if s.ListenAddr != "" {
		if !server {
			return errors.New("stats.listen_addr is for server mode only")
		}
		if clientCA == "" {
			return errors.New("stats.listen_addr needs client_ca_file, so the stats endpoint requires a client certificate")
		}
	}
	return nil
}

// validate checks the category map. When disabled it is ignored entirely,
// so a leftover block never changes behavior. When enabled, every UUID must be
// valid, and no UUID or label may appear twice.
func (c *Categories) validate(s Stats) error {
	if c == nil || !c.Enabled {
		return nil
	}
	if !s.Enabled {
		return errors.New("stats.categories needs stats.enabled = true")
	}
	if len(c.Groups) == 0 {
		return errors.New("stats.categories is enabled but has no groups")
	}
	seenUUID := map[string]bool{}
	seenLabel := map[string]bool{}
	for _, g := range c.Groups {
		if strings.TrimSpace(g.Name) == "" {
			return errors.New("every group in stats.categories needs a name")
		}
		for _, d := range g.Devices {
			u := strings.ToLower(strings.TrimSpace(d.UUID))
			if !validUUID(u) {
				return fmt.Errorf("stats.categories: %q is not a UUID", d.UUID)
			}
			if strings.TrimSpace(d.Label) == "" {
				return fmt.Errorf("stats.categories: device %s needs a label", u)
			}
			if seenUUID[u] {
				return fmt.Errorf("stats.categories: UUID %s is listed twice", u)
			}
			if seenLabel[d.Label] {
				return fmt.Errorf("stats.categories: label %q is used twice", d.Label)
			}
			seenUUID[u] = true
			seenLabel[d.Label] = true
		}
	}
	return nil
}

// validUUID reports whether s is in the 8-4-4-4-12 hex form.
func validUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		switch i {
		case 8, 13, 18, 23:
			if r != '-' {
				return false
			}
		default:
			if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')) {
				return false
			}
		}
	}
	return true
}

// validateSender checks the bot settings shared by the traffic report and the checks.
func (n Notify) validateSender() error {
	if n.BotToken == "" {
		return errors.New("notify.bot_token is required")
	}
	if n.ChatID == "" {
		return errors.New("notify.chat_id is required")
	}
	switch n.Provider {
	case "", "bale", "telegram":
	default:
		return errors.New(`notify.provider must be "bale" or "telegram"`)
	}
	if n.APIBase != "" && !strings.HasPrefix(n.APIBase, "https://") && !strings.HasPrefix(n.APIBase, "http://") {
		return errors.New("notify.api_base must start with https://")
	}
	return nil
}

func (n Notify) validate(s Stats, certFile, keyFile, serverName string) error {
	if !n.Enabled {
		return nil
	}
	if !s.Enabled {
		return errors.New("notify needs stats.enabled = true, because the report uses the counters")
	}
	if err := n.validateSender(); err != nil {
		return err
	}
	if _, err := n.Clocks(); err != nil {
		return fmt.Errorf("notify.send_at: %w", err)
	}
	if n.ForeignStatsAddr != "" {
		if certFile == "" || keyFile == "" {
			return errors.New("notify.foreign_stats_addr needs client_cert_file and client_key_file")
		}
		if serverName == "" {
			return errors.New("notify.foreign_stats_addr needs server_name")
		}
	}
	return nil
}

func (c Checks) validate(n Notify) error {
	if !c.Enabled {
		return nil
	}
	days, err := c.Weekdays()
	if err != nil {
		return err
	}
	if len(days) == 0 {
		return errors.New(`checks.send_days needs at least one day, such as ["friday"]`)
	}
	if _, err := c.Clocks(); err != nil {
		return fmt.Errorf("checks.send_at: %w", err)
	}
	if _, err := c.Location(); err != nil {
		return fmt.Errorf("checks.timezone: %w", err)
	}
	if c.TargetsFile == "" {
		return errors.New("checks.targets_file is required")
	}
	if err := n.validateSender(); err != nil {
		return fmt.Errorf("checks send through the bot in notify: %w", err)
	}
	return nil
}
