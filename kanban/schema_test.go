package main

import (
	"context"
	"reflect"
	"testing"
)

func TestSchemaIdempotent(t *testing.T) {
	a := newTestApp(t)
	if err := a.initSchema(context.Background()); err != nil {
		t.Fatalf("second initSchema: %v", err)
	}
}

// seedWorld makes the live layout: one human, one board "Ran", optionally a card.
func seedWorld(t *testing.T, a *App, withCard bool) {
	t.Helper()
	mustExec(t, a, `INSERT INTO users(name,kind) VALUES ('Ran Xiao','human')`)
	mustExec(t, a, `INSERT INTO boards(name) VALUES ('Ran')`)
	mustExec(t, a, `INSERT INTO columns(board_id,name,position) SELECT id,'BackLog',1000 FROM boards WHERE name='Ran'`)
	if withCard {
		mustExec(t, a, `INSERT INTO cards(column_id,title) SELECT id,'old card' FROM columns WHERE name='BackLog'`)
	}
	// newTestApp already ran seed on the empty database; the live database has its
	// data before the first seed, so forget that run.
	mustExec(t, a, `DELETE FROM kanban_meta`)
	mustExec(t, a, `DELETE FROM lanes`)
}

func laneNames(t *testing.T, a *App) []string {
	t.Helper()
	rows, err := a.db.Query(context.Background(), `SELECT name FROM lanes ORDER BY position`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		rows.Scan(&s)
		out = append(out, s)
	}
	return out
}

func TestSeedCreatesClaudeAndLanes(t *testing.T) {
	a := newTestApp(t)
	seedWorld(t, a, false)
	ctx := context.Background()
	if err := a.seed(ctx); err != nil {
		t.Fatal(err)
	}
	if err := a.seed(ctx); err != nil { // idempotent
		t.Fatal(err)
	}
	if n := mustInt(t, a, `SELECT COUNT(*) FROM users WHERE kind='agent' AND name='Claude'`); n != 1 {
		t.Fatalf("Claude users = %d, want 1", n)
	}
	want := []string{"Balance bot", "Arm bot", "FPV", "Athena", "Home"}
	if got := laneNames(t, a); !reflect.DeepEqual(got, want) {
		t.Fatalf("lanes = %v, want %v", got, want)
	}
}

func TestSeedBackfillsAssigneeOnce(t *testing.T) {
	a := newTestApp(t)
	seedWorld(t, a, true)
	ctx := context.Background()
	if err := a.seed(ctx); err != nil {
		t.Fatal(err)
	}
	human := mustInt(t, a, `SELECT id FROM users WHERE kind='human'`)
	if got := mustInt(t, a, `SELECT COALESCE(assignee_id,0) FROM cards`); got != human {
		t.Fatalf("assignee = %d, want human %d", got, human)
	}
	mustExec(t, a, `UPDATE cards SET assignee_id=NULL`)
	if err := a.seed(ctx); err != nil {
		t.Fatal(err)
	}
	if got := mustInt(t, a, `SELECT COALESCE(assignee_id,0) FROM cards`); got != 0 {
		t.Fatalf("second seed re-filled assignee: %d", got)
	}
}

func TestDefaultBoard(t *testing.T) {
	a := newTestApp(t)
	mustExec(t, a, `INSERT INTO boards(name,created_at) VALUES ('First', NOW()-interval '1 day')`)
	mustExec(t, a, `INSERT INTO boards(name) VALUES ('Second')`)
	ctx := context.Background()
	first := mustInt(t, a, `SELECT id FROM boards WHERE name='First'`)
	second := mustInt(t, a, `SELECT id FROM boards WHERE name='Second'`)
	if id, err := a.defaultBoardID(ctx); err != nil || id != first {
		t.Fatalf("default = %d, %v; want %d", id, err, first)
	}
	a.defaultBoard = "Second"
	if id, err := a.defaultBoardID(ctx); err != nil || id != second {
		t.Fatalf("named default = %d, %v; want %d", id, err, second)
	}
}
