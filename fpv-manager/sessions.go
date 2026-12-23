package main

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const quickFlightLabel = "Quick flight"

func (a *App) droneChecks(r *http.Request, sessionID int) ([]DroneCheck, error) {
	ctx := r.Context()
	rows, err := a.db.Query(ctx, `
        SELECT d.id, d.name,
               EXISTS(SELECT 1 FROM session_drones sd WHERE sd.session_id=$1 AND sd.drone_id=d.id) AS checked
        FROM drones d
        WHERE d.status <> 'retired'
           OR EXISTS(SELECT 1 FROM session_drones sd WHERE sd.session_id=$1 AND sd.drone_id=d.id)
        ORDER BY d.name`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var checks []DroneCheck
	for rows.Next() {
		var c DroneCheck
		if err := rows.Scan(&c.ID, &c.Label, &c.Checked); err != nil {
			return nil, err
		}
		checks = append(checks, c)
	}
	return checks, rows.Err()
}

func (a *App) sessionDroneBatteryChecks(r *http.Request, sessionID, droneID int) ([]BatteryCheck, error) {
	ctx := r.Context()
	rows, err := a.db.Query(ctx, `
        SELECT b.id,
               COALESCE(br.name||' ','')|| b.name||' ('||COALESCE(c.label,'?')||' '||b.capacity_mah||'mAh)',
               EXISTS(SELECT 1 FROM session_drone_batteries sdb
                      WHERE sdb.session_id=$1 AND sdb.drone_id=$2 AND sdb.battery_id=b.id),
               COALESCE((SELECT sdb.count FROM session_drone_batteries sdb
                         WHERE sdb.session_id=$1 AND sdb.drone_id=$2 AND sdb.battery_id=b.id), 1)
        FROM batteries b
        LEFT JOIN brands br ON br.id=b.brand_id
        LEFT JOIN cells c ON c.id=b.cell_id
        WHERE EXISTS(SELECT 1 FROM drone_batteries db WHERE db.drone_id=$2 AND db.battery_id=b.id)
           OR EXISTS(SELECT 1 FROM session_drone_batteries sdb
                     WHERE sdb.session_id=$1 AND sdb.drone_id=$2 AND sdb.battery_id=b.id)
        ORDER BY br.name, b.name`, sessionID, droneID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var checks []BatteryCheck
	for rows.Next() {
		var c BatteryCheck
		if err := rows.Scan(&c.ID, &c.Label, &c.Checked, &c.Count); err != nil {
			return nil, err
		}
		checks = append(checks, c)
	}
	return checks, rows.Err()
}

func (a *App) sessionDroneBatterySections(r *http.Request, sessionID int) ([]DroneBatterySection, error) {
	ctx := r.Context()
	rows, err := a.db.Query(ctx, `SELECT id, name FROM drones ORDER BY name`)
	if err != nil {
		return nil, err
	}
	type droneIDName struct {
		ID   int
		Name string
	}
	var drones []droneIDName
	for rows.Next() {
		var d droneIDName
		if err := rows.Scan(&d.ID, &d.Name); err != nil {
			rows.Close()
			return nil, err
		}
		drones = append(drones, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var sections []DroneBatterySection
	for _, d := range drones {
		checks, err := a.sessionDroneBatteryChecks(r, sessionID, d.ID)
		if err != nil {
			return nil, err
		}
		sections = append(sections, DroneBatterySection{DroneID: d.ID, DroneName: d.Name, Batteries: checks})
	}
	return sections, nil
}

// ---- Sessions / Log ----

func (a *App) handleLog(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rows, err := a.db.Query(ctx, `
        SELECT s.id, s.title, s.type,
               TO_CHAR(s.session_date,'YYYY-MM-DD'),
               session_minutes(s.id), COALESCE((SELECT NULLIF(pl.short_name,'') FROM places pl WHERE pl.name=s.location LIMIT 1), s.location), s.notes,
               ARRAY(SELECT d.id FROM session_drones sd JOIN drones d ON d.id=sd.drone_id
                     WHERE sd.session_id=s.id ORDER BY d.name, d.id),
               ARRAY(SELECT d.name FROM session_drones sd JOIN drones d ON d.id=sd.drone_id
                     WHERE sd.session_id=s.id ORDER BY d.name, d.id),
               COALESCE((SELECT string_agg(DISTINCT b.name||' ('||COALESCE(c.label,'?')||')', ', ' ORDER BY b.name||' ('||COALESCE(c.label,'?')||')')
                         FROM session_drone_batteries sdb JOIN batteries b ON b.id=sdb.battery_id
                         LEFT JOIN cells c ON c.id=b.cell_id
                         WHERE sdb.session_id=s.id),''),
               (s.notes=$1 AND s.title=''),
               COALESCE((SELECT COUNT(*)>0 AND BOOL_AND(checked) FROM session_checklist WHERE session_id=s.id), false),
               COALESCE((SELECT id FROM session_videos WHERE session_id=s.id ORDER BY id LIMIT 1), 0)
        FROM sessions s
        ORDER BY s.session_date DESC, s.created_at DESC`, quickFlightLabel)
	if err != nil {
		httpErr(w, err)
		return
	}
	defer rows.Close()
	var sessions []SessionRow
	for rows.Next() {
		var s SessionRow
		var droneIDs []int
		var droneNames []string
		if err := rows.Scan(&s.ID, &s.Title, &s.Type, &s.SessionDate,
			&s.DurationMin, &s.Location, &s.Notes, &droneIDs, &droneNames, &s.BatteryList, &s.IsQuickFlight, &s.ChecklistComplete, &s.FirstVideoID); err != nil {
			httpErr(w, err)
			return
		}
		if d, err := time.Parse("2006-01-02", s.SessionDate); err == nil {
			s.DayName, s.DayNum = d.Format("Mon"), d.Format("2")
		}
		for i, id := range droneIDs {
			s.Drones = append(s.Drones, DroneRef{id, droneNames[i]})
		}
		s.DroneNames = strings.Join(droneNames, ", ")
		s.ListTitle, s.ListSub, s.ListSubPhone = logRowText(s)
		sessions = append(sessions, s)
	}
	if err := rows.Err(); err != nil {
		httpErr(w, err)
		return
	}
	page := LogListPage{ActiveTab: "log"}
	droneID, _ := strconv.Atoi(r.URL.Query().Get("drone"))
	page.Drones = logDrones(sessions, droneID)
	for _, d := range page.Drones {
		if d.Active {
			page.Drone = d.DroneRef
		}
	}
	if page.Drone.ID != 0 { // an unknown drone shows the whole log
		sessions = filterByDrone(sessions, page.Drone.ID)
	}
	page.Sessions, page.Months = sessions, groupLogMonths(sessions)
	now := time.Now()
	page.Year, page.YearQuick = yearStats(sessions, now, false), yearStats(sessions, now, true)
	render(w, "log-list", page)
}

// logRowText gives a flight log row its title and the line under it. An
// untitled session is named by its notes, else by its drones; the drones then
// aren't repeated underneath. Phones show minutes in the line, desktops in a
// column of their own, with batteries in the line instead.
func logRowText(s SessionRow) (title, sub, subPhone string) {
	drones := s.DroneNames
	switch {
	case s.Title != "":
		title = s.Title
	case s.Notes != "":
		title = s.Notes
	case drones != "":
		title, drones = drones, ""
	default:
		title = "Untitled session"
	}
	join := func(parts ...string) string {
		var keep []string
		for _, p := range parts {
			if p != "" {
				keep = append(keep, p)
			}
		}
		return strings.Join(keep, " · ")
	}
	mins := ""
	if s.DurationMin > 0 {
		mins = fmt.Sprintf("%d min", s.DurationMin)
	}
	return title, join(drones, s.Location, s.BatteryList), join(mins, drones, s.Location)
}

// groupLogMonths splits date-ordered sessions into months, each with a
// summary such as "3 sessions · 1 h 5 min" that leaves out quick flights.
func groupLogMonths(sessions []SessionRow) []LogMonth {
	var months []LogMonth
	count, minutes := 0, 0
	finish := func() {
		if len(months) > 0 {
			months[len(months)-1].Summary = logSummary(count, minutes)
		}
		count, minutes = 0, 0
	}
	for _, s := range sessions {
		label := "Undated"
		if d, err := time.Parse("2006-01-02", s.SessionDate); err == nil {
			label = d.Format("January 2006")
		}
		if len(months) == 0 || months[len(months)-1].Label != label {
			finish()
			months = append(months, LogMonth{Label: label})
		}
		m := &months[len(months)-1]
		m.Sessions = append(m.Sessions, s)
		if !s.IsQuickFlight {
			count++
			minutes += s.DurationMin
		}
	}
	finish()
	return months
}

// logSummary must match logSummary in the log page's script.
func logSummary(count, minutes int) string {
	if count == 0 {
		return ""
	}
	out := "1 session"
	if count != 1 {
		out = fmt.Sprintf("%d sessions", count)
	}
	if minutes > 0 {
		out += " · " + fmtMinutes(minutes)
	}
	return out
}

func fmtMinutes(m int) string {
	switch {
	case m < 60:
		return fmt.Sprintf("%d min", m)
	case m%60 == 0:
		return fmt.Sprintf("%d h", m/60)
	default:
		return fmt.Sprintf("%d h %d min", m/60, m%60)
	}
}

func insertSessionDroneBatteries(ctx context.Context, tx pgx.Tx, r *http.Request, sessionID int, droneIDs []int) error {
	for _, did := range droneIDs {
		for _, batIDStr := range r.Form[fmt.Sprintf("battery_ids_%d", did)] {
			batID, err := strconv.Atoi(batIDStr)
			if err != nil {
				continue
			}
			cnt, _ := strconv.Atoi(r.FormValue(fmt.Sprintf("battery_count_%d_%d", did, batID)))
			if cnt < 1 {
				cnt = 1
			}
			if _, err := tx.Exec(ctx, `INSERT INTO session_drone_batteries (session_id,drone_id,battery_id,count) VALUES ($1,$2,$3,$4)`, sessionID, did, batID, cnt); err != nil {
				return err
			}
		}
		// Individual packs (Field log): record each pack, and add it to the
		// per-model counts the rest of the app reads.
		for _, packID := range parseIntList(r.Form[fmt.Sprintf("pack_ids_%d", did)]) {
			tag, err := tx.Exec(ctx, `INSERT INTO session_packs (session_id, pack_id, drone_id) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, sessionID, packID, did)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				continue // same pack listed twice
			}
			if _, err := tx.Exec(ctx, `
                INSERT INTO session_drone_batteries (session_id, drone_id, battery_id, count)
                SELECT $1, $2, battery_id, 1 FROM battery_packs WHERE id=$3
                ON CONFLICT (session_id, drone_id, battery_id) DO UPDATE SET count = session_drone_batteries.count + 1`,
				sessionID, did, packID); err != nil {
				return err
			}
			// Flown today or yesterday: the pack is now flat.
			if _, err := tx.Exec(ctx, `
                UPDATE battery_packs SET state='empty', state_changed_at=NOW()
                WHERE id=$1 AND (SELECT session_date FROM sessions WHERE id=$2) >= CURRENT_DATE - 1`, packID, sessionID); err != nil {
				return err
			}
		}
	}
	return nil
}

func (a *App) handleSessionNew(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		droneIDs := parseIntList(r.Form["drone_ids"])
		if len(droneIDs) == 0 {
			page := SessionFormPage{ActiveTab: "log", Error: "Select at least one drone", Type: "flight"}
			page.Drones, _ = a.droneChecks(r, 0)
			page.DroneBatterySections, _ = a.sessionDroneBatterySections(r, 0)
			page.Places, _ = a.placeOptions(r)
			render(w, "session-form", page)
			return
		}
		dur, _ := strconv.Atoi(r.FormValue("duration_min"))

		tx, err := a.db.Begin(ctx)
		if err != nil {
			httpErr(w, err)
			return
		}
		defer tx.Rollback(ctx)

		var sessionID int
		err = tx.QueryRow(ctx,
			`INSERT INTO sessions (title,type,session_date,duration_min,location,notes)
             VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
			r.FormValue("title"), r.FormValue("type"), nullDate(r.FormValue("session_date")), dur,
			r.FormValue("location"), r.FormValue("notes")).Scan(&sessionID)
		if err != nil {
			httpErr(w, err)
			return
		}
		for _, did := range droneIDs {
			if _, err := tx.Exec(ctx, `INSERT INTO session_drones (session_id,drone_id) VALUES ($1,$2)`, sessionID, did); err != nil {
				httpErr(w, err)
				return
			}
		}
		if err := insertSessionDroneBatteries(ctx, tx, r, sessionID, droneIDs); err != nil {
			httpErr(w, err)
			return
		}
		if err := tx.Commit(ctx); err != nil {
			httpErr(w, err)
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/log/%d", sessionID), http.StatusSeeOther)
		return
	}
	page := SessionFormPage{ActiveTab: "log", Type: "flight", SessionDate: time.Now().Format("2006-01-02")}
	page.Drones, _ = a.droneChecks(r, 0)
	page.DroneBatterySections, _ = a.sessionDroneBatterySections(r, 0)
	page.Places, _ = a.placeOptions(r)
	render(w, "session-form", page)
}

func (a *App) handleSessionDetail(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	var page SessionDetailPage
	err := a.db.QueryRow(ctx, `
        SELECT s.id, s.title, s.type, TO_CHAR(s.session_date,'YYYY-MM-DD'),
               session_minutes(s.id), s.location, s.notes,
               COALESCE((SELECT string_agg(d.name,', ' ORDER BY d.name)
                         FROM session_drones sd JOIN drones d ON d.id=sd.drone_id
                         WHERE sd.session_id=s.id),''),
               s.duration_min = 0
        FROM sessions s WHERE s.id=$1`, id).
		Scan(&page.ID, &page.Title, &page.Type, &page.Date,
			&page.Duration, &page.Location, &page.Notes, &page.DroneNames, &page.DurationFromVideo)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	page.DateLabel, page.IsToday = sessionDateLabel(page.Date, time.Now())
	if prow, err := a.db.Query(ctx, `
        SELECT p.id, COALESCE(d.name,''), COALESCE(br.name||' ','')||b.name||' '||p.label, p.state
        FROM session_packs sp JOIN battery_packs p ON p.id=sp.pack_id
        JOIN batteries b ON b.id=p.battery_id LEFT JOIN brands br ON br.id=b.brand_id
        LEFT JOIN drones d ON d.id=sp.drone_id
        WHERE sp.session_id=$1 ORDER BY d.name, b.name, p.label`, id); err == nil {
		for prow.Next() {
			var sp SessionPackRow
			if prow.Scan(&sp.PackID, &sp.Drone, &sp.Label, &sp.State) == nil {
				page.Packs = append(page.Packs, sp)
			}
		}
		prow.Close()
	}
	rows, err := a.db.Query(ctx, `
        SELECT d.name, COALESCE(br.name,''), b.name, COALESCE(c.label,''), b.capacity_mah, sdb.count
        FROM session_drone_batteries sdb
        JOIN drones d ON d.id=sdb.drone_id
        JOIN batteries b ON b.id=sdb.battery_id
        LEFT JOIN brands br ON br.id=b.brand_id
        LEFT JOIN cells c ON c.id=b.cell_id
        WHERE sdb.session_id=$1 ORDER BY d.name, br.name, b.name`, id)
	if err != nil {
		httpErr(w, err)
		return
	}
	for rows.Next() {
		var b SessionDroneBatteryRow
		if err := rows.Scan(&b.DroneName, &b.Brand, &b.Name, &b.CellLabel, &b.CapacityMAh, &b.Count); err != nil {
			rows.Close()
			httpErr(w, err)
			return
		}
		page.DroneBatteries = append(page.DroneBatteries, b)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		httpErr(w, err)
		return
	}
	// session drones for video drone picker
	droneOptRows, _ := a.db.Query(ctx,
		`SELECT d.id, d.name FROM drones d JOIN session_drones sd ON sd.drone_id=d.id
         WHERE sd.session_id=$1 ORDER BY d.name`, id)
	if droneOptRows != nil {
		for droneOptRows.Next() {
			var o OptionItem
			droneOptRows.Scan(&o.ID, &o.Label)
			page.Drones = append(page.Drones, o)
		}
		droneOptRows.Close()
	}

	rows, err = a.db.Query(ctx,
		`SELECT sv.id, sv.original_name, sv.notes, COALESCE(sv.drone_id,0), COALESCE(d.name,'')
         FROM session_videos sv LEFT JOIN drones d ON d.id=sv.drone_id
         WHERE sv.session_id=$1 ORDER BY sv.created_at`, id)
	if err != nil {
		httpErr(w, err)
		return
	}
	for rows.Next() {
		var v VideoRow
		if err := rows.Scan(&v.ID, &v.OriginalName, &v.Notes, &v.DroneID, &v.DroneName); err != nil {
			rows.Close()
			httpErr(w, err)
			return
		}
		page.Videos = append(page.Videos, v)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		httpErr(w, err)
		return
	}
	rows, err = a.db.Query(ctx,
		`SELECT id, original_name, notes FROM photos WHERE owner_type='session' AND owner_id=$1 ORDER BY created_at`, id)
	if err != nil {
		httpErr(w, err)
		return
	}
	for rows.Next() {
		var p PhotoRow
		if err := rows.Scan(&p.ID, &p.OriginalName, &p.Notes); err != nil {
			rows.Close()
			httpErr(w, err)
			return
		}
		page.Photos = append(page.Photos, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		httpErr(w, err)
		return
	}
	clRows, err := a.db.Query(ctx, `
		SELECT ci.label, COALESCE(sc.checked, false)
		FROM checklist_items ci
		LEFT JOIN session_checklist sc ON sc.session_id=$1 AND sc.label=ci.label
		WHERE ci.enabled=true
		ORDER BY ci.sort_order, ci.id`, id)
	if err != nil {
		httpErr(w, err)
		return
	}
	for clRows.Next() {
		var ci SessionChecklistItem
		if err := clRows.Scan(&ci.Label, &ci.Checked); err != nil {
			clRows.Close()
			httpErr(w, err)
			return
		}
		page.Checklist = append(page.Checklist, ci)
	}
	clRows.Close()
	if err := clRows.Err(); err != nil {
		httpErr(w, err)
		return
	}
	page.ActiveTab = "log"
	page.Missing = page.missingDetails()
	render(w, "session-detail", page)
}

func (a *App) handleSessionEdit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		droneIDs := parseIntList(r.Form["drone_ids"])
		if len(droneIDs) == 0 {
			page := SessionFormPage{ActiveTab: "log", Error: "Select at least one drone", ID: id}
			page.Drones, _ = a.droneChecks(r, id)
			page.DroneBatterySections, _ = a.sessionDroneBatterySections(r, id)
			page.Places, _ = a.placeOptions(r)
			render(w, "session-form", page)
			return
		}
		dur, _ := strconv.Atoi(r.FormValue("duration_min"))

		tx, err := a.db.Begin(ctx)
		if err != nil {
			httpErr(w, err)
			return
		}
		defer tx.Rollback(ctx)

		if _, err := tx.Exec(ctx, `DELETE FROM session_drones WHERE session_id=$1`, id); err != nil {
			httpErr(w, err)
			return
		}
		for _, did := range droneIDs {
			if _, err := tx.Exec(ctx, `INSERT INTO session_drones (session_id,drone_id) VALUES ($1,$2)`, id, did); err != nil {
				httpErr(w, err)
				return
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM session_drone_batteries WHERE session_id=$1`, id); err != nil {
			httpErr(w, err)
			return
		}
		if err := insertSessionDroneBatteries(ctx, tx, r, id, droneIDs); err != nil {
			httpErr(w, err)
			return
		}
		_, err = tx.Exec(ctx,
			`UPDATE sessions SET title=$1,type=$2,session_date=$3,duration_min=$4,location=$5,notes=$6 WHERE id=$7`,
			r.FormValue("title"), r.FormValue("type"), nullDate(r.FormValue("session_date")), dur,
			r.FormValue("location"), r.FormValue("notes"), id)
		if err != nil {
			httpErr(w, err)
			return
		}
		if err := tx.Commit(ctx); err != nil {
			httpErr(w, err)
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/log/%d", id), http.StatusSeeOther)
		return
	}
	var page SessionFormPage
	var dur int
	err := a.db.QueryRow(ctx,
		`SELECT id,title,type,TO_CHAR(session_date,'YYYY-MM-DD'),duration_min,location,notes FROM sessions WHERE id=$1`, id).
		Scan(&page.ID, &page.Title, &page.Type, &page.SessionDate, &dur, &page.Location, &page.Notes)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	page.DurationMin = strconv.Itoa(dur)
	page.ActiveTab = "log"
	page.Drones, _ = a.droneChecks(r, id)
	page.DroneBatterySections, _ = a.sessionDroneBatterySections(r, id)
	page.Places, _ = a.placeOptions(r)
	render(w, "session-form", page)
}

func (a *App) handleSessionDelete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	tx, err := a.db.Begin(ctx)
	if err != nil {
		httpErr(w, err)
		return
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE id=$1`, id); err != nil {
		httpErr(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		httpErr(w, err)
		return
	}
	http.Redirect(w, r, "/log", http.StatusSeeOther)
}

func (a *App) handleSessionChecklistSave(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		httpErr(w, err)
		return
	}
	label := strings.TrimSpace(r.FormValue("label"))
	if label == "" {
		http.Error(w, "label required", http.StatusBadRequest)
		return
	}
	checked := r.FormValue("checked") == "1"
	_, err := a.db.Exec(r.Context(), `
		INSERT INTO session_checklist (session_id, label, checked, sort_order)
		VALUES ($1, $2, $3, 0)
		ON CONFLICT (session_id, label) DO UPDATE SET checked=EXCLUDED.checked`,
		id, label, checked)
	if err != nil {
		httpErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// sessionDateLabel formats a stored date ("2026-12-05") for people and reports
// whether it is today.
func sessionDateLabel(date string, now time.Time) (string, bool) {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date, false
	}
	layout := "Mon 2 Jan"
	if t.Year() != now.Year() {
		layout += " 2006"
	}
	return t.Format(layout), date == now.Format("2006-01-02")
}

// shortDate is a stored date as "13 Sep", with the year if it isn't this one.
func shortDate(date string, now time.Time) string {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}
	if t.Year() != now.Year() {
		return t.Format("2 Jan 2006")
	}
	return t.Format("2 Jan")
}

// missingDetails names the empty optional fields, for one "+ Add …" link.
func (p *SessionDetailPage) missingDetails() string {
	var m []string
	if p.Location == "" {
		m = append(m, "place")
	}
	if len(p.Packs) == 0 && len(p.DroneBatteries) == 0 {
		m = append(m, "batteries")
	}
	if p.Notes == "" {
		m = append(m, "notes")
	}
	if n := len(m); n > 1 {
		return strings.Join(m[:n-1], ", ") + " and " + m[n-1]
	}
	return strings.Join(m, "")
}
