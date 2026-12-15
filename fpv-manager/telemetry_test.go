package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestParseFlightMeta(t *testing.T) {
	ok := `{"flight_id":"a1b2c3-000123-01","format":"fpvl","size_bytes":10,"crc32":"9F3C21AA","start_utc":null,"summary":{"duration_s":80.0}}`
	m, err := parseFlightMeta([]byte(ok))
	if err != nil || m.CRC32 != "9f3c21aa" || m.StartUTC != nil || m.Summary.DurationS == nil || *m.Summary.DurationS != 80 {
		t.Fatalf("got %+v, %v", m, err)
	}
	for _, c := range [][2]string{
		{"a1b2c3-000123-01", "../../etc/passwd"},
		{"a1b2c3-000123-01", "a1b2c3-000123-01/x"},
		{`"fpvl"`, `"other"`},
		{"9F3C21AA", "xyz"},
		{":10,", ":0,"},
		{":10,", ":99999999,"},
		{"null", `"yesterday"`},
	} {
		if _, err := parseFlightMeta([]byte(strings.Replace(ok, c[0], c[1], 1))); err == nil {
			t.Errorf("accepted %s", c[1])
		}
	}
}

func TestLoggerToken(t *testing.T) {
	a, err := newLoggerToken()
	b, _ := newLoggerToken()
	if err != nil || len(a) != 24 || a == b || strings.ToLower(a) != a {
		t.Errorf("tokens %q %q %v", a, b, err)
	}
}

func TestLoggerBaseURL(t *testing.T) {
	for _, c := range []struct{ ip, want string }{
		{"192.168.30.7", "http://192.168.30.7:10091"},
		{"100.64.0.5", "http://athena:10091"}, // Tailscale: the logger cannot reach it
		{"127.0.0.1", "http://athena:10091"},
	} {
		if got := loggerBaseURL(&net.TCPAddr{IP: net.ParseIP(c.ip), Port: 10091}, "athena:10091"); got != c.want {
			t.Errorf("%s: got %s", c.ip, got)
		}
	}
}

