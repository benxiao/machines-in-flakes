package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// Client talks to the kanban JSON API (/api/v1).
type Client struct {
	base string
	http *http.Client
}

func newClient(base string) *Client {
	return &Client{base: strings.TrimRight(base, "/"), http: &http.Client{Timeout: 30 * time.Second}}
}

// apiError is an error the server explained; tools show it to the agent as is.
type apiError struct{ msg string }

func (e apiError) Error() string { return e.msg }

func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return apiError{fmt.Sprintf("cannot reach the kanban at %s: %v", c.base, err)}
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if resp.StatusCode >= 300 {
		var e struct{ Error string }
		if json.Unmarshal(b, &e) == nil && e.Error != "" {
			return apiError{e.Error}
		}
		return apiError{fmt.Sprintf("kanban answered %s: %s", resp.Status, strings.TrimSpace(string(b)))}
	}
	if out != nil {
		return json.Unmarshal(b, out)
	}
	return nil
}

// Stamp says which Claude Code session made a change.
type Stamp struct{ SessionID, Cwd, URL string }

// stampFromEnv reads the session this server was started for: Claude Code
// passes its session id (what `claude --resume` takes) and, when the session
// is linked to claude.ai, the bridge id; stdio servers start in its folder.
func stampFromEnv() Stamp {
	var s Stamp
	s.SessionID = os.Getenv("CLAUDE_CODE_SESSION_ID")
	s.Cwd, _ = os.Getwd()
	if b := os.Getenv("CLAUDE_CODE_BRIDGE_SESSION_ID"); b != "" {
		s.URL = "https://claude.ai/code/" + b
	}
	return s
}

// ── API shapes ────────────────────────────────────────────────────────────────

type Session struct {
	ID     string `json:"id"`
	Cwd    string `json:"cwd"`
	URL    string `json:"url"`
	Resume string `json:"resume"`
}

type Comment struct {
	ID        int     `json:"id"`
	User      string  `json:"user"`
	UserKind  string  `json:"user_kind"`
	Body      string  `json:"body"`
	CreatedAt string  `json:"created_at"`
	Session   Session `json:"session"`
}

type Attachment struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
	Mime string `json:"mime"`
}

type Card struct {
	ID          int          `json:"id"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Kind        string       `json:"kind"`
	Column      string       `json:"column"`
	Lane        string       `json:"lane"`
	Assignee    string       `json:"assignee"`
	CreatedBy   string       `json:"created_by"`
	Due         *string      `json:"due"`
	Overdue     bool         `json:"overdue"`
	RepeatDays  *int         `json:"repeat_days"`
	Label       string       `json:"label"`
	URL         string       `json:"url"`
	Session     Session      `json:"session"`
	Comments    []Comment    `json:"comments"`
	Attachments []Attachment `json:"attachments"`
}

type named struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Kind  string `json:"kind"`
	Color string `json:"color"`
}

type Board struct {
	Board   named   `json:"board"`
	Columns []named `json:"columns"`
	Lanes   []named `json:"lanes"`
	Cards   []Card  `json:"cards"`
}

type Summary struct {
	ClaudeOpen      []Card `json:"claude_open"`
	BlockedAnswered []Card `json:"blocked_answered"`
	UserOverdue     []Card `json:"user_overdue"`
}
