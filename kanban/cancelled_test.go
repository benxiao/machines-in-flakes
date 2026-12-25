package main

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestColumnRoleCancelled(t *testing.T) {
	for _, n := range []string{"Cancelled", "canceled", " CANCELLED "} {
		if r := columnRole(n); r != "cancelled" {
			t.Errorf("%q: role %q", n, r)
		}
	}
	if !finished("done") || !finished("cancelled") || finished("blocked") || finished("") {
		t.Error("finished() wrong")
	}
}

func columnNames(t *testing.T, a *App, board int) []string {
	t.Helper()
	rows, err := a.db.Query(context.Background(), `SELECT name FROM columns WHERE board_id=$1 ORDER BY position`, board)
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

// The live board's columns sit at 1000..6000 with Blocked after Done.
func TestSeedAddsCancelledAfterDoneOnce(t *testing.T) {
	a := newTestApp(t)
	seedWorld(t, a, false)
	board := mustInt(t, a, `SELECT id FROM boards WHERE name='Ran'`)
	for i, n := range []string{"Refined", "In Progress", "Review", "Done", "Blocked"} {
		mustExec(t, a, `INSERT INTO columns(board_id,name,position) VALUES ($1,$2,$3)`, board, n, (i+2)*1000)
	}
	ctx := context.Background()
	if err := a.seed(ctx); err != nil {
		t.Fatal(err)
	}
	a.seed(ctx)
	want := "BackLog,Refined,In Progress,Review,Done,Cancelled,Blocked"
	if got := strings.Join(columnNames(t, a, board), ","); got != want {
		t.Fatalf("columns %s, want %s", got, want)
	}
	mustExec(t, a, `DELETE FROM columns WHERE name='Cancelled'`)
	a.seed(ctx)
	if n := mustInt(t, a, `SELECT COUNT(*) FROM columns WHERE name='Cancelled'`); n != 0 {
		t.Fatal("seed brought back a Cancelled column the user deleted")
	}
}

func TestSeedSkipsBoardWithoutDone(t *testing.T) {
	a := newTestApp(t)
	seedWorld(t, a, false)
	a.seed(context.Background())
	if n := mustInt(t, a, `SELECT COUNT(*) FROM columns WHERE name='Cancelled'`); n != 0 {
		t.Fatal("added Cancelled to a board with no Done column")
	}
}

func TestNewBoardHasCancelled(t *testing.T) {
	a := newTestApp(t)
	id, err := a.createBoard(context.Background(), "New")
	if err != nil {
		t.Fatal(err)
	}
	want := "BackLog,Refined,In Progress,Review,Done,Cancelled,Blocked"
	if got := strings.Join(columnNames(t, a, id), ","); got != want {
		t.Fatalf("columns %s, want %s", got, want)
	}
}

func cancelledWorld(t *testing.T, a *App) (world, int) {
	w := newWorld(t, a)
	return w, mustInt(t, a, `INSERT INTO columns(board_id,name,position) VALUES ($1,'Cancelled',3500) RETURNING id`, w.board)
}

func TestCancelRepeatingCardMakesNoCopy(t *testing.T) {
	a := newTestApp(t)
	w, cancelled := cancelledWorld(t, a)
	ctx := context.Background()
	c, _ := a.createCard(ctx, NewCard{ColumnID: w.doing, Title: "water", RepeatDays: ip(3)})
	if err := a.moveCard(ctx, c, cancelled, nil, 0); err != nil {
		t.Fatal(err)
	}
	if n := mustInt(t, a, `SELECT COUNT(*) FROM cards WHERE repeat_from=$1`, c); n != 0 {
		t.Fatal("cancelling made a repeat copy")
	}
	// Cancelled by mistake, then really done: the copy appears.
	if err := a.moveCard(ctx, c, w.done, nil, 0); err != nil {
		t.Fatal(err)
	}
	if n := mustInt(t, a, `SELECT COUNT(*) FROM cards WHERE repeat_from=$1`, c); n != 1 {
		t.Fatalf("cancelled → done made %d copies", n)
	}
}

func TestFinishedCardsNotOverdue(t *testing.T) {
	a := newTestApp(t)
	w, cancelled := cancelledWorld(t, a)
	ctx := context.Background()
	past := time.Now().AddDate(0, 0, -3).Format("2006-01-02")
	ids := map[string]int{}
	for name, col := range map[string]int{"doing": w.doing, "done": w.done, "cancelled": cancelled} {
		d, _ := parseDue(past)
		ids[name], _ = a.createCard(ctx, NewCard{ColumnID: col, Title: name, Due: d})
	}
	for name, id := range ids {
		page, err := a.cardData(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if page.Card.Overdue != (name == "doing") {
			t.Errorf("%s: overdue=%v", name, page.Card.Overdue)
		}
	}
}

func TestSummaryIgnoresCancelled(t *testing.T) {
	a := newTestApp(t)
	w, cancelled := cancelledWorld(t, a)
	ctx := context.Background()
	d, _ := parseDue(time.Now().AddDate(0, 0, -3).Format("2006-01-02"))
	a.createCard(ctx, NewCard{ColumnID: cancelled, Title: "claude's", AssigneeID: ip(w.claude)})
	a.createCard(ctx, NewCard{ColumnID: cancelled, Title: "mine late", AssigneeID: ip(w.human), Due: d})
	var s map[string][]any
	if code := apiDo(t, a, "GET", "/api/v1/summary", nil, &s); code != 200 {
		t.Fatal(code)
	}
	if len(s["claude_open"]) != 0 || len(s["user_overdue"]) != 0 {
		t.Fatalf("cancelled cards in the summary: %v", s)
	}
}

func TestBoardCollapsesOldCancelled(t *testing.T) {
	a := newTestApp(t)
	w, cancelled := cancelledWorld(t, a)
	ctx := context.Background()
	for i := 0; i < doneShown+1; i++ {
		a.createCard(ctx, NewCard{ColumnID: cancelled, Title: fmt.Sprint("c", i)})
	}
	page, _ := a.boardData(ctx, w.board)
	for i, col := range page.Columns {
		if col.ID == cancelled {
			if cell := page.Lanes[len(page.Lanes)-1].Cells[i]; cell.Older != 1 {
				t.Fatalf("no-lane cancelled cell: older=%d", cell.Older)
			}
		}
	}
}
