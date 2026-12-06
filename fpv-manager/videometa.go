package main

import (
	"context"
	"encoding/json"
	"log"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

// ---- Video metadata (ffprobe) ----

// videoMeta is what we keep from ffprobe: recording time and length.
type videoMeta struct {
	RecordedAt  *time.Time
	DurationSec *float64
}

// parseProbe reads ffprobe's JSON (-show_entries format=duration:format_tags=creation_time).
// DJI goggles write creation_time in UTC.
func parseProbe(out []byte) videoMeta {
	var p struct {
		Format struct {
			Duration string            `json:"duration"`
			Tags     map[string]string `json:"tags"`
		} `json:"format"`
	}
	var m videoMeta
	if json.Unmarshal(out, &p) != nil {
		return m
	}
	if d, err := strconv.ParseFloat(p.Format.Duration, 64); err == nil && d > 0 {
		m.DurationSec = &d
	}
	if ct := p.Format.Tags["creation_time"]; ct != "" {
		if t, err := time.Parse(time.RFC3339Nano, ct); err == nil && t.Year() > 2000 {
			m.RecordedAt = &t
		}
	}
	return m
}

func (a *App) ffprobePath() string {
	if a.ffmpegPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(a.ffmpegPath), "ffprobe")
}

func (a *App) probeVideo(ctx context.Context, path string) videoMeta {
	fp := a.ffprobePath()
	if fp == "" {
		return videoMeta{}
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, fp, "-v", "error", "-of", "json",
		"-show_entries", "format=duration:format_tags=creation_time", path).Output()
	if err != nil {
		return videoMeta{}
	}
	return parseProbe(out)
}

// storeVideoMeta probes one session_videos row and saves the result.
func (a *App) storeVideoMeta(ctx context.Context, videoID int, filename string) videoMeta {
	m := a.probeVideo(ctx, filepath.Join(a.videoDir, filename))
	if _, err := a.db.Exec(ctx, `UPDATE session_videos SET recorded_at=$1, duration_sec=$2, probed=TRUE WHERE id=$3`,
		m.RecordedAt, m.DurationSec, videoID); err != nil {
		log.Printf("video %d meta: %v", videoID, err)
	}
	return m
}

// backfillVideoMeta probes videos uploaded before metadata was recorded.
func (a *App) backfillVideoMeta(ctx context.Context) {
	if a.ffprobePath() == "" {
		return
	}
	rows, err := a.db.Query(ctx, `SELECT id, filename FROM session_videos WHERE NOT probed ORDER BY id`)
	if err != nil {
		log.Printf("video backfill: %v", err)
		return
	}
	type vid struct {
		id   int
		name string
	}
	var todo []vid
	for rows.Next() {
		var v vid
		if rows.Scan(&v.id, &v.name) == nil {
			todo = append(todo, v)
		}
	}
	rows.Close()
	for _, v := range todo {
		a.storeVideoMeta(ctx, v.id, v.name)
	}
	if len(todo) > 0 {
		log.Printf("video backfill: probed %d videos", len(todo))
	}
}
