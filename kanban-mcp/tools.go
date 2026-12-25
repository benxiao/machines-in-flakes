package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type tools struct {
	c     *Client
	stamp Stamp // defaults for session_id / cwd / session_url
}

// result turns an API error into an error result the agent can read.
func result(text string, err error) (*mcp.CallToolResult, error) {
	var ae apiError
	if errors.As(err, &ae) {
		return mcp.NewToolResultError(ae.msg), nil
	}
	if err != nil {
		return nil, err
	}
	return mcp.NewToolResultText(text), nil
}

// stampArgs fills session_id, cwd and session_url from the call, else from the environment.
func (t *tools) stampArgs(req mcp.CallToolRequest, body map[string]any) {
	for k, def := range map[string]string{"session_id": t.stamp.SessionID, "cwd": t.stamp.Cwd, "session_url": t.stamp.URL} {
		if v := req.GetString(k, ""); v != "" {
			body[k] = v
		} else if def != "" {
			body[k] = def
		}
	}
}

// copyArgs copies the given keys that the call actually has (including "" to clear).
func copyArgs(req mcp.CallToolRequest, body map[string]any, keys ...string) {
	args := req.GetArguments()
	for _, k := range keys {
		if v, ok := args[k]; ok {
			body[k] = v
		}
	}
}

const stampNote = " session_id, cwd and session_url default to this Claude Code session; pass them only to override."

func registerTools(s *server.MCPServer, t *tools) {
	s.AddTool(mcp.NewTool("board_summary",
		mcp.WithDescription("What needs attention: open cards assigned to Claude, Blocked cards the user has answered since Claude last commented, and the user's overdue cards. Check this at the start of a session."),
	), t.boardSummary)

	s.AddTool(mcp.NewTool("list_boards", mcp.WithDescription("List the boards.")), t.listBoards)

	s.AddTool(mcp.NewTool("list_board",
		mcp.WithDescription("Show a board: its lanes (categories), columns and every card with id, type, assignee and due date."),
		mcp.WithNumber("board_id", mcp.Description("Board id; omit for the default board")),
	), t.listBoard)

	s.AddTool(mcp.NewTool("get_card",
		mcp.WithDescription("Full card: description, comments (with the session that wrote them), attachments, and the resume command of the latest session."),
		mcp.WithNumber("card_id", mcp.Required()),
	), t.getCard)

	s.AddTool(mcp.NewTool("create_card",
		mcp.WithDescription("Add a card. Only title is needed. Tasks for the user: assignee \"me\", a lane, a due date and a description saying exactly what to do. Without assignee the card is Claude's."+stampNote),
		mcp.WithString("title", mcp.Required()),
		mcp.WithString("description", mcp.Description("Markdown")),
		mcp.WithString("kind", mcp.Description("task (default), bug or feature")),
		mcp.WithString("column", mcp.Description("Column name or id; default the first column (BackLog)")),
		mcp.WithString("lane", mcp.Description("Lane (category) name or id, e.g. Balance bot, FPV, Home")),
		mcp.WithString("assignee", mcp.Description("\"me\" for the user, \"claude\", or a user name")),
		mcp.WithString("due", mcp.Description("YYYY-MM-DD")),
		mcp.WithNumber("repeat_days", mcp.Description("Repeat: when moved to Done, a new copy appears due this many days later (moving it to Cancelled stops the repeats)")),
		mcp.WithString("label", mcp.Description("Label name or id")),
		mcp.WithNumber("board_id", mcp.Description("Board id; omit for the default board")),
		mcp.WithString("session_id"), mcp.WithString("cwd"), mcp.WithString("session_url"),
	), t.createCard)

	s.AddTool(mcp.NewTool("update_card",
		mcp.WithDescription("Change a card. Pass only the fields to change; \"\" clears due, lane, label or assignee."),
		mcp.WithNumber("card_id", mcp.Required()),
		mcp.WithString("title"), mcp.WithString("description", mcp.Description("Markdown")),
		mcp.WithString("kind", mcp.Description("task, bug or feature")),
		mcp.WithString("column", mcp.Description("Column name or id (moves the card)")),
		mcp.WithString("lane"), mcp.WithString("assignee", mcp.Description("\"me\", \"claude\" or a user name")),
		mcp.WithString("due", mcp.Description("YYYY-MM-DD or \"\"")),
		mcp.WithNumber("repeat_days", mcp.Description("0 stops repeating")), mcp.WithString("label"),
	), t.updateCard)

	s.AddTool(mcp.NewTool("move_card",
		mcp.WithDescription("Move a card to a column (and optionally a lane). Stuck or need the user? Move it to Blocked and add_comment saying exactly what you need."),
		mcp.WithNumber("card_id", mcp.Required()),
		mcp.WithString("column", mcp.Required(), mcp.Description("Column name or id")),
		mcp.WithString("lane", mcp.Description("Lane name or id")),
	), t.moveCard)

	s.AddTool(mcp.NewTool("add_comment",
		mcp.WithDescription("Comment on a card as Claude (Markdown)."+stampNote),
		mcp.WithNumber("card_id", mcp.Required()),
		mcp.WithString("body", mcp.Required()),
		mcp.WithString("session_id"), mcp.WithString("cwd"), mcp.WithString("session_url"),
	), t.addComment)

	s.AddTool(mcp.NewTool("list_labels", mcp.WithDescription("List labels.")), t.listLabels)
	s.AddTool(mcp.NewTool("list_users", mcp.WithDescription("List users (human and agent).")), t.listUsers)
}

