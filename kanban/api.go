package main

// JSON API for Claude (through kanban-mcp). Everything it does is attributed to
// the agent user "Claude" and may carry a session stamp.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type apiSession struct {
	ID     string `json:"id"`
	Cwd    string `json:"cwd"`
	URL    string `json:"url"`
	Resume string `json:"resume"`
}

type apiComment struct {
	ID        int        `json:"id"`
	User      string     `json:"user"`
	UserKind  string     `json:"user_kind"`
	Body      string     `json:"body"`
	CreatedAt string     `json:"created_at"`
	Session   apiSession `json:"session"`
}

type apiAttachment struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
	Mime string `json:"mime"`
}

type apiCard struct {
	ID          int             `json:"id"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Kind        string          `json:"kind"`
	Column      string          `json:"column"`
	Lane        string          `json:"lane"`
	Assignee    string          `json:"assignee"`
	CreatedBy   string          `json:"created_by"`
	Due         *string         `json:"due"`
	Overdue     bool            `json:"overdue"`
	RepeatDays  *int            `json:"repeat_days"`
	Label       string          `json:"label"`
	URL         string          `json:"url"`
	Session     apiSession      `json:"session"`
	Comments    []apiComment    `json:"comments,omitempty"`
	Attachments []apiAttachment `json:"attachments,omitempty"`
}

func stampJSON(s Stamp) apiSession {
	return apiSession{ID: s.SessionID, Cwd: s.Cwd, URL: s.URL, Resume: resumeCommand(s.Cwd, s.SessionID)}
}

// baseURL is how the caller reached us, for links it can hand to the user.
func baseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

func toAPICard(r *http.Request, c Card, column string) apiCard {
	out := apiCard{ID: c.ID, Title: c.Title, Description: c.Description, Kind: c.Kind, Column: column,
		Lane: c.LaneName, Assignee: c.AssigneeName, CreatedBy: c.CreatedByName, Overdue: c.Overdue,
		RepeatDays: c.RepeatDays, Label: c.LabelName, URL: fmt.Sprintf("%s/cards/%d", baseURL(r), c.ID),
		Session: stampJSON(Stamp{c.SessionID, c.SessionCwd, c.SessionURL})}
	if c.DueDateStr != "" {
		d := c.DueDateStr
		out.Due = &d
	}
	return out
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func apiError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errNotFound):
		writeJSON(w, 404, map[string]string{"error": err.Error()})
	case errors.Is(err, errBadField), errors.Is(err, errBadValue):
		writeJSON(w, 400, map[string]string{"error": err.Error()})
	default:
		httpErr(w, err)
	}
}

// ref is a JSON value that names something by name or id: "FPV", 3 or "3".
type ref string

func (r *ref) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*r = ""
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		*r = ref(strings.TrimSpace(s))
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return fmt.Errorf("%w: want a name or an id", errBadValue)
	}
	*r = ref(n.String())
	return nil
}

type named struct {
	ID   int
	Name string
}

// resolve finds a name (case-insensitive) or id among choices; the error lists them.
func resolve(what string, v ref, choices []named) (int, error) {
	for _, c := range choices {
		if strings.EqualFold(c.Name, string(v)) || strconv.Itoa(c.ID) == string(v) {
			return c.ID, nil
		}
	}
	names := make([]string, len(choices))
	for i, c := range choices {
		names[i] = c.Name
	}
	return 0, fmt.Errorf("%w: unknown %s %q; choose one of: %s", errBadValue, what, v, strings.Join(names, ", "))
}

func (a *App) namedRows(ctx context.Context, sql string, args ...any) ([]named, error) {
	rows, err := a.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (named, error) {
		var n named
		err := r.Scan(&n.ID, &n.Name)
		return n, err
	})
}

func (a *App) boardColumns(ctx context.Context, board int) ([]named, error) {
	return a.namedRows(ctx, `SELECT id, name FROM columns WHERE board_id=$1 ORDER BY position, id`, board)
}

func (a *App) boardLaneNames(ctx context.Context, board int) ([]named, error) {
	return a.namedRows(ctx, `SELECT id, name FROM lanes WHERE board_id=$1 ORDER BY position, id`, board)
}

// resolveUser: "me"/"user" = the single human, "claude" = the agent, else a user name or id.
func (a *App) resolveUser(ctx context.Context, v ref) (*int, error) {
	switch strings.ToLower(string(v)) {
	case "":
		return nil, nil
	case "me", "user":
		h, err := a.humanUserID(ctx)
		if err == nil && h == nil {
			err = fmt.Errorf("%w: there is not exactly one human user", errBadValue)
		}
		return h, err
	case "claude":
		id, err := a.agentUserID(ctx)
		return &id, err
	}
	users, err := a.namedRows(ctx, `SELECT id, name FROM users ORDER BY id`)
	if err != nil {
		return nil, err
	}
	id, err := resolve("user", v, users)
	return &id, err
}

func (a *App) resolveLabel(ctx context.Context, v ref) (*int, error) {
	if v == "" {
		return nil, nil
	}
	labels, err := a.namedRows(ctx, `SELECT id, name FROM labels ORDER BY name`)
	if err != nil {
		return nil, err
	}
	id, err := resolve("label", v, labels)
	return &id, err
}

func parseDue(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil, fmt.Errorf("%w: due must be YYYY-MM-DD", errBadValue)
	}
	return &t, nil
}

func (a *App) apiBoardID(ctx context.Context, v string) (int, error) {
	if v == "" || v == "default" {
		id, err := a.defaultBoardID(ctx)
		if errors.Is(err, errNoBoard) {
			return 0, errNotFound
		}
		return id, err
	}
	id, err := strconv.Atoi(v)
	if err != nil {
		return 0, errNotFound
	}
	return id, nil
}

// apiCardByID loads one card as JSON, with comments and attachments.
func (a *App) apiCardByID(r *http.Request, id int) (apiCard, error) {
	page, err := a.cardData(r.Context(), id)
	if err != nil {
		return apiCard{}, err
	}
	out := toAPICard(r, page.Card, page.ColumnName)
	out.Session = stampJSON(page.LatestStamp)
	out.Comments = []apiComment{}
	for _, co := range page.Comments {
		out.Comments = append(out.Comments, apiComment{ID: co.ID, User: co.UserName, UserKind: co.UserKind,
			Body: co.Body, CreatedAt: co.Time.Format(time.RFC3339),
			Session: stampJSON(Stamp{co.SessionID, co.SessionCwd, co.SessionURL})})
	}
	out.Attachments = []apiAttachment{}
	for _, at := range page.Attachments {
		out.Attachments = append(out.Attachments, apiAttachment{ID: at.ID, Name: at.OriginalName,
			URL: fmt.Sprintf("%s/attachments/%d", baseURL(r), at.ID), Mime: at.MimeType})
	}
	return out, nil
}

// ── Handlers ──────────────────────────────────────────────────────────────────

func (a *App) apiBoards(w http.ResponseWriter, r *http.Request) {
	boards, err := a.namedRows(r.Context(), `SELECT id, name FROM boards ORDER BY created_at, id`)
	if err != nil {
		apiError(w, err)
		return
	}
	out := []map[string]any{}
	for _, b := range boards {
		out = append(out, map[string]any{"id": b.ID, "name": b.Name})
	}
	writeJSON(w, 200, out)
}

func (a *App) apiBoard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := a.apiBoardID(ctx, r.PathValue("id"))
	if err != nil {
		apiError(w, err)
		return
	}
	page, err := a.boardData(ctx, id)
	if err != nil {
		apiError(w, err)
		return
	}
	cols, lanes := []map[string]any{}, []map[string]any{}
	cards := []apiCard{}
	for _, c := range page.Columns {
		cols = append(cols, map[string]any{"id": c.ID, "name": c.Name})
		for _, card := range c.Cards {
			cards = append(cards, toAPICard(r, card, c.Name))
		}
	}
	for _, row := range page.Lanes {
		if row.Lane.ID != 0 {
			lanes = append(lanes, map[string]any{"id": row.Lane.ID, "name": row.Lane.Name})
		}
	}
	writeJSON(w, 200, map[string]any{"board": map[string]any{"id": page.Board.ID, "name": page.Board.Name},
		"columns": cols, "lanes": lanes, "cards": cards})
}

func (a *App) apiGetCard(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		apiError(w, errNotFound)
		return
	}
	out, err := a.apiCardByID(r, id)
	if err != nil {
		apiError(w, err)
		return
	}
	writeJSON(w, 200, out)
}

type apiNewCard struct {
	BoardID     ref    `json:"board_id"`
	Column      ref    `json:"column"`
	Lane        ref    `json:"lane"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Kind        string `json:"kind"`
	Assignee    ref    `json:"assignee"`
	Due         string `json:"due"`
	RepeatDays  *int   `json:"repeat_days"`
	Label       ref    `json:"label"`
	SessionID   string `json:"session_id"`
	Cwd         string `json:"cwd"`
	SessionURL  string `json:"session_url"`
}

