package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

// recorder is a fake kanban server that keeps the last request.
type recorder struct {
	method, path string
	body         map[string]any
	reply        string
	code         int
}

func (rc *recorder) server(t *testing.T) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rc.method, rc.path = r.Method, r.URL.Path
		b, _ := io.ReadAll(r.Body)
		rc.body = nil
		json.Unmarshal(b, &rc.body)
		if rc.code == 0 {
			rc.code = 200
		}
		w.WriteHeader(rc.code)
		io.WriteString(w, rc.reply)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func call(args map[string]any) mcp.CallToolRequest {
	var req mcp.CallToolRequest
	req.Params.Arguments = args
	return req
}

func text(res *mcp.CallToolResult) string {
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}

func TestCreateCardSendsStamp(t *testing.T) {
	rc := &recorder{reply: `{"id":7,"url":"http://athena:10092/cards/7"}`}
	tl := &tools{c: newClient(rc.server(t).URL), stamp: Stamp{SessionID: "env-id", Cwd: "/env/dir", URL: "https://claude.ai/code/env"}}
	res, err := tl.createCard(context.Background(), call(map[string]any{
		"title": "Print decks", "lane": "Balance bot", "assignee": "me", "due": "2026-12-28", "session_id": "explicit-id"}))
	if err != nil || res.IsError {
		t.Fatalf("err=%v res=%s", err, text(res))
	}
	if rc.method != "POST" || rc.path != "/api/v1/cards" {
		t.Fatalf("sent %s %s", rc.method, rc.path)
	}
	want := map[string]any{"title": "Print decks", "lane": "Balance bot", "assignee": "me", "due": "2026-12-28",
		"session_id": "explicit-id", "cwd": "/env/dir", "session_url": "https://claude.ai/code/env"}
	for k, v := range want {
		if rc.body[k] != v {
			t.Errorf("body[%s] = %v, want %v (body %v)", k, rc.body[k], v, rc.body)
		}
	}
	if !strings.Contains(text(res), "#7") || !strings.Contains(text(res), "http://athena:10092/cards/7") {
		t.Fatalf("result = %q", text(res))
	}
}

func TestToolErrorSurfaced(t *testing.T) {
	rc := &recorder{code: 400, reply: `{"error":"bad value: unknown lane \"Garden\"; choose one of: FPV, Home"}`}
	tl := &tools{c: newClient(rc.server(t).URL)}
	res, err := tl.createCard(context.Background(), call(map[string]any{"title": "x", "lane": "Garden"}))
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError || !strings.Contains(text(res), "unknown lane") || !strings.Contains(text(res), "FPV, Home") {
		t.Fatalf("want error result with the server's message, got IsError=%v %q", res.IsError, text(res))
	}
}

func TestUpdateCardSendsOnlyGivenFields(t *testing.T) {
	rc := &recorder{reply: `{"id":3,"title":"t","column":"Done","url":"u","session":{}}`}
	tl := &tools{c: newClient(rc.server(t).URL)}
	res, _ := tl.updateCard(context.Background(), call(map[string]any{"card_id": float64(3), "due": "", "column": "Done"}))
	if res.IsError || rc.method != "PATCH" || rc.path != "/api/v1/cards/3" {
		t.Fatalf("sent %s %s: %s", rc.method, rc.path, text(res))
	}
	if len(rc.body) != 2 || rc.body["due"] != "" || rc.body["column"] != "Done" {
		t.Fatalf("body = %v", rc.body)
	}
}

func TestStampFromEnv(t *testing.T) {
	t.Setenv("CLAUDE_CODE_SESSION_ID", "abc")
	t.Setenv("CLAUDE_CODE_BRIDGE_SESSION_ID", "session_01X")
	s := stampFromEnv()
	if s.SessionID != "abc" || s.URL != "https://claude.ai/code/session_01X" || s.Cwd == "" {
		t.Fatalf("stamp = %+v", s)
	}
	t.Setenv("CLAUDE_CODE_BRIDGE_SESSION_ID", "")
	if s := stampFromEnv(); s.URL != "" {
		t.Fatalf("url without bridge id = %q", s.URL)
	}
}
