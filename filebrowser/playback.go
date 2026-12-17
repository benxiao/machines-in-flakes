package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
)

// defaultAudioResumeMinSec: 15 min — above any normal song, below a typical
// audiobook chapter. Long classical movements may land either side; tune via
// FB_AUDIO_RESUME_MIN_SEC (0 = resume every audio track, the old behaviour).
const defaultAudioResumeMinSec = 15 * 60

func parseAudioResumeMinSec(v string) float64 {
	if v == "" {
		return defaultAudioResumeMinSec
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil || n < 0 {
		return defaultAudioResumeMinSec
	}
	return n
}

// audioResumeMinSecFor: the user's own threshold from Settings, else the
// server default.
func (a *App) audioResumeMinSecFor(ctx context.Context, userID int64) float64 {
	var v *float64
	if a.db.QueryRow(ctx, `SELECT audio_resume_min_sec FROM users WHERE id = $1`, userID).Scan(&v) != nil || v == nil {
		return a.audioResumeMinSec
	}
	return *v
}

// handleSaveAudioResume stores the threshold from the Settings page.
// {"minutes": null} clears it back to the server default.
func (a *App) handleSaveAudioResume(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Minutes *float64 `json:"minutes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || (req.Minutes != nil && *req.Minutes < 0) {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	var sec *float64
	if req.Minutes != nil {
		v := *req.Minutes * 60
		sec = &v
	}
	if _, err := a.db.Exec(r.Context(), `UPDATE users SET audio_resume_min_sec = $2 WHERE id = $1`, uid(r), sec); err != nil {
		httpErr(w, err, 500)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// fmtMinutes renders seconds as minutes for the Settings input, without a
// trailing ".0" (900 → "15", 90 → "1.5").
func fmtMinutes(sec float64) string {
	return strconv.FormatFloat(sec/60, 'f', -1, 64)
}

// Accepted per-track speed range. Wider than the UI slider (0.7–1.3) so a
// future range change doesn't need a server change, but rejects nonsense.
const minTrackSpeed, maxTrackSpeed = 0.25, 4.0

// normTrackSpeed: the value to store for a requested speed — nil (forget it)
// for normal speed, ok=false for out-of-range input.
func normTrackSpeed(v float64) (stored *float64, ok bool) {
	if v < minTrackSpeed || v > maxTrackSpeed {
		return nil, false
	}
	if math.Abs(v-1) < 0.005 {
		return nil, true
	}
	return &v, true
}

// handleSaveTrackSpeed remembers a track's playback speed (speed 1 forgets it).
// Upserts so a track that's never had a position saved can still get one.
func (a *App) handleSaveTrackSpeed(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path  string  `json:"path"`
		Speed float64 `json:"speed"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	absPath := filepath.Clean(req.Path)
	if !a.isAllowedPath(r, absPath) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	speed, ok := normTrackSpeed(req.Speed)
	if !ok {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	var err error
	if speed == nil {
		// Don't create a row just to record "normal".
		_, err = a.db.Exec(r.Context(), `UPDATE video_positions SET speed = NULL WHERE user_id = $1 AND path = $2`, uid(r), absPath)
	} else {
		// updated_at deliberately untouched: Recent orders by it, and changing
		// speed isn't playing.
		_, err = a.db.Exec(r.Context(), `
			INSERT INTO video_positions (user_id, path, speed) VALUES ($1, $2, $3)
			ON CONFLICT (user_id, path) DO UPDATE SET speed = EXCLUDED.speed
		`, uid(r), absPath, *speed)
	}
	if err != nil {
		httpErr(w, err, 500)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// fillTrackSpeeds sets Speed on each item from the user's remembered speeds,
// so the player knows a track's speed before it starts (the gapless engine
// fetches the next track, already time-stretched, ahead of the boundary).
func (a *App) fillTrackSpeeds(ctx context.Context, userID int64, items []PlaylistItem) {
	if len(items) == 0 {
		return
	}
	paths := make([]string, len(items))
	for i, it := range items {
		paths[i] = it.Path
	}
	rows, err := a.db.Query(ctx, `
		SELECT path, speed FROM video_positions
		WHERE user_id = $1 AND speed IS NOT NULL AND path = ANY($2)
	`, userID, paths)
	if err != nil {
		return
	}
	defer rows.Close()
	speeds := map[string]float64{}
	for rows.Next() {
		var p string
		var s float64
		if rows.Scan(&p, &s) == nil {
			speeds[p] = s
		}
	}
	for i := range items {
		items[i].Speed = speeds[items[i].Path]
	}
}

// skipAudioResume: a short audio track shouldn't remember where it stopped.
// durationSec <= 0 means the client doesn't know the length yet (e.g. still
// buffering), in which case the position is kept as before.
func skipAudioResume(absPath string, durationSec, minSec float64) bool {
	return minSec > 0 && durationSec > 0 && durationSec < minSec &&
		classifyExt(filepath.Ext(absPath)) == "audio"
}

type videoPositionResp struct {
	Position   float64 `json:"position"`
	WatchCount int64   `json:"watch_count"`
	// Audio only: tracks shorter than this don't resume. The client checks
	// it once the duration is known, so resume points saved before the
	// threshold existed are ignored too.
	ResumeMinSec float64 `json:"resume_min_sec,omitempty"`
	// Remembered playback speed; 0/omitted = normal (1x).
	Speed float64 `json:"speed,omitempty"`
}

type videoPositionReq struct {
	Path      string  `json:"path"`
	Position  float64 `json:"position"`
	Completed bool    `json:"completed"`
	DeltaSec  int     `json:"delta_sec"`
	Duration  float64 `json:"duration"` // seconds; 0 = unknown
}

func (a *App) handleGetVideoPosition(w http.ResponseWriter, r *http.Request) {
	rawPath := r.URL.Query().Get("path")
	if rawPath == "" {
		http.NotFound(w, r)
		return
	}
	absPath := filepath.Clean(rawPath)
	if !a.isAllowedPath(r, absPath) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	var resp videoPositionResp
	var speed *float64
	err := a.db.QueryRow(r.Context(),
		`SELECT position_sec, watch_count, speed FROM video_positions WHERE user_id = $1 AND path = $2`, uid(r), absPath,
	).Scan(&resp.Position, &resp.WatchCount, &speed)
	if err == nil && speed != nil {
		resp.Speed = *speed
	}
	if err != nil {
		resp = videoPositionResp{}
	}
	if classifyExt(filepath.Ext(absPath)) == "audio" {
		resp.ResumeMinSec = a.audioResumeMinSecFor(r.Context(), uid(r))
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

type trackBookmark struct {
	ID          int64   `json:"id"`
	Label       string  `json:"label"`
	PositionSec float64 `json:"position_sec"`
}

func (a *App) handleListBookmarks(w http.ResponseWriter, r *http.Request) {
	absPath := filepath.Clean(r.URL.Query().Get("path"))
	if !a.isAllowedPath(r, absPath) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	rows, err := a.db.Query(r.Context(), `
		SELECT id, label, position_sec FROM track_bookmarks
		WHERE user_id = $1 AND path = $2 ORDER BY position_sec ASC
	`, uid(r), absPath)
	if err != nil {
		httpErr(w, err, 500)
		return
	}
	defer rows.Close()
	marks := []trackBookmark{}
	for rows.Next() {
		var b trackBookmark
		if rows.Scan(&b.ID, &b.Label, &b.PositionSec) == nil {
			marks = append(marks, b)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(marks)
}

func (a *App) handleAddBookmark(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path        string  `json:"path"`
		Label       string  `json:"label"`
		PositionSec float64 `json:"position_sec"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	absPath := filepath.Clean(req.Path)
	if !a.isAllowedPath(r, absPath) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	if req.PositionSec < 0 {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	label := strings.TrimSpace(req.Label)
	if label == "" {
		label = fmtDurStr(int64(req.PositionSec))
	}
	var id int64
	err := a.db.QueryRow(r.Context(), `
		INSERT INTO track_bookmarks (user_id, path, label, position_sec) VALUES ($1, $2, $3, $4)
		RETURNING id
	`, uid(r), absPath, label, req.PositionSec).Scan(&id)
	if err != nil {
		httpErr(w, err, 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trackBookmark{ID: id, Label: label, PositionSec: req.PositionSec})
}

func (a *App) handleDeleteBookmark(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if _, err := a.db.Exec(r.Context(), `DELETE FROM track_bookmarks WHERE id = $1 AND user_id = $2`, id, uid(r)); err != nil {
		httpErr(w, err, 500)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// folderKeyFor names the top-level folder a path groups under for the "top
// folders" stat: the first path segment below whichever allowed root most
// specifically contains it (e.g. the composer under a Classical music root),
// or the root's own name if the file sits directly inside it.
func folderKeyFor(absPath string, roots []string) string {
	var best string
	for _, root := range roots {
		if underRoot(absPath, root) && len(root) > len(best) {
			best = root
		}
	}
	if best == "" {
		return ""
	}
	rel := strings.TrimPrefix(absPath, best+"/")
	if rel == absPath {
		return filepath.Base(best)
	}
	if i := strings.IndexByte(rel, '/'); i >= 0 {
		return rel[:i]
	}
	return filepath.Base(best)
}

func (a *App) accumulatePlayTime(ctx context.Context, userID int64, deltaSec int, mediaType, folder string) {
	if deltaSec <= 0 || deltaSec > 30 {
		return
	}
	if mediaType == "" {
		mediaType = "video"
	}
	a.db.Exec(ctx, `
		INSERT INTO play_time (user_id, day, media_type, seconds) VALUES ($1, CURRENT_DATE, $2, $3)
		ON CONFLICT (user_id, day, media_type) DO UPDATE SET seconds = play_time.seconds + EXCLUDED.seconds
	`, userID, mediaType, deltaSec)
	if folder != "" {
		a.db.Exec(ctx, `
			INSERT INTO folder_play_time (user_id, media_type, folder, seconds) VALUES ($1, $2, $3, $4)
			ON CONFLICT (user_id, media_type, folder) DO UPDATE SET seconds = folder_play_time.seconds + EXCLUDED.seconds
		`, userID, mediaType, folder, deltaSec)
	}
}

func (a *App) handlePlayStats(w http.ResponseWriter, r *http.Request) {
	var todaySec, totalSec, audioTodaySec, audioTotalSec int64
	a.db.QueryRow(r.Context(), `
		SELECT COALESCE(SUM(CASE WHEN day = CURRENT_DATE AND media_type = 'video' THEN seconds END), 0),
		       COALESCE(SUM(CASE WHEN media_type = 'video' THEN seconds END), 0),
		       COALESCE(SUM(CASE WHEN day = CURRENT_DATE AND media_type = 'audio' THEN seconds END), 0),
		       COALESCE(SUM(CASE WHEN media_type = 'audio' THEN seconds END), 0)
		FROM play_time WHERE user_id = $1`, uid(r)).Scan(&todaySec, &totalSec, &audioTodaySec, &audioTotalSec)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"today_sec":%d,"total_sec":%d,"audio_today_sec":%d,"audio_total_sec":%d}`,
		todaySec, totalSec, audioTodaySec, audioTotalSec)
}

func (a *App) handleSaveVideoPosition(w http.ResponseWriter, r *http.Request) {
	var req videoPositionReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	absPath := filepath.Clean(req.Path)
	if !a.isAllowedPath(r, absPath) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	mediaType := "video"
	if classifyExt(filepath.Ext(absPath)) == "audio" {
		mediaType = "audio"
	}
	if mediaType == "audio" && skipAudioResume(absPath, req.Duration, a.audioResumeMinSecFor(r.Context(), uid(r))) {
		// Still upserted (not skipped) so updated_at and play-time stats
		// carry on; position 0 just keeps it out of "Continue".
		req.Position = 0
	}
	var err error
	if req.Completed {
		_, err = a.db.Exec(r.Context(), `
			INSERT INTO video_positions (user_id, path, position_sec, watch_count, updated_at)
			VALUES ($1, $2, 0, 1, now())
			ON CONFLICT (user_id, path) DO UPDATE
			  SET position_sec = 0,
			      watch_count  = video_positions.watch_count + 1,
			      updated_at   = now()
		`, uid(r), absPath)
	} else {
		_, err = a.db.Exec(r.Context(), `
			INSERT INTO video_positions (user_id, path, position_sec, duration_sec, updated_at)
			VALUES ($1, $2, $3, NULLIF($4::double precision, 0), now())
			ON CONFLICT (user_id, path) DO UPDATE
			  SET position_sec = EXCLUDED.position_sec,
			      duration_sec = COALESCE(EXCLUDED.duration_sec, video_positions.duration_sec),
			      updated_at   = now()
		`, uid(r), absPath, req.Position, req.Duration)
	}
	if err != nil {
		httpErr(w, err, 500)
		return
	}
	a.accumulatePlayTime(r.Context(), uid(r), req.DeltaSec, mediaType, folderKeyFor(absPath, a.allowedRoots(r)))
	w.WriteHeader(http.StatusNoContent)
}
