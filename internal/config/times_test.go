package config

import (
	"encoding/json"
	"testing"
)

func TestTimesAcceptsStringOrList(t *testing.T) {
	var one Notify
	if err := json.Unmarshal([]byte(`{"send_at":"23:55"}`), &one); err != nil {
		t.Fatal(err)
	}
	if len(one.SendAt) != 1 || one.SendAt[0] != "23:55" {
		t.Fatalf("single string not read: %v", one.SendAt)
	}

	var many Notify
	if err := json.Unmarshal([]byte(`{"send_at":["07:00","23:55"]}`), &many); err != nil {
		t.Fatal(err)
	}
	if len(many.SendAt) != 2 {
		t.Fatalf("list not read: %v", many.SendAt)
	}
}
