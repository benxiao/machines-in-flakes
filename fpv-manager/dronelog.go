package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (a *App) handleDroneLogAdd(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		httpErr(w, err)
		return
	}
	loggedAt := time.Now()
	if s := r.FormValue("logged_at"); s != "" {
		if t, err := time.ParseInLocation("2006-01-02T15:04", s, time.Local); err == nil {
			loggedAt = t
		}
	}
	body := strings.TrimSpace(r.FormValue("body"))
	if note := a.consumePart(r.Context(), r.FormValue("part"), r.FormValue("part_qty")); note != "" {
		if body == "" {
			body = note
		} else {
			body += "\n" + note
		}
	}
	if body != "" {
		a.db.Exec(r.Context(),
			`INSERT INTO drone_log_entries (drone_id, logged_at, body) VALUES ($1, $2, $3)`,
			id, loggedAt, body)
	}
	http.Redirect(w, r, fmt.Sprintf("/drones/%d", id), http.StatusSeeOther)
}

// partTables maps part option types to their inventory tables (all have name + brand_id).
var partTables = map[string]string{
	"frame": "frames", "fc": "flight_controllers", "esc": "escs",
	"motor": "motors", "vtx": "vtx_units", "gps": "gps_modules", "rx": "radio_receivers",
}

// partOptions lists in-stock props and components for the repair-log "part used" dropdown.
// Values are encoded as "type:id", e.g. "prop:3" or "motor:7".
func (a *App) partOptions(ctx context.Context) []PartOption {
	sql := `
        SELECT 'prop:'||p.id,
               'Prop: '||COALESCE(b.name||' ','')||p.name||COALESCE(' '||s.label||'"','')||' — have '||p.quantity
        FROM propellers p
        LEFT JOIN brands b ON b.id=p.brand_id
        LEFT JOIN sizes s ON s.id=p.size_id
        WHERE p.quantity > 0`
	labels := map[string]string{
		"frame": "Frame", "fc": "FC", "esc": "ESC",
		"motor": "Motor", "vtx": "VTX", "gps": "GPS", "rx": "RX",
	}
	for _, typ := range []string{"frame", "fc", "esc", "motor", "vtx", "gps", "rx"} {
		sql += `
        UNION ALL
        SELECT '` + typ + `:'||t.id,
               '` + labels[typ] + `: '||COALESCE(b.name||' ','')||t.name||' — have '||ic.count
        FROM ` + partTables[typ] + ` t
        JOIN item_counts ic ON ic.item_type='` + typ + `' AND ic.item_id=t.id
        LEFT JOIN brands b ON b.id=t.brand_id
        WHERE ic.count > 0`
	}
	sql += `
        ORDER BY 2`
	rows, err := a.db.Query(ctx, sql)
	if err != nil {
		log.Printf("part options: %v", err)
		return nil
	}
	defer rows.Close()
	var opts []PartOption
	for rows.Next() {
		var o PartOption
		if rows.Scan(&o.Value, &o.Label) == nil {
			opts = append(opts, o)
		}
	}
	return opts
}

// consumePart decrements stock for a "type:id" part value and returns a log note like
// "Used 2× HQProp 3.5"; empty input or unknown parts return "".
func (a *App) consumePart(ctx context.Context, part, qtyStr string) string {
	part = strings.TrimSpace(part)
	if part == "" {
		return ""
	}
	typ, idStr, ok := strings.Cut(part, ":")
	if !ok {
		return ""
	}
	pid, _ := strconv.Atoi(idStr)
	if pid <= 0 {
		return ""
	}
	qty, _ := strconv.Atoi(qtyStr)
	if qty <= 0 {
		qty = 1
	}
	var name string
	var err error
	switch {
	case typ == "prop":
		err = a.db.QueryRow(ctx, `
            UPDATE propellers SET quantity=GREATEST(quantity-$2,0) WHERE id=$1
            RETURNING COALESCE((SELECT b.name||' ' FROM brands b WHERE b.id=propellers.brand_id),'')||propellers.name||' props'`,
			pid, qty).Scan(&name)
	case partTables[typ] != "":
		table := partTables[typ]
		if _, err = a.db.Exec(ctx, `
            UPDATE item_counts SET count=GREATEST(count-$3,0) WHERE item_type=$1 AND item_id=$2`,
			typ, pid, qty); err == nil {
			err = a.db.QueryRow(ctx, `
                SELECT COALESCE(b.name||' ','')||t.name FROM `+table+` t
                LEFT JOIN brands b ON b.id=t.brand_id WHERE t.id=$1`, pid).Scan(&name)
		}
	default:
		return ""
	}
	if err != nil {
		log.Printf("consume part %s: %v", part, err)
		return ""
	}
	return fmt.Sprintf("Used %d× %s", qty, name)
}

func (a *App) handleDroneLogDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	var droneID int
	err := a.db.QueryRow(ctx, `SELECT drone_id FROM drone_log_entries WHERE id=$1`, id).Scan(&droneID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(ctx, `DELETE FROM drone_log_entries WHERE id=$1`, id)
	http.Redirect(w, r, fmt.Sprintf("/drones/%d", droneID), http.StatusSeeOther)
}

func (a *App) handleDroneLogEdit(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		httpErr(w, err)
		return
	}
	ctx := r.Context()
	var droneID int
	err := a.db.QueryRow(ctx, `SELECT drone_id FROM drone_log_entries WHERE id=$1`, id).Scan(&droneID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	loggedAt := time.Now()
	if s := r.FormValue("logged_at"); s != "" {
		if t, err := time.ParseInLocation("2006-01-02T15:04", s, time.Local); err == nil {
			loggedAt = t
		}
	}
	body := strings.TrimSpace(r.FormValue("body"))
	a.db.Exec(ctx, `UPDATE drone_log_entries SET logged_at=$1, body=$2 WHERE id=$3`, loggedAt, body, id)
	http.Redirect(w, r, fmt.Sprintf("/drones/%d", droneID), http.StatusSeeOther)
}
