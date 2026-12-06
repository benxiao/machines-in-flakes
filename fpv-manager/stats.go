package main

import (
	"context"
	"net/http"
	"time"
)

// ---- Stats ----

func (a *App) handleStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	page := StatsPage{ActiveTab: "stats"}

	if err := a.db.QueryRow(ctx, `
        SELECT COUNT(*) FILTER (WHERE type='flight'),
               COUNT(DISTINCT session_date) FILTER (WHERE type='flight'),
               COALESCE(SUM(session_minutes(id)) FILTER (WHERE type='flight'),0),
               COUNT(*) FILTER (WHERE type='crash')
        FROM sessions`).Scan(&page.TotalFlights, &page.FlightDays, &page.TotalMinutes, &page.Crashes); err != nil {
		httpErr(w, err)
		return
	}
	if err := a.db.QueryRow(ctx, `
        SELECT COUNT(*), COUNT(*) FILTER (WHERE status='flying') FROM drones`).Scan(
		&page.TotalDrones, &page.FlyingDrones); err != nil {
		httpErr(w, err)
		return
	}

	droneRows, err := a.db.Query(ctx, `
        SELECT d.id, d.name, d.status,
               COALESCE(f.cnt,0),
               COALESCE(TO_CHAR(f.last,'YYYY-MM-DD'),''),
               COALESCE((CURRENT_DATE - f.last)::int, -1)
        FROM drones d
        LEFT JOIN LATERAL (
            SELECT COUNT(*)::int AS cnt, MAX(s.session_date) AS last
            FROM session_drones sd
            JOIN sessions s ON s.id=sd.session_id
            WHERE sd.drone_id=d.id AND s.type='flight'
        ) f ON true
        ORDER BY f.cnt DESC, d.name`)
	if err != nil {
		httpErr(w, err)
		return
	}
	maxFlights := 0
	for droneRows.Next() {
		var d DroneStat
		if err := droneRows.Scan(&d.ID, &d.Name, &d.Status, &d.Flights, &d.LastFlight, &d.DaysSince); err != nil {
			droneRows.Close()
			httpErr(w, err)
			return
		}
		if d.Flights > maxFlights {
			maxFlights = d.Flights
		}
		page.DroneStats = append(page.DroneStats, d)
	}
	droneRows.Close()
	for i := range page.DroneStats {
		page.DroneStats[i].BarPct = barPct(page.DroneStats[i].Flights, maxFlights)
	}

	batRows, err := a.db.Query(ctx, `
        SELECT b.id,
               COALESCE(br.name||' ','')||b.name||' ('||COALESCE(c.label,'?')||' '||b.capacity_mah||'mAh)',
               COALESCE(u.sessions,0), COALESCE(u.cycles,0),
               COALESCE(TO_CHAR(u.last_used,'YYYY-MM-DD'),''),
               COALESCE((CURRENT_DATE - u.last_used)::int, -1)
        FROM batteries b
        LEFT JOIN brands br ON br.id=b.brand_id
        LEFT JOIN cells c ON c.id=b.cell_id
        LEFT JOIN LATERAL (
            SELECT COUNT(DISTINCT sdb.session_id)::int AS sessions, COALESCE(SUM(sdb.count),0)::int AS cycles, MAX(s.session_date) AS last_used
            FROM session_drone_batteries sdb
            JOIN sessions s ON s.id=sdb.session_id
            WHERE sdb.battery_id=b.id
        ) u ON true
        ORDER BY u.cycles DESC, b.name`)
	if err != nil {
		httpErr(w, err)
		return
	}
	maxCycles := 0
	for batRows.Next() {
		var b BatteryStat
		if err := batRows.Scan(&b.ID, &b.Label, &b.Sessions, &b.Cycles, &b.LastUsed, &b.DaysSince); err != nil {
			batRows.Close()
			httpErr(w, err)
			return
		}
		if b.Cycles > maxCycles {
			maxCycles = b.Cycles
		}
		page.BatteryStats = append(page.BatteryStats, b)
	}
	batRows.Close()
	for i := range page.BatteryStats {
		page.BatteryStats[i].BarPct = barPct(page.BatteryStats[i].Cycles, maxCycles)
	}

	weeks, err := a.sessionHeatmap(ctx)
	if err != nil {
		httpErr(w, err)
		return
	}
	page.Weeks = weeks

	page.Usage, err = a.usageReport(ctx, a.routes)
	if err != nil {
		httpErr(w, err)
		return
	}
	render(w, "stats", page)
}

func barPct(v, max int) int {
	if max == 0 || v == 0 {
		return 0
	}
	pct := v * 100 / max
	if pct < 3 {
		pct = 3
	}
	return pct
}

const heatmapWeeks = 26

// sessionHeatmap builds a GitHub-style activity grid: one column per week
// (Mon-Sun rows) covering the last heatmapWeeks weeks up to today.
func (a *App) sessionHeatmap(ctx context.Context) ([]HeatWeek, error) {
	today := time.Now()
	todayDate := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.Local)
	// Monday of the current week, then back (heatmapWeeks-1) weeks.
	wd := int(todayDate.Weekday()+6) % 7 // Mon=0 .. Sun=6
	start := todayDate.AddDate(0, 0, -wd-(heatmapWeeks-1)*7)

	rows, err := a.db.Query(ctx, `
        SELECT TO_CHAR(session_date,'YYYY-MM-DD'), COUNT(*)::int
        FROM sessions WHERE session_date >= $1
        GROUP BY session_date`, start)
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	for rows.Next() {
		var d string
		var n int
		if rows.Scan(&d, &n) == nil {
			counts[d] = n
		}
	}
	rows.Close()

	var weeks []HeatWeek
	prevMonth := time.Month(0)
	for w := 0; w < heatmapWeeks; w++ {
		monday := start.AddDate(0, 0, w*7)
		week := HeatWeek{}
		if monday.Month() != prevMonth {
			week.MonthLabel = monday.Format("Jan")
			prevMonth = monday.Month()
		}
		for d := 0; d < 7; d++ {
			day := monday.AddDate(0, 0, d)
			hd := HeatDay{Date: day.Format("2006-01-02")}
			if day.After(todayDate) {
				hd.Blank = true
			} else {
				hd.Count = counts[hd.Date]
				switch {
				case hd.Count >= 3:
					hd.Level = 3
				case hd.Count == 2:
					hd.Level = 2
				case hd.Count == 1:
					hd.Level = 1
				}
			}
			week.Days = append(week.Days, hd)
		}
		weeks = append(weeks, week)
	}
	return weeks, nil
}
