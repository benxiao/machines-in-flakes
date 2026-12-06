package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
)

// ---- Battery packs ----
//
// Each battery model (batteries row) has individual packs (battery_packs).
// A pack's state tracks charge — storage / charged / empty — so we can nag
// about packs left full or flat. Cycles = history_cycles + logged uses.

// packIdleDays: a pack left charged or empty this long should go to storage voltage.
const packIdleDays = 3

type PackChip struct {
	ID       int
	Label    string
	State    string
	IdleDays int // days in the current state
}

// PackNeedsAttention reports whether a pack has sat charged or empty too long.
func (p PackChip) PackNeedsAttention() bool {
	return p.State != "storage" && p.IdleDays >= packIdleDays
}

type PackReading struct {
	ID         int
	MeasuredOn string
	IRmOhm     float64
	Notes      string
}

type PackSession struct {
	ID    int
	Date  string
	Title string
	Drone string
	Uses  int
}

type PackPage struct {
	ActiveTab     string
	ID            int
	BatteryID     int
	Model         string
	Label         string
	State         string
	IdleDays      int
	HistoryCycles int
	LoggedCycles  int
	Retired       bool
	Notes         string
	Readings      []PackReading
	Sessions      []PackSession
	Today         string
}

func (p PackPage) Cycles() int { return p.HistoryCycles + p.LoggedCycles }

// packModelLabel is the SQL display name of a pack's model, e.g. "GNB 850 4S".
const packModelLabel = `COALESCE(br.name||' ','')||b.name||COALESCE(' '||c.label,'')`

// packsByBattery returns active packs per battery model.
func (a *App) packsByBattery(ctx context.Context) (map[int][]PackChip, error) {
	rows, err := a.db.Query(ctx, `
        SELECT battery_id, id, label, state, (CURRENT_DATE - state_changed_at::date)::int
        FROM battery_packs WHERE retired_at IS NULL
        ORDER BY battery_id, length(label), label`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int][]PackChip{}
	for rows.Next() {
		var bid int
		var p PackChip
		if err := rows.Scan(&bid, &p.ID, &p.Label, &p.State, &p.IdleDays); err != nil {
			return nil, err
		}
		out[bid] = append(out[bid], p)
	}
	return out, rows.Err()
}

func (a *App) handlePack(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	var p PackPage
	var retiredAt *string
	err := a.db.QueryRow(ctx, `
        SELECT p.id, p.battery_id, `+packModelLabel+`, p.label, p.state,
               (CURRENT_DATE - p.state_changed_at::date)::int, p.history_cycles,
               COALESCE((SELECT SUM(uses) FROM session_packs WHERE pack_id=p.id),0)::int,
               TO_CHAR(p.retired_at,'YYYY-MM-DD'), p.notes
        FROM battery_packs p
        JOIN batteries b ON b.id=p.battery_id
        LEFT JOIN brands br ON br.id=b.brand_id
        LEFT JOIN cells c ON c.id=b.cell_id
        WHERE p.id=$1`, id).Scan(&p.ID, &p.BatteryID, &p.Model, &p.Label, &p.State, &p.IdleDays,
		&p.HistoryCycles, &p.LoggedCycles, &retiredAt, &p.Notes)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	p.Retired = retiredAt != nil
	rows, err := a.db.Query(ctx, `SELECT id, TO_CHAR(measured_on,'YYYY-MM-DD'), ir_mohm::float8, notes
        FROM pack_readings WHERE pack_id=$1 ORDER BY measured_on DESC, id DESC`, id)
	if err != nil {
		httpErr(w, err)
		return
	}
	for rows.Next() {
		var rd PackReading
		if rows.Scan(&rd.ID, &rd.MeasuredOn, &rd.IRmOhm, &rd.Notes) == nil {
			p.Readings = append(p.Readings, rd)
		}
	}
	rows.Close()
	rows, err = a.db.Query(ctx, `SELECT s.id, TO_CHAR(s.session_date,'YYYY-MM-DD'), s.title, COALESCE(d.name,''), sp.uses
        FROM session_packs sp JOIN sessions s ON s.id=sp.session_id LEFT JOIN drones d ON d.id=sp.drone_id
        WHERE sp.pack_id=$1 ORDER BY s.session_date DESC`, id)
	if err != nil {
		httpErr(w, err)
		return
	}
	for rows.Next() {
		var s PackSession
		if rows.Scan(&s.ID, &s.Date, &s.Title, &s.Drone, &s.Uses) == nil {
			p.Sessions = append(p.Sessions, s)
		}
	}
	rows.Close()
	p.ActiveTab = "batteries"
	p.Today = timeNowDate()
	render(w, "pack", p)
}

// handlePackAction applies one change to a pack, chosen by the "action" field.
func (a *App) handlePackAction(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		httpErr(w, err)
		return
	}
	var err error
	switch r.FormValue("action") {
	case "state":
		st := r.FormValue("state")
		if st != "storage" && st != "charged" && st != "empty" {
			http.Error(w, "bad state", http.StatusBadRequest)
			return
		}
		_, err = a.db.Exec(ctx, `UPDATE battery_packs SET state=$1, state_changed_at=NOW() WHERE id=$2 AND state<>$1`, st, id)
	case "edit":
		label := strings.TrimSpace(r.FormValue("label"))
		if label == "" {
			http.Error(w, "label required", http.StatusBadRequest)
			return
		}
		hist := derefInt(nullIntPtr(r.FormValue("history_cycles")))
		_, err = a.db.Exec(ctx, `UPDATE battery_packs SET label=$1, notes=$2, history_cycles=GREATEST(0,$3) WHERE id=$4`,
			label, r.FormValue("notes"), hist, id)
	case "retire", "unretire":
		err = a.setPackRetired(ctx, id, r.FormValue("action") == "retire")
	case "reading":
		ir := nullFloat64(r.FormValue("ir_mohm"))
		if ir == nil || *ir <= 0 {
			http.Error(w, "IR reading required", http.StatusBadRequest)
			return
		}
		_, err = a.db.Exec(ctx, `INSERT INTO pack_readings (pack_id, measured_on, ir_mohm, notes) VALUES ($1, COALESCE($2, CURRENT_DATE), $3, $4)`,
			id, nullDate(r.FormValue("measured_on")), *ir, r.FormValue("notes"))
	default:
		http.Error(w, "unknown action", http.StatusBadRequest)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	backTo(w, r, fmt.Sprintf("/packs/%d", id))
}

// setPackRetired retires or restores a pack and keeps batteries.count equal to
// the active pack count (the sync trigger then has nothing to do).
func (a *App) setPackRetired(ctx context.Context, id int, retire bool) error {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var bid int
	q := `UPDATE battery_packs SET retired_at=NOW() WHERE id=$1 AND retired_at IS NULL RETURNING battery_id`
	if !retire {
		q = `UPDATE battery_packs SET retired_at=NULL WHERE id=$1 AND retired_at IS NOT NULL RETURNING battery_id`
	}
	if err := tx.QueryRow(ctx, q, id).Scan(&bid); err == pgx.ErrNoRows {
		return nil // already in that state
	} else if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE batteries SET count=(SELECT COUNT(*) FROM battery_packs WHERE battery_id=$1 AND retired_at IS NULL) WHERE id=$1`, bid); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (a *App) handlePackReadingDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	var packID int
	if err := a.db.QueryRow(r.Context(), `DELETE FROM pack_readings WHERE id=$1 RETURNING pack_id`, id).Scan(&packID); err != nil {
		http.NotFound(w, r)
		return
	}
	backTo(w, r, fmt.Sprintf("/packs/%d", packID))
}
