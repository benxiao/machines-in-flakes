package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ── Constants ─────────────────────────────────────────────────────────────────

// appVersion is set by the flake (-X main.appVersion=...).
var appVersion = "dev"

const defaultListen = ":10092"
const defaultDSN = "host=/run/postgresql dbname=kanban user=kanban sslmode=disable"

// ── Data types ────────────────────────────────────────────────────────────────

type User struct {
	ID   int
	Name string
	Kind string // "human" | "agent"
}

type Label struct {
	ID    int
	Name  string
	Color string
}

type Board struct {
	ID        int
	Name      string
	CardCount int
}

type Column struct {
	ID       int
	BoardID  int
	Name     string
	Position int
	Cards    []Card
}

type Card struct {
	ID            int
	ColumnID      int
	Title         string
	Description   string
	DueDate       *time.Time
	DueDateStr    string
	Position      int
	Overdue       bool
	CreatedByID   *int
	CreatedByName string
	CreatedByKind string
	LabelID       *int
	LabelName     string
	LabelColor    string
	AssigneeID    *int
	AssigneeName  string
	AssigneeKind  string
	Kind          string // bug | feature | task
	LaneID        *int
	LaneName      string
	RepeatDays    *int
	SessionID     string
	SessionCwd    string
	SessionURL    string
	CreatedAt     time.Time
	Old           bool       // an older card in a Done cell, hidden until "Show older"
	Column        string     // the column's name
	FinishedAt    *time.Time // when it moved into Done or Cancelled
}

// ── Page data structs ─────────────────────────────────────────────────────────

type BoardListPage struct{ Boards []Board }

type BoardViewPage struct {
	Board    Board
	Columns  []Column
	Lanes    []LaneRow
	Archived int // finished cards older than archiveAfter, left off the board
}

type Attachment struct {
	ID           int
	CardID       int
	OriginalName string
	SizeBytes    int64
	MimeType     string
	CreatedAt    string
}

type Comment struct {
	ID         int
	CardID     int
	UserName   string
	UserKind   string
	Body       string
	CreatedAt  string
	Time       time.Time
	SessionID  string
	SessionCwd string
	SessionURL string
}

type CardViewPage struct {
	Card        Card
	BoardID     int
	BoardName   string
	ColumnName  string
	Comments    []Comment
	Users       []User
	Labels      []Label
	Attachments []Attachment
	Lanes       []Lane
	Columns     []Column
	LatestStamp Stamp
}

type CardNewPage struct {
	Board   Board
	Columns []Column
	Lanes   []Lane
	Users   []User
	Labels  []Label
}

type CardEditPage struct {
	Card       Card
	BoardID    int
	BoardName  string
	ColumnName string
	Labels     []Label
	Users      []User
}

type UserListPage struct{ Users []User }
type LabelListPage struct{ Labels []Label }

// ── App ───────────────────────────────────────────────────────────────────────

type App struct {
	db           *pgxpool.Pool
	uploadDir    string
	defaultBoard string // board name for the API/MCP default; "" = the oldest board
}

func newApp(ctx context.Context, dsn, uploadDir string) (*App, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	return &App{db: pool, uploadDir: uploadDir}, nil
}

func (a *App) initSchema(ctx context.Context) error {
	if _, err := a.db.Exec(ctx, schema); err != nil {
		return err
	}
	if _, err := a.db.Exec(ctx, schemaShared); err != nil {
		return err
	}
	return a.seed(ctx)
}

