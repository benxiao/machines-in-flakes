package main

import (
	"reflect"
	"testing"
	"time"
)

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

func logFixture() []SessionRow {
	bandit, maria, neo := DroneRef{8, "3-Armed Bandit"}, DroneRef{12, "Maria"}, DroneRef{11, "NEO, the small one"}
	return []SessionRow{
		{ID: 5, SessionDate: "2026-12-19", DurationMin: 5, Drones: []DroneRef{bandit}},
		{ID: 4, SessionDate: "2026-11-02", DurationMin: 60, Drones: []DroneRef{bandit, maria}},
		{ID: 3, SessionDate: "2026-10-01", IsQuickFlight: true, Drones: []DroneRef{neo}},
		{ID: 2, SessionDate: "2025-07-01", DurationMin: 9, Drones: []DroneRef{maria}},
		{ID: 1, SessionDate: "2025-06-01", DurationMin: 9, Drones: []DroneRef{maria}},
	}
}

func TestFilterByDrone(t *testing.T) {
	ids := func(rows []SessionRow) (out []int) {
		for _, r := range rows {
			out = append(out, r.ID)
		}
		return
	}
	if got := ids(filterByDrone(logFixture(), 8)); !reflect.DeepEqual(got, []int{5, 4}) {
		t.Errorf("bandit: %v", got)
	}
	if got := filterByDrone(logFixture(), 99); len(got) != 0 {
		t.Errorf("unknown drone: %v", got)
	}
}

func TestLogDrones(t *testing.T) {
	want := []LogDrone{
		{DroneRef: DroneRef{12, "Maria"}, Active: true},
		{DroneRef: DroneRef{8, "3-Armed Bandit"}},
		{DroneRef: DroneRef{11, "NEO, the small one"}, QuickOnly: true},
	}
	if got := logDrones(logFixture(), 12); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestYearStats(t *testing.T) {
	dec := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	got := yearStats(logFixture(), dec, false)
	if got.Year != 2026 || got.Sessions != 2 || got.Time != "1 h 5 min" {
		t.Errorf("2026: %+v", got)
	}
	if len(got.Top) != 2 || got.Top[0].Name != "3-Armed Bandit" || got.Top[0].Count != 2 || got.Top[1].BarPct != 50 {
		t.Errorf("top: %+v", got.Top)
	}
	if got := yearStats(logFixture(), dec, true); got.Sessions != 3 || len(got.Top) != 3 {
		t.Errorf("with quick flights: %+v", got)
	}
	// In January, before the first flight, the last year flown is shown.
	if got := yearStats(logFixture(), dec.AddDate(1, 0, 0), false); got.Year != 2026 || got.Sessions != 2 {
		t.Errorf("empty year: %+v", got)
	}
	if got := yearStats(nil, dec, false); got.Sessions != 0 {
		t.Errorf("no sessions: %+v", got)
	}
}
