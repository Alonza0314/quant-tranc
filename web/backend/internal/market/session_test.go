package market

import (
	"testing"
	"time"
)

func TestSessionOpen(t *testing.T) {
	at := func(s string) time.Time {
		tm, err := time.ParseInLocation("2006-01-02 15:04", s, Taipei)
		if err != nil {
			t.Fatal(err)
		}
		return tm
	}
	cases := []struct {
		when string
		want bool
	}{
		{"2026-12-09 08:59", false}, // Wednesday, before the open
		{"2026-12-09 09:00", true},
		{"2026-12-09 13:30", true}, // closing auction
		{"2026-12-09 13:35", false},
		{"2026-12-12 10:00", false}, // Saturday
		{"2026-12-13 10:00", false}, // Sunday
	}
	for _, c := range cases {
		if got := SessionOpen(at(c.when)); got != c.want {
			t.Errorf("SessionOpen(%s) = %v, want %v", c.when, got, c.want)
		}
	}

	// the same instant seen from UTC still uses Taipei hours
	if !SessionOpen(at("2026-12-09 10:00").UTC()) {
		t.Error("SessionOpen should convert to Taipei time")
	}
}