func (a *App) registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", a.handleBoards)
	mux.HandleFunc("POST /boards", a.handleBoardCreate)
	mux.HandleFunc("/boards/{id}", a.handleBoardView)
	mux.HandleFunc("GET /boards/{id}/archive", a.handleArchive)
	mux.HandleFunc("POST /boards/{id}/delete", a.handleBoardDelete)
	mux.HandleFunc("POST /boards/{id}/rename", a.handleBoardRename)
	mux.HandleFunc("POST /boards/{id}/columns", a.handleColumnCreate)
	mux.HandleFunc("POST /columns/{id}/delete", a.handleColumnDelete)
	mux.HandleFunc("POST /columns/{id}/rename", a.handleColumnRename)
	mux.HandleFunc("POST /columns/{id}/cards", a.handleCardCreate)
	mux.HandleFunc("/boards/{id}/cards/new", a.handleCardNew)
	mux.HandleFunc("GET /cards/{id}", a.handleCardView)
	mux.HandleFunc("/cards/{id}/edit", a.handleCardEdit)
	mux.HandleFunc("POST /cards/{id}/delete", a.handleCardDelete)
	mux.HandleFunc("POST /cards/{id}/comments", a.handleCommentCreate)
	mux.HandleFunc("POST /api/cards/{id}/update", a.handleCardFieldUpdate)
	mux.HandleFunc("POST /cards/{id}/attachments", a.handleAttachmentUpload)
	mux.HandleFunc("GET /attachments/{id}", a.handleAttachmentServe)
	mux.HandleFunc("POST /attachments/{id}/delete", a.handleAttachmentDelete)
	mux.HandleFunc("POST /comments/{id}/delete", a.handleCommentDelete)
	mux.HandleFunc("POST /api/move", a.handleMove)
	mux.HandleFunc("POST /boards/{id}/lanes", a.handleLaneCreate)
	mux.HandleFunc("POST /lanes/{id}/rename", a.handleLaneRename)
	mux.HandleFunc("POST /lanes/{id}/delete", a.handleLaneDelete)
	mux.HandleFunc("POST /lanes/{id}/move", a.handleLaneMove)
	mux.HandleFunc("GET /static/fonts/{name}", handleFont)
	mux.HandleFunc("GET /api/v1/boards", a.apiBoards)
	mux.HandleFunc("GET /api/v1/boards/{id}", a.apiBoard)
	mux.HandleFunc("GET /api/v1/cards/{id}", a.apiGetCard)
	mux.HandleFunc("POST /api/v1/cards", a.apiCreateCard)
	mux.HandleFunc("PATCH /api/v1/cards/{id}", a.apiPatchCard)
	mux.HandleFunc("POST /api/v1/cards/{id}/comments", a.apiAddComment)
	mux.HandleFunc("POST /api/v1/cards/{id}/attachments", a.apiUploadAttachment)
	mux.HandleFunc("GET /api/v1/summary", a.apiSummary)
	mux.HandleFunc("GET /api/v1/labels", a.apiLabels)
	mux.HandleFunc("GET /api/v1/users", a.apiUsers)
	mux.HandleFunc("/labels", a.handleLabels)
	mux.HandleFunc("POST /labels", a.handleLabelCreate)
	mux.HandleFunc("POST /labels/{id}/delete", a.handleLabelDelete)
	mux.HandleFunc("/users", a.handleUsers)
	mux.HandleFunc("POST /users", a.handleUserCreate)
	mux.HandleFunc("POST /users/{id}/delete", a.handleUserDelete)
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func parseID(r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	return id, err == nil && id > 0
}

func httpErr(w http.ResponseWriter, err error) {
	log.Println(err)
	http.Error(w, "internal error", 500)
}

// storeErr maps store errors to HTTP statuses.
func storeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errNotFound):
		http.Error(w, err.Error(), 404)
	case errors.Is(err, errBadField), errors.Is(err, errBadValue):
		http.Error(w, err.Error(), 400)
	default:
		httpErr(w, err)
	}
}

func seeOther(w http.ResponseWriter, r *http.Request, url string) {
	http.Redirect(w, r, url, http.StatusSeeOther)
}

// enrichCard fills the display fields; role is the card's column role (a
// finished card is never overdue).
func enrichCard(c *Card, role string) {
	if c.DueDate != nil {
		c.DueDateStr = c.DueDate.Format("2006-01-02")
		// due dates come back as midnight UTC; compare with today's local date
		y, m, d := time.Now().Date()
		today := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
		c.Overdue = !finished(role) && c.DueDate.Before(today)
	}
}

// ── Handlers ──────────────────────────────────────────────────────────────────

func (a *App) handleBoards(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	rows, err := a.db.Query(r.Context(), `
		SELECT b.id, b.name, COUNT(c.id)
		FROM boards b
		LEFT JOIN columns col ON col.board_id = b.id
		LEFT JOIN cards c ON c.column_id = col.id
		GROUP BY b.id, b.name
		ORDER BY b.created_at`)
	if err != nil {
		httpErr(w, err)
		return
	}
	defer rows.Close()
	var boards []Board
	for rows.Next() {
		var b Board
		if err := rows.Scan(&b.ID, &b.Name, &b.CardCount); err != nil {
			httpErr(w, err)
			return
		}
		boards = append(boards, b)
	}
	render(w, "board-list", BoardListPage{Boards: boards})
}

