package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

// world is a small board for store tests: columns BackLog, Doing, Done, Blocked;
// lanes A and B; the single human and Claude.
type world struct {
	board, backlog, doing, done, blocked, laneA, laneB, human, claude int
}

func newWorld(t *testing.T, a *App) world {
	t.Helper()
	var w world
	mustExec(t, a, `INSERT INTO users(name,kind) VALUES ('Ran Xiao','human')`)
	w.human = mustInt(t, a, `SELECT id FROM users WHERE kind='human'`)
	w.claude = mustInt(t, a, `SELECT id FROM users WHERE kind='agent' AND name='Claude'`)
	w.board = mustInt(t, a, `INSERT INTO boards(name) VALUES ('Test') RETURNING id`)
	col := func(name string, pos int) int {
		return mustInt(t, a, `INSERT INTO columns(board_id,name,position) VALUES ($1,$2,$3) RETURNING id`, w.board, name, pos)
	}
	w.backlog, w.doing, w.done, w.blocked = col("BackLog", 1000), col("Doing", 2000), col("Done", 3000), col("Blocked", 4000)
	lane := func(name string, pos int) int {
		return mustInt(t, a, `INSERT INTO lanes(board_id,name,position) VALUES ($1,$2,$3) RETURNING id`, w.board, name, pos)
	}
	w.laneA, w.laneB = lane("A", 1000), lane("B", 2000)
	return w
}

func ip(v int) *int { return &v }

