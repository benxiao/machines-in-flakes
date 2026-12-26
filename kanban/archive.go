package main

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

// ArchivePage lists a board's cards that were done or cancelled more than
// archiveAfter ago, newest first.
type ArchivePage struct {
	Board Board
	Cards []Card
}

func (a *App) archiveData(ctx context.Context, boardID int) (ArchivePage, error) {
	var page ArchivePage
	err := a.db.QueryRow(ctx, `SELECT id, name FROM boards WHERE id=$1`, boardID).Scan(&page.Board.ID, &page.Board.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return page, errNotFound
	}
	if err != nil {
		return page, err
	}
	rows, err := a.db.Query(ctx, cardSelect+`
		WHERE col.board_id=$1 AND c.finished_at IS NOT NULL ORDER BY c.finished_at DESC, c.id DESC`, boardID)
	if err != nil {
		return page, err
	}
	cards, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Card, error) { return scanCard(r) })
	if err != nil {
		return page, err
	}
	now := time.Now()
	for _, c := range cards {
		if archived(c, now) {
			page.Cards = append(page.Cards, c)
		}
	}
	return page, nil
}

func (a *App) handleArchive(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	page, err := a.archiveData(r.Context(), id)
	if errors.Is(err, errNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	render(w, "archive", page)
}

const archiveTmpl = `{{define "title"}}Archive · {{.Board.Name}} · Kanban{{end}}
{{define "content"}}
<span class="crumb"><a href="/boards/{{.Board.ID}}">{{.Board.Name}}</a> / Archive</span>
<div class="page-header"><h2>Archive</h2></div>
<p class="muted" style="font-size:13px">Cards leave the board a week after they're done or cancelled. Move one back to another column to bring it back.</p>
{{if .Cards}}
<div class="table-wrap"><table>
<thead><tr><th>Card</th><th>Column</th><th>Lane</th><th>Finished</th></tr></thead>
<tbody>
{{range .Cards}}
<tr>
  <td><a href="/cards/{{.ID}}">{{.Title}}</a></td>
  <td>{{.Column}}</td>
  <td>{{.LaneName}}</td>
  <td style="white-space:nowrap">{{if .FinishedAt}}{{.FinishedAt.Format "2 Jan 2006"}}{{end}}</td>
</tr>
{{end}}
</tbody></table></div>
{{else}}<p class="muted">Nothing archived yet.</p>{{end}}
{{end}}`
