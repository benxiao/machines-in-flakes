package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func postForm(t *testing.T, a *App, path string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	a.registerRoutes(mux)
	req := httptest.NewRequest("POST", path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestDeleteLaneKeepsCards(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	ctx := context.Background()
	c1, _ := a.createCard(ctx, NewCard{ColumnID: w.backlog, LaneID: ip(w.laneA), Title: "one"})
	c2, _ := a.createCard(ctx, NewCard{ColumnID: w.doing, LaneID: ip(w.laneA), Title: "two"})
	if rec := postForm(t, a, fmt.Sprintf("/lanes/%d/delete", w.laneA), nil); rec.Code != http.StatusSeeOther {
		t.Fatalf("delete lane: %d %s", rec.Code, rec.Body)
	}
	if n := mustInt(t, a, `SELECT COUNT(*) FROM cards WHERE id IN ($1,$2) AND lane_id IS NULL`, c1, c2); n != 2 {
		t.Fatalf("cards left with no lane = %d, want 2", n)
	}
	page, err := a.boardData(ctx, w.board)
	if err != nil {
		t.Fatal(err)
	}
	last := page.Lanes[len(page.Lanes)-1]
	if last.Lane.ID != 0 || len(last.Cells[0].Cards)+len(last.Cells[1].Cards) != 2 {
		t.Fatalf("No lane row missing the cards: %+v", last)
	}
}

func TestLaneMoveSwapsPosition(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	if rec := postForm(t, a, fmt.Sprintf("/lanes/%d/move", w.laneB), url.Values{"dir": {"up"}}); rec.Code != http.StatusSeeOther {
		t.Fatalf("move: %d %s", rec.Code, rec.Body)
	}
	lanes, _ := a.boardLanes(context.Background(), w.board)
	if lanes[0].ID != w.laneB || lanes[1].ID != w.laneA {
		t.Fatalf("order after up = %v", lanes)
	}
	// already at the top: nothing changes
	postForm(t, a, fmt.Sprintf("/lanes/%d/move", w.laneB), url.Values{"dir": {"up"}})
	lanes, _ = a.boardLanes(context.Background(), w.board)
	if lanes[0].ID != w.laneB {
		t.Fatalf("top lane moved further: %v", lanes)
	}
}

func TestLaneCreateAndRename(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	postForm(t, a, fmt.Sprintf("/boards/%d/lanes", w.board), url.Values{"name": {"  Garden "}})
	lanes, _ := a.boardLanes(context.Background(), w.board)
	if len(lanes) != 3 || lanes[2].Name != "Garden" {
		t.Fatalf("lanes = %v", lanes)
	}
	postForm(t, a, fmt.Sprintf("/lanes/%d/rename", lanes[2].ID), url.Values{"name": {"Yard"}})
	postForm(t, a, fmt.Sprintf("/lanes/%d/rename", lanes[2].ID), url.Values{"name": {"   "}}) // ignored
	lanes, _ = a.boardLanes(context.Background(), w.board)
	if lanes[2].Name != "Yard" {
		t.Fatalf("rename: %v", lanes)
	}
}
