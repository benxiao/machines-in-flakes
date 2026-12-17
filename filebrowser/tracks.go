package main

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// TrackRow is one audio file in the track list, the default view of a folder
// that is mostly music.
type TrackRow struct {
	N     int
	Title string // file name without extension or a leading track number
	File  *FileRow
}

// leadingTrackNo matches "07 - ", "7. ", "07_" and the like at the start of a
// name. A number without a separator ("24 Preludes") is part of the title.
var leadingTrackNo = regexp.MustCompile(`^\d{1,3}\s*[-._)]\s*`)

// buildTracks reports whether a folder is mostly music (more audio files than
// videos and photos together) and, if so, lists its audio files in track
// order.
func buildTracks(files []FileRow) ([]TrackRow, bool) {
	audio, media := 0, 0
	for _, f := range files {
		switch f.FileType {
		case "audio":
			audio++
			media++
		case "video", "photo":
			media++
		}
	}
	if audio == 0 || audio*2 <= media {
		return nil, false
	}
	var tracks []TrackRow
	for i := range files {
		if files[i].FileType != "audio" {
			continue
		}
		title := stem(files[i].Filename)
		if t := leadingTrackNo.ReplaceAllString(title, ""); t != "" {
			title = t
		}
		tracks = append(tracks, TrackRow{Title: title, File: &files[i]})
	}
	sort.SliceStable(tracks, func(a, b int) bool {
		return naturalLess(tracks[a].File.Filename, tracks[b].File.Filename)
	})
	for i := range tracks {
		tracks[i].N = i + 1
	}
	return tracks, true
}

// realExt matches a file extension: a dot and 1-5 letters or digits, at least
// one a letter. "Op. 32 No. 2" has none.
var realExt = regexp.MustCompile(`\.[A-Za-z0-9]*[A-Za-z][A-Za-z0-9]*$`)

// stem is a file name without its extension, for showing a track's name.
func stem(name string) string {
	if loc := realExt.FindStringIndex(name); loc != nil && loc[1]-loc[0] <= 6 && loc[0] > 0 {
		return name[:loc[0]]
	}
	return name
}

// naturalLess orders "2 x" before "10 x" and ignores case.
func naturalLess(a, b string) bool {
	a, b = strings.ToLower(a), strings.ToLower(b)
	for a != "" && b != "" {
		ca, cb := chunk(a), chunk(b)
		a, b = a[len(ca):], b[len(cb):]
		if ca == cb {
			continue
		}
		da, db := unicode.IsDigit(rune(ca[0])), unicode.IsDigit(rune(cb[0]))
		if da && db {
			na, nb := strings.TrimLeft(ca, "0"), strings.TrimLeft(cb, "0")
			if len(na) != len(nb) {
				return len(na) < len(nb)
			}
			if na != nb {
				return na < nb
			}
			continue
		}
		return ca < cb
	}
	return len(a) < len(b)
}

// chunk returns the leading run of digits, or of non-digits, in s.
func chunk(s string) string {
	digit := unicode.IsDigit(rune(s[0]))
	for i, r := range s {
		if unicode.IsDigit(r) != digit {
			return s[:i]
		}
	}
	return s
}

// isFolderIndex reports whether a folder holds subfolders but no media, and
// most subfolders have no cover to show: a grid would be rows of identical
// folder icons with cut-off names, so it opens as a list instead.
func isFolderIndex(subdirs []SubdirRow, files []FileRow) bool {
	if len(subdirs) == 0 {
		return false
	}
	for _, f := range files {
		switch f.FileType {
		case "audio", "video", "photo":
			return false
		}
	}
	covers := 0
	for _, d := range subdirs {
		if d.AlbumArt != "" {
			covers++
		}
	}
	return covers*2 < len(subdirs)
}

// isVideoFolder reports whether most of a folder's media files are videos.
func isVideoFolder(files []FileRow) bool {
	video, media := 0, 0
	for _, f := range files {
		switch f.FileType {
		case "video":
			video++
			media++
		case "audio", "photo":
			media++
		}
	}
	return video > 0 && video*2 > media
}