func decode(r *http.Request, v any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%w: %v", errBadValue, err)
	}
	return nil
}

func (a *App) apiCreateCard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req apiNewCard
	if err := decode(r, &req); err != nil {
		apiError(w, err)
		return
	}
	board, err := a.apiBoardID(ctx, string(req.BoardID))
	if err != nil {
		apiError(w, err)
		return
	}
	cols, err := a.boardColumns(ctx, board)
	if err != nil {
		apiError(w, err)
		return
	}
	if len(cols) == 0 {
		apiError(w, fmt.Errorf("%w: the board has no columns", errBadValue))
		return
	}
	nc := NewCard{ColumnID: cols[0].ID, Title: req.Title, Description: req.Description, Kind: req.Kind,
		RepeatDays: req.RepeatDays, Stamp: Stamp{req.SessionID, req.Cwd, req.SessionURL}}
	if req.Column != "" {
		if nc.ColumnID, err = resolve("column", req.Column, cols); err != nil {
			apiError(w, err)
			return
		}
	}
	if req.Lane != "" {
		lanes, err := a.boardLaneNames(ctx, board)
		if err != nil {
			apiError(w, err)
			return
		}
		lane, err := resolve("lane", req.Lane, lanes)
		if err != nil {
			apiError(w, err)
			return
		}
		nc.LaneID = &lane
	}
	claude, err := a.agentUserID(ctx)
	if err != nil {
		apiError(w, err)
		return
	}
	nc.CreatedByID, nc.AssigneeID = &claude, &claude
	if req.Assignee != "" {
		if nc.AssigneeID, err = a.resolveUser(ctx, req.Assignee); err != nil {
			apiError(w, err)
			return
		}
	}
	if nc.LabelID, err = a.resolveLabel(ctx, req.Label); err != nil {
		apiError(w, err)
		return
	}
	if nc.Due, err = parseDue(req.Due); err != nil {
		apiError(w, err)
		return
	}
	id, err := a.createCard(ctx, nc)
	if err != nil {
		apiError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"id": id, "url": fmt.Sprintf("%s/cards/%d", baseURL(r), id)})
}

