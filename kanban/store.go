package main

// The store: card, comment and board logic shared by the web pages and the
// JSON API, so both behave the same (defaults, ordering, stamps, recurrence).

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var (
	errBadField = errors.New("unknown field")
	errBadValue = errors.New("bad value")
	errNotFound = errors.New("not found")
)

// Stamp records which Claude Code session did something: its session id,
// working directory and claude.ai URL. Empty for the human.
type Stamp struct{ SessionID, Cwd, URL string }

// NewCard is everything a new card can carry. Only ColumnID and Title are needed.
type NewCard struct {
	ColumnID    int
	LaneID      *int
	Title       string
	Description string
	Kind        string
	AssigneeID  *int
	CreatedByID *int
	LabelID     *int
	Due         *time.Time
	RepeatDays  *int
	Stamp       Stamp
}

type Lane struct {
	ID       int
	Name     string
	Position int
}

// Cell is one column of one lane row on the board.
type Cell struct {
	ColumnID int
	Cards    []Card
	Older    int // Done cells: how many cards are hidden behind "Show older"
}

// doneShown is how many of the newest cards a Done cell shows.
const doneShown = 5

// archiveAfter is how long a card stays on the board after it is done or
// cancelled; then it is only on the board's archive page.
const archiveAfter = 7 * 24 * time.Hour

func archived(c Card, now time.Time) bool {
	return finished(columnRole(c.Column)) && c.FinishedAt != nil && c.FinishedAt.Before(now.Add(-archiveAfter))
}

// columnName reads a column's name inside q (a pool or a transaction).
func columnName(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, id int) (string, error) {
	var name string
	err := q.QueryRow(ctx, `SELECT name FROM columns WHERE id=$1`, id).Scan(&name)
	return name, err
}

// LaneRow is one swimlane: a cell per column, in column order.
type LaneRow struct {
	Lane  Lane
	Cells []Cell
}

var validKinds = map[string]bool{"bug": true, "feature": true, "task": true}

// cardSelect and scanCard read a card with its joined names.
const cardSelect = `
SELECT c.id, c.column_id, c.title, c.description, c.due_date, c.position,
       c.created_by, COALESCE(cu.name,''), COALESCE(cu.kind,''),
       c.label_id, COALESCE(l.name,''), COALESCE(l.color,''),
       c.assignee_id, COALESCE(au.name,''), COALESCE(au.kind,''),
       c.kind, c.lane_id, COALESCE(ln.name,''), c.repeat_days,
       c.session_id, c.session_cwd, c.session_url, c.created_at, COALESCE(col.name,''), c.finished_at
FROM cards c
LEFT JOIN columns col ON col.id = c.column_id
LEFT JOIN users  cu ON cu.id = c.created_by
LEFT JOIN users  au ON au.id = c.assignee_id
LEFT JOIN labels l  ON l.id  = c.label_id
LEFT JOIN lanes  ln ON ln.id = c.lane_id`

func scanCard(row pgx.Row) (Card, error) {
	var c Card
	var colName string
	err := row.Scan(&c.ID, &c.ColumnID, &c.Title, &c.Description, &c.DueDate, &c.Position,
		&c.CreatedByID, &c.CreatedByName, &c.CreatedByKind,
		&c.LabelID, &c.LabelName, &c.LabelColor,
		&c.AssigneeID, &c.AssigneeName, &c.AssigneeKind,
		&c.Kind, &c.LaneID, &c.LaneName, &c.RepeatDays,
		&c.SessionID, &c.SessionCwd, &c.SessionURL, &c.CreatedAt, &colName, &c.FinishedAt)
	if err == nil {
		c.Column = colName
		enrichCard(&c, columnRole(colName))
	}
	return c, err
}