// TestTelemetryIngest runs the API against a real database. Set FPV_TEST_DSN to
// an empty throwaway database, never the live one:
//
//	FPV_TEST_DSN="host=/tmp/pg dbname=postgres" go test -run Telemetry ./...
func TestTelemetryIngest(t *testing.T) {
	dsn := os.Getenv("FPV_TEST_DSN")
	if dsn == "" {
		t.Skip("FPV_TEST_DSN not set")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a := &App{db: db, telemetryDir: t.TempDir()}
	if err := a.initSchema(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `TRUNCATE telemetry_flights, telemetry_loggers`); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte("good"))
	if _, err := db.Exec(ctx, `INSERT INTO telemetry_loggers (name,token_sha256) VALUES ('test',$1)`, sum[:]); err != nil {
		t.Fatal(err)
	}
	mux := &routeMux{ServeMux: http.NewServeMux()}
	a.registerRoutes(mux)
	srv := httptest.NewServer(a.withUsage(mux.ServeMux))
	defer srv.Close()

	call := func(method, path, token, crc string, body []byte) (int, map[string]any) {
		t.Helper()
		req, _ := http.NewRequest(method, srv.URL+"/api/v1/telemetry"+path, bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-Logger-Id", "a1b2c3")
		req.Header.Set("X-Content-CRC32", crc)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		out := map[string]any{}
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatalf("%s %s: not JSON: %s", method, path, raw)
		}
		return resp.StatusCode, out
	}
	want := func(step string, gotCode, code int, body map[string]any, status string) {
		t.Helper()
		if s, _ := body["status"].(string); gotCode != code || s != status {
			t.Fatalf("%s: got %d %v, want %d %q", step, gotCode, body, code, status)
		}
	}

	const id = "a1b2c3-000001-01"
	rec := bytes.Repeat([]byte("telemetry"), 5000)
	crc := fmt.Sprintf("%08x", crc32.ChecksumIEEE(rec))
	meta := func(id, crc string, size int) []byte {
		return []byte(fmt.Sprintf(`{"flight_id":%q,"format":"fpvl","firmware":"0.1.0","size_bytes":%d,"crc32":%q,"start_utc":"2026-12-20T02:14:05.000Z","summary":{"duration_s":80.0,"armed_s":60.0}}`, id, size, crc))
	}
	data := "/flights/" + id + "/data"
	file := filepath.Join(a.telemetryDir, id+".etl")

	code, b := call("GET", "/health", "good", "", nil)
	if code != 200 || b["ok"] != true {
		t.Fatalf("health: %d %v", code, b)
	}
	code, b = call("GET", "/health", "bad", "", nil)
	want("bad token", code, 401, b, "")
	code, b = call("PUT", data, "good", crc, rec)
	want("data before create", code, 404, b, "")
	code, b = call("POST", "/flights", "good", "", meta(id, "00000000", 5))
	want("create", code, 201, b, "awaiting_data")
	code, b = call("POST", "/flights", "good", "", meta(id, crc, len(rec)))
	want("create again before the data, new content", code, 201, b, "awaiting_data")

	code, b = call("PUT", data, "good", crc, rec[:100])
	want("short body", code, 400, b, "")
	bad := bytes.Clone(rec)
	bad[1234] ^= 1
	code, b = call("PUT", data, "good", crc, bad)
	want("one flipped bit", code, 400, b, "")
	if left, _ := os.ReadDir(a.telemetryDir); len(left) != 0 {
		t.Fatalf("rejected upload left files: %v", left)
	}

	code, b = call("PUT", data, "good", strings.ToUpper(crc), rec)
	want("data", code, 201, b, "complete")
	if b["crc32"] != crc || b["stored_bytes"] != float64(len(rec)) {
		t.Fatalf("confirmation %v", b)
	}
	if got, _ := os.ReadFile(file); !bytes.Equal(got, rec) {
		t.Fatal("stored file differs")
	}
	code, b = call("POST", "/flights", "good", "", meta(id, crc, len(rec)))
	want("create again", code, 200, b, "complete")
	code, b = call("PUT", data, "good", crc, rec)
	want("data again", code, 201, b, "complete")
	code, b = call("POST", "/flights", "good", "", meta(id, "00000000", len(rec)))
	want("same id, other content", code, 409, b, "")

	// The stored file is damaged, then lost: never "complete" until it is back.
	for _, damage := range []func() error{
		func() error { return os.WriteFile(file, bad, 0644) },
		func() error { return os.Remove(file) },
	} {
		if err := damage(); err != nil {
			t.Fatal(err)
		}
		code, b = call("POST", "/flights", "good", "", meta(id, crc, len(rec)))
		want("create with a damaged file", code, 201, b, "awaiting_data")
		code, b = call("PUT", data, "good", crc, rec)
		want("data repairs it", code, 201, b, "complete")
	}

	nul := bytes.Replace(meta("a1b2c3-000001-02", crc, len(rec)), []byte(`"summary"`), []byte(`"x":"\u0000","summary"`), 1)
	code, b = call("POST", "/flights", "good", "", nul)
	want("unstorable metadata", code, 400, b, "")

	// The disk failing is the server's problem: the logger must retry (5xx).
	a.telemetryDir = filepath.Join(a.telemetryDir, "gone")
	code, b = call("POST", "/flights", "good", "", meta("a1b2c3-000001-03", crc, len(rec)))
	want("create 3", code, 201, b, "awaiting_data")
	code, b = call("PUT", "/flights/a1b2c3-000001-03/data", "good", crc, rec)
	want("no directory", code, 500, b, "")

	var stored int
	var device, firmware string
	if err := db.QueryRow(ctx, `SELECT count(*) FROM telemetry_flights WHERE stored_at IS NOT NULL`).Scan(&stored); err != nil || stored != 1 {
		t.Errorf("stored flights: %d %v", stored, err)
	}
	if err := db.QueryRow(ctx, `SELECT device_id, firmware FROM telemetry_loggers`).Scan(&device, &firmware); err != nil ||
		device != "a1b2c3" || firmware != "0.1.0" {
		t.Errorf("logger: %q %q %v", device, firmware, err)
	}
}
