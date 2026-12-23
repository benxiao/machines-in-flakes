package main

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

func (a *App) dronePropChecks(r *http.Request, droneID int) ([]PropCheck, error) {
	ctx := r.Context()
	rows, err := a.db.Query(ctx, `
        SELECT p.id,
               COALESCE(br.name||' ','')|| p.name||
               CASE WHEN sz.label IS NOT NULL THEN ' '||sz.label||'"' ELSE '' END,
               EXISTS(SELECT 1 FROM drone_props dp WHERE dp.drone_id=$1 AND dp.prop_id=p.id)
        FROM propellers p
        LEFT JOIN brands br ON br.id=p.brand_id
        LEFT JOIN sizes sz ON sz.id=p.size_id
        JOIN (SELECT size_id FROM drones WHERE id=$1) dd ON (p.size_id=dd.size_id OR dd.size_id IS NULL)
        ORDER BY br.name, p.name`, droneID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var checks []PropCheck
	for rows.Next() {
		var c PropCheck
		if err := rows.Scan(&c.ID, &c.Label, &c.Checked); err != nil {
			return nil, err
		}
		checks = append(checks, c)
	}
	return checks, rows.Err()
}

func (a *App) droneBatteryChecks(r *http.Request, droneID int) ([]BatteryCheck, error) {
	ctx := r.Context()
	rows, err := a.db.Query(ctx, `
        SELECT b.id,
               COALESCE(br.name||' ','')|| b.name||' ('||COALESCE(c.label,'?')||' '||b.capacity_mah||'mAh)',
               EXISTS(SELECT 1 FROM drone_batteries db WHERE db.drone_id=$1 AND db.battery_id=b.id)
        FROM batteries b
        LEFT JOIN brands br ON br.id=b.brand_id
        LEFT JOIN cells c ON c.id=b.cell_id
        JOIN (SELECT cell_id FROM drones WHERE id=$1) dd ON (b.cell_id=dd.cell_id OR dd.cell_id IS NULL)
        ORDER BY br.name, b.name`, droneID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var checks []BatteryCheck
	for rows.Next() {
		var c BatteryCheck
		if err := rows.Scan(&c.ID, &c.Label, &c.Checked); err != nil {
			return nil, err
		}
		checks = append(checks, c)
	}
	return checks, rows.Err()
}

// ---- Drones ----

func (a *App) handleDrones(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rows, err := a.db.Query(ctx, `
        SELECT d.id, d.name, d.status,
               COALESCE(sz.label,''), COALESCE(c.label,''),
               d.sub_250g,
               fl.flight_count, COALESCE(dp.id,0), fl.has_today,
               GREATEST(CURRENT_DATE - d.status_changed_at::date, 0)::int, pk.packs,
               COALESCE(CURRENT_DATE - fl.last_flown, -1)::int,
               COALESCE(ls.id,0), COALESCE(ls.title,''), COALESCE(ls.date,''), COALESCE(ls.place,''), COALESCE(ls.minutes,0)
        FROM drones d
        LEFT JOIN sizes sz ON sz.id=d.size_id
        LEFT JOIN cells c ON c.id=d.cell_id
        LEFT JOIN LATERAL (
            SELECT id FROM photos WHERE owner_type='drone' AND owner_id=d.id ORDER BY created_at LIMIT 1
        ) dp ON true
        LEFT JOIN LATERAL (
            SELECT COUNT(*)::int AS flight_count,
                   COALESCE(bool_or(s.session_date=CURRENT_DATE), false) AS has_today,
                   MAX(s.session_date) AS last_flown
            FROM session_drones sd
            JOIN sessions s ON s.id=sd.session_id
            WHERE sd.drone_id=d.id AND s.type='flight'
        ) fl ON true
        LEFT JOIN LATERAL (
            SELECT COALESCE(SUM(sdb.count),0)::int AS packs
            FROM session_drone_batteries sdb
            JOIN sessions s2 ON s2.id=sdb.session_id AND s2.type='flight'
            WHERE sdb.drone_id=d.id
        ) pk ON true
        LEFT JOIN LATERAL (
            SELECT s3.id, COALESCE(NULLIF(s3.title,''), NULLIF(s3.notes,''), '') AS title,
                   TO_CHAR(s3.session_date,'YYYY-MM-DD') AS date, session_minutes(s3.id) AS minutes,
                   COALESCE((SELECT NULLIF(pl.short_name,'') FROM places pl WHERE pl.name=s3.location LIMIT 1), s3.location) AS place
            FROM session_drones sd3
            JOIN sessions s3 ON s3.id=sd3.session_id AND s3.type='flight'
            WHERE sd3.drone_id=d.id
            ORDER BY s3.session_date DESC, s3.created_at DESC LIMIT 1
        ) ls ON true
        ORDER BY fl.last_flown DESC NULLS LAST, d.name`)
	if err != nil {
		httpErr(w, err)
		return
	}
	defer rows.Close()
	var drones []DroneRow
	for rows.Next() {
		var d DroneRow
		var lastDate, lastPlace string
		var lastMin int
		if err := rows.Scan(&d.ID, &d.Name, &d.Status,
			&d.SizeInch, &d.CellLabel, &d.Sub250g, &d.FlightCount, &d.FirstPhotoID, &d.HasFlightToday, &d.DaysInStatus, &d.PacksFlown, &d.DaysSinceFlown,
			&d.LastSessionID, &d.LastTitle, &lastDate, &lastPlace, &lastMin); err != nil {
			httpErr(w, err)
			return
		}
		if d.LastSessionID != 0 {
			date, _ := sessionDateLabel(lastDate, time.Now())
			sub := []string{date}
			if d.LastTitle == "" { // untitled: the date is the title
				d.LastTitle, sub = date, nil
			}
			if lastPlace != "" {
				sub = append(sub, lastPlace)
			}
			if lastMin > 0 {
				sub = append(sub, fmtMinutes(lastMin))
			}
			d.LastSub = strings.Join(sub, " · ")
		}
		drones = append(drones, d)
	}
	if err := rows.Err(); err != nil {
		httpErr(w, err)
		return
	}
	groups, stale := groupDrones(drones)
	render(w, "drone-list", DroneListPage{ActiveTab: "drones", Drones: drones, Groups: groups, Stale: stale})
}

// recentDays: drones flown within this many days lead the list as wide cards.
const recentDays = 60

// groupDrones sorts date-ordered drones (most recently flown first) into
// recently flown, then the rest of the flying fleet, the bench, shelved and
// retired. It also returns the flying drones not flown in staleDays.
func groupDrones(drones []DroneRow) (groups []DroneGroup, stale []DroneRow) {
	groups = []DroneGroup{
		{Title: "Recently flown"},
		{Title: "Not flown lately", Compact: true},
		{Title: "On the bench", Compact: true},
		{Title: "Shelved", Compact: true},
		{Title: "Retired", Compact: true},
	}
	for _, d := range drones {
		switch d.Status {
		case "flying":
			if d.DaysSinceFlown >= 0 && d.DaysSinceFlown <= recentDays {
				groups[0].Drones = append(groups[0].Drones, d)
			} else {
				groups[1].Drones = append(groups[1].Drones, d)
			}
			if d.DaysSinceFlown > staleDays || (d.DaysSinceFlown < 0 && d.DaysInStatus > staleDays) {
				stale = append(stale, d)
			}
		case "shelved":
			groups[3].Drones = append(groups[3].Drones, d)
		case "retired":
			groups[4].Drones = append(groups[4].Drones, d)
		default:
			groups[2].Drones = append(groups[2].Drones, d)
		}
	}
	// With nothing flown lately, the drone flown last leads.
	if rest := groups[1].Drones; len(groups[0].Drones) == 0 && len(rest) > 0 {
		if rest[0].DaysSinceFlown >= 0 {
			groups[0].Title, groups[0].Drones, groups[1].Drones = "Last flown", rest[:1:1], rest[1:]
		} else {
			groups[1].Title = "Flying"
		}
	}
	return groups, stale
}

// staleDays: a drone marked flying that hasn't flown for this long is offered for shelving.
const staleDays = 90

// handleDronesShelve sets the posted drones (ids) to shelved.
func (a *App) handleDronesShelve(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		httpErr(w, err)
		return
	}
	ids := parseIntList(r.Form["ids"])
	if len(ids) > 0 {
		if _, err := a.db.Exec(r.Context(),
			`UPDATE drones SET status='shelved', status_changed_at=NOW() WHERE id = ANY($1) AND status='flying'`, ids); err != nil {
			httpErr(w, err)
			return
		}
	}
	http.Redirect(w, r, "/drones", http.StatusSeeOther)
}

func (a *App) fillDroneFormOptions(r *http.Request, page *DroneFormPage) {
	page.Sizes, _ = a.sizeOptions(r)
	page.Cells, _ = a.cellOptions(r)
	page.Frames, _ = a.frameOptions(r)
	page.FCs, _ = a.fcOptions(r)
	page.ESCs, _ = a.escOptions(r)
	page.VTXs, _ = a.vtxOptions(r)
	page.Motors, _ = a.motorOptions(r)
	page.GPSs, _ = a.gpsOptions(r)
	page.RXs, _ = a.rxOptions(r)
}

func (a *App) fillDronePageOptions(r *http.Request, page *DronePage) {
	page.Sizes, _ = a.sizeOptions(r)
	page.Cells, _ = a.cellOptions(r)
	page.Frames, _ = a.frameOptions(r)
	page.FCs, _ = a.fcOptions(r)
	page.ESCs, _ = a.escOptions(r)
	page.VTXs, _ = a.vtxOptions(r)
	page.Motors, _ = a.motorOptions(r)
	page.GPSs, _ = a.gpsOptions(r)
	page.RXs, _ = a.rxOptions(r)
}

func (a *App) handleDroneNew(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		name := strings.TrimSpace(r.FormValue("name"))
		if name == "" {
			page := DroneFormPage{ActiveTab: "drones", Error: "Name is required", Status: "build"}
			a.fillDroneFormOptions(r, &page)
			render(w, "drone-form", page)
			return
		}
		mc, _ := strconv.Atoi(r.FormValue("motor_count"))
		if mc == 0 {
			mc = 4
		}
		var droneID int
		err := a.db.QueryRow(ctx, `
            INSERT INTO drones (name,frame_id,fc_id,esc_id,vtx_id,motor_id,motor_count,size_id,cell_id,gps_id,rx_id,status,build_date,weight_g,sub_250g,notes)
            VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16) RETURNING id`,
			name,
			nullID(r.FormValue("frame_id")),
			nullID(r.FormValue("fc_id")),
			nullID(r.FormValue("esc_id")),
			nullID(r.FormValue("vtx_id")),
			nullID(r.FormValue("motor_id")),
			mc,
			nullID(r.FormValue("size_id")),
			nullID(r.FormValue("cell_id")),
			nullID(r.FormValue("gps_id")),
			nullID(r.FormValue("rx_id")),
			r.FormValue("status"),
			nullDate(r.FormValue("build_date")),
			nullIntPtr(r.FormValue("weight_g")),
			r.FormValue("sub_250g") == "on",
			r.FormValue("notes")).Scan(&droneID)
		if err != nil {
			httpErr(w, err)
			return
		}
		if err := a.updateDroneBatteries(ctx, droneID, r.Form["battery_ids"]); err != nil {
			httpErr(w, err)
			return
		}
		for _, pidStr := range r.Form["prop_ids"] {
			pid, _ := strconv.Atoi(pidStr)
			if pid > 0 {
				if _, err := a.db.Exec(ctx, `INSERT INTO drone_props (drone_id,prop_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, droneID, pid); err != nil {
					httpErr(w, err)
					return
				}
			}
		}
		http.Redirect(w, r, "/drones", http.StatusSeeOther)
		return
	}
	page := DroneFormPage{ActiveTab: "drones", Status: "build", BuildDate: time.Now().Format("2006-01-02")}
	a.fillDroneFormOptions(r, &page)
	page.Spare = a.partSpares(ctx, 0)
	page.Batteries, _ = a.droneBatteryChecks(r, 0)
	page.Props, _ = a.dronePropChecks(r, 0)
	render(w, "drone-form", page)
}

func (a *App) handleDroneEdit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if r.Method == http.MethodGet {
		var page DronePage
		var frameID, fcID, escID, vtxID, motorID, sizeID, cellID, gpsID, rxID *int
		var motorCount int
		var bd *string
		var weightGInt *int
		err := a.db.QueryRow(ctx, `
	        SELECT id,name,status,size_id,cell_id,frame_id,fc_id,esc_id,vtx_id,motor_id,motor_count,
	               gps_id,rx_id,TO_CHAR(build_date,'YYYY-MM-DD'),weight_g,sub_250g,notes
	        FROM drones WHERE id=$1`, id).Scan(
			&page.ID, &page.Name, &page.Status,
			&sizeID, &cellID, &frameID, &fcID, &escID, &vtxID, &motorID, &motorCount,
			&gpsID, &rxID, &bd, &weightGInt, &page.Sub250g, &page.Notes)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		page.SizeID = derefInt(sizeID)
		page.CellID = derefInt(cellID)
		page.FrameID = derefInt(frameID)
		page.FCID = derefInt(fcID)
		page.ESCID = derefInt(escID)
		page.VTXID = derefInt(vtxID)
		page.MotorID = derefInt(motorID)
		page.MotorCount = strconv.Itoa(motorCount)
		page.GPSID = derefInt(gpsID)
		page.RXID = derefInt(rxID)
		if bd != nil {
			page.BuildDate = *bd
		}
		if weightGInt != nil {
			page.WeightG = strconv.Itoa(*weightGInt)
		}
		page.Batteries, _ = a.droneBatteryChecks(r, id)
		batRows, _ := a.db.Query(ctx, `
	        SELECT COALESCE(br.name||' ','')|| b.name||' ('||COALESCE(c2.label,'?')||' '||b.capacity_mah||'mAh)'
	        FROM drone_batteries db2
	        JOIN batteries b ON b.id=db2.battery_id
	        LEFT JOIN brands br ON br.id=b.brand_id
	        LEFT JOIN cells c2 ON c2.id=b.cell_id
	        WHERE db2.drone_id=$1 ORDER BY b.name`, id)
		var batNames []string
		if batRows != nil {
			for batRows.Next() {
				var s string
				batRows.Scan(&s)
				batNames = append(batNames, s)
			}
			batRows.Close()
		}
		page.BatteryNames = strings.Join(batNames, ", ")
		propRows, _ := a.db.Query(ctx, `
	        SELECT COALESCE(br.name||' ','')|| p.name||COALESCE(' '||sz2.label||'"','')
	        FROM drone_props dp2
	        JOIN propellers p ON p.id=dp2.prop_id
	        LEFT JOIN brands br ON br.id=p.brand_id
	        LEFT JOIN sizes sz2 ON sz2.id=p.size_id
	        WHERE dp2.drone_id=$1 ORDER BY p.name`, id)
		var propNames []string
		if propRows != nil {
			for propRows.Next() {
				var s string
				propRows.Scan(&s)
				propNames = append(propNames, s)
			}
			propRows.Close()
		}
		page.PropNames = strings.Join(propNames, ", ")
		a.fillDronePageOptions(r, &page)
		page.Spare = a.partSpares(ctx, id)
		page.ActiveTab = "drones"
		render(w, "drone-edit", page)
		return
	}
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		name := strings.TrimSpace(r.FormValue("name"))
		if name == "" {
			page := DroneFormPage{ActiveTab: "drones", Error: "Name is required", ID: id}
			a.fillDroneFormOptions(r, &page)
			render(w, "drone-form", page)
			return
		}
		mc, _ := strconv.Atoi(r.FormValue("motor_count"))
		if mc == 0 {
			mc = 4
		}
		_, err := a.db.Exec(ctx, `
            UPDATE drones SET name=$1,frame_id=$2,fc_id=$3,esc_id=$4,vtx_id=$5,
            motor_id=$6,motor_count=$7,size_id=$8,cell_id=$9,
            gps_id=$10,rx_id=$11,status=$12,build_date=$13,weight_g=$14,sub_250g=$15,notes=$16,
            status_changed_at=CASE WHEN status IS DISTINCT FROM $12 THEN NOW() ELSE status_changed_at END
            WHERE id=$17`,
			name,
			nullID(r.FormValue("frame_id")),
			nullID(r.FormValue("fc_id")),
			nullID(r.FormValue("esc_id")),
			nullID(r.FormValue("vtx_id")),
			nullID(r.FormValue("motor_id")),
			mc,
			nullID(r.FormValue("size_id")),
			nullID(r.FormValue("cell_id")),
			nullID(r.FormValue("gps_id")),
			nullID(r.FormValue("rx_id")),
			r.FormValue("status"),
			nullDate(r.FormValue("build_date")),
			nullIntPtr(r.FormValue("weight_g")),
			r.FormValue("sub_250g") == "on",
			r.FormValue("notes"), id)
		if err != nil {
			httpErr(w, err)
			return
		}
		if err := a.updateDroneBatteries(ctx, id, r.Form["battery_ids"]); err != nil {
			httpErr(w, err)
			return
		}
		newPropIDs := parseIntList(r.Form["prop_ids"])
		if _, err := a.db.Exec(ctx, `DELETE FROM drone_props WHERE drone_id=$1`, id); err != nil {
			httpErr(w, err)
			return
		}
		for _, pid := range newPropIDs {
			if _, err := a.db.Exec(ctx, `INSERT INTO drone_props (drone_id,prop_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, id, pid); err != nil {
				httpErr(w, err)
				return
			}
		}
		http.Redirect(w, r, "/drones", http.StatusSeeOther)
		return
	}
	var page DroneFormPage
	var frameID, fcID, escID, vtxID, motorID, sizeID, cellID, gpsID, rxID *int
	var motorCount int
	var bd *string
	var weightG *int
	err := a.db.QueryRow(ctx, `
        SELECT id,name,frame_id,fc_id,esc_id,vtx_id,motor_id,motor_count,size_id,cell_id,
               gps_id,rx_id,
               status,TO_CHAR(build_date,'YYYY-MM-DD'),weight_g,sub_250g,notes
        FROM drones WHERE id=$1`, id).Scan(
		&page.ID, &page.Name, &frameID, &fcID, &escID, &vtxID,
		&motorID, &motorCount, &sizeID, &cellID,
		&gpsID, &rxID, &page.Status, &bd, &weightG, &page.Sub250g, &page.Notes)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	page.FrameID = derefInt(frameID)
	page.FCID = derefInt(fcID)
	page.ESCID = derefInt(escID)
	page.VTXID = derefInt(vtxID)
	page.MotorID = derefInt(motorID)
	page.SizeID = derefInt(sizeID)
	page.CellID = derefInt(cellID)
	page.GPSID = derefInt(gpsID)
	page.RXID = derefInt(rxID)
	page.MotorCount = strconv.Itoa(motorCount)
	if bd != nil {
		page.BuildDate = *bd
	}
	if weightG != nil {
		page.WeightG = strconv.Itoa(*weightG)
	}
	photoRows, err := a.db.Query(ctx,
		`SELECT id, original_name, notes FROM photos WHERE owner_type='drone' AND owner_id=$1 ORDER BY created_at`, id)
	if err != nil {
		httpErr(w, err)
		return
	}
	for photoRows.Next() {
		var p DronePhotoRow
		if err := photoRows.Scan(&p.ID, &p.OriginalName, &p.Notes); err != nil {
			photoRows.Close()
			httpErr(w, err)
			return
		}
		page.Photos = append(page.Photos, p)
	}
	photoRows.Close()
	if err := photoRows.Err(); err != nil {
		httpErr(w, err)
		return
	}
	page.ActiveTab = "drones"
	a.fillDroneFormOptions(r, &page)
	page.Spare = a.partSpares(ctx, id)
	page.Batteries, _ = a.droneBatteryChecks(r, id)
	page.Props, _ = a.dronePropChecks(r, id)
	render(w, "drone-form", page)
}

func (a *App) handleDroneDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if _, err := a.db.Exec(r.Context(), `DELETE FROM drones WHERE id=$1`, id); err != nil {
		httpErr(w, err)
		return
	}
	http.Redirect(w, r, "/drones", http.StatusSeeOther)
}

func (a *App) handleQuickFlight(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	back := "/drones" // or the drone's page, if the button was pressed there
	if r.FormValue("back") == "drone" {
		back = "/drones/" + strconv.Itoa(id)
	}
	ctx := r.Context()
	tx, err := a.db.Begin(ctx)
	if err != nil {
		httpErr(w, err)
		return
	}
	defer tx.Rollback(ctx)
	var exists bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM session_drones sd
			JOIN sessions s ON s.id=sd.session_id
			WHERE sd.drone_id=$1 AND s.type='flight' AND s.session_date=CURRENT_DATE
		)`, id).Scan(&exists); err != nil {
		httpErr(w, err)
		return
	}
	if exists {
		http.Redirect(w, r, back, http.StatusSeeOther)
		return
	}
	var sessionID int
	if err := tx.QueryRow(ctx,
		`INSERT INTO sessions (type,session_date,duration_min,location,notes)
		 VALUES ('flight',CURRENT_DATE,0,'',$1) RETURNING id`, quickFlightLabel,
	).Scan(&sessionID); err != nil {
		httpErr(w, err)
		return
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO session_drones (session_id,drone_id) VALUES ($1,$2)`, sessionID, id); err != nil {
		httpErr(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		httpErr(w, err)
		return
	}
	http.Redirect(w, r, back, http.StatusSeeOther)
}

