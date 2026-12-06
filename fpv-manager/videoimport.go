package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// ---- Video import: upload videos first, sessions follow ----
//
// Each uploaded video is probed for its recording time and attached to the
// flight session on that (local) day — preferring one that shares a selected
// drone — or a new session is created for that day with the selected drones.
// The page uploads files one at a time, so same-day files never race.

type importResult struct {
	SessionID int    `json:"session_id"`
	Date      string `json:"date"`
	Created   bool   `json:"created"`
	Minutes   int    `json:"minutes"`
	Dated     bool   `json:"dated"` // false when the video had no recording time
}

func (a *App) handleVideoImportPage(w http.ResponseWriter, r *http.Request) {
	page := FieldPage{ActiveTab: "log"}
	rows, err := a.db.Query(r.Context(), `
        WITH last AS (SELECT id FROM sessions WHERE type='flight' ORDER BY session_date DESC, created_at DESC LIMIT 1)
        SELECT d.id, d.name,
               EXISTS(SELECT 1 FROM session_drones sd WHERE sd.drone_id=d.id AND sd.session_id=(SELECT id FROM last))
        FROM drones d WHERE d.status <> 'retired' ORDER BY d.name`)
	if err != nil {
		httpErr(w, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var d FieldDrone
		if rows.Scan(&d.ID, &d.Name, &d.Selected) == nil {
			page.Drones = append(page.Drones, d)
		}
	}
	render(w, "video-import", page)
}

// handleVideoImport receives one video (multipart: drone_ids fields first, then
// "video"), streaming it to disk rather than buffering it in memory.
func (a *App) handleVideoImport(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	mr, err := r.MultipartReader()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var droneIDs []int
	var filename, original string
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		switch part.FormName() {
		case "drone_ids":
			b, _ := io.ReadAll(io.LimitReader(part, 32))
			if id, err := strconv.Atoi(string(b)); err == nil && id > 0 {
				droneIDs = append(droneIDs, id)
			}
		case "video":
			original = part.FileName()
			filename = fmt.Sprintf("%d%s", time.Now().UnixNano(), filepath.Ext(original))
			dst := filepath.Join(a.videoDir, filename)
			out, err := os.Create(dst)
			if err != nil {
				httpErr(w, err)
				return
			}
			_, err = io.Copy(out, part)
			out.Close()
			if err != nil {
				os.Remove(dst)
				httpErr(w, err)
				return
			}
		}
	}
	if filename == "" {
		http.Error(w, "no video in upload", http.StatusBadRequest)
		return
	}
	dst := filepath.Join(a.videoDir, filename)
	meta := a.probeVideo(ctx, dst)

	tx, err := a.db.Begin(ctx)
	if err != nil {
		os.Remove(dst)
		httpErr(w, err)
		return
	}
	defer tx.Rollback(ctx)

	var res importResult
	res.Dated = meta.RecordedAt != nil
	// Local calendar day of the recording (DB session runs in local time).
	if err := tx.QueryRow(ctx, `SELECT TO_CHAR(COALESCE($1::timestamptz, NOW())::date,'YYYY-MM-DD')`, meta.RecordedAt).Scan(&res.Date); err != nil {
		os.Remove(dst)
		httpErr(w, err)
		return
	}
	err = tx.QueryRow(ctx, `
        SELECT s.id FROM sessions s
        WHERE s.type='flight' AND s.session_date=$1::date
        ORDER BY EXISTS(SELECT 1 FROM session_drones sd WHERE sd.session_id=s.id AND sd.drone_id = ANY($2)) DESC, s.created_at
        LIMIT 1`, res.Date, droneIDs).Scan(&res.SessionID)
	if err != nil { // no session that day: create one
		if err := tx.QueryRow(ctx, `INSERT INTO sessions (type, session_date) VALUES ('flight', $1::date) RETURNING id`, res.Date).Scan(&res.SessionID); err != nil {
			os.Remove(dst)
			httpErr(w, err)
			return
		}
		res.Created = true
	}
	for _, did := range droneIDs {
		if _, err := tx.Exec(ctx, `INSERT INTO session_drones (session_id,drone_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, res.SessionID, did); err != nil {
			os.Remove(dst)
			httpErr(w, err)
			return
		}
	}
	var videoDrone *int
	if len(droneIDs) == 1 {
		videoDrone = &droneIDs[0]
	}
	if _, err := tx.Exec(ctx, `
        INSERT INTO session_videos (session_id, filename, original_name, drone_id, recorded_at, duration_sec, probed)
        VALUES ($1,$2,$3,$4,$5,$6,TRUE)`,
		res.SessionID, filename, original, videoDrone, meta.RecordedAt, meta.DurationSec); err != nil {
		os.Remove(dst)
		httpErr(w, err)
		return
	}
	if err := tx.QueryRow(ctx, `SELECT session_minutes($1)`, res.SessionID).Scan(&res.Minutes); err != nil {
		os.Remove(dst)
		httpErr(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		os.Remove(dst)
		httpErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}
