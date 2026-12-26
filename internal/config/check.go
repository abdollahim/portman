package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strconv"
)

// Problem is one thing that is wrong or risky in a config file.
type Problem struct {
	Level   string // "error" or "warn"
	Message string
}

// Check reads a config file and returns every problem it finds, not just the first.
// It never starts a listener or contacts a server.
func Check(path string) []Problem {
	data, err := os.ReadFile(path)
	if err != nil {
		return []Problem{{"error", fmt.Sprintf("cannot read %s: %v", path, err)}}
	}

	// JSON errors first: a leading zero or a stray comma stops the decoder.
	var raw map[string]any
	if err := json.NewDecoder(bytes.NewReader(data)).Decode(&raw); err != nil {
		return []Problem{{"error", fmt.Sprintf("JSON: %v", err)}}
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return []Problem{{"error", fmt.Sprintf("config shape: %v", err)}}
	}

	var out []Problem
	if err := cfg.Validate(); err != nil {
		out = append(out, Problem{"error", err.Error()})
	}
	out = append(out, portProblems(cfg)...)
	return out
}

// portProblems finds listen addresses that clash or that a non-root service
// user cannot bind.
func portProblems(cfg Config) []Problem {
	var out []Problem
	type listener struct{ name, addr string }
	var ls []listener

	if cfg.ListenAddr != "" {
		ls = append(ls, listener{"listen_addr", cfg.ListenAddr})
	}
	if cfg.Stats.Enabled && cfg.Stats.ListenAddr != "" {
		ls = append(ls, listener{"stats.listen_addr", cfg.Stats.ListenAddr})
	}

	seen := map[string]string{}
	for _, l := range ls {
		port := portOf(l.addr)
		if port == "" {
			out = append(out, Problem{"error", fmt.Sprintf("%s %q has no port", l.name, l.addr)})
			continue
		}
		if n, err := strconv.Atoi(port); err == nil && n < 1024 {
			out = append(out, Problem{"warn", fmt.Sprintf(
				"%s uses port %d; the portman service user cannot bind ports below 1024", l.name, n)})
		}
		if other, ok := seen[port]; ok {
			out = append(out, Problem{"error", fmt.Sprintf(
				"%s and %s both use port %s", other, l.name, port)})
		}
		seen[port] = l.name
	}
	return out
}

// portOf returns the port part of an address such as ":4443" or "127.0.0.1:20001".
func portOf(addr string) string {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return ""
	}
	return port
}