func (a *App) handleBoardCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		httpErr(w, err)
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		seeOther(w, r, "/")
		return
	}
	id, err := a.createBoard(r.Context(), name)
	if err != nil {
		httpErr(w, err)
		return
	}
	seeOther(w, r, fmt.Sprintf("/boards/%d", id))
}

func (a *App) handleBoardDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(r.Context(), `DELETE FROM boards WHERE id=$1`, id)
	seeOther(w, r, "/")
}

func (a *App) handleBoardRename(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		httpErr(w, err)
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	if name != "" {
		a.db.Exec(r.Context(), `UPDATE boards SET name=$1 WHERE id=$2`, name, id)
	}
	w.WriteHeader(200)
}

func (a *App) handleBoardView(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	page, err := a.boardData(r.Context(), id)
	if errors.Is(err, errNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	render(w, "board-view", page)
}

func (a *App) handleColumnCreate(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		httpErr(w, err)
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		name = "New Column"
	}
	ctx := r.Context()
	var maxPos int
	a.db.QueryRow(ctx, `SELECT COALESCE(MAX(position),0) FROM columns WHERE board_id=$1`, id).Scan(&maxPos)
	a.db.Exec(ctx, `INSERT INTO columns (board_id, name, position) VALUES ($1,$2,$3)`, id, name, maxPos+1000)
	seeOther(w, r, fmt.Sprintf("/boards/%d", id))
}

func (a *App) handleColumnDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	var boardID int
	a.db.QueryRow(ctx, `SELECT board_id FROM columns WHERE id=$1`, id).Scan(&boardID)
	a.db.Exec(ctx, `DELETE FROM columns WHERE id=$1`, id)
	seeOther(w, r, fmt.Sprintf("/boards/%d", boardID))
}

func (a *App) handleColumnRename(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		httpErr(w, err)
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	if name != "" {
		a.db.Exec(r.Context(), `UPDATE columns SET name=$1 WHERE id=$2`, name, id)
	}
	w.WriteHeader(200)
}

func (a *App) handleCardCreate(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r) // column id
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		httpErr(w, err)
		return
	}
	ctx := r.Context()
	var boardID int
	if err := a.db.QueryRow(ctx, `SELECT board_id FROM columns WHERE id=$1`, id).Scan(&boardID); err != nil {
		http.NotFound(w, r)
		return
	}
	laneID, _ := optInt(r.FormValue("lane_id"))
	if laneID != nil && *laneID == 0 {
		laneID = nil
	}
	human, err := a.humanUserID(ctx)
	if err != nil {
		httpErr(w, err)
		return
	}
	_, err = a.createCard(ctx, NewCard{ColumnID: id, LaneID: laneID, Title: r.FormValue("title"),
		AssigneeID: human, CreatedByID: human})
	if err != nil && !errors.Is(err, errBadValue) {
		httpErr(w, err)
		return
	}
	seeOther(w, r, fmt.Sprintf("/boards/%d", boardID))
}

func (a *App) handleCardEdit(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()

	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		for _, f := range []string{"title", "description", "due_date", "label_id"} {
			if err := a.updateCardField(ctx, id, f, r.FormValue(f)); err != nil && !errors.Is(err, errBadValue) {
				storeErr(w, err)
				return
			}
		}
		seeOther(w, r, fmt.Sprintf("/cards/%d", id))
		return
	}

	var c Card
	err := a.db.QueryRow(ctx,
		`SELECT c.id, c.column_id, c.title, c.description, c.due_date,
		        c.position, c.created_by, COALESCE(u.name,''), COALESCE(u.kind,''),
		        c.label_id, COALESCE(l.name,''), COALESCE(l.color,'')
		 FROM cards c
		 LEFT JOIN users  u ON u.id = c.created_by
		 LEFT JOIN labels l ON l.id = c.label_id
		 WHERE c.id=$1`, id).
		Scan(&c.ID, &c.ColumnID, &c.Title, &c.Description, &c.DueDate,
			&c.Position, &c.CreatedByID, &c.CreatedByName, &c.CreatedByKind,
			&c.LabelID, &c.LabelName, &c.LabelColor)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	var boardID int
	var boardName, colName string
	a.db.QueryRow(ctx,
		`SELECT b.id, b.name, col.name FROM columns col JOIN boards b ON b.id=col.board_id WHERE col.id=$1`,
		c.ColumnID).Scan(&boardID, &boardName, &colName)
	enrichCard(&c, columnRole(colName))

	users, _ := a.listUsers(ctx)
	labels, _ := a.listLabels(ctx)
	render(w, "card-edit", CardEditPage{
		Card: c, BoardID: boardID, BoardName: boardName,
		ColumnName: colName, Labels: labels, Users: users,
	})
}

