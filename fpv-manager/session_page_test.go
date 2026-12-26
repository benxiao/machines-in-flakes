package main

import (
	"testing"
	"time"
)

func TestSessionDateLabel(t *testing.T) {
	now := time.Date(2026, 12, 17, 13, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		date, want string
		today      bool
	}{
		{"2026-12-17", "Thu 17 Dec", true},
		{"2026-12-05", "Sat 5 Dec", false},
		{"2025-12-17", "Wed 17 Dec 2025", false},
		{"", "", false},
	} {
		if got, today := sessionDateLabel(c.date, now); got != c.want || today != c.today {
			t.Errorf("%q: got %q %v", c.date, got, today)
		}
	}
}

func TestMissingDetails(t *testing.T) {
	p := SessionDetailPage{}
	if got := p.missingDetails(); got != "place, batteries and notes" {
		t.Errorf("got %q", got)
	}
	p.Location, p.Packs = "Wyndham", []SessionPackRow{{}}
	if got := p.missingDetails(); got != "notes" {
		t.Errorf("got %q", got)
	}
	p.Notes = "x"
	if got := p.missingDetails(); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestShortDate(t *testing.T) {
	now := time.Date(2026, 12, 17, 13, 0, 0, 0, time.UTC)
	for date, want := range map[string]string{"2026-09-13": "13 Sep", "2025-09-03": "3 Sep 2025", "": ""} {
		if got := shortDate(date, now); got != want {
			t.Errorf("%q: got %q, want %q", date, got, want)
		}
	}
}
