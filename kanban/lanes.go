package main

// Swimlanes: rows on a board, one per category of work.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
)

func (a *App) laneBoard(ctx context.Context, laneID int) (int, error) {
	var board int
	err := a.db.QueryRow(ctx, `SELECT board_id FROM lanes WHERE id=$1`, laneID).Scan(&board)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, errNotFound
	}
	return board, err
}

// createLane adds a lane at the bottom of a board.
func (a *App) createLane(ctx context.Context, boardID int, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("%w: lane name is empty", errBadValue)
	}
	_, err := a.db.Exec(ctx, `
		INSERT INTO lanes (board_id, name, position)
		VALUES ($1, $2, (SELECT COALESCE(MAX(position),0)+1000 FROM lanes WHERE board_id=$1))`, boardID, name)
	return err
}

// moveLane swaps a lane with its neighbour above (up) or below (down).
func (a *App) moveLane(ctx context.Context, laneID int, up bool) error {
	board, err := a.laneBoard(ctx, laneID)
	if err != nil {
		return err
	}
	lanes, err := a.boardLanes(ctx, board)
	if err != nil {
		return err
	}
	for i, l := range lanes {
		if l.ID != laneID {
			continue
		}
		j := i + 1
		if up {
			j = i - 1
		}
		if j < 0 || j >= len(lanes) {
			return nil
		}
		lanes[i], lanes[j] = lanes[j], lanes[i]
		break
	}
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for i, l := range lanes {
		if _, err := tx.Exec(ctx, `UPDATE lanes SET position=$1 WHERE id=$2`, (i+1)*1000, l.ID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (a *App) handleLaneCreate(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r) // board id
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := a.createLane(r.Context(), id, r.FormValue("name")); err != nil && !errors.Is(err, errBadValue) {
		storeErr(w, err)
		return
	}
	seeOther(w, r, fmt.Sprintf("/boards/%d", id))
}

func (a *App) handleLaneRename(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	board, err := a.laneBoard(r.Context(), id)
	if err != nil {
		storeErr(w, err)
		return
	}
	if name := strings.TrimSpace(r.FormValue("name")); name != "" {
		if _, err := a.db.Exec(r.Context(), `UPDATE lanes SET name=$1 WHERE id=$2`, name, id); err != nil {
			httpErr(w, err)
			return
		}
	}
	seeOther(w, r, fmt.Sprintf("/boards/%d", board))
}

// handleLaneDelete removes a lane; its cards move to "No lane" (ON DELETE SET NULL).
func (a *App) handleLaneDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	board, err := a.laneBoard(r.Context(), id)
	if err != nil {
		storeErr(w, err)
		return
	}
	if _, err := a.db.Exec(r.Context(), `DELETE FROM lanes WHERE id=$1`, id); err != nil {
		httpErr(w, err)
		return
	}
	seeOther(w, r, fmt.Sprintf("/boards/%d", board))
}

func (a *App) handleLaneMove(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	board, err := a.laneBoard(r.Context(), id)
	if err != nil {
		storeErr(w, err)
		return
	}
	if err := a.moveLane(r.Context(), id, r.FormValue("dir") == "up"); err != nil {
		httpErr(w, err)
		return
	}
	seeOther(w, r, fmt.Sprintf("/boards/%d", board))
}
