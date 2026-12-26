package main

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// The original schema (kept as it was) followed by the shared-board migrations.
const schema = `
CREATE TABLE IF NOT EXISTS users (
    id         SERIAL PRIMARY KEY,
    name       TEXT NOT NULL,
    kind       TEXT NOT NULL DEFAULT 'human' CHECK (kind IN ('human', 'agent')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS boards (
    id         SERIAL PRIMARY KEY,
    name       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS columns (
    id         SERIAL PRIMARY KEY,
    board_id   INTEGER NOT NULL REFERENCES boards(id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    position   INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS labels (
    id         SERIAL PRIMARY KEY,
    name       TEXT NOT NULL,
    color      TEXT NOT NULL DEFAULT '#6e7681',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS cards (
    id          SERIAL PRIMARY KEY,
    column_id   INTEGER NOT NULL REFERENCES columns(id) ON DELETE CASCADE,
    title       TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    due_date    DATE,
    position    INTEGER NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS comments (
    id         SERIAL PRIMARY KEY,
    card_id    INTEGER NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    user_id    INTEGER REFERENCES users(id) ON DELETE SET NULL,
    body       TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Migrations
DO $$ BEGIN
  ALTER TABLE cards ADD COLUMN created_by INTEGER REFERENCES users(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_column THEN NULL; END $$;
DO $$ BEGIN
  ALTER TABLE cards ADD COLUMN label_id INTEGER REFERENCES labels(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_column THEN NULL; END $$;
DO $$ BEGIN
  ALTER TABLE cards DROP COLUMN label;
EXCEPTION WHEN undefined_column THEN NULL; END $$;

CREATE INDEX IF NOT EXISTS idx_columns_board    ON columns(board_id);
CREATE INDEX IF NOT EXISTS idx_columns_position ON columns(board_id, position);
CREATE INDEX IF NOT EXISTS idx_cards_column     ON cards(column_id);
CREATE INDEX IF NOT EXISTS idx_cards_position   ON cards(column_id, position);
CREATE INDEX IF NOT EXISTS idx_cards_created_by ON cards(created_by);
CREATE INDEX IF NOT EXISTS idx_cards_label      ON cards(label_id);
CREATE INDEX IF NOT EXISTS idx_labels_name      ON labels(name);
CREATE INDEX IF NOT EXISTS idx_comments_card    ON comments(card_id);

CREATE TABLE IF NOT EXISTS card_attachments (
    id            SERIAL PRIMARY KEY,
    card_id       INTEGER NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    filename      TEXT NOT NULL,
    original_name TEXT NOT NULL DEFAULT '',
    size_bytes    BIGINT NOT NULL DEFAULT 0,
    mime_type     TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_attachments_card ON card_attachments(card_id);
`

// schemaShared: the shared-board migrations (2026-12-25). Additive and idempotent.
const schemaShared = `
ALTER TABLE cards ADD COLUMN IF NOT EXISTS finished_at TIMESTAMPTZ;
CREATE TABLE IF NOT EXISTS lanes (
    id         SERIAL PRIMARY KEY,
    board_id   INTEGER NOT NULL REFERENCES boards(id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    position   INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_lanes_board ON lanes(board_id, position);

CREATE TABLE IF NOT EXISTS kanban_meta (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL DEFAULT ''
);

DO $$ BEGIN
  ALTER TABLE cards ADD COLUMN assignee_id INTEGER REFERENCES users(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_column THEN NULL; END $$;
DO $$ BEGIN
  ALTER TABLE cards ADD COLUMN kind TEXT NOT NULL DEFAULT 'task' CHECK (kind IN ('bug','feature','task'));
EXCEPTION WHEN duplicate_column THEN NULL; END $$;
DO $$ BEGIN
  ALTER TABLE cards ADD COLUMN lane_id INTEGER REFERENCES lanes(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_column THEN NULL; END $$;
DO $$ BEGIN
  ALTER TABLE cards ADD COLUMN repeat_days INTEGER CHECK (repeat_days IS NULL OR repeat_days > 0);
EXCEPTION WHEN duplicate_column THEN NULL; END $$;
DO $$ BEGIN
  ALTER TABLE cards ADD COLUMN repeat_from INTEGER REFERENCES cards(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_column THEN NULL; END $$;
DO $$ BEGIN
  ALTER TABLE cards ADD COLUMN session_id TEXT NOT NULL DEFAULT '';
EXCEPTION WHEN duplicate_column THEN NULL; END $$;
DO $$ BEGIN
  ALTER TABLE cards ADD COLUMN session_cwd TEXT NOT NULL DEFAULT '';
EXCEPTION WHEN duplicate_column THEN NULL; END $$;
DO $$ BEGIN
  ALTER TABLE cards ADD COLUMN session_url TEXT NOT NULL DEFAULT '';
EXCEPTION WHEN duplicate_column THEN NULL; END $$;
DO $$ BEGIN
  ALTER TABLE comments ADD COLUMN session_id TEXT NOT NULL DEFAULT '';
EXCEPTION WHEN duplicate_column THEN NULL; END $$;
DO $$ BEGIN
  ALTER TABLE comments ADD COLUMN session_cwd TEXT NOT NULL DEFAULT '';
EXCEPTION WHEN duplicate_column THEN NULL; END $$;
DO $$ BEGIN
  ALTER TABLE comments ADD COLUMN session_url TEXT NOT NULL DEFAULT '';
EXCEPTION WHEN duplicate_column THEN NULL; END $$;

CREATE INDEX IF NOT EXISTS idx_cards_assignee ON cards(assignee_id);
CREATE INDEX IF NOT EXISTS idx_cards_lane     ON cards(lane_id);
CREATE INDEX IF NOT EXISTS idx_cards_repeat   ON cards(repeat_from);
`

