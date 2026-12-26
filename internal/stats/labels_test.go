package stats

import (
	"path/filepath"
	"testing"
	"time"
)

func TestAddLabelCountsPerDeviceAndSurvivesSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	s, err := Open(path, "eth0", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	s.AddLabel("phone", 100, 900)
	s.AddLabel("phone", 50, 50)
	s.AddLabel("laptop", 10, 20)
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}

	again, err := Open(path, "eth0", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	snap := again.Snapshot(time.Now())
	ph := snap.Today.Labels["phone"]
	if ph.Conns != 2 || ph.Up != 150 || ph.Down != 950 {
		t.Fatalf("phone = %+v", ph)
	}
	la := snap.Today.Labels["laptop"]
	if la.Conns != 1 || la.Up != 10 || la.Down != 20 {
		t.Fatalf("laptop = %+v", la)
	}
}
