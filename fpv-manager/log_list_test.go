package main

import "testing"

func TestLogRowText(t *testing.T) {
	cases := []struct {
		row                  SessionRow
		title, sub, subPhone string
	}{
		{SessionRow{Title: "beev2", DroneNames: "3-Armed Bandit", DurationMin: 3},
			"beev2", "3-Armed Bandit", "3 min · 3-Armed Bandit"},
		{SessionRow{Notes: "windy", DroneNames: "Maria", Location: "Wyndham", BatteryList: "v1 (6S)"},
			"windy", "Maria · Wyndham · v1 (6S)", "Maria · Wyndham"},
		{SessionRow{DroneNames: "Maria, Purple Mario", DurationMin: 8, Location: "Wyndham"},
			"Maria, Purple Mario", "Wyndham", "8 min · Wyndham"},
		{SessionRow{}, "Untitled session", "", ""},
	}
	for _, c := range cases {
		title, sub, subPhone := logRowText(c.row)
		if title != c.title || sub != c.sub || subPhone != c.subPhone {
			t.Errorf("logRowText(%+v) = %q, %q, %q; want %q, %q, %q", c.row, title, sub, subPhone, c.title, c.sub, c.subPhone)
		}
	}
}

func TestGroupLogMonths(t *testing.T) {
	months := groupLogMonths([]SessionRow{
		{ID: 1, SessionDate: "2026-12-17", DurationMin: 50},
		{ID: 2, SessionDate: "2026-12-05", DurationMin: 15},
		{ID: 3, SessionDate: "2026-12-01", DurationMin: 4, IsQuickFlight: true},
		{ID: 4, SessionDate: "2026-11-15", DurationMin: 9},
		{ID: 5, SessionDate: "2026-10-02", IsQuickFlight: true},
	})
	want := []struct {
		label, summary string
		n              int
	}{
		{"December 2026", "2 sessions · 1 h 5 min", 3},
		{"November 2026", "1 session · 9 min", 1},
		{"October 2026", "", 1},
	}
	if len(months) != len(want) {
		t.Fatalf("got %d months, want %d", len(months), len(want))
	}
	for i, w := range want {
		m := months[i]
		if m.Label != w.label || m.Summary != w.summary || len(m.Sessions) != w.n {
			t.Errorf("month %d = %q %q %d sessions; want %q %q %d", i, m.Label, m.Summary, len(m.Sessions), w.label, w.summary, w.n)
		}
	}
}

func TestFmtMinutes(t *testing.T) {
	for m, want := range map[int]string{0: "0 min", 59: "59 min", 60: "1 h", 125: "2 h 5 min"} {
		if got := fmtMinutes(m); got != want {
			t.Errorf("fmtMinutes(%d) = %q, want %q", m, got, want)
		}
	}
}
