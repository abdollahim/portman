package config

import (
	"errors"
	"strings"
	"testing"
)

func TestHintLeadingZero(t *testing.T) {
	err := errors.New("decode config: invalid character '1' after object key:value pair")
	if !strings.Contains(Hint(err), "leading zero") {
		t.Fatalf("no hint for leading zero: %s", Hint(err))
	}
}

func TestHintLogPermission(t *testing.T) {
	err := errors.New("open /var/log/portman/client.log: permission denied")
	if !strings.Contains(Hint(err), "chown portman:portman") {
		t.Fatalf("no hint for log permission: %s", Hint(err))
	}
}

func TestHintStateDirPermission(t *testing.T) {
	err := errors.New("open /var/lib/portman/state.json: permission denied")
	if !strings.Contains(Hint(err), "/var/lib/portman") {
		t.Fatalf("no hint for state permission: %s", Hint(err))
	}
}

func TestHintAddressInUse(t *testing.T) {
	err := errors.New("listen tcp :4443: bind: address already in use")
	if !strings.Contains(Hint(err), "ss -tlnp") {
		t.Fatalf("no hint for address in use: %s", Hint(err))
	}
}

func TestHintUnknownErrorPassesThrough(t *testing.T) {
	err := errors.New("something else")
	if Hint(err) != "something else" {
		t.Fatalf("unknown error changed: %s", Hint(err))
	}
}

func TestHintNilIsEmpty(t *testing.T) {
	if Hint(nil) != "" {
		t.Fatal("nil error should give no hint")
	}
}
