package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ---- Telemetry ingest ----
//
// The ESP32 telemetry logger uploads each flight in two calls: create (the
// metadata) and data (the .etl recording). It deletes its own copy, the only
// other one, as soon as a reply says "complete" with the right size and crc32.
// So "complete" is only ever sent after the file on disk was read back and
// checked, and both calls can be repeated safely.
//
// What the logger does with each status: 401/403 stops and shows an auth error;
// 5xx or a dropped connection retries later; 409 and other 4xx park that flight
// until the user clears it, and carry on with the next one.

const (
	maxTelemetryMeta = 64 << 10
	maxTelemetryFile = 16 << 20 // the largest logger flash
)

var (
	flightIDRe = regexp.MustCompile(`^[0-9a-f]{6}-[0-9]{6,10}-[0-9]{2,10}$`)
	crc32Re    = regexp.MustCompile(`^[0-9a-f]{8}$`)
	deviceIDRe = regexp.MustCompile(`^[0-9a-f]{6}$`)
)

// flightMeta is the part of the create call the server itself needs.
type flightMeta struct {
	FlightID  string     `json:"flight_id"`
	Format    string     `json:"format"`
	Firmware  string     `json:"firmware"`
	SizeBytes int64      `json:"size_bytes"`
	CRC32     string     `json:"crc32"`
	StartUTC  *time.Time `json:"start_utc"`
	Summary   struct {
		DurationS *float64 `json:"duration_s"`
		ArmedS    *float64 `json:"armed_s"`
	} `json:"summary"`
}

func parseFlightMeta(body []byte) (flightMeta, error) {
	var m flightMeta
	if err := json.Unmarshal(body, &m); err != nil {
		return m, fmt.Errorf("bad JSON: %w", err)
	}
	m.CRC32 = strings.ToLower(m.CRC32)
	switch {
	case !flightIDRe.MatchString(m.FlightID):
		return m, errors.New("bad flight_id")
	case m.Format != "fpvl":
		return m, errors.New("unknown format")
	case !crc32Re.MatchString(m.CRC32):
		return m, errors.New("bad crc32")
	case m.SizeBytes <= 0 || m.SizeBytes > maxTelemetryFile:
		return m, errors.New("bad size_bytes")
	}
	return m, nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("telemetry: reply: %v", err)
	}
}

func telemetryError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func telemetryFail(w http.ResponseWriter, err error) {
	log.Printf("telemetry: %v", err)
	telemetryError(w, http.StatusInternalServerError, "internal error")
}

// fileCRC reads a file back and returns its size and crc32.
func fileCRC(path string) (int64, string, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	h := crc32.NewIEEE()
	n, err := io.Copy(h, f)
	return n, fmt.Sprintf("%08x", h.Sum32()), err
}

func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

func (a *App) telemetryPath(flightID string) string {
	return filepath.Join(a.telemetryDir, flightID+".etl")
}

// initTelemetryDir creates the directory and removes uploads cut short by a crash.
func initTelemetryDir(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	parts, err := filepath.Glob(filepath.Join(dir, "*.part"))
	if err != nil {
		return err
	}
	for _, p := range parts {
		if err := os.Remove(p); err != nil {
			return err
		}
	}
	return nil
}

// telemetryAuth wraps an API handler with the bearer token check and passes on
// the logger's id.
func (a *App) telemetryAuth(h func(http.ResponseWriter, *http.Request, int)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			telemetryError(w, http.StatusUnauthorized, "missing token")
			return
		}
		device := r.Header.Get("X-Logger-Id")
		if !deviceIDRe.MatchString(device) {
			device = ""
		}
		sum := sha256.Sum256([]byte(token))
		var id int
		err := a.db.QueryRow(r.Context(), `
			UPDATE telemetry_loggers
			SET last_seen_at = now(), device_id = COALESCE(NULLIF($2,''), device_id)
			WHERE token_sha256 = $1 RETURNING id`, sum[:], device).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			telemetryError(w, http.StatusUnauthorized, "bad token")
			return
		}
		if err != nil {
			telemetryFail(w, err)
			return
		}
		h(w, r, id)
	}
}

func (a *App) handleTelemetryHealth(w http.ResponseWriter, r *http.Request, _ int) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "server_time": time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
	})
}

