package main

import (
	"sort"
	"time"
)

// ---- Flight log: drone filter and the year's figures beside the list ----

// filterByDrone keeps the sessions a drone took part in.
func filterByDrone(sessions []SessionRow, droneID int) []SessionRow {
	var out []SessionRow
	for _, s := range sessions {
		for _, d := range s.Drones {
			if d.ID == droneID {
				out = append(out, s)
				break
			}
		}
	}
	return out
}

// logDrones lists the drones in the log for the filter chips, the most logged
// first. Drones with nothing but quick flights are marked, because those
// sessions are hidden by default.
func logDrones(sessions []SessionRow, activeID int) []LogDrone {
	count, full := map[int]int{}, map[int]bool{}
	var drones []LogDrone
	for _, s := range sessions {
		for _, d := range s.Drones {
			if count[d.ID] == 0 {
				drones = append(drones, LogDrone{DroneRef: d, Active: d.ID == activeID})
			}
			count[d.ID]++
			full[d.ID] = full[d.ID] || !s.IsQuickFlight
		}
	}
	for i := range drones {
		drones[i].QuickOnly = !full[drones[i].ID]
	}
	sort.SliceStable(drones, func(i, j int) bool {
		a, b := drones[i], drones[j]
		if a.QuickOnly != b.QuickOnly {
			return b.QuickOnly
		}
		if count[a.ID] != count[b.ID] {
			return count[a.ID] > count[b.ID]
		}
		return a.Name < b.Name
	})
	return drones
}

// topDrones is how many drones the log's side column lists.
const topDrones = 5

// yearStats sums up the current year, or the last year with sessions if there
// are none yet. Sessions must be newest first.
func yearStats(sessions []SessionRow, now time.Time, withQuick bool) YearStats {
	st := YearStats{Year: now.Year()}
	minutes := 0
	count := map[int]int{}
	for _, s := range sessions {
		d, err := time.Parse("2006-01-02", s.SessionDate)
		if err != nil || d.Year() > now.Year() || (s.IsQuickFlight && !withQuick) {
			continue
		}
		if st.Sessions == 0 {
			st.Year = d.Year()
		}
		if d.Year() != st.Year {
			break
		}
		st.Sessions++
		minutes += s.DurationMin
		for _, dr := range s.Drones {
			if count[dr.ID] == 0 {
				st.Top = append(st.Top, DroneCount{DroneRef: dr})
			}
			count[dr.ID]++
		}
	}
	for i := range st.Top {
		st.Top[i].Count = count[st.Top[i].ID]
	}
	sort.SliceStable(st.Top, func(i, j int) bool { return st.Top[i].Count > st.Top[j].Count })
	if len(st.Top) > topDrones {
		st.Top = st.Top[:topDrones]
	}
	for i := range st.Top {
		st.Top[i].BarPct = barPct(st.Top[i].Count, st.Top[0].Count)
	}
	if minutes > 0 {
		st.Time = fmtMinutes(minutes)
	}
	return st
}
