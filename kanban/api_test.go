package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// apiDo sends a JSON request to the app and decodes the JSON reply into out.
func apiDo(t *testing.T, a *App, method, path string, body any, out any) int {
	t.Helper()
	var rd *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	} else {
		rd = bytes.NewReader(nil)
	}
	mux := http.NewServeMux()
	a.registerRoutes(mux)
	req := httptest.NewRequest(method, path, rd)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if out != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			t.Fatalf("%s %s: bad JSON %q: %v", method, path, rec.Body.String(), err)
		}
	}
	return rec.Code
}

// apiWorld is newWorld on the default board (the API defaults to it).
func apiWorld(t *testing.T, a *App) world {
	w := newWorld(t, a)
	a.defaultBoard = "Test"
	return w
}

func TestAPICreateByLaneName(t *testing.T) {
	a := newTestApp(t)
	w := apiWorld(t, a)
	var res struct {
		ID  int    `json:"id"`
		URL string `json:"url"`
	}
	code := apiDo(t, a, "POST", "/api/v1/cards", map[string]any{
		"title": "Ask about wheels", "lane": "b", "column": "blocked", "kind": "feature", "assignee": "me",
		"session_id": "s-1", "cwd": "/home/r/balance-bot", "session_url": "https://claude.ai/code/s-1"}, &res)
	if code != 200 || res.ID == 0 || !strings.HasSuffix(res.URL, fmt.Sprintf("/cards/%d", res.ID)) {
		t.Fatalf("create: %d %+v", code, res)
	}
	var c apiCard
	apiDo(t, a, "GET", fmt.Sprintf("/api/v1/cards/%d", res.ID), nil, &c)
	if c.Lane != "B" || c.Column != "Blocked" || c.Kind != "feature" || c.Assignee != "Ran Xiao" || c.CreatedBy != "Claude" {
		t.Fatalf("card = %+v", c)
	}
	if c.Session.ID != "s-1" || c.Session.Cwd != "/home/r/balance-bot" || c.Session.Resume != "cd '/home/r/balance-bot' && claude --resume s-1" {
		t.Fatalf("session = %+v", c.Session)
	}
	_ = w
}

func TestAPICreateDefaults(t *testing.T) {
	a := newTestApp(t)
	w := apiWorld(t, a)
	var res struct{ ID int }
	apiDo(t, a, "POST", "/api/v1/cards", map[string]any{"title": "just a title"}, &res)
	if got := mustInt(t, a, `SELECT column_id FROM cards WHERE id=$1`, res.ID); got != w.backlog {
		t.Fatalf("column = %d, want first column %d", got, w.backlog)
	}
	if got := mustInt(t, a, `SELECT COALESCE(assignee_id,0) FROM cards WHERE id=$1`, res.ID); got != w.claude {
		t.Fatalf("assignee = %d, want Claude %d when none given", got, w.claude)
	}
}

func TestAPICreateUnknownLane(t *testing.T) {
	a := newTestApp(t)
	apiWorld(t, a)
	var res struct{ Error string }
	code := apiDo(t, a, "POST", "/api/v1/cards", map[string]any{"title": "x", "lane": "Garden"}, &res)
	if code != 400 || !strings.Contains(res.Error, "Garden") || !strings.Contains(res.Error, "A, B") {
		t.Fatalf("got %d %q", code, res.Error)
	}
	code = apiDo(t, a, "POST", "/api/v1/cards", map[string]any{"title": "x", "assignee": "Bob"}, &res)
	if code != 400 || !strings.Contains(res.Error, "Ran Xiao") {
		t.Fatalf("unknown assignee: %d %q", code, res.Error)
	}
	code = apiDo(t, a, "POST", "/api/v1/cards", map[string]any{"title": ""}, &res)
	if code != 400 {
		t.Fatalf("empty title: %d", code)
	}
}

func TestAPIPatchMovesColumn(t *testing.T) {
	a := newTestApp(t)
	w := apiWorld(t, a)
	c, _ := a.createCard(context.Background(), NewCard{ColumnID: w.backlog, LaneID: ip(w.laneA), Title: "x"})
	a.updateCardField(context.Background(), c, "due_date", "2026-12-31")
	var out apiCard
	code := apiDo(t, a, "PATCH", fmt.Sprintf("/api/v1/cards/%d", c), map[string]any{
		"column": "Doing", "title": "renamed", "due": nil, "lane": "", "assignee": "claude"}, &out)
	if code != 200 || out.Column != "Doing" || out.Title != "renamed" || out.Due != nil || out.Lane != "" || out.Assignee != "Claude" {
		t.Fatalf("patch: %d %+v", code, out)
	}
	if code := apiDo(t, a, "PATCH", "/api/v1/cards/99999", map[string]any{"title": "x"}, nil); code != 404 {
		t.Fatalf("missing card: %d", code)
	}
	var e struct{ Error string }
	if code := apiDo(t, a, "PATCH", fmt.Sprintf("/api/v1/cards/%d", c), map[string]any{"colour": "red"}, &e); code != 400 {
		t.Fatalf("unknown field: %d %q", code, e.Error)
	}
}

