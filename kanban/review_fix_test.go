package main

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// The card page's Column select must not send the lane it was rendered with:
// after a lane change on the same page that would move the card back.
func TestCardPageColumnMoveKeepsLane(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	initTemplates()
	c, _ := a.createCard(context.Background(), NewCard{ColumnID: w.backlog, LaneID: ip(w.laneA), Title: "x"})
	body := get(t, a, fmt.Sprintf("/cards/%d", c)).Body.String()
	i := strings.Index(body, "function moveTo")
	if i < 0 {
		t.Fatal("no moveTo")
	}
	fn := body[i : i+strings.Index(body[i:], "}")]
	if strings.Contains(fn, "lane_id") {
		t.Fatalf("moveTo sends a stale lane: %s", fn)
	}
}

func TestAPIPatchAllOrNothing(t *testing.T) {
	a := newTestApp(t)
	w := apiWorld(t, a)
	c, _ := a.createCard(context.Background(), NewCard{ColumnID: w.backlog, Title: "t1", RepeatDays: ip(3)})
	var e struct{ Error string }
	code := apiDo(t, a, "PATCH", fmt.Sprintf("/api/v1/cards/%d", c), map[string]any{"column": "Done", "lane": "Nope", "title": "t2"}, &e)
	if code != 400 || !strings.Contains(e.Error, "Nope") {
		t.Fatalf("got %d %q", code, e.Error)
	}
	if col := mustInt(t, a, `SELECT column_id FROM cards WHERE id=$1`, c); col != w.backlog {
		t.Fatalf("card moved to %d despite the error", col)
	}
	if n := mustInt(t, a, `SELECT COUNT(*) FROM cards WHERE title='t2' OR repeat_from=$1`, c); n != 0 {
		t.Fatal("title changed or repeat copy made despite the error")
	}
	for _, bad := range []map[string]any{{"title": "t3", "due": "31/12/2026"}, {"title": "t3", "kind": "epic"}, {"title": "t3", "repeat_days": -1}} {
		if code := apiDo(t, a, "PATCH", fmt.Sprintf("/api/v1/cards/%d", c), bad, &e); code != 400 {
			t.Fatalf("%v: code %d", bad, code)
		}
		if n := mustInt(t, a, `SELECT COUNT(*) FROM cards WHERE title='t3'`); n != 0 {
			t.Fatalf("%v: title applied despite the error", bad)
		}
	}
}

func TestSeedDoesNotRestoreDeletedLanes(t *testing.T) {
	a := newTestApp(t)
	seedWorld(t, a, false)
	ctx := context.Background()
	a.seed(ctx)
	mustExec(t, a, `DELETE FROM lanes`)
	a.seed(ctx)
	if n := mustInt(t, a, `SELECT COUNT(*) FROM lanes`); n != 0 {
		t.Fatalf("seed brought back %d lanes the user deleted", n)
	}
}

// Done cells show the newest doneShown cards; older ones are marked Old (hidden
// behind "show older").
func TestBoardDataCollapsesOldDone(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	ctx := context.Background()
	var ids []int
	for i := 0; i < doneShown+2; i++ {
		id, _ := a.createCard(ctx, NewCard{ColumnID: w.doing, LaneID: ip(w.laneA), Title: fmt.Sprint("c", i)})
		a.moveCard(ctx, id, w.done, ip(w.laneA), 0)
		ids = append(ids, id)
	}
	a.createCard(ctx, NewCard{ColumnID: w.doing, LaneID: ip(w.laneA), Title: "not done"})
	page, _ := a.boardData(ctx, w.board)
	var done, doing Cell
	for i, col := range page.Columns {
		if col.ID == w.done {
			done = page.Lanes[0].Cells[i]
		}
		if col.ID == w.doing {
			doing = page.Lanes[0].Cells[i]
		}
	}
	if len(done.Cards) != doneShown+2 || done.Older != 2 || !done.Cards[0].Old || !done.Cards[1].Old || done.Cards[2].Old {
		t.Fatalf("done cell: older=%d cards=%v", done.Older, done.Cards)
	}
	if done.Cards[len(done.Cards)-1].ID != ids[len(ids)-1] {
		t.Fatal("newest done card is not last")
	}
	if doing.Older != 0 {
		t.Fatal("non-Done cell collapsed")
	}
	initTemplates()
	body := get(t, a, fmt.Sprintf("/boards/%d", w.board)).Body.String()
	if !strings.Contains(body, "Show 2 older") {
		t.Fatal("board lacks the show-older control")
	}
}