// apiPatchCard changes any of: title, description, kind, assignee, due, lane,
// label, repeat_days, column. null or "" clears the clearable ones.
func (a *App) apiPatchCard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := parseID(r)
	if !ok {
		apiError(w, errNotFound)
		return
	}
	var req map[string]json.RawMessage
	if err := decode(r, &req); err != nil {
		apiError(w, err)
		return
	}
	var colID, board int
	var laneID *int
	err := a.db.QueryRow(ctx, `SELECT c.column_id, c.lane_id, col.board_id FROM cards c JOIN columns col ON col.id=c.column_id WHERE c.id=$1`, id).
		Scan(&colID, &laneID, &board)
	if errors.Is(err, pgx.ErrNoRows) {
		apiError(w, errNotFound)
		return
	}
	if err != nil {
		apiError(w, err)
		return
	}
	// First check every field, so a bad one changes nothing; then apply.
	str := func(k string) (string, error) {
		var v *string
		if err := json.Unmarshal(req[k], &v); err != nil {
			return "", fmt.Errorf("%w: %s must be a string", errBadValue, k)
		}
		if v == nil {
			return "", nil
		}
		return *v, nil
	}
	refOf := func(k string) (ref, error) {
		var v ref
		err := v.UnmarshalJSON(req[k])
		return v, err
	}
	idStr := func(p *int) string {
		if p == nil {
			return ""
		}
		return strconv.Itoa(*p)
	}
	type change struct{ field, value string }
	var changes []change
	var moveTo *int // new column
	laneSet, newLane := false, laneID
	for k := range req {
		var v string
		switch k {
		case "title", "description":
			if v, err = str(k); err == nil && k == "title" && strings.TrimSpace(v) == "" {
				err = fmt.Errorf("%w: title is empty", errBadValue)
			}
			changes = append(changes, change{k, v})
		case "kind":
			if v, err = str(k); err == nil && !validKinds[v] {
				err = fmt.Errorf("%w: kind must be bug, feature or task", errBadValue)
			}
			changes = append(changes, change{k, v})
		case "due":
			if v, err = str(k); err == nil {
				_, err = parseDue(v)
			}
			changes = append(changes, change{"due_date", v})
		case "repeat_days":
			var n *int
			if err = json.Unmarshal(req[k], &n); err != nil || (n != nil && *n < 0) {
				err = fmt.Errorf("%w: repeat_days must be a whole number, 0 to stop", errBadValue)
			} else if n != nil && *n > 0 {
				v = strconv.Itoa(*n)
			}
			changes = append(changes, change{k, v})
		case "assignee", "label":
			var rv ref
			var p *int
			if rv, err = refOf(k); err == nil {
				if k == "assignee" {
					p, err = a.resolveUser(ctx, rv)
				} else {
					p, err = a.resolveLabel(ctx, rv)
				}
			}
			changes = append(changes, change{k + "_id", idStr(p)})
		case "lane":
			var rv ref
			laneSet, newLane = true, nil
			if rv, err = refOf(k); err == nil && rv != "" {
				var lanes []named
				if lanes, err = a.boardLaneNames(ctx, board); err == nil {
					var l int
					l, err = resolve("lane", rv, lanes)
					newLane = &l
				}
			}
		case "column":
			var rv ref
			var cols []named
			if rv, err = refOf(k); err == nil {
				if cols, err = a.boardColumns(ctx, board); err == nil {
					var c int
					if c, err = resolve("column", rv, cols); err == nil && c != colID {
						moveTo = &c
					}
				}
			}
		default:
			err = fmt.Errorf("%w: %s (use title, description, kind, assignee, due, lane, label, repeat_days, column)", errBadField, k)
		}
		if err != nil {
			apiError(w, err)
			return
		}
	}
	for _, c := range changes {
		if err := a.updateCardField(ctx, id, c.field, c.value); err != nil {
			apiError(w, err)
			return
		}
	}
	// The move goes last, so a repeat copy made by moving into Done has the new text.
	if moveTo != nil {
		err = a.moveCard(ctx, id, *moveTo, newLane, 0)
	} else if laneSet {
		err = a.updateCardField(ctx, id, "lane_id", idStr(newLane))
	}
	if err != nil {
		apiError(w, err)
		return
	}
	out, err := a.apiCardByID(r, id)
	if err != nil {
		apiError(w, err)
		return
	}
	writeJSON(w, 200, out)
}

