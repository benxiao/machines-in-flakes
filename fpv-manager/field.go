package main

import (
	"net/http"
	"time"
)

// ---- Field log ----
//
// A one-screen, phone-first way to log a session at the field. It posts to the
// regular /log/new handler (same form field names), so there is only one
// write path for sessions.

type FieldBattery struct {
	ID    int
	Label string
	Packs []PackChip
}

type FieldDrone struct {
	ID        int
	Name      string
	Selected  bool // flown in the most recent session
	Batteries []FieldBattery
}

type FieldPlace struct {
	Name     string
	Label    string // short name if set
	Lat, Lng *float64
}

type FieldPage struct {
	ActiveTab string
	Today     string
	Drones    []FieldDrone
	Places    []FieldPlace
	LastPlace string
}

func (a *App) handleField(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	page := FieldPage{ActiveTab: "log", Today: time.Now().Format("2006-01-02")}

	// Drones not retired; flown-recently first, preselect those from the last session.
	rows, err := a.db.Query(ctx, `
        WITH last AS (
            SELECT id FROM sessions WHERE type='flight' ORDER BY session_date DESC, created_at DESC LIMIT 1
        )
        SELECT d.id, d.name,
               EXISTS(SELECT 1 FROM session_drones sd WHERE sd.drone_id=d.id AND sd.session_id=(SELECT id FROM last))
        FROM drones d
        WHERE d.status <> 'retired'
        ORDER BY (SELECT MAX(s.session_date) FROM session_drones sd JOIN sessions s ON s.id=sd.session_id
                  WHERE sd.drone_id=d.id) DESC NULLS LAST, d.name`)
	if err != nil {
		httpErr(w, err)
		return
	}
	idx := map[int]int{}
	for rows.Next() {
		var d FieldDrone
		if err := rows.Scan(&d.ID, &d.Name, &d.Selected); err != nil {
			rows.Close()
			httpErr(w, err)
			return
		}
		idx[d.ID] = len(page.Drones)
		page.Drones = append(page.Drones, d)
	}
	rows.Close()

	brows, err := a.db.Query(ctx, `
        SELECT db.drone_id, b.id, COALESCE(br.name||' ','')||b.name||COALESCE(' '||c.label,'')
        FROM drone_batteries db
        JOIN batteries b ON b.id=db.battery_id
        LEFT JOIN brands br ON br.id=b.brand_id
        LEFT JOIN cells c ON c.id=b.cell_id
        ORDER BY b.name`)
	if err != nil {
		httpErr(w, err)
		return
	}
	for brows.Next() {
		var did int
		var b FieldBattery
		if err := brows.Scan(&did, &b.ID, &b.Label); err != nil {
			brows.Close()
			httpErr(w, err)
			return
		}
		if i, ok := idx[did]; ok {
			page.Drones[i].Batteries = append(page.Drones[i].Batteries, b)
		}
	}
	brows.Close()

	packs, err := a.packsByBattery(ctx)
	if err != nil {
		httpErr(w, err)
		return
	}
	for i := range page.Drones {
		for j := range page.Drones[i].Batteries {
			b := &page.Drones[i].Batteries[j]
			b.Packs = packs[b.ID]
		}
	}

	prows, err := a.db.Query(ctx, `SELECT name, COALESCE(NULLIF(short_name,''), name), lat::float8, lng::float8 FROM places ORDER BY name`)
	if err != nil {
		httpErr(w, err)
		return
	}
	for prows.Next() {
		var p FieldPlace
		if err := prows.Scan(&p.Name, &p.Label, &p.Lat, &p.Lng); err != nil {
			prows.Close()
			httpErr(w, err)
			return
		}
		page.Places = append(page.Places, p)
	}
	prows.Close()

	a.db.QueryRow(ctx, `SELECT location FROM sessions WHERE location<>'' ORDER BY session_date DESC, created_at DESC LIMIT 1`).Scan(&page.LastPlace)
	render(w, "field", page)
}