// ── Handlers ──────────────────────────────────────────────────────────────────

func (t *tools) boardSummary(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var s Summary
	err := t.c.do(ctx, "GET", "/api/v1/summary", nil, &s)
	var b strings.Builder
	section := func(title, empty string, cards []Card) {
		fmt.Fprintf(&b, "## %s\n", title)
		if len(cards) == 0 {
			b.WriteString(empty + "\n\n")
			return
		}
		for _, c := range cards {
			b.WriteString(cardLine(c, true) + "\n")
		}
		b.WriteString("\n")
	}
	section("Claude's open cards", "none", s.ClaudeOpen)
	section("Blocked, answered by the user", "none", s.BlockedAnswered)
	section("User's overdue cards (remind them)", "none", s.UserOverdue)
	return result(b.String(), err)
}

func (t *tools) listBoards(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var boards []named
	err := t.c.do(ctx, "GET", "/api/v1/boards", nil, &boards)
	var b strings.Builder
	for _, x := range boards {
		fmt.Fprintf(&b, "#%d %s\n", x.ID, x.Name)
	}
	return result(b.String(), err)
}

func (t *tools) listBoard(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id := "default"
	if n := req.GetInt("board_id", 0); n > 0 {
		id = fmt.Sprint(n)
	}
	var bd Board
	if err := t.c.do(ctx, "GET", "/api/v1/boards/"+id, nil, &bd); err != nil {
		return result("", err)
	}
	return result(formatBoard(bd), nil)
}

func formatBoard(bd Board) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s (board #%d)\n", bd.Board.Name, bd.Board.ID)
	names := func(xs []named) string {
		out := make([]string, len(xs))
		for i, x := range xs {
			out[i] = x.Name
		}
		return strings.Join(out, ", ")
	}
	fmt.Fprintf(&b, "Columns: %s\nLanes: %s\n", names(bd.Columns), names(bd.Lanes))
	lanes := []string{}
	for _, l := range bd.Lanes {
		lanes = append(lanes, l.Name)
	}
	lanes = append(lanes, "") // cards without a lane
	for _, lane := range lanes {
		var lines []string
		for _, col := range bd.Columns {
			for _, c := range bd.Cards {
				if c.Lane == lane && c.Column == col.Name {
					lines = append(lines, "  "+cardLine(c, false))
				}
			}
		}
		if len(lines) == 0 {
			continue
		}
		title := lane
		if title == "" {
			title = "No lane"
		}
		fmt.Fprintf(&b, "\n## %s\n%s\n", title, strings.Join(lines, "\n"))
	}
	return b.String()
}

// cardLine: "#12 [bug] Title — Doing · Ran Xiao · due 2026-12-28 (overdue) · ↻3d".
func cardLine(c Card, withLane bool) string {
	parts := []string{c.Column}
	if withLane && c.Lane != "" {
		parts = append(parts, c.Lane)
	}
	if c.Assignee != "" {
		parts = append(parts, c.Assignee)
	}
	if c.Due != nil {
		d := "due " + *c.Due
		if c.Overdue {
			d += " (overdue)"
		}
		parts = append(parts, d)
	}
	if c.RepeatDays != nil {
		parts = append(parts, fmt.Sprintf("repeats every %d days", *c.RepeatDays))
	}
	if c.Label != "" {
		parts = append(parts, "label "+c.Label)
	}
	return fmt.Sprintf("#%d [%s] %s — %s", c.ID, c.Kind, c.Title, strings.Join(parts, " · "))
}

