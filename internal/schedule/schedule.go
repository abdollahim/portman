// Package schedule computes when recurring jobs run: at one or more times of
// day, on chosen weekdays, in a time zone.
package schedule

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

// Clock is a time of day.
type Clock struct {
	Hour, Minute int
}

// ParseClock reads "HH:MM" (24-hour).
func ParseClock(s string) (Clock, error) {
	t, err := time.Parse("15:04", s)
	if err != nil {
		return Clock{}, fmt.Errorf("%q is not HH:MM, for example 07:00", s)
	}
	return Clock{Hour: t.Hour(), Minute: t.Minute()}, nil
}

// ParseClocks parses a list of HH:MM values, removes duplicates, and sorts them.
func ParseClocks(values []string) ([]Clock, error) {
	if len(values) == 0 {
		return nil, errors.New(`at least one time is required, for example "23:55"`)
	}
	seen := map[Clock]bool{}
	var out []Clock
	for _, v := range values {
		c, err := ParseClock(v)
		if err != nil {
			return nil, err
		}
		if !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Hour != out[j].Hour {
			return out[i].Hour < out[j].Hour
		}
		return out[i].Minute < out[j].Minute
	})
	return out, nil
}

// NextAt returns the first moment after now that matches one of clocks in loc,
// on one of days. A nil or empty days list means every day.
func NextAt(now time.Time, days []time.Weekday, clocks []Clock, loc *time.Location) time.Time {
	local := now.In(loc)
	for i := 0; i <= 8; i++ {
		day := time.Date(local.Year(), local.Month(), local.Day()+i, 0, 0, 0, 0, loc)
		if len(days) > 0 && !containsDay(days, day.Weekday()) {
			continue
		}
		for _, c := range clocks {
			candidate := time.Date(day.Year(), day.Month(), day.Day(), c.Hour, c.Minute, 0, 0, loc)
			if candidate.After(now) {
				return candidate
			}
		}
	}
	return now.Add(24 * time.Hour) // not reached when clocks is non-empty
}

func containsDay(days []time.Weekday, d time.Weekday) bool {
	for _, x := range days {
		if x == d {
			return true
		}
	}
	return false
}