func (a *App) apiAddComment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := parseID(r)
	if !ok {
		apiError(w, errNotFound)
		return
	}
	var req struct {
		Body       string `json:"body"`
		SessionID  string `json:"session_id"`
		Cwd        string `json:"cwd"`
		SessionURL string `json:"session_url"`
	}
	if err := decode(r, &req); err != nil {
		apiError(w, err)
		return
	}
	claude, err := a.agentUserID(ctx)
	if err != nil {
		apiError(w, err)
		return
	}
	cid, err := a.addComment(ctx, id, &claude, req.Body, Stamp{req.SessionID, req.Cwd, req.SessionURL})
	if err != nil {
		apiError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"id": cid})
}

func (a *App) apiUploadAttachment(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		apiError(w, errNotFound)
		return
	}
	att, err := a.saveUpload(r, id)
	if err != nil {
		apiError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"id": att.ID, "url": fmt.Sprintf("%s/attachments/%d", baseURL(r), att.ID),
		"markdown": attachmentMarkdown(att)})
}

// attachmentMarkdown is how an attachment is put into a description or comment.
func attachmentMarkdown(at Attachment) string {
	name := strings.NewReplacer("[", "(", "]", ")").Replace(at.OriginalName)
	if strings.HasPrefix(at.MimeType, "image/") {
		return fmt.Sprintf("![%s](/attachments/%d)", name, at.ID)
	}
	return fmt.Sprintf("[%s](/attachments/%d)", name, at.ID)
}

