package schedule

import (
	"testing"
	"time"
)

var zone = time.FixedZone("TEST", 3*3600+1800)

func TestParseClocksDedupesAndSorts(t *testing.T) {
	got, err := ParseClocks([]string{"23:55", "07:00", "07:00", "13:00"})
	if err != nil {
		t.Fatal(err)
	}
	want := []Clock{{7, 0}, {13, 0}, {23, 55}}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestParseClocksRejectsBadInput(t *testing.T) {
	bad := [][]string{nil, {}, {"7am"}, {"25:00"}, {"07:00", "x"}}
	for _, b := range bad {
		if _, err := ParseClocks(b); err == nil {
			t.Fatalf("expected an error for %v", b)
		}
	}
}

func TestNextAtWithSeveralTimes(t *testing.T) {
	clocks, err := ParseClocks([]string{"07:00", "13:00", "23:55"})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ now, want time.Time }{
		{time.Date(2026, 12, 15, 6, 0, 0, 0, zone), time.Date(2026, 12, 15, 7, 0, 0, 0, zone)},
		{time.Date(2026, 12, 15, 7, 0, 0, 0, zone), time.Date(2026, 12, 15, 13, 0, 0, 0, zone)},
		{time.Date(2026, 12, 15, 13, 30, 0, 0, zone), time.Date(2026, 12, 15, 23, 55, 0, 0, zone)},
		{time.Date(2026, 12, 15, 23, 56, 0, 0, zone), time.Date(2026, 12, 16, 7, 0, 0, 0, zone)},
	}
	for _, c := range cases {
		if got := NextAt(c.now, nil, clocks, zone); !got.Equal(c.want) {
			t.Fatalf("NextAt(%v) = %v, want %v", c.now, got, c.want)
		}
	}
}

func TestNextAtWithDays(t *testing.T) {
	clocks, _ := ParseClocks([]string{"07:00", "13:00"})
	friday := []time.Weekday{time.Friday}
	// Tuesday 15 Dec 2026: the next Friday is 18 Dec.
	got := NextAt(time.Date(2026, 12, 15, 9, 0, 0, 0, zone), friday, clocks, zone)
	want := time.Date(2026, 12, 18, 7, 0, 0, 0, zone)
	if !got.Equal(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
