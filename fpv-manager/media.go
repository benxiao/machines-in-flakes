package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ---- Videos ----

func (a *App) handleVideoUpload(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	if err := r.ParseMultipartForm(4 << 30); err != nil {
		httpErr(w, err)
		return
	}
	file, header, err := r.FormFile("video")
	if err != nil {
		http.Redirect(w, r, fmt.Sprintf("/log/%d", id), http.StatusSeeOther)
		return
	}
	defer file.Close()

	ext := filepath.Ext(header.Filename)
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	dst := filepath.Join(a.videoDir, filename)
	out, err := os.Create(dst)
	if err != nil {
		httpErr(w, err)
		return
	}
	if _, err := io.Copy(out, file); err != nil {
		out.Close()
		os.Remove(dst)
		httpErr(w, err)
		return
	}
	out.Close()

	_, err = a.db.Exec(ctx,
		`INSERT INTO session_videos (session_id,filename,original_name,drone_id) VALUES ($1,$2,$3,$4)`,
		id, filename, header.Filename, nullIntPtr(r.FormValue("drone_id")))
	if err != nil {
		os.Remove(dst)
		httpErr(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/log/%d", id), http.StatusSeeOther)
}

// ---- Video transcoding helpers ----

type countingWriter struct {
	w io.Writer
	n int64
}

func (cw *countingWriter) Write(p []byte) (int, error) {
	n, err := cw.w.Write(p)
	cw.n += int64(n)
	return n, err
}

// detectNVENC probes whether ffmpeg can open an h264_nvenc encode session.
func detectNVENC(ffmpegPath string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, ffmpegPath,
		"-hide_banner", "-f", "lavfi", "-i", "color=black:s=256x256:d=0.2",
		"-c:v", "h264_nvenc", "-f", "null", "-")
	return cmd.Run() == nil
}

var nvencPresetMap = map[string]string{
	"ultrafast": "p1", "superfast": "p2", "veryfast": "p3", "faster": "p4",
	"fast": "p4", "medium": "p5", "slow": "p6", "slower": "p7", "veryslow": "p7",
}

func nvencSegmentArgs(cfg AppConfig, srcPath string, startSec int, useNvenc bool) []string {
	bitrateStr := strconv.Itoa(cfg.VideoBitrateK) + "k"
	args := []string{
		"-y",
		"-ss", strconv.Itoa(startSec),
		"-i", srcPath,
		"-t", strconv.Itoa(cfg.HLSSegmentSec),
	}
	if useNvenc {
		preset := nvencPresetMap[cfg.FFmpegPreset]
		if preset == "" {
			preset = "p4"
		}
		args = append(args,
			"-c:v", "h264_nvenc",
			"-rc", "vbr", "-cq", strconv.Itoa(cfg.FFmpegCRF),
			"-preset", preset,
			"-profile:v", "main", "-level", "4.0",
			"-pix_fmt", "yuv420p",
			"-bf", "0",
			"-spatial-aq", "1",
		)
	} else {
		args = append(args,
			"-c:v", "libx264", "-crf", strconv.Itoa(cfg.FFmpegCRF), "-preset", cfg.FFmpegPreset,
			"-profile:v", "main", "-level", "4.0",
			"-pix_fmt", "yuv420p",
			"-bf", "0",
		)
	}
	args = append(args,
		"-vf", fmt.Sprintf("scale='min(%d,iw)':-2", cfg.VideoMaxWidth),
		"-b:v", bitrateStr, "-maxrate", bitrateStr, "-bufsize", strconv.Itoa(cfg.VideoBitrateK*2)+"k",
		"-c:a", "aac", "-b:a", "128k",
		"-muxdelay", "0", "-muxpreload", "0",
		"-f", "mpegts", "pipe:1",
	)
	return args
}

func (a *App) handleVideoServe(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	var filename string
	err := a.db.QueryRow(r.Context(), `SELECT filename FROM session_videos WHERE id=$1`, id).Scan(&filename)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, filepath.Join(a.videoDir, filename))
}