func TestCreateCardDefaults(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	ctx := context.Background()
	first, err := a.createCard(ctx, NewCard{ColumnID: w.backlog, Title: "one"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := a.createCard(ctx, NewCard{ColumnID: w.backlog, Title: "two"})
	if err != nil {
		t.Fatal(err)
	}
	var kind string
	a.db.QueryRow(ctx, `SELECT kind FROM cards WHERE id=$1`, first).Scan(&kind)
	if kind != "task" {
		t.Fatalf("kind = %q, want task", kind)
	}
	p1 := mustInt(t, a, `SELECT position FROM cards WHERE id=$1`, first)
	p2 := mustInt(t, a, `SELECT position FROM cards WHERE id=$1`, second)
	if p2 <= p1 {
		t.Fatalf("second card not appended: positions %d, %d", p1, p2)
	}
}

func TestCreateCardRejectsBadKind(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	_, err := a.createCard(context.Background(), NewCard{ColumnID: w.backlog, Title: "x", Kind: "epic"})
	if !errors.Is(err, errBadValue) {
		t.Fatalf("err = %v, want errBadValue", err)
	}
	_, err = a.createCard(context.Background(), NewCard{ColumnID: w.backlog, Title: "  "})
	if !errors.Is(err, errBadValue) {
		t.Fatalf("empty title err = %v, want errBadValue", err)
	}
}

func TestMoveCardSetsLaneAndOrder(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	ctx := context.Background()
	x, _ := a.createCard(ctx, NewCard{ColumnID: w.doing, LaneID: ip(w.laneB), Title: "x"})
	y, _ := a.createCard(ctx, NewCard{ColumnID: w.doing, LaneID: ip(w.laneB), Title: "y"})
	m, _ := a.createCard(ctx, NewCard{ColumnID: w.backlog, Title: "moving"})
	if err := a.moveCard(ctx, m, w.doing, ip(w.laneB), y); err != nil {
		t.Fatal(err)
	}
	if got := mustInt(t, a, `SELECT COALESCE(lane_id,0) FROM cards WHERE id=$1`, m); got != w.laneB {
		t.Fatalf("lane = %d, want %d", got, w.laneB)
	}
	px := mustInt(t, a, `SELECT position FROM cards WHERE id=$1`, x)
	pm := mustInt(t, a, `SELECT position FROM cards WHERE id=$1`, m)
	py := mustInt(t, a, `SELECT position FROM cards WHERE id=$1`, y)
	if !(px < pm && pm < py) {
		t.Fatalf("order x=%d moving=%d y=%d, want x < moving < y", px, pm, py)
	}
	// moving to "no lane"
	if err := a.moveCard(ctx, m, w.backlog, nil, 0); err != nil {
		t.Fatal(err)
	}
	if got := mustInt(t, a, `SELECT COALESCE(lane_id,0) FROM cards WHERE id=$1`, m); got != 0 {
		t.Fatalf("lane after move to no lane = %d", got)
	}
}

func TestClearDueDate(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	ctx := context.Background()
	c, _ := a.createCard(ctx, NewCard{ColumnID: w.backlog, Title: "due"})
	if err := a.updateCardField(ctx, c, "due_date", "2026-12-31"); err != nil {
		t.Fatal(err)
	}
	if n := mustInt(t, a, `SELECT COUNT(*) FROM cards WHERE id=$1 AND due_date='2026-12-31'`, c); n != 1 {
		t.Fatal("due date not set")
	}
	if err := a.updateCardField(ctx, c, "due_date", ""); err != nil {
		t.Fatal(err)
	}
	if n := mustInt(t, a, `SELECT COUNT(*) FROM cards WHERE id=$1 AND due_date IS NULL`, c); n != 1 {
		t.Fatal("due date not cleared")
	}
}

func TestUpdateUnknownField(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	ctx := context.Background()
	c, _ := a.createCard(ctx, NewCard{ColumnID: w.backlog, Title: "x"})
	if err := a.updateCardField(ctx, c, "created_by", "1"); !errors.Is(err, errBadField) {
		t.Fatalf("created_by err = %v, want errBadField", err)
	}
	if err := a.updateCardField(ctx, c, "kind", "epic"); !errors.Is(err, errBadValue) {
		t.Fatalf("bad kind err = %v, want errBadValue", err)
	}
	if err := a.updateCardField(ctx, c, "assignee_id", "x"); !errors.Is(err, errBadValue) {
		t.Fatalf("bad assignee err = %v, want errBadValue", err)
	}
}

func TestBoardDataLanes(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	ctx := context.Background()
	a.createCard(ctx, NewCard{ColumnID: w.backlog, LaneID: ip(w.laneA), Title: "in A"})
	page, err := a.boardData(ctx, w.board)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Lanes) != 2 {
		t.Fatalf("rows = %d, want 2 (no laneless cards)", len(page.Lanes))
	}
	if len(page.Lanes[0].Cells) != 4 || page.Lanes[0].Cells[0].ColumnID != w.backlog || len(page.Lanes[0].Cells[0].Cards) != 1 {
		t.Fatalf("lane A cells wrong: %+v", page.Lanes[0].Cells)
	}
	a.createCard(ctx, NewCard{ColumnID: w.doing, Title: "loose"})
	page, _ = a.boardData(ctx, w.board)
	if len(page.Lanes) != 3 || page.Lanes[2].Lane.ID != 0 || page.Lanes[2].Lane.Name != "No lane" {
		t.Fatalf("want trailing No lane row, got %d rows: %+v", len(page.Lanes), page.Lanes[len(page.Lanes)-1].Lane)
	}
	// the old template still reads Columns[i].Cards
	if len(page.Columns[0].Cards)+len(page.Columns[1].Cards) != 2 {
		t.Fatal("Columns[i].Cards not filled")
	}
}

func TestBoardWithoutLanesShowsNoLaneRow(t *testing.T) {
	a := newTestApp(t)
	id, err := a.createBoard(context.Background(), "Fresh")
	if err != nil {
		t.Fatal(err)
	}
	page, err := a.boardData(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Columns) != 7 || page.Columns[4].Name != "Done" || page.Columns[5].Name != "Cancelled" {
		t.Fatalf("columns = %+v", page.Columns)
	}
	if len(page.Lanes) != 1 || page.Lanes[0].Lane.ID != 0 {
		t.Fatalf("want one No lane row, got %+v", page.Lanes)
	}
}

func TestCardDataLatestStamp(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	ctx := context.Background()
	c, _ := a.createCard(ctx, NewCard{ColumnID: w.backlog, Title: "x", CreatedByID: ip(w.claude),
		Stamp: Stamp{SessionID: "old", Cwd: "/a"}})
	time.Sleep(10 * time.Millisecond)
	if _, err := a.addComment(ctx, c, ip(w.claude), "later", Stamp{SessionID: "new", Cwd: "/b"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.addComment(ctx, c, ip(w.human), "user note", Stamp{}); err != nil {
		t.Fatal(err)
	}
	page, err := a.cardData(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if page.LatestStamp.SessionID != "new" || page.LatestStamp.Cwd != "/b" {
		t.Fatalf("latest stamp = %+v, want new /b", page.LatestStamp)
	}
	if _, err := a.addComment(ctx, c, ip(w.human), "   ", Stamp{}); !errors.Is(err, errBadValue) {
		t.Fatalf("empty comment err = %v", err)
	}
}