// handleTelemetryCreate registers a flight. 201 asks for the recording; 200
// "complete" means it is already stored and the logger can delete its copy.
func (a *App) handleTelemetryCreate(w http.ResponseWriter, r *http.Request, loggerID int) {
	ctx := r.Context()
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxTelemetryMeta))
	if err != nil {
		telemetryError(w, http.StatusBadRequest, "cannot read metadata")
		return
	}
	m, err := parseFlightMeta(body)
	if err != nil {
		telemetryError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := a.db.Exec(ctx, `UPDATE telemetry_loggers SET firmware=$2 WHERE id=$1`, loggerID, m.Firmware); err != nil {
		telemetryFail(w, err)
		return
	}
	// A flight that is still waiting for its recording can be replaced: nothing
	// is stored under that id yet. A stored one never is.
	tag, err := a.db.Exec(ctx, `
		INSERT INTO telemetry_flights (flight_id,logger_id,size_bytes,crc32,start_utc,duration_s,armed_s,metadata)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		ON CONFLICT (flight_id) DO UPDATE SET
			logger_id=EXCLUDED.logger_id, size_bytes=EXCLUDED.size_bytes, crc32=EXCLUDED.crc32,
			start_utc=EXCLUDED.start_utc, duration_s=EXCLUDED.duration_s, armed_s=EXCLUDED.armed_s,
			metadata=EXCLUDED.metadata
		WHERE telemetry_flights.stored_at IS NULL`,
		m.FlightID, loggerID, m.SizeBytes, m.CRC32, m.StartUTC, m.Summary.DurationS, m.Summary.ArmedS, string(body))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && strings.HasPrefix(pgErr.Code, "22") { // data exception, e.g. \u0000 in a string
		telemetryError(w, http.StatusBadRequest, "metadata cannot be stored: "+pgErr.Message)
		return
	}
	if err != nil {
		telemetryFail(w, err)
		return
	}
	if tag.RowsAffected() == 1 {
		writeJSON(w, http.StatusCreated, map[string]string{"flight_id": m.FlightID, "status": "awaiting_data"})
		return
	}

	// Already stored. Same content?
	var size int64
	var crc string
	if err := a.db.QueryRow(ctx, `SELECT size_bytes, crc32 FROM telemetry_flights WHERE flight_id=$1`, m.FlightID).
		Scan(&size, &crc); err != nil {
		telemetryFail(w, err)
		return
	}
	if size != m.SizeBytes || crc != m.CRC32 {
		telemetryError(w, http.StatusConflict, "same flight id, different content")
		return
	}
	// The logger deletes its copy on "complete", so look at ours first. If it has
	// gone missing or bad, ask for the recording again.
	n, got, err := fileCRC(a.telemetryPath(m.FlightID))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		telemetryFail(w, err)
		return
	}
	if err != nil || n != size || got != crc {
		log.Printf("telemetry: %s: stored file is missing or damaged, asking for it again", m.FlightID)
		writeJSON(w, http.StatusCreated, map[string]string{"flight_id": m.FlightID, "status": "awaiting_data"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"flight_id": m.FlightID, "status": "complete"})
}

// handleTelemetryData stores the recording of a created flight.
func (a *App) handleTelemetryData(w http.ResponseWriter, r *http.Request, _ int) {
	id := r.PathValue("id")
	if !flightIDRe.MatchString(id) {
		telemetryError(w, http.StatusNotFound, "no such flight")
		return
	}
	var size int64
	var crc string
	err := a.db.QueryRow(r.Context(), `SELECT size_bytes, crc32 FROM telemetry_flights WHERE flight_id=$1`, id).Scan(&size, &crc)
	if errors.Is(err, pgx.ErrNoRows) {
		telemetryError(w, http.StatusNotFound, "create the flight first")
		return
	}
	if err != nil {
		telemetryFail(w, err)
		return
	}
	if claimed := strings.ToLower(r.Header.Get("X-Content-CRC32")); claimed != crc {
		telemetryError(w, http.StatusConflict, "X-Content-CRC32 differs from the created flight")
		return
	}
	if r.ContentLength >= 0 && r.ContentLength != size {
		telemetryError(w, http.StatusBadRequest, "body size differs from the created flight")
		return
	}

	stored, got, err := a.storeRecording(id, http.MaxBytesReader(w, r.Body, maxTelemetryFile), size, crc)
	switch {
	case errors.Is(err, errRecordingMismatch):
		log.Printf("telemetry: %s: got %d bytes crc %s, expected %d bytes crc %s", id, stored, got, size, crc)
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "crc or size mismatch", "stored_bytes": stored, "crc32": got})
		return
	case err != nil:
		telemetryFail(w, fmt.Errorf("store %s: %w", id, err))
		return
	}

	// The file is safe; record that even if the logger has hung up meanwhile.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 10*time.Second)
	defer cancel()
	tag, err := a.db.Exec(ctx, `
		UPDATE telemetry_flights SET stored_at = COALESCE(stored_at, now())
		WHERE flight_id=$1 AND size_bytes=$2 AND crc32=$3`, id, size, crc)
	if err == nil && tag.RowsAffected() != 1 {
		err = fmt.Errorf("%s changed during the upload", id)
	}
	if err != nil {
		telemetryFail(w, err)
		return
	}
	log.Printf("telemetry: stored %s (%d bytes, crc %s)", id, stored, got)
	writeJSON(w, http.StatusCreated, map[string]any{
		"flight_id": id, "stored_bytes": stored, "crc32": got, "status": "complete",
	})
}

var errRecordingMismatch = errors.New("recording does not match its size or crc32")

// storeRecording writes the body to a temporary file, flushes it to disk, reads
// it back, and only moves it into place if size and crc32 are as expected. It
// returns what was read back.
func (a *App) storeRecording(id string, body io.Reader, size int64, crc string) (int64, string, error) {
	tmp, err := os.CreateTemp(a.telemetryDir, id+".*.part")
	if err != nil {
		return 0, "", err
	}
	defer os.Remove(tmp.Name()) // no-op once renamed
	_, err = io.Copy(tmp, body)
	if err == nil {
		err = tmp.Chmod(0644) // CreateTemp makes it 0600; match the other media files
	}
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return 0, "", err
	}
	n, got, err := fileCRC(tmp.Name())
	if err != nil {
		return 0, "", err
	}
	if n != size || got != crc {
		return n, got, errRecordingMismatch
	}
	if err := os.Rename(tmp.Name(), a.telemetryPath(id)); err != nil {
		return 0, "", err
	}
	return n, got, syncDir(a.telemetryDir)
}