// handleVideoPoster serves a JPEG frame from 15 s into the video,
// cached under <videoDir>/posters/. If the cache can't be written (e.g. a test
// instance without write access) the frame is generated and served directly.
func (a *App) handleVideoPoster(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok || a.ffmpegPath == "" {
		http.NotFound(w, r)
		return
	}
	var filename string
	if err := a.db.QueryRow(r.Context(), `SELECT filename FROM session_videos WHERE id=$1`, id).Scan(&filename); err != nil {
		http.NotFound(w, r)
		return
	}
	src := filepath.Join(a.videoDir, filename)
	if strings.Contains(filename, "/") || strings.Contains(filename, "..") {
		http.NotFound(w, r)
		return
	}
	posterDir := filepath.Join(a.videoDir, "posters")
	cached := filepath.Join(posterDir, filename+".jpg")
	if _, err := os.Stat(cached); err == nil {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		http.ServeFile(w, r, cached)
		return
	}
	frame := func(seek string) []byte {
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, a.ffmpegPath, "-hide_banner", "-loglevel", "error",
			"-ss", seek, "-i", src, "-frames:v", "1", "-vf", "scale=640:-2",
			"-q:v", "4", "-f", "image2", "-c:v", "mjpeg", "pipe:1").Output()
		if err != nil {
			return nil
		}
		return out
	}
	img := frame("15") // usually airborne by then
	if len(img) == 0 { // shorter than 15 s
		img = frame("0")
	}
	if len(img) == 0 {
		http.NotFound(w, r)
		return
	}
	if os.MkdirAll(posterDir, 0755) == nil {
		tmp := cached + ".tmp"
		if os.WriteFile(tmp, img, 0644) == nil {
			os.Rename(tmp, cached)
		}
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Write(img)
}

func (a *App) handleMobilePlaylist(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if a.ffmpegPath == "" {
		http.Error(w, "transcoding not configured", http.StatusServiceUnavailable)
		return
	}
	var filename string
	err := a.db.QueryRow(r.Context(), `SELECT filename FROM session_videos WHERE id=$1`, id).Scan(&filename)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	srcPath := filepath.Join(a.videoDir, filename)
	ffprobePath := filepath.Join(filepath.Dir(a.ffmpegPath), "ffprobe")
	out, err := exec.CommandContext(r.Context(), ffprobePath,
		"-v", "quiet", "-show_entries", "format=duration", "-of", "csv=p=0", srcPath,
	).Output()
	if err != nil {
		http.Error(w, "could not probe video", http.StatusInternalServerError)
		return
	}
	duration, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	if err != nil || duration <= 0 {
		http.Error(w, "invalid duration", http.StatusInternalServerError)
		return
	}

	cfg := a.loadConfig(r.Context())
	var b strings.Builder
	b.WriteString("#EXTM3U\n")
	b.WriteString("#EXT-X-VERSION:3\n")
	fmt.Fprintf(&b, "#EXT-X-TARGETDURATION:%d\n", cfg.HLSSegmentSec)
	b.WriteString("#EXT-X-MEDIA-SEQUENCE:0\n")
	b.WriteString("#EXT-X-PLAYLIST-TYPE:VOD\n")
	fullSegments := int(duration) / cfg.HLSSegmentSec
	lastDur := duration - float64(fullSegments*cfg.HLSSegmentSec)
	for i := range fullSegments {
		if i > 0 {
			b.WriteString("#EXT-X-DISCONTINUITY\n")
		}
		fmt.Fprintf(&b, "#EXTINF:%d.000,\nmobile/%d.ts\n", cfg.HLSSegmentSec, i)
	}
	if lastDur > 0.05 {
		if fullSegments > 0 {
			b.WriteString("#EXT-X-DISCONTINUITY\n")
		}
		fmt.Fprintf(&b, "#EXTINF:%.3f,\nmobile/%d.ts\n", lastDur, fullSegments)
	}
	b.WriteString("#EXT-X-ENDLIST\n")

	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.Write([]byte(b.String()))
}

func (a *App) handleMobileSegment(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if a.ffmpegPath == "" {
		http.Error(w, "transcoding not configured", http.StatusServiceUnavailable)
		return
	}
	name := r.PathValue("name")
	if !strings.HasSuffix(name, ".ts") {
		http.NotFound(w, r)
		return
	}
	n, err := strconv.Atoi(strings.TrimSuffix(name, ".ts"))
	if err != nil || n < 0 {
		http.NotFound(w, r)
		return
	}
	var filename string
	err = a.db.QueryRow(r.Context(), `SELECT filename FROM session_videos WHERE id=$1`, id).Scan(&filename)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	srcPath := filepath.Join(a.videoDir, filename)
	cfg := a.loadConfig(r.Context())
	startSec := n * cfg.HLSSegmentSec

	useNvenc := a.nvencOK.Load()
	var stderr bytes.Buffer
	cw := &countingWriter{w: w}
	cmd := exec.CommandContext(r.Context(), a.ffmpegPath, nvencSegmentArgs(cfg, srcPath, startSec, useNvenc)...)
	cmd.Stdout = cw
	cmd.Stderr = &stderr
	w.Header().Set("Content-Type", "video/mp2t")
	if err := cmd.Run(); err != nil {
		if useNvenc && cw.n == 0 && r.Context().Err() == nil {
			es := stderr.String()
			if !strings.Contains(es, "OpenEncodeSessionEx") && !strings.Contains(es, "out of memory") {
				a.nvencOK.Store(false)
				log.Printf("nvenc disabled after failure")
			}
			log.Printf("nvenc segment %d/%d failed, retrying cpu: %v\n%s", id, n, err, es)
			stderr.Reset()
			cmd = exec.CommandContext(r.Context(), a.ffmpegPath, nvencSegmentArgs(cfg, srcPath, startSec, false)...)
			cmd.Stdout = cw
			cmd.Stderr = &stderr
			if err := cmd.Run(); err != nil {
				log.Printf("transcode segment %d/%d: %v\n%s", id, n, err, stderr.String())
			}
			return
		}
		log.Printf("transcode segment %d/%d: %v\n%s", id, n, err, stderr.String())
	}
}

