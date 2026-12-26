package main

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

func finishedAt(t *testing.T, a *App, id int) *time.Time {
	t.Helper()
	var f *time.Time
	if err := a.db.QueryRow(context.Background(), `SELECT finished_at FROM cards WHERE id=$1`, id).Scan(&f); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestMoveTracksFinishedAt(t *testing.T) {
	a := newTestApp(t)
	w, cancelled := cancelledWorld(t, a)
	ctx := context.Background()
	c, _ := a.createCard(ctx, NewCard{ColumnID: w.doing, Title: "x"})
	if finishedAt(t, a, c) != nil {
		t.Fatal("new card in Doing is finished")
	}
	a.moveCard(ctx, c, w.done, nil, 0)
	first := finishedAt(t, a, c)
	if first == nil {
		t.Fatal("moving to Done did not set finished_at")
	}
	a.moveCard(ctx, c, cancelled, nil, 0)
	if f := finishedAt(t, a, c); f == nil || !f.Equal(*first) {
		t.Fatalf("Done → Cancelled changed finished_at: %v → %v", first, f)
	}
	a.moveCard(ctx, c, w.blocked, nil, 0)
	if finishedAt(t, a, c) != nil {
		t.Fatal("moving out of Cancelled kept finished_at")
	}
}

func TestCreateInDoneIsFinished(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	c, _ := a.createCard(context.Background(), NewCard{ColumnID: w.done, Title: "x"})
	if finishedAt(t, a, c) == nil {
		t.Fatal("card created in Done has no finished_at")
	}
}

// Cards finished more than archiveAfter ago leave the board, the API board and
// the column counts, and show up on the board's archive page.
func TestOldFinishedCardsArchived(t *testing.T) {
	a := newTestApp(t)
	w, cancelled := cancelledWorld(t, a)
	ctx := context.Background()
	mk := func(title string, col int, daysAgo int) int {
		id, _ := a.createCard(ctx, NewCard{ColumnID: col, Title: title})
		mustExec(t, a, `UPDATE cards SET finished_at = NOW() - make_interval(days => $2) WHERE id=$1`, id, daysAgo)
		return id
	}
	oldDone := mk("old done", w.done, 8)
	mk("old cancelled", cancelled, 8)
	mk("recent done", w.done, 6)
	a.createCard(ctx, NewCard{ColumnID: w.doing, Title: "active"})
	page, err := a.boardData(ctx, w.board)
	if err != nil {
		t.Fatal(err)
	}
	var titles []string
	for _, col := range page.Columns {
		for _, c := range col.Cards {
			titles = append(titles, c.Title)
		}
	}
	if got := strings.Join(titles, ","); got != "active,recent done" {
		t.Fatalf("board shows %s", got)
	}
	if page.Archived != 2 {
		t.Fatalf("archived = %d", page.Archived)
	}
	initTemplates()
	body := get(t, a, fmt.Sprintf("/boards/%d", w.board)).Body.String()
	if strings.Contains(body, "old done") || !strings.Contains(body, "Archived (2)") {
		t.Fatal("board page shows an archived card or lacks the archive link")
	}
	var b struct{ Cards []struct{ Title string } }
	apiDo(t, a, "GET", fmt.Sprintf("/api/v1/boards/%d", w.board), nil, &b)
	if len(b.Cards) != 2 {
		t.Fatalf("API board lists %d cards", len(b.Cards))
	}
	arch := get(t, a, fmt.Sprintf("/boards/%d/archive", w.board))
	if arch.Code != 200 || !strings.Contains(arch.Body.String(), "old done") || !strings.Contains(arch.Body.String(), "old cancelled") ||
		strings.Contains(arch.Body.String(), "recent done") {
		t.Fatalf("archive page %d: wrong cards", arch.Code)
	}
	if get(t, a, fmt.Sprintf("/cards/%d", oldDone)).Code != 200 {
		t.Fatal("archived card page gone")
	}
	// Moving it back out brings it back.
	a.moveCard(ctx, oldDone, w.doing, nil, 0)
	page, _ = a.boardData(ctx, w.board)
	if page.Archived != 1 {
		t.Fatalf("after reopening: archived = %d", page.Archived)
	}
}

// Cards already in Done when this ships start their week at the upgrade.
func TestFinishedBackfillOnce(t *testing.T) {
	a := newTestApp(t)
	seedWorld(t, a, false)
	board := mustInt(t, a, `SELECT id FROM boards WHERE name='Ran'`)
	done := mustInt(t, a, `INSERT INTO columns(board_id,name,position) VALUES ($1,'Done',5000) RETURNING id`, board)
	id := mustInt(t, a, `INSERT INTO cards(column_id,title) VALUES ($1,'already done') RETURNING id`, done)
	active := mustInt(t, a, `INSERT INTO cards(column_id,title) SELECT id,'active' FROM columns WHERE name='BackLog' RETURNING id`)
	ctx := context.Background()
	a.seed(ctx)
	if finishedAt(t, a, id) == nil || finishedAt(t, a, active) != nil {
		t.Fatal("backfill wrong")
	}
	mustExec(t, a, `UPDATE cards SET finished_at=NULL WHERE id=$1`, id)
	a.seed(ctx)
	if finishedAt(t, a, id) != nil {
		t.Fatal("backfill ran twice")
	}
}