func (t *tools) getCard(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var c Card
	if err := t.c.do(ctx, "GET", fmt.Sprintf("/api/v1/cards/%d", req.GetInt("card_id", 0)), nil, &c); err != nil {
		return result("", err)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s\nCreated by %s. %s\n", cardLine(c, true), c.CreatedBy, c.URL)
	if c.Session.ID != "" {
		fmt.Fprintf(&b, "Latest session: %s (%s)", c.Session.ID, c.Session.Cwd)
		if c.Session.Resume != "" {
			fmt.Fprintf(&b, " — resume: %s", c.Session.Resume)
		}
		b.WriteString("\n")
	}
	if c.Description != "" {
		fmt.Fprintf(&b, "\n## Description\n%s\n", c.Description)
	}
	if len(c.Attachments) > 0 {
		b.WriteString("\n## Attachments\n")
		for _, a := range c.Attachments {
			fmt.Fprintf(&b, "- %s (%s) %s\n", a.Name, a.Mime, a.URL)
		}
	}
	if len(c.Comments) > 0 {
		b.WriteString("\n## Comments\n")
		for _, co := range c.Comments {
			who := co.User
			if co.UserKind == "agent" {
				who += " (AI)"
			}
			fmt.Fprintf(&b, "### %s, %s\n%s\n", who, co.CreatedAt, co.Body)
		}
	}
	return result(b.String(), nil)
}

func (t *tools) createCard(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	body := map[string]any{}
	copyArgs(req, body, "title", "description", "kind", "column", "lane", "assignee", "due", "repeat_days", "label", "board_id")
	t.stampArgs(req, body)
	var out struct {
		ID  int    `json:"id"`
		URL string `json:"url"`
	}
	err := t.c.do(ctx, "POST", "/api/v1/cards", body, &out)
	return result(fmt.Sprintf("Created card #%d: %s", out.ID, out.URL), err)
}

func (t *tools) updateCard(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	body := map[string]any{}
	copyArgs(req, body, "title", "description", "kind", "column", "lane", "assignee", "due", "repeat_days", "label")
	if len(body) == 0 {
		return mcp.NewToolResultError("nothing to change: pass at least one field"), nil
	}
	var c Card
	err := t.c.do(ctx, "PATCH", fmt.Sprintf("/api/v1/cards/%d", req.GetInt("card_id", 0)), body, &c)
	return result("Updated: "+cardLine(c, true), err)
}

func (t *tools) moveCard(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	body := map[string]any{}
	copyArgs(req, body, "column", "lane")
	var c Card
	err := t.c.do(ctx, "PATCH", fmt.Sprintf("/api/v1/cards/%d", req.GetInt("card_id", 0)), body, &c)
	return result("Moved: "+cardLine(c, true), err)
}

func (t *tools) addComment(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id := req.GetInt("card_id", 0)
	body := map[string]any{"body": req.GetString("body", "")}
	t.stampArgs(req, body)
	var out struct {
		ID int `json:"id"`
	}
	err := t.c.do(ctx, "POST", fmt.Sprintf("/api/v1/cards/%d/comments", id), body, &out)
	return result(fmt.Sprintf("Added comment #%d on card #%d", out.ID, id), err)
}

func (t *tools) listLabels(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var xs []named
	err := t.c.do(ctx, "GET", "/api/v1/labels", nil, &xs)
	var b strings.Builder
	for _, x := range xs {
		fmt.Fprintf(&b, "#%d %s (%s)\n", x.ID, x.Name, x.Color)
	}
	return result(b.String(), err)
}

func (t *tools) listUsers(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var xs []named
	err := t.c.do(ctx, "GET", "/api/v1/users", nil, &xs)
	var b strings.Builder
	for _, x := range xs {
		fmt.Fprintf(&b, "#%d %s (%s)\n", x.ID, x.Name, x.Kind)
	}
	return result(b.String(), err)
}