func (a *App) handleVideoDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	var filename string
	var sessionID int
	err := a.db.QueryRow(ctx,
		`SELECT session_id,filename FROM session_videos WHERE id=$1`, id).Scan(&sessionID, &filename)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(ctx, `DELETE FROM session_videos WHERE id=$1`, id)
	os.Remove(filepath.Join(a.videoDir, filename))
	http.Redirect(w, r, fmt.Sprintf("/log/%d", sessionID), http.StatusSeeOther)
}

func (a *App) handleVideoNote(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	if err := r.ParseForm(); err != nil {
		httpErr(w, err)
		return
	}
	var sessionID int
	err := a.db.QueryRow(ctx, `SELECT session_id FROM session_videos WHERE id=$1`, id).Scan(&sessionID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(ctx, `UPDATE session_videos SET notes=$1 WHERE id=$2`, r.FormValue("notes"), id)
	http.Redirect(w, r, fmt.Sprintf("/log/%d", sessionID), http.StatusSeeOther)
}

func (a *App) handleVideoDrone(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	var sessionID int
	err := a.db.QueryRow(ctx, `SELECT session_id FROM session_videos WHERE id=$1`, id).Scan(&sessionID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(ctx, `UPDATE session_videos SET drone_id=$1 WHERE id=$2`, nullIntPtr(r.FormValue("drone_id")), id)
	http.Redirect(w, r, fmt.Sprintf("/log/%d", sessionID), http.StatusSeeOther)
}

func (a *App) handlePhotoUpload(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	if err := r.ParseMultipartForm(256 << 20); err != nil {
		httpErr(w, err)
		return
	}
	file, header, err := r.FormFile("photo")
	if err != nil {
		http.Redirect(w, r, fmt.Sprintf("/log/%d", id), http.StatusSeeOther)
		return
	}
	defer file.Close()

	ext := filepath.Ext(header.Filename)
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	dst := filepath.Join(a.videoDir, filename)
	out, err := os.Create(dst)
	if err != nil {
		httpErr(w, err)
		return
	}
	if _, err := io.Copy(out, file); err != nil {
		out.Close()
		os.Remove(dst)
		httpErr(w, err)
		return
	}
	out.Close()

	_, err = a.db.Exec(ctx,
		`INSERT INTO session_photos (session_id,filename,original_name) VALUES ($1,$2,$3)`,
		id, filename, header.Filename)
	if err != nil {
		os.Remove(dst)
		httpErr(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/log/%d", id), http.StatusSeeOther)
}

func (a *App) handlePhotoServe(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	var filename string
	err := a.db.QueryRow(r.Context(), `SELECT filename FROM session_photos WHERE id=$1`, id).Scan(&filename)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, filepath.Join(a.videoDir, filename))
}

func (a *App) handlePhotoDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	var filename string
	var sessionID int
	err := a.db.QueryRow(ctx,
		`SELECT session_id,filename FROM session_photos WHERE id=$1`, id).Scan(&sessionID, &filename)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(ctx, `DELETE FROM session_photos WHERE id=$1`, id)
	os.Remove(filepath.Join(a.videoDir, filename))
	http.Redirect(w, r, fmt.Sprintf("/log/%d", sessionID), http.StatusSeeOther)
}

func (a *App) handlePhotoNote(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	if err := r.ParseForm(); err != nil {
		httpErr(w, err)
		return
	}
	var sessionID int
	err := a.db.QueryRow(ctx, `SELECT session_id FROM session_photos WHERE id=$1`, id).Scan(&sessionID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(ctx, `UPDATE session_photos SET notes=$1 WHERE id=$2`, r.FormValue("notes"), id)
	http.Redirect(w, r, fmt.Sprintf("/log/%d", sessionID), http.StatusSeeOther)
}
