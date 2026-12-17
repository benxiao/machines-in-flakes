package main

import "testing"

func TestGroupDrones(t *testing.T) {
	groups, stale := groupDrones([]DroneRow{
		{ID: 1, Status: "flying", DaysSinceFlown: 12},
		{ID: 2, Status: "flying", DaysSinceFlown: 95},
		{ID: 3, Status: "flying", DaysSinceFlown: -1, DaysInStatus: 200},
		{ID: 4, Status: "repairing", DaysSinceFlown: 5},
		{ID: 5, Status: "shelved"},
		{ID: 6, Status: "retired"},
	})
	want := map[string][]int{"Recently flown": {1}, "Not flown lately": {2, 3}, "On the bench": {4}, "Shelved": {5}, "Retired": {6}}
	for _, g := range groups {
		var ids []int
		for _, d := range g.Drones {
			ids = append(ids, d.ID)
		}
		if len(ids) != len(want[g.Title]) {
			t.Errorf("%s: got %v, want %v", g.Title, ids, want[g.Title])
			continue
		}
		for i := range ids {
			if ids[i] != want[g.Title][i] {
				t.Errorf("%s: got %v, want %v", g.Title, ids, want[g.Title])
			}
		}
		if g.Compact != (g.Title != "Recently flown") {
			t.Errorf("%s: compact = %v", g.Title, g.Compact)
		}
	}
	if len(stale) != 2 {
		t.Errorf("stale: got %d, want 2", len(stale))
	}

	groups, _ = groupDrones([]DroneRow{{ID: 1, Status: "flying", DaysSinceFlown: 300}})
	if groups[1].Title != "Flying" || groups[1].Compact {
		t.Errorf("nothing recent: got %q compact=%v, want full-size Flying", groups[1].Title, groups[1].Compact)
	}
}