// defaultLanes are created on the default board when it has none.
var defaultLanes = []string{"Balance bot", "Arm bot", "FPV", "Athena", "Home"}

// seed adds what the shared board needs, safely on every start:
//   - the agent user "Claude"
//   - once: existing cards without an assignee go to the single human
//   - once: the default lanes on the default board, if it has no lanes
func (a *App) seed(ctx context.Context) error {
	if _, err := a.db.Exec(ctx, `
		INSERT INTO users (name, kind)
		SELECT 'Claude', 'agent'
		WHERE NOT EXISTS (SELECT 1 FROM users WHERE kind='agent' AND name='Claude')`); err != nil {
		return err
	}
	var done bool
	if err := a.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM kanban_meta WHERE key='assignee_backfill')`).Scan(&done); err != nil {
		return err
	}
	if !done {
		if _, err := a.db.Exec(ctx, `
			UPDATE cards SET assignee_id = (SELECT id FROM users WHERE kind='human')
			WHERE assignee_id IS NULL AND (SELECT COUNT(*) FROM users WHERE kind='human') = 1`); err != nil {
			return err
		}
		if _, err := a.db.Exec(ctx, `INSERT INTO kanban_meta (key, value) VALUES ('assignee_backfill', 'done') ON CONFLICT DO NOTHING`); err != nil {
			return err
		}
	}
	board, err := a.defaultBoardID(ctx)
	if errors.Is(err, errNoBoard) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := a.seedCancelled(ctx); err != nil {
		return err
	}
	// Once: cards already in Done/Cancelled start their week on the board now.
	if tag, err := a.db.Exec(ctx, `INSERT INTO kanban_meta (key, value) VALUES ('finished_at_backfill', 'done') ON CONFLICT DO NOTHING`); err != nil {
		return err
	} else if tag.RowsAffected() == 1 {
		if _, err := a.db.Exec(ctx, `
			UPDATE cards c SET finished_at = NOW()
			FROM columns col
			WHERE col.id = c.column_id AND c.finished_at IS NULL
			  AND lower(trim(col.name)) IN ('done', 'cancelled', 'canceled')`); err != nil {
			return err
		}
	}
	// Once only: lanes the user deletes later stay deleted.
	var seeded bool
	if err := a.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM kanban_meta WHERE key='default_lanes')`).Scan(&seeded); err != nil {
		return err
	}
	if seeded {
		return nil
	}
	if _, err := a.db.Exec(ctx, `INSERT INTO kanban_meta (key, value) VALUES ('default_lanes', 'done') ON CONFLICT DO NOTHING`); err != nil {
		return err
	}
	var lanes int
	if err := a.db.QueryRow(ctx, `SELECT COUNT(*) FROM lanes WHERE board_id=$1`, board).Scan(&lanes); err != nil {
		return err
	}
	if lanes > 0 {
		return nil
	}
	for i, name := range defaultLanes {
		if _, err := a.db.Exec(ctx, `INSERT INTO lanes (board_id, name, position) VALUES ($1,$2,$3)`,
			board, name, (i+1)*1000); err != nil {
			return err
		}
	}
	return nil
}

var errNoBoard = errors.New("no board")

// defaultBoardID is the board the API and MCP use when none is given: the one
// named by KANBAN_DEFAULT_BOARD, else the oldest board.
func (a *App) defaultBoardID(ctx context.Context) (int, error) {
	var id int
	var err error
	if a.defaultBoard != "" {
		err = a.db.QueryRow(ctx, `SELECT id FROM boards WHERE name=$1 ORDER BY created_at LIMIT 1`, a.defaultBoard).Scan(&id)
	} else {
		err = a.db.QueryRow(ctx, `SELECT id FROM boards ORDER BY created_at, id LIMIT 1`).Scan(&id)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, errNoBoard
	}
	return id, err
}

// seedCancelled adds a Cancelled column right after Done on every board that
// has Done but no Cancelled. Once only: a Cancelled column the user deletes
// stays deleted.
func (a *App) seedCancelled(ctx context.Context) error {
	tag, err := a.db.Exec(ctx, `INSERT INTO kanban_meta (key, value) VALUES ('cancelled_column', 'done') ON CONFLICT DO NOTHING`)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	rows, err := a.db.Query(ctx, `SELECT board_id, name, position FROM columns ORDER BY board_id, position`)
	if err != nil {
		return err
	}
	type col struct {
		board, pos int
		name       string
	}
	var cols []col
	for rows.Next() {
		var c col
		if err := rows.Scan(&c.board, &c.name, &c.pos); err != nil {
			rows.Close()
			return err
		}
		cols = append(cols, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	donePos, hasCancelled := map[int]int{}, map[int]bool{}
	for _, c := range cols {
		switch columnRole(c.name) {
		case "done":
			if _, ok := donePos[c.board]; !ok {
				donePos[c.board] = c.pos
			}
		case "cancelled":
			hasCancelled[c.board] = true
		}
	}
	for board, pos := range donePos {
		if hasCancelled[board] {
			continue
		}
		if _, err := a.db.Exec(ctx, `UPDATE columns SET position = position + 1 WHERE board_id=$1 AND position > $2`, board, pos); err != nil {
			return err
		}
		if _, err := a.db.Exec(ctx, `INSERT INTO columns (board_id, name, position) VALUES ($1, 'Cancelled', $2)`, board, pos+1); err != nil {
			return err
		}
	}
	return nil
}