// ---- Drone log ----

func (a *App) handleDroneDetail(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	var page DronePage
	err := a.db.QueryRow(ctx, `
        SELECT id, name, status, GREATEST(CURRENT_DATE - status_changed_at::date, 0)::int
        FROM drones WHERE id=$1`, id).Scan(
		&page.ID, &page.Name, &page.Status, &page.DaysInStatus)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	page.Photos = a.fetchPhotos(ctx, "drone", id)
	page.Parts = a.partOptions(ctx)
	now := time.Now()

	var spec struct{ size, cell, weight, built, frame, fc, esc, motor, vtx, rx, gps, batteries, props string }
	if err := a.db.QueryRow(ctx, `
        SELECT COALESCE(sz.label||'"',''), COALESCE(c.label,''),
               COALESCE(d.weight_g::text||' g',''), COALESCE(TO_CHAR(d.build_date,'YYYY-MM-DD'),''),
               COALESCE((SELECT COALESCE(b.name||' ','')||x.name FROM frames x LEFT JOIN brands b ON b.id=x.brand_id WHERE x.id=d.frame_id),''),
               COALESCE((SELECT COALESCE(b.name||' ','')||x.name FROM flight_controllers x LEFT JOIN brands b ON b.id=x.brand_id WHERE x.id=d.fc_id),''),
               COALESCE((SELECT COALESCE(b.name||' ','')||x.name FROM escs x LEFT JOIN brands b ON b.id=x.brand_id WHERE x.id=d.esc_id),''),
               COALESCE((SELECT COALESCE(b.name||' ','')||x.name||COALESCE(' '||x.kv||'kv','')||' ×'||d.motor_count
                         FROM motors x LEFT JOIN brands b ON b.id=x.brand_id WHERE x.id=d.motor_id),''),
               COALESCE((SELECT COALESCE(b.name||' ','')||x.name FROM vtx_units x LEFT JOIN brands b ON b.id=x.brand_id WHERE x.id=d.vtx_id),''),
               COALESCE((SELECT COALESCE(b.name||' ','')||x.name FROM radio_receivers x LEFT JOIN brands b ON b.id=x.brand_id WHERE x.id=d.rx_id),''),
               COALESCE((SELECT COALESCE(b.name||' ','')||x.name FROM gps_modules x LEFT JOIN brands b ON b.id=x.brand_id WHERE x.id=d.gps_id),''),
               COALESCE((SELECT string_agg(COALESCE(br.name||' ','')||b.name, ', ' ORDER BY b.name)
                         FROM drone_batteries db JOIN batteries b ON b.id=db.battery_id
                         LEFT JOIN brands br ON br.id=b.brand_id WHERE db.drone_id=d.id),''),
               COALESCE((SELECT string_agg(COALESCE(br.name||' ','')||p.name, ', ' ORDER BY p.name)
                         FROM drone_props dp JOIN propellers p ON p.id=dp.prop_id
                         LEFT JOIN brands br ON br.id=p.brand_id WHERE dp.drone_id=d.id),'')
        FROM drones d
        LEFT JOIN sizes sz ON sz.id=d.size_id
        LEFT JOIN cells c ON c.id=d.cell_id
        WHERE d.id=$1`, id).Scan(&spec.size, &spec.cell, &spec.weight, &spec.built,
		&spec.frame, &spec.fc, &spec.esc, &spec.motor, &spec.vtx, &spec.rx, &spec.gps,
		&spec.batteries, &spec.props); err != nil {
		httpErr(w, err)
		return
	}
	for _, kv := range [][2]string{
		{"Frame", spec.frame}, {"FC", spec.fc}, {"ESC", spec.esc}, {"Motors", spec.motor},
		{"VTX", spec.vtx}, {"Receiver", spec.rx}, {"GPS", spec.gps},
		{"Size", strings.TrimSpace(spec.size + " " + spec.cell)}, {"Weight", spec.weight},
		{"Batteries", spec.batteries}, {"Props", spec.props}, {"Built", shortDate(spec.built, now)},
	} {
		if kv[1] != "" {
			page.Spec = append(page.Spec, SpecRow{Label: kv[0], Value: kv[1]})
		}
	}

	logRows, err := a.db.Query(ctx,
		`SELECT id, logged_at, body FROM drone_log_entries WHERE drone_id=$1`, id)
	if err != nil {
		httpErr(w, err)
		return
	}
	for logRows.Next() {
		var e DroneTimelineEntry
		var t time.Time
		if logRows.Scan(&e.LogID, &t, &e.Body) == nil {
			lt := t.Local()
			e.Kind = "log"
			e.SortKey = lt.Format("2006-01-02 15:04:05")
			e.LoggedAt = shortDate(lt.Format("2006-01-02"), now) + lt.Format(", 15:04")
			e.LoggedAtInput = lt.Format("2006-01-02T15:04")
			page.Timeline = append(page.Timeline, e)
		}
	}
	logRows.Close()

	sessRows, _ := a.db.Query(ctx, `
        SELECT s.id, s.title, s.type, TO_CHAR(s.session_date,'YYYY-MM-DD'),
               session_minutes(s.id), COALESCE((SELECT NULLIF(pl.short_name,'') FROM places pl WHERE pl.name=s.location LIMIT 1), s.location)
        FROM sessions s
        JOIN session_drones sd ON sd.session_id=s.id
        WHERE sd.drone_id=$1`, id)
	if sessRows != nil {
		for sessRows.Next() {
			var e DroneTimelineEntry
			e.Kind = "session"
			sessRows.Scan(&e.SessionID, &e.SessionTitle, &e.SessionType, &e.Date, &e.DurationMin, &e.Location)
			e.SortKey = e.Date + " 00:00:00"
			page.FlownToday = page.FlownToday || (e.SessionType == "flight" && e.Date == now.Format("2006-01-02"))
			e.Date = shortDate(e.Date, now)
			page.Timeline = append(page.Timeline, e)
		}
		sessRows.Close()
	}
	sort.Slice(page.Timeline, func(i, j int) bool {
		return page.Timeline[i].SortKey > page.Timeline[j].SortKey
	})

	page.ActiveTab = "drones"
	render(w, "drone", page)
}

