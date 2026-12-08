package main

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"time"
)

// Media files are removed through media_trash (migration 007): a trigger queues
// the filename of every deleted photos / session_videos row, whichever path
// deleted it (a single photo, or a drone/session/part and everything under it).
// emptyMediaTrash removes the queued files. It never lists the directory, so it
// can only delete files the database has just let go of.

const mediaTrashInterval = time.Minute

// trashableName reports whether a queued filename is safe to remove: a plain
// file name inside videoDir, never a path.
func trashableName(name string) bool {
	return name != "" && name != "." && name != ".." && filepath.Base(name) == name
}

// emptyMediaTrash removes queued files that no photo or video row references,
// then drops their queue entries. A file that is referenced again (the same
// name re-inserted) is kept and only its entry dropped.
func (a *App) emptyMediaTrash(ctx context.Context) {
	rows, err := a.db.Query(ctx, `
		SELECT t.filename,
		       EXISTS (SELECT 1 FROM photos p WHERE p.filename = t.filename)
		    OR EXISTS (SELECT 1 FROM session_videos v WHERE v.filename = t.filename)
		FROM media_trash t`)
	if err != nil {
		log.Printf("media trash: %v", err)
		return
	}
	type entry struct {
		name  string
		inUse bool
	}
	var queued []entry
	for rows.Next() {
		var e entry
		if err := rows.Scan(&e.name, &e.inUse); err != nil {
			rows.Close()
			log.Printf("media trash: %v", err)
			return
		}
		queued = append(queued, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		log.Printf("media trash: %v", err)
		return
	}

	for _, e := range queued {
		if !e.inUse {
			if !trashableName(e.name) {
				log.Printf("media trash: refusing to remove %q (not a plain file name)", e.name)
			} else if err := os.Remove(filepath.Join(a.videoDir, e.name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
				log.Printf("media trash: %v", err) // keep the entry and retry next time
				continue
			} else if err == nil {
				log.Printf("media trash: removed %s", e.name)
			}
		}
		if _, err := a.db.Exec(ctx, `DELETE FROM media_trash WHERE filename=$1`, e.name); err != nil {
			log.Printf("media trash: %v", err)
		}
	}
}

// runMediaTrash empties the trash at startup and then every mediaTrashInterval.
func (a *App) runMediaTrash(ctx context.Context) {
	a.emptyMediaTrash(ctx)
	t := time.NewTicker(mediaTrashInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			a.emptyMediaTrash(ctx)
		}
	}
}
