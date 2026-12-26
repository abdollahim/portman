package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "c.json")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func hasProblem(ps []Problem, level, substr string) bool {
	for _, p := range ps {
		if p.Level == level && strings.Contains(p.Message, substr) {
			return true
		}
	}
	return false
}

func TestCheckFindsLeadingZero(t *testing.T) {
	p := writeConfig(t, `{"mode":"client","billing_day":01}`)
	ps := Check(p)
	if !hasProblem(ps, "error", "JSON") {
		t.Fatalf("leading zero not reported: %+v", ps)
	}
}

func TestCheckWarnsLowPort(t *testing.T) {
	p := writeConfig(t, `{"mode":"server","listen_addr":":80","backend_addr":"127.0.0.1:10000",
		"cert_file":"c.pem","key_file":"k.pem","client_ca_file":"ca.pem","log_path":"x.log"}`)
	if !hasProblem(Check(p), "warn", "below 1024") {
		t.Fatal("low port not reported")
	}
}

func TestCheckFindsPortClash(t *testing.T) {
	p := writeConfig(t, `{"mode":"server","listen_addr":":8080","backend_addr":"127.0.0.1:10000",
		"cert_file":"c.pem","key_file":"k.pem","client_ca_file":"ca.pem","log_path":"x.log",
		"stats":{"enabled":true,"label":"f","state_path":"s.json","interface":"eth0","listen_addr":":8080"}}`)
	if !hasProblem(Check(p), "error", "both use port 8080") {
		t.Fatal("clash not reported")
	}
}

func TestCheckReportsAllProblemsNotJustFirst(t *testing.T) {
	p := writeConfig(t, `{"mode":"server","listen_addr":":80","backend_addr":"127.0.0.1:10000",
		"cert_file":"c.pem","key_file":"k.pem","client_ca_file":"ca.pem","log_path":"x.log",
		"stats":{"enabled":true,"label":"f","state_path":"s.json","interface":"eth0","listen_addr":":80"}}`)
	ps := Check(p)
	if len(ps) < 2 {
		t.Fatalf("expected several problems at once, got %+v", ps)
	}
	if !hasProblem(ps, "warn", "below 1024") || !hasProblem(ps, "error", "both use port 80") {
		t.Fatalf("expected both the low-port warning and the clash error: %+v", ps)
	}
}

func TestCheckCleanConfigHasNoErrors(t *testing.T) {
	p := writeConfig(t, `{"mode":"server","listen_addr":":4443","backend_addr":"127.0.0.1:10000",
		"cert_file":"c.pem","key_file":"k.pem","client_ca_file":"ca.pem","log_path":"x.log"}`)
	for _, pr := range Check(p) {
		if pr.Level == "error" {
			t.Fatalf("clean config reported an error: %+v", pr)
		}
	}
}