func (a *App) updateDroneBatteries(ctx context.Context, droneID int, bidStrs []string) error {
	if _, err := a.db.Exec(ctx, `DELETE FROM drone_batteries WHERE drone_id=$1`, droneID); err != nil {
		return err
	}
	for _, s := range bidStrs {
		bid, _ := strconv.Atoi(s)
		if bid > 0 {
			if _, err := a.db.Exec(ctx, `INSERT INTO drone_batteries (drone_id,battery_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, droneID, bid); err != nil {
				return err
			}
		}
	}
	return nil
}

func (a *App) handleDroneBatteries(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		httpErr(w, err)
		return
	}
	if err := a.updateDroneBatteries(r.Context(), id, r.Form["battery_ids"]); err != nil {
		httpErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) handleDroneSave(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		httpErr(w, err)
		return
	}
	mc, _ := strconv.Atoi(r.FormValue("motor_count"))
	if mc == 0 {
		mc = 4
	}
	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if _, err := a.db.Exec(r.Context(), `
        UPDATE drones SET name=$1,frame_id=$2,fc_id=$3,esc_id=$4,vtx_id=$5,
        motor_id=$6,motor_count=$7,size_id=$8,cell_id=$9,
        gps_id=$10,rx_id=$11,status=$12,build_date=$13,weight_g=$14,sub_250g=$15,notes=$16,
        status_changed_at=CASE WHEN status IS DISTINCT FROM $12 THEN NOW() ELSE status_changed_at END
        WHERE id=$17`,
		name,
		nullID(r.FormValue("frame_id")),
		nullID(r.FormValue("fc_id")),
		nullID(r.FormValue("esc_id")),
		nullID(r.FormValue("vtx_id")),
		nullID(r.FormValue("motor_id")),
		mc,
		nullID(r.FormValue("size_id")),
		nullID(r.FormValue("cell_id")),
		nullID(r.FormValue("gps_id")),
		nullID(r.FormValue("rx_id")),
		r.FormValue("status"),
		nullDate(r.FormValue("build_date")),
		nullIntPtr(r.FormValue("weight_g")),
		r.FormValue("sub_250g") == "on",
		r.FormValue("notes"),
		id); err != nil {
		httpErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
