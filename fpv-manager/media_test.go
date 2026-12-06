package main

import (
	"slices"
	"testing"
)

func TestNvencSegmentArgs(t *testing.T) {
	cfg := AppConfig{FFmpegCRF: 23, FFmpegPreset: "fast", VideoMaxWidth: 1280, VideoBitrateK: 3000, HLSSegmentSec: 6}
	gpu := nvencSegmentArgs(cfg, "/v/a.mov", 12, true)
	cpu := nvencSegmentArgs(cfg, "/v/a.mov", 12, false)
	for _, want := range [][]string{{"-ss", "12"}, {"-t", "6"}, {"-b:v", "3000k"}, {"-bufsize", "6000k"}} {
		for _, args := range [][]string{gpu, cpu} {
			i := slices.Index(args, want[0])
			if i < 0 || args[i+1] != want[1] {
				t.Errorf("missing %v in %v", want, args)
			}
		}
	}
	if !slices.Contains(gpu, "h264_nvenc") || slices.Contains(cpu, "h264_nvenc") || !slices.Contains(cpu, "libx264") {
		t.Error("encoder selection wrong")
	}
	if args := nvencSegmentArgs(AppConfig{FFmpegPreset: "unknown"}, "x", 0, true); args[slices.Index(args, "-preset")+1] != "p4" {
		t.Error("unknown preset should fall back to p4")
	}
}