// apiSummary is what Claude checks at the start of a session: its open cards,
// blocked cards the user has answered, and the user's overdue cards.
func (a *App) apiSummary(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claude, err := a.agentUserID(ctx)
	if err != nil {
		apiError(w, err)
		return
	}
	human, err := a.humanUserID(ctx)
	if err != nil {
		apiError(w, err)
		return
	}
	rows, err := a.db.Query(ctx, `
		SELECT c.id, col.name, c.assignee_id, c.created_at,
		       (SELECT MAX(co.created_at) FROM comments co JOIN users u ON u.id=co.user_id
		         WHERE co.card_id=c.id AND u.kind='human'),
		       (SELECT MAX(co.created_at) FROM comments co WHERE co.card_id=c.id AND co.user_id=$1)
		FROM cards c JOIN columns col ON col.id = c.column_id
		ORDER BY col.board_id, col.position, c.lane_id NULLS LAST, c.position, c.id`, claude)
	if err != nil {
		apiError(w, err)
		return
	}
	type row struct {
		id                    int
		column                string
		assignee              *int
		created               time.Time
		humanLast, claudeLast *time.Time
	}
	all, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		err := r.Scan(&x.id, &x.column, &x.assignee, &x.created, &x.humanLast, &x.claudeLast)
		return x, err
	})
	if err != nil {
		apiError(w, err)
		return
	}
	out := map[string][]apiCard{"claude_open": {}, "blocked_answered": {}, "user_overdue": {}}
	for _, x := range all {
		role := columnRole(x.column)
		var buckets []string
		if !finished(role) && x.assignee != nil && *x.assignee == claude {
			buckets = append(buckets, "claude_open")
		}
		if role == "blocked" && x.humanLast != nil {
			since := x.created
			if x.claudeLast != nil && x.claudeLast.After(since) {
				since = *x.claudeLast
			}
			if x.humanLast.After(since) {
				buckets = append(buckets, "blocked_answered")
			}
		}
		if len(buckets) == 0 && (finished(role) || human == nil || x.assignee == nil || *x.assignee != *human) {
			continue
		}
		c, err := scanCard(a.db.QueryRow(ctx, cardSelect+` WHERE c.id=$1`, x.id))
		if err != nil {
			apiError(w, err)
			return
		}
		if !finished(role) && human != nil && x.assignee != nil && *x.assignee == *human && c.Overdue {
			buckets = append(buckets, "user_overdue")
		}
		for _, b := range buckets {
			out[b] = append(out[b], toAPICard(r, c, x.column))
		}
	}
	writeJSON(w, 200, out)
}

func (a *App) apiLabels(w http.ResponseWriter, r *http.Request) {
	labels, err := a.listLabels(r.Context())
	if err != nil {
		apiError(w, err)
		return
	}
	out := []map[string]any{}
	for _, l := range labels {
		out = append(out, map[string]any{"id": l.ID, "name": l.Name, "color": l.Color})
	}
	writeJSON(w, 200, out)
}

func (a *App) apiUsers(w http.ResponseWriter, r *http.Request) {
	users, err := a.listUsers(r.Context())
	if err != nil {
		apiError(w, err)
		return
	}
	out := []map[string]any{}
	for _, u := range users {
		out = append(out, map[string]any{"id": u.ID, "name": u.Name, "kind": u.Kind})
	}
	writeJSON(w, 200, out)
}