// checkLane makes sure a lane (if any) is on the same board as the column.
func (a *App) checkLane(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, columnID int, laneID *int) error {
	var colBoard int
	if err := q.QueryRow(ctx, `SELECT board_id FROM columns WHERE id=$1`, columnID).Scan(&colBoard); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w: no column %d", errBadValue, columnID)
		}
		return err
	}
	if laneID == nil {
		return nil
	}
	var laneBoard int
	err := q.QueryRow(ctx, `SELECT board_id FROM lanes WHERE id=$1`, *laneID).Scan(&laneBoard)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && laneBoard != colBoard) {
		return fmt.Errorf("%w: lane %d is not on this board", errBadValue, *laneID)
	}
	return err
}

// createCard adds a card at the bottom of its column. Kind defaults to task.
func (a *App) createCard(ctx context.Context, nc NewCard) (int, error) {
	nc.Title = strings.TrimSpace(nc.Title)
	if nc.Title == "" {
		return 0, fmt.Errorf("%w: title is empty", errBadValue)
	}
	if nc.Kind == "" {
		nc.Kind = "task"
	}
	if !validKinds[nc.Kind] {
		return 0, fmt.Errorf("%w: kind must be bug, feature or task", errBadValue)
	}
	if nc.RepeatDays != nil && *nc.RepeatDays <= 0 {
		return 0, fmt.Errorf("%w: repeat_days must be positive", errBadValue)
	}
	if err := a.checkLane(ctx, a.db, nc.ColumnID, nc.LaneID); err != nil {
		return 0, err
	}
	var id int
	err := a.db.QueryRow(ctx, `
		INSERT INTO cards (column_id, lane_id, title, description, kind, assignee_id, created_by,
		                   label_id, due_date, repeat_days, session_id, session_cwd, session_url, position)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,
		        (SELECT COALESCE(MAX(position),0)+1000 FROM cards WHERE column_id=$1))
		RETURNING id`,
		nc.ColumnID, nc.LaneID, nc.Title, nc.Description, nc.Kind, nc.AssigneeID, nc.CreatedByID,
		nc.LabelID, nc.Due, nc.RepeatDays, nc.Stamp.SessionID, nc.Stamp.Cwd, nc.Stamp.URL).Scan(&id)
	if err != nil {
		return 0, err
	}
	if name, err := columnName(ctx, a.db, nc.ColumnID); err != nil {
		return id, err
	} else if finished(columnRole(name)) {
		_, err = a.db.Exec(ctx, `UPDATE cards SET finished_at=NOW() WHERE id=$1`, id)
		return id, err
	}
	return id, nil
}