func (a *App) handleCardDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	var colID int
	a.db.QueryRow(ctx, `SELECT column_id FROM cards WHERE id=$1`, id).Scan(&colID)
	var boardID int
	a.db.QueryRow(ctx, `SELECT board_id FROM columns WHERE id=$1`, colID).Scan(&boardID)
	a.db.Exec(ctx, `DELETE FROM cards WHERE id=$1`, id)
	seeOther(w, r, fmt.Sprintf("/boards/%d", boardID))
}

func (a *App) handleMove(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CardID   int  `json:"card_id"`
		ColumnID int  `json:"column_id"`
		LaneID   *int `json:"lane_id"` // absent = keep the card's lane; 0 = no lane
		BeforeID int  `json:"before_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	ctx := r.Context()
	lane := req.LaneID
	if lane == nil {
		if err := a.db.QueryRow(ctx, `SELECT lane_id FROM cards WHERE id=$1`, req.CardID).Scan(&lane); err != nil {
			http.NotFound(w, r)
			return
		}
	} else if *lane == 0 {
		lane = nil
	}
	if err := a.moveCard(ctx, req.CardID, req.ColumnID, lane, req.BeforeID); err != nil {
		storeErr(w, err)
		return
	}
	w.WriteHeader(200)
}

// ── Card creation ─────────────────────────────────────────────────────────────

func (a *App) handleCardNew(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r) // board id
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()

	var board Board
	err := a.db.QueryRow(ctx, `SELECT id, name FROM boards WHERE id=$1`, id).Scan(&board.ID, &board.Name)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}

	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		colID, _ := strconv.Atoi(r.FormValue("column_id"))
		human, err := a.humanUserID(ctx)
		if err != nil {
			httpErr(w, err)
			return
		}
		nc := NewCard{ColumnID: colID, Title: r.FormValue("title"), Description: r.FormValue("description"),
			Kind: r.FormValue("kind"), AssigneeID: human, CreatedByID: human}
		if v, err := optInt(r.FormValue("assignee_id")); err == nil && v != nil {
			nc.AssigneeID = v
		}
		if v, err := optInt(r.FormValue("lane_id")); err == nil && v != nil && *v != 0 {
			nc.LaneID = v
		}
		nc.LabelID, _ = optInt(r.FormValue("label_id"))
		if v, err := optInt(r.FormValue("repeat_days")); err == nil && v != nil && *v > 0 {
			nc.RepeatDays = v
		}
		if t, err := time.Parse("2006-01-02", r.FormValue("due_date")); err == nil {
			nc.Due = &t
		}
		if _, err := a.createCard(ctx, nc); err != nil {
			if errors.Is(err, errBadValue) {
				seeOther(w, r, fmt.Sprintf("/boards/%d/cards/new", id))
				return
			}
			httpErr(w, err)
			return
		}
		seeOther(w, r, fmt.Sprintf("/boards/%d", id))
		return
	}

	colRows, err := a.db.Query(ctx,
		`SELECT id, name FROM columns WHERE board_id=$1 ORDER BY position`, id)
	if err != nil {
		httpErr(w, err)
		return
	}
	defer colRows.Close()
	var columns []Column
	for colRows.Next() {
		var col Column
		colRows.Scan(&col.ID, &col.Name)
		columns = append(columns, col)
	}
	colRows.Close()

	users, _ := a.listUsers(ctx)
	labels, _ := a.listLabels(ctx)
	lanes, _ := a.boardLanes(ctx, id)
	render(w, "card-new", CardNewPage{Board: board, Columns: columns, Lanes: lanes, Users: users, Labels: labels})
}

// ── Card view & comments ──────────────────────────────────────────────────────

func (a *App) handleCardView(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	page, err := a.cardData(r.Context(), id)
	if errors.Is(err, errNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	render(w, "card-view", page)
}

func (a *App) handleCardFieldUpdate(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	var req struct {
		Field string `json:"field"`
		Value string `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if err := a.updateCardField(r.Context(), id, req.Field, req.Value); err != nil {
		storeErr(w, err)
		return
	}
	w.WriteHeader(200)
}

