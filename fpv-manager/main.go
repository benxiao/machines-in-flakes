package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var appVersion = "dev"

type App struct {
	routes       []string // registered route patterns (for the usage report)
	db           *pgxpool.Pool
	videoDir     string
	telemetryDir string
	ffmpegPath   string
	nvencOK      atomic.Bool
}

// systemTimezone reads the IANA timezone name from /etc/localtime symlink.
// On NixOS, time.Local.String() returns "Local", so we resolve the symlink instead.
func systemTimezone() string {
	target, err := os.Readlink("/etc/localtime")
	if err != nil {
		return time.Local.String()
	}
	const marker = "zoneinfo/"
	if i := strings.LastIndex(target, marker); i >= 0 {
		return target[i+len(marker):]
	}
	return ""
}

func main() {
	ctx := context.Background()
	dsn := os.Getenv("FPV_DB_DSN")
	if dsn == "" {
		dsn = "host=/run/postgresql dbname=fpv_manager user=fpv_manager sslmode=disable"
	}
	poolCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Fatalf("parse dsn: %v", err)
	}
	if tz := systemTimezone(); tz != "" && tz != "UTC" {
		poolCfg.ConnConfig.RuntimeParams["timezone"] = tz
	}
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer pool.Close()

	videoDir := os.Getenv("FPV_VIDEO_DIR")
	if videoDir == "" {
		videoDir = "/var/lib/fpv-manager/videos"
	}
	if err := os.MkdirAll(videoDir, 0755); err != nil {
		log.Fatalf("create video dir: %v", err)
	}

	telemetryDir := os.Getenv("FPV_TELEMETRY_DIR")
	if telemetryDir == "" {
		telemetryDir = "/var/lib/fpv-manager/telemetry"
	}
	if err := initTelemetryDir(telemetryDir); err != nil {
		log.Fatalf("telemetry dir: %v", err)
	}

	ffmpegPath := os.Getenv("FPV_FFMPEG")
	app := &App{db: pool, videoDir: videoDir, telemetryDir: telemetryDir, ffmpegPath: ffmpegPath}
	if err := app.initSchema(ctx); err != nil {
		log.Fatalf("init schema: %v", err)
	}
	if ffmpegPath != "" {
		app.nvencOK.Store(detectNVENC(ffmpegPath))
		log.Printf("nvenc: %v", app.nvencOK.Load())
	}
	go app.backfillVideoMeta(context.Background())
	go app.runMediaTrash(context.Background())
	initTemplates()

	addr := os.Getenv("FPV_LISTEN")
	if addr == "" {
		addr = ":10091"
	}
	mux := &routeMux{ServeMux: http.NewServeMux()}
	app.registerRoutes(mux)
	app.routes = mux.patterns
	log.Printf("fpv-manager listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, app.withUsage(mux.ServeMux)))
}