// moveCard puts a card into a column and lane (nil = no lane), before beforeID
// (0 = at the end), and renumbers that cell.
func (a *App) moveCard(ctx context.Context, cardID, columnID int, laneID *int, beforeID int) error {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var fromColumn int
	err = tx.QueryRow(ctx, `SELECT column_id FROM cards WHERE id=$1 FOR UPDATE`, cardID).Scan(&fromColumn)
	if errors.Is(err, pgx.ErrNoRows) {
		return errNotFound
	}
	if err != nil {
		return err
	}
	if err := a.checkLane(ctx, tx, columnID, laneID); err != nil {
		return err
	}
	rows, err := tx.Query(ctx,
		`SELECT id FROM cards WHERE column_id=$1 AND lane_id IS NOT DISTINCT FROM $2 AND id<>$3 ORDER BY position, id`,
		columnID, laneID, cardID)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int])
	if err != nil {
		return err
	}
	at := len(ids)
	for i, id := range ids {
		if id == beforeID {
			at = i
			break
		}
	}
	ordered := append(append(append(make([]int, 0, len(ids)+1), ids[:at]...), cardID), ids[at:]...)
	for i, id := range ordered {
		if _, err := tx.Exec(ctx, `UPDATE cards SET column_id=$1, lane_id=$2, position=$3 WHERE id=$4`,
			columnID, laneID, (i+1)*1000, id); err != nil {
			return err
		}
	}
	// finished_at: set on the way into Done/Cancelled, kept between the two,
	// cleared on the way out.
	fromName, err := columnName(ctx, tx, fromColumn)
	if err != nil {
		return err
	}
	toName, err := columnName(ctx, tx, columnID)
	if err != nil {
		return err
	}
	switch from, to := finished(columnRole(fromName)), finished(columnRole(toName)); {
	case to && !from:
		_, err = tx.Exec(ctx, `UPDATE cards SET finished_at=NOW() WHERE id=$1`, cardID)
	case !to:
		_, err = tx.Exec(ctx, `UPDATE cards SET finished_at=NULL WHERE id=$1`, cardID)
	}
	if err != nil {
		return err
	}
	if err := spawnRepeat(ctx, tx, cardID, fromColumn, columnID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// addComment adds a comment by userID (nil = nobody) with an optional stamp.
func (a *App) addComment(ctx context.Context, cardID int, userID *int, body string, st Stamp) (int, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return 0, fmt.Errorf("%w: comment is empty", errBadValue)
	}
	var id int
	err := a.db.QueryRow(ctx, `
		INSERT INTO comments (card_id, user_id, body, session_id, session_cwd, session_url)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		cardID, userID, body, st.SessionID, st.Cwd, st.URL).Scan(&id)
	if err != nil && strings.Contains(err.Error(), "comments_card_id_fkey") {
		return 0, errNotFound
	}
	return id, err
}

// optInt parses "" as NULL and anything else as an int.
func optInt(v string) (*int, error) {
	if v == "" {
		return nil, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return nil, fmt.Errorf("%w: %q is not a number", errBadValue, v)
	}
	return &n, nil
}

// updateCardField changes one field. An empty value clears nullable fields.
func (a *App) updateCardField(ctx context.Context, cardID int, field, value string) error {
	var sql string
	var arg any
	switch field {
	case "title":
		value = strings.TrimSpace(value)
		if value == "" {
			return fmt.Errorf("%w: title is empty", errBadValue)
		}
		sql, arg = `UPDATE cards SET title=$1 WHERE id=$2`, value
	case "description":
		sql, arg = `UPDATE cards SET description=$1 WHERE id=$2`, value
	case "kind":
		if !validKinds[value] {
			return fmt.Errorf("%w: kind must be bug, feature or task", errBadValue)
		}
		sql, arg = `UPDATE cards SET kind=$1 WHERE id=$2`, value
	case "due_date":
		var due *time.Time
		if value != "" {
			t, err := time.Parse("2006-01-02", value)
			if err != nil {
				return fmt.Errorf("%w: date must be YYYY-MM-DD", errBadValue)
			}
			due = &t
		}
		sql, arg = `UPDATE cards SET due_date=$1 WHERE id=$2`, due
	case "label_id", "assignee_id", "lane_id", "repeat_days":
		n, err := optInt(value)
		if err != nil {
			return err
		}
		if field == "repeat_days" && n != nil && *n <= 0 {
			return fmt.Errorf("%w: repeat_days must be positive", errBadValue)
		}
		if field == "lane_id" && n != nil {
			var col int
			if err := a.db.QueryRow(ctx, `SELECT column_id FROM cards WHERE id=$1`, cardID).Scan(&col); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return errNotFound
				}
				return err
			}
			if err := a.checkLane(ctx, a.db, col, n); err != nil {
				return err
			}
		}
		sql, arg = `UPDATE cards SET `+field+`=$1 WHERE id=$2`, n
	default:
		return fmt.Errorf("%w: %s", errBadField, field)
	}
	tag, err := a.db.Exec(ctx, sql, arg, cardID)
	if err != nil {
		if strings.Contains(err.Error(), "foreign key") {
			return fmt.Errorf("%w: %s %q does not exist", errBadValue, field, value)
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return errNotFound
	}
	return nil
}

// humanUserID is the single human user, or nil when there are none or several.
func (a *App) humanUserID(ctx context.Context) (*int, error) {
	rows, err := a.db.Query(ctx, `SELECT id FROM users WHERE kind='human' LIMIT 2`)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int])
	if err != nil || len(ids) != 1 {
		return nil, err
	}
	return &ids[0], nil
}

// agentUserID is the user "Claude" (created by seed).
func (a *App) agentUserID(ctx context.Context) (int, error) {
	var id int
	err := a.db.QueryRow(ctx, `SELECT id FROM users WHERE kind='agent' AND name='Claude' ORDER BY id LIMIT 1`).Scan(&id)
	return id, err
}

func (a *App) boardLanes(ctx context.Context, boardID int) ([]Lane, error) {
	rows, err := a.db.Query(ctx, `SELECT id, name, position FROM lanes WHERE board_id=$1 ORDER BY position, id`, boardID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Lane, error) {
		var l Lane
		err := r.Scan(&l.ID, &l.Name, &l.Position)
		return l, err
	})
}

// boardData loads a board as lane rows × columns. A trailing "No lane" row
// (Lane.ID 0) appears only when some card has no lane. Columns[i].Cards also
// holds every card of the column, all lanes merged.
func (a *App) boardData(ctx context.Context, boardID int) (BoardViewPage, error) {
	var page BoardViewPage
	err := a.db.QueryRow(ctx, `SELECT id, name FROM boards WHERE id=$1`, boardID).Scan(&page.Board.ID, &page.Board.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return page, errNotFound
	}
	if err != nil {
		return page, err
	}
	rows, err := a.db.Query(ctx, `SELECT id, name, position FROM columns WHERE board_id=$1 ORDER BY position, id`, boardID)
	if err != nil {
		return page, err
	}
	page.Columns, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Column, error) {
		c := Column{BoardID: boardID}
		err := r.Scan(&c.ID, &c.Name, &c.Position)
		return c, err
	})
	if err != nil {
		return page, err
	}
	lanes, err := a.boardLanes(ctx, boardID)
	if err != nil {
		return page, err
	}
	rows, err = a.db.Query(ctx, cardSelect+`
		WHERE col.board_id=$1 ORDER BY c.position, c.id`, boardID)
	if err != nil {
		return page, err
	}
	cards, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Card, error) { return scanCard(r) })
	if err != nil {
		return page, err
	}
	colIdx := map[int]int{}
	for i, c := range page.Columns {
		colIdx[c.ID] = i
	}
	newRow := func(l Lane) LaneRow {
		row := LaneRow{Lane: l, Cells: make([]Cell, len(page.Columns))}
		for i, c := range page.Columns {
			row.Cells[i].ColumnID = c.ID
		}
		return row
	}
	laneIdx := map[int]int{}
	for i, l := range lanes {
		page.Lanes = append(page.Lanes, newRow(l))
		laneIdx[l.ID] = i
	}
	noLane := newRow(Lane{Name: "No lane"})
	now := time.Now()
	for _, c := range cards {
		if archived(c, now) {
			page.Archived++
			continue
		}
		ci := colIdx[c.ColumnID]
		page.Columns[ci].Cards = append(page.Columns[ci].Cards, c)
		if c.LaneID != nil {
			if li, ok := laneIdx[*c.LaneID]; ok {
				page.Lanes[li].Cells[ci].Cards = append(page.Lanes[li].Cells[ci].Cards, c)
				continue
			}
		}
		noLane.Cells[ci].Cards = append(noLane.Cells[ci].Cards, c)
	}
	// Done and Cancelled cells keep their newest doneShown cards in view (moves append at
	// the end, so the newest are last); the rest wait behind "Show older".
	markOld := func(row *LaneRow) {
		for i := range row.Cells {
			if !finished(columnRole(page.Columns[i].Name)) || len(row.Cells[i].Cards) <= doneShown {
				continue
			}
			cell := &row.Cells[i]
			cell.Older = len(cell.Cards) - doneShown
			for j := 0; j < cell.Older; j++ {
				cell.Cards[j].Old = true
			}
		}
	}
	for i := range page.Lanes {
		markOld(&page.Lanes[i])
	}
	markOld(&noLane)
	// Shown when it holds cards, and on a board without lanes (else there is
	// nowhere to add a card).
	show := len(lanes) == 0
	for _, cell := range noLane.Cells {
		show = show || len(cell.Cards) > 0
	}
	if show {
		page.Lanes = append(page.Lanes, noLane)
	}
	return page, nil
}

// cardData loads a card with its comments, attachments, choices for the
// selects, and the newest session stamp (card or comment).
func (a *App) cardData(ctx context.Context, cardID int) (CardViewPage, error) {
	var page CardViewPage
	c, err := scanCard(a.db.QueryRow(ctx, cardSelect+` WHERE c.id=$1`, cardID))
	if errors.Is(err, pgx.ErrNoRows) {
		return page, errNotFound
	}
	if err != nil {
		return page, err
	}
	page.Card = c
	if err := a.db.QueryRow(ctx,
		`SELECT b.id, b.name, col.name FROM columns col JOIN boards b ON b.id=col.board_id WHERE col.id=$1`,
		c.ColumnID).Scan(&page.BoardID, &page.BoardName, &page.ColumnName); err != nil {
		return page, err
	}
	rows, err := a.db.Query(ctx, `
		SELECT co.id, co.card_id, COALESCE(u.name,''), COALESCE(u.kind,''), co.body, co.created_at,
		       co.session_id, co.session_cwd, co.session_url
		FROM comments co LEFT JOIN users u ON u.id = co.user_id
		WHERE co.card_id=$1 ORDER BY co.created_at, co.id`, cardID)
	if err != nil {
		return page, err
	}
	latest := Stamp{SessionID: c.SessionID, Cwd: c.SessionCwd, URL: c.SessionURL}
	page.Comments, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Comment, error) {
		var co Comment
		var t time.Time
		err := r.Scan(&co.ID, &co.CardID, &co.UserName, &co.UserKind, &co.Body, &t,
			&co.SessionID, &co.SessionCwd, &co.SessionURL)
		co.CreatedAt = t.Local().Format("2006-01-02 15:04")
		co.Time = t
		return co, err
	})
	if err != nil {
		return page, err
	}
	for _, co := range page.Comments { // oldest first, so the last stamped one wins
		if co.SessionID != "" {
			latest = Stamp{SessionID: co.SessionID, Cwd: co.SessionCwd, URL: co.SessionURL}
		}
	}
	page.LatestStamp = latest
	rows, err = a.db.Query(ctx, `
		SELECT id, card_id, original_name, size_bytes, mime_type, created_at
		FROM card_attachments WHERE card_id=$1 ORDER BY created_at, id`, cardID)
	if err != nil {
		return page, err
	}
	page.Attachments, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Attachment, error) {
		var at Attachment
		var t time.Time
		err := r.Scan(&at.ID, &at.CardID, &at.OriginalName, &at.SizeBytes, &at.MimeType, &t)
		at.CreatedAt = t.Local().Format("2006-01-02 15:04")
		return at, err
	})
	if err != nil {
		return page, err
	}
	if page.Users, err = a.listUsers(ctx); err != nil {
		return page, err
	}
	if page.Labels, err = a.listLabels(ctx); err != nil {
		return page, err
	}
	page.Lanes, err = a.boardLanes(ctx, page.BoardID)
	if err != nil {
		return page, err
	}
	rows, err = a.db.Query(ctx, `SELECT id, name, position FROM columns WHERE board_id=$1 ORDER BY position, id`, page.BoardID)
	if err != nil {
		return page, err
	}
	page.Columns, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Column, error) {
		c := Column{BoardID: page.BoardID}
		err := r.Scan(&c.ID, &c.Name, &c.Position)
		return c, err
	})
	return page, err
}

// defaultColumns are the columns a new board starts with (the same as the
// first board's).
var defaultColumns = []string{"BackLog", "Refined", "In Progress", "Review", "Done", "Cancelled", "Blocked"}

// createBoard makes a board with the default columns.
func (a *App) createBoard(ctx context.Context, name string) (int, error) {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	var id int
	if err := tx.QueryRow(ctx, `INSERT INTO boards (name) VALUES ($1) RETURNING id`, name).Scan(&id); err != nil {
		return 0, err
	}
	for i, col := range defaultColumns {
		if _, err := tx.Exec(ctx, `INSERT INTO columns (board_id, name, position) VALUES ($1,$2,$3)`, id, col, (i+1)*1000); err != nil {
			return 0, err
		}
	}
	return id, tx.Commit(ctx)
}