func (a *App) handleCommentDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	var cardID int
	a.db.QueryRow(ctx, `SELECT card_id FROM comments WHERE id=$1`, id).Scan(&cardID)
	a.db.Exec(ctx, `DELETE FROM comments WHERE id=$1`, id)
	seeOther(w, r, fmt.Sprintf("/cards/%d#comments", cardID))
}

func (a *App) handleCommentCreate(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r) // card id
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		httpErr(w, err)
		return
	}
	ctx := r.Context()
	human, err := a.humanUserID(ctx)
	if err != nil {
		httpErr(w, err)
		return
	}
	if _, err := a.addComment(ctx, id, human, r.FormValue("body"), Stamp{}); err != nil && !errors.Is(err, errBadValue) {
		storeErr(w, err)
		return
	}
	seeOther(w, r, fmt.Sprintf("/cards/%d#comments", id))
}

// ── Attachment handlers ───────────────────────────────────────────────────────

// saveUpload stores the "file" field of a multipart request as an attachment.
func (a *App) saveUpload(r *http.Request, cardID int) (Attachment, error) {
	var at Attachment
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		return at, fmt.Errorf("%w: %v", errBadValue, err)
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		return at, fmt.Errorf("%w: no file", errBadValue)
	}
	defer file.Close()
	var exists bool
	if err := a.db.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM cards WHERE id=$1)`, cardID).Scan(&exists); err != nil {
		return at, err
	}
	if !exists {
		return at, errNotFound
	}
	stored := fmt.Sprintf("%d%s", time.Now().UnixNano(), filepath.Ext(header.Filename))
	dst := filepath.Join(a.uploadDir, stored)
	out, err := os.Create(dst)
	if err != nil {
		return at, err
	}
	n, err := io.Copy(out, file)
	out.Close()
	if err != nil {
		os.Remove(dst)
		return at, err
	}
	at = Attachment{CardID: cardID, OriginalName: header.Filename, SizeBytes: n, MimeType: header.Header.Get("Content-Type")}
	if at.MimeType == "" {
		at.MimeType = "application/octet-stream"
	}
	err = a.db.QueryRow(r.Context(),
		`INSERT INTO card_attachments (card_id, filename, original_name, size_bytes, mime_type)
		 VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		cardID, stored, at.OriginalName, n, at.MimeType).Scan(&at.ID)
	if err != nil {
		os.Remove(dst)
	}
	return at, err
}

func (a *App) handleAttachmentUpload(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	at, err := a.saveUpload(r, id)
	if strings.Contains(r.Header.Get("Accept"), "application/json") { // the editor's paste/drop upload
		if err != nil {
			apiError(w, err)
			return
		}
		writeJSON(w, 200, map[string]any{"id": at.ID, "url": fmt.Sprintf("/attachments/%d", at.ID), "markdown": attachmentMarkdown(at)})
		return
	}
	if err != nil && !errors.Is(err, errBadValue) {
		storeErr(w, err)
		return
	}
	seeOther(w, r, fmt.Sprintf("/cards/%d#attachments", id))
}

