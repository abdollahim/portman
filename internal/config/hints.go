package config

import (
	"fmt"
	"os"
	"os/user"
	"strconv"
)

// Hint turns a startup failure into one line that says what to fix.
// It is used only when the program is about to exit, so it never blocks a start.
func Hint(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	switch {
	case contains(msg, "permission denied") && contains(msg, "/var/log/portman"):
		return msg + " — the log file or directory is not owned by the service user. Run: sudo chown portman:portman <path>"
	case contains(msg, "permission denied") && contains(msg, "/var/lib/portman"):
		return msg + " — the state directory is not owned by the service user. Run: sudo chown -R portman:portman /var/lib/portman"
	case contains(msg, "permission denied") && contains(msg, "/etc/portman"):
		return msg + " — the service user cannot read this config or key. Run: sudo chown root:portman <path> && sudo chmod 0640 <path>"
	case contains(msg, "permission denied") && contains(msg, "/etc/letsencrypt"):
		return msg + " — the service user cannot read the certificate. Grant read access with setfacl (see the setup guide, step 2.2)."
	case contains(msg, "permission denied") && contains(msg, "bind"):
		return msg + " — the service user cannot bind this port. Ports below 1024 need a higher port number."
	case contains(msg, "address already in use"):
		return msg + " — another process is using this port. Check with: sudo ss -tlnp"
	case contains(msg, "no such file or directory"):
		return msg + " — a file in the config does not exist. Check the path in the config."
	case contains(msg, "certificate") && contains(msg, "expired"):
		return msg + " — the certificate has expired. Renew it, then restart the service."
	case contains(msg, "invalid character") && contains(msg, "after object key"):
		return msg + " — a JSON number has a leading zero (for example 01) or a comma is missing. Run: python3 -m json.tool <config>"
	}
	return msg
}

// Hints returns warnings about files the portman user cannot read. It returns
// nothing when the user does not exist on this machine, or everything is readable.
func Hints(cfg Config, path string) []string {
	var out []string
	for _, p := range []string{path, cfg.KeyFile, cfg.ClientKeyFile, cfg.CertFile} {
		if p == "" {
			continue
		}
		if _, err := os.Stat(p); err != nil {
			continue
		}
		if !readableByService(p) {
			out = append(out, fmt.Sprintf("%s is not readable by the service user; fix with: sudo chown root:portman %s && sudo chmod 0640 %s", p, p, p))
		}
	}
	return out
}

// serviceUID returns the uid of the portman user, if it exists on this machine.
func serviceUID() (int, bool) {
	u, err := user.Lookup("portman")
	if err != nil {
		return 0, false
	}
	id, err := strconv.Atoi(u.Uid)
	if err != nil {
		return 0, false
	}
	return id, true
}

func contains(s, sub string) bool {
	return len(sub) > 0 && indexOf(s, sub) >= 0
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
