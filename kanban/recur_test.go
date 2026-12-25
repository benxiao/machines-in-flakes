package main

import (
	"context"
	"fmt"
	"net/url"
	"testing"
	"time"
)

func TestNextDue(t *testing.T) {
	mel, err := time.LoadLocation("Australia/Melbourne")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		done time.Time
		days int
		want string
	}{
		{time.Date(2026, 12, 25, 23, 30, 0, 0, mel), 3, "2026-12-28"},
		{time.Date(2026, 12, 25, 13, 30, 0, 0, time.UTC), 3, "2026-12-29"}, // 13:30 UTC on the 25th is 00:30 on the 26th in Melbourne
		{time.Date(2027, 4, 3, 22, 0, 0, 0, mel), 1, "2027-04-04"},         // DST ends that night
		{time.Date(2026, 12, 31, 9, 0, 0, 0, mel), 7, "2027-01-07"},
	} {
		if got := nextDue(c.done, c.days).Format("2006-01-02"); got != c.want {
			t.Errorf("nextDue(%v, %d) = %s, want %s", c.done, c.days, got, c.want)
		}
	}
}

func successors(t *testing.T, a *App, id int) int {
	return mustInt(t, a, `SELECT COUNT(*) FROM cards WHERE repeat_from=$1`, id)
}

func TestRepeatSpawnsCopy(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	ctx := context.Background()
	c, _ := a.createCard(ctx, NewCard{ColumnID: w.doing, LaneID: ip(w.laneB), Title: "Water the plants", Kind: "task",
		Description: "the ferns too", AssigneeID: ip(w.human), CreatedByID: ip(w.claude), RepeatDays: ip(3)})
	if err := a.moveCard(ctx, c, w.done, ip(w.laneB), 0); err != nil {
		t.Fatal(err)
	}
	var col, lane, assignee, createdBy, repeat int
	var title, desc, due string
	err := a.db.QueryRow(ctx, `SELECT column_id, lane_id, assignee_id, created_by, repeat_days, title, description, due_date::text
		FROM cards WHERE repeat_from=$1`, c).Scan(&col, &lane, &assignee, &createdBy, &repeat, &title, &desc, &due)
	if err != nil {
		t.Fatalf("no copy: %v", err)
	}
	if col != w.backlog || lane != w.laneB || assignee != w.human || createdBy != w.claude || repeat != 3 ||
		title != "Water the plants" || desc != "the ferns too" {
		t.Fatalf("copy wrong: col=%d lane=%d assignee=%d by=%d repeat=%d %q %q", col, lane, assignee, createdBy, repeat, title, desc)
	}
	if want := nextDue(time.Now(), 3).Format("2006-01-02"); due != want {
		t.Fatalf("due = %s, want %s", due, want)
	}
}

func TestRepeatNoDuplicateOnRedrag(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	ctx := context.Background()
	c, _ := a.createCard(ctx, NewCard{ColumnID: w.doing, Title: "x", RepeatDays: ip(7)})
	a.moveCard(ctx, c, w.done, nil, 0)
	a.moveCard(ctx, c, w.backlog, nil, 0)
	a.moveCard(ctx, c, w.done, nil, 0)
	if n := successors(t, a, c); n != 1 {
		t.Fatalf("copies = %d, want 1", n)
	}
}

func TestRepeatReorderInsideDone(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	ctx := context.Background()
	c, _ := a.createCard(ctx, NewCard{ColumnID: w.done, Title: "already done", RepeatDays: ip(2)})
	other, _ := a.createCard(ctx, NewCard{ColumnID: w.done, Title: "other"})
	a.moveCard(ctx, c, w.done, nil, other)
	if n := successors(t, a, c); n != 0 {
		t.Fatalf("reorder inside Done made %d copies", n)
	}
}

func TestNonRepeatingMovesNothing(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	ctx := context.Background()
	a.createCard(ctx, NewCard{ColumnID: w.doing, Title: "once"})
	before := mustInt(t, a, `SELECT COUNT(*) FROM cards`)
	c := mustInt(t, a, `SELECT id FROM cards WHERE title='once'`)
	a.moveCard(ctx, c, w.done, nil, 0)
	if after := mustInt(t, a, `SELECT COUNT(*) FROM cards`); after != before {
		t.Fatalf("cards %d -> %d", before, after)
	}
}

// The copy's own completion repeats again (a chain, not a one-off).
func TestRepeatChains(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	ctx := context.Background()
	c, _ := a.createCard(ctx, NewCard{ColumnID: w.doing, Title: "x", RepeatDays: ip(1)})
	a.moveCard(ctx, c, w.done, nil, 0)
	next := mustInt(t, a, `SELECT id FROM cards WHERE repeat_from=$1`, c)
	a.moveCard(ctx, next, w.done, nil, 0)
	if n := successors(t, a, next); n != 1 {
		t.Fatalf("second completion made %d copies", n)
	}
}

func TestNewCardFormRepeat(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	rec := postForm(t, a, fmt.Sprintf("/boards/%d/cards/new", w.board), url.Values{
		"title": {"Water plants"}, "column_id": {fmt.Sprint(w.backlog)}, "repeat_days": {"3"}})
	if rec.Code != 303 {
		t.Fatalf("code %d", rec.Code)
	}
	if n := mustInt(t, a, `SELECT COALESCE(repeat_days,0) FROM cards WHERE title='Water plants'`); n != 3 {
		t.Fatalf("repeat_days = %d", n)
	}
}