func (a *App) handleAttachmentServe(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	var stored, originalName, mimeType string
	err := a.db.QueryRow(r.Context(),
		`SELECT filename, original_name, mime_type FROM card_attachments WHERE id=$1`, id).
		Scan(&stored, &originalName, &mimeType)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	disposition := "attachment"
	if inlineImageMIME(mimeType) {
		w.Header().Set("Content-Type", mimeType)
		disposition = "inline"
	} else {
		w.Header().Set("Content-Type", "application/octet-stream")
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", disposition+`; filename="`+strings.NewReplacer(`"`, "", "\r", "", "\n", "").Replace(originalName)+`"`)
	http.ServeFile(w, r, filepath.Join(a.uploadDir, stored))
}

func (a *App) handleAttachmentDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	var cardID int
	var stored string
	err := a.db.QueryRow(ctx,
		`SELECT card_id, filename FROM card_attachments WHERE id=$1`, id).
		Scan(&cardID, &stored)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(ctx, `DELETE FROM card_attachments WHERE id=$1`, id)
	os.Remove(filepath.Join(a.uploadDir, stored))
	seeOther(w, r, fmt.Sprintf("/cards/%d#attachments", cardID))
}

// ── Label handlers ────────────────────────────────────────────────────────────

func (a *App) listLabels(ctx context.Context) ([]Label, error) {
	rows, err := a.db.Query(ctx, `SELECT id, name, color FROM labels ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var labels []Label
	for rows.Next() {
		var l Label
		rows.Scan(&l.ID, &l.Name, &l.Color)
		labels = append(labels, l)
	}
	return labels, nil
}

func (a *App) handleLabels(w http.ResponseWriter, r *http.Request) {
	labels, err := a.listLabels(r.Context())
	if err != nil {
		httpErr(w, err)
		return
	}
	render(w, "label-list", LabelListPage{Labels: labels})
}

func (a *App) handleLabelCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		httpErr(w, err)
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	color := r.FormValue("color")
	if name == "" {
		seeOther(w, r, "/labels")
		return
	}
	if color == "" {
		color = "#6e7681"
	}
	a.db.Exec(r.Context(), `INSERT INTO labels (name, color) VALUES ($1, $2)`, name, color)
	seeOther(w, r, "/labels")
}

func (a *App) handleLabelDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(r.Context(), `DELETE FROM labels WHERE id=$1`, id)
	seeOther(w, r, "/labels")
}

// ── User handlers ─────────────────────────────────────────────────────────────

func (a *App) listUsers(ctx context.Context) ([]User, error) {
	rows, err := a.db.Query(ctx, `SELECT id, name, kind FROM users ORDER BY kind, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []User
	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.Name, &u.Kind)
		users = append(users, u)
	}
	return users, nil
}

func (a *App) handleUsers(w http.ResponseWriter, r *http.Request) {
	users, err := a.listUsers(r.Context())
	if err != nil {
		httpErr(w, err)
		return
	}
	render(w, "user-list", UserListPage{Users: users})
}

func (a *App) handleUserCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		httpErr(w, err)
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	kind := r.FormValue("kind")
	if name == "" {
		seeOther(w, r, "/users")
		return
	}
	if kind != "human" && kind != "agent" {
		kind = "human"
	}
	a.db.Exec(r.Context(), `INSERT INTO users (name, kind) VALUES ($1, $2)`, name, kind)
	seeOther(w, r, "/users")
}

func (a *App) handleUserDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(r.Context(), `DELETE FROM users WHERE id=$1`, id)
	seeOther(w, r, "/users")
}

// ── Templates ─────────────────────────────────────────────────────────────────

// ── Main ──────────────────────────────────────────────────────────────────────

func main() {
	listen := os.Getenv("KANBAN_LISTEN")
	if listen == "" {
		listen = defaultListen
	}
	dsn := os.Getenv("KANBAN_DB_DSN")
	if dsn == "" {
		dsn = defaultDSN
	}
	uploadDir := os.Getenv("KANBAN_UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "/var/lib/kanban/uploads"
	}
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Fatal("upload dir:", err)
	}

	ctx := context.Background()
	app, err := newApp(ctx, dsn, uploadDir)
	if err != nil {
		log.Fatal("db connect:", err)
	}
	if err := app.initSchema(ctx); err != nil {
		log.Fatal("schema:", err)
	}

	app.defaultBoard = os.Getenv("KANBAN_DEFAULT_BOARD")
	initTemplates()

	mux := http.NewServeMux()
	app.registerRoutes(mux)

	log.Printf("Kanban on http://0.0.0.0%s", listen)
	if err := http.ListenAndServe(listen, mux); err != nil {
		log.Fatal(err)
	}
}