func TestAPICommentStamp(t *testing.T) {
	a := newTestApp(t)
	w := apiWorld(t, a)
	c, _ := a.createCard(context.Background(), NewCard{ColumnID: w.blocked, Title: "x"})
	var res struct{ ID int }
	code := apiDo(t, a, "POST", fmt.Sprintf("/api/v1/cards/%d/comments", c), map[string]any{
		"body": "Which wheel?", "session_id": "s-9", "cwd": "/x"}, &res)
	if code != 200 || res.ID == 0 {
		t.Fatalf("comment: %d", code)
	}
	var out apiCard
	apiDo(t, a, "GET", fmt.Sprintf("/api/v1/cards/%d", c), nil, &out)
	if len(out.Comments) != 1 || out.Comments[0].User != "Claude" || out.Comments[0].UserKind != "agent" || out.Comments[0].Session.ID != "s-9" {
		t.Fatalf("comments = %+v", out.Comments)
	}
	if out.Session.ID != "s-9" {
		t.Fatalf("card shows latest stamp %+v, want s-9", out.Session)
	}
}

func TestAPISummary(t *testing.T) {
	a := newTestApp(t)
	w := apiWorld(t, a)
	ctx := context.Background()
	yesterday := time.Now().AddDate(0, 0, -1)
	mine, _ := a.createCard(ctx, NewCard{ColumnID: w.backlog, Title: "claude's", AssigneeID: ip(w.claude)})
	a.createCard(ctx, NewCard{ColumnID: w.done, Title: "claude's done", AssigneeID: ip(w.claude)})
	answered, _ := a.createCard(ctx, NewCard{ColumnID: w.blocked, Title: "answered", AssigneeID: ip(w.claude)})
	a.addComment(ctx, answered, ip(w.claude), "question", Stamp{})
	time.Sleep(10 * time.Millisecond)
	a.addComment(ctx, answered, ip(w.human), "answer", Stamp{})
	waiting, _ := a.createCard(ctx, NewCard{ColumnID: w.blocked, Title: "waiting", AssigneeID: ip(w.human)})
	a.addComment(ctx, waiting, ip(w.human), "early note", Stamp{})
	time.Sleep(10 * time.Millisecond)
	a.addComment(ctx, waiting, ip(w.claude), "question", Stamp{})
	late, _ := a.createCard(ctx, NewCard{ColumnID: w.doing, Title: "late", AssigneeID: ip(w.human), Due: &yesterday})
	a.createCard(ctx, NewCard{ColumnID: w.done, Title: "late but done", AssigneeID: ip(w.human), Due: &yesterday})
	var s struct {
		ClaudeOpen      []apiCard `json:"claude_open"`
		BlockedAnswered []apiCard `json:"blocked_answered"`
		UserOverdue     []apiCard `json:"user_overdue"`
	}
	if code := apiDo(t, a, "GET", "/api/v1/summary", nil, &s); code != 200 {
		t.Fatalf("summary %d", code)
	}
	ids := func(cs []apiCard) []int {
		var out []int
		for _, c := range cs {
			out = append(out, c.ID)
		}
		return out
	}
	if got := ids(s.ClaudeOpen); fmt.Sprint(got) != fmt.Sprint([]int{mine, answered}) {
		t.Errorf("claude_open = %v, want [%d %d]", got, mine, answered)
	}
	if got := ids(s.BlockedAnswered); fmt.Sprint(got) != fmt.Sprint([]int{answered}) {
		t.Errorf("blocked_answered = %v, want [%d]", got, answered)
	}
	if got := ids(s.UserOverdue); fmt.Sprint(got) != fmt.Sprint([]int{late}) {
		t.Errorf("user_overdue = %v, want [%d]", got, late)
	}
}

func TestAPIBoard(t *testing.T) {
	a := newTestApp(t)
	w := apiWorld(t, a)
	a.createCard(context.Background(), NewCard{ColumnID: w.backlog, LaneID: ip(w.laneA), Title: "x"})
	var b struct {
		Board   struct{ ID int }
		Columns []struct{ Name string }
		Lanes   []struct{ Name string }
		Cards   []apiCard
	}
	if code := apiDo(t, a, "GET", "/api/v1/boards/default", nil, &b); code != 200 || b.Board.ID != w.board || len(b.Columns) != 4 || len(b.Lanes) != 2 || len(b.Cards) != 1 {
		t.Fatalf("board: %d %+v", code, b)
	}
	var list []struct{ ID int }
	if apiDo(t, a, "GET", "/api/v1/boards", nil, &list); len(list) != 1 {
		t.Fatalf("boards = %+v", list)
	}
}

func TestAPILabelsAndUsers(t *testing.T) {
	a := newTestApp(t)
	apiWorld(t, a)
	mustExec(t, a, `INSERT INTO labels(name,color) VALUES ('Drone','#123456')`)
	var labels []struct{ Name, Color string }
	if code := apiDo(t, a, "GET", "/api/v1/labels", nil, &labels); code != 200 || len(labels) != 1 || labels[0].Name != "Drone" {
		t.Fatalf("labels: %d %+v", code, labels)
	}
	var users []struct{ Name, Kind string }
	if code := apiDo(t, a, "GET", "/api/v1/users", nil, &users); code != 200 || len(users) != 2 {
		t.Fatalf("users: %d %+v", code, users)
	}
}
