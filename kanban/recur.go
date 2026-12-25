package main

// Repeating cards: a card with repeat_days that moves into Done leaves a fresh
// copy in the first column, due that many days after it was done.

import (
	"context"
	"time"
	_ "time/tzdata" // Melbourne's rules even where the system has no zoneinfo

	"github.com/jackc/pgx/v5"
)

var melbourne = func() *time.Location {
	loc, err := time.LoadLocation("Australia/Melbourne")
	if err != nil {
		return time.Local
	}
	return loc
}()

// nextDue is the calendar date repeatDays after the day (in Melbourne) the card
// was done, as a date-only value (midnight UTC, like due dates from the database).
func nextDue(done time.Time, repeatDays int) time.Time {
	y, m, d := done.In(melbourne).Date()
	return time.Date(y, m, d+repeatDays, 0, 0, 0, 0, time.UTC)
}

// spawnRepeat runs inside moveCard after a card moved from fromColumn to toColumn.
func spawnRepeat(ctx context.Context, tx pgx.Tx, cardID, fromColumn, toColumn int) error {
	var fromName, toName string
	if err := tx.QueryRow(ctx, `SELECT name FROM columns WHERE id=$1`, fromColumn).Scan(&fromName); err != nil {
		return err
	}
	if err := tx.QueryRow(ctx, `SELECT name FROM columns WHERE id=$1`, toColumn).Scan(&toName); err != nil {
		return err
	}
	if columnRole(toName) != "done" || columnRole(fromName) == "done" {
		return nil
	}
	var repeat *int
	var hasNext bool
	if err := tx.QueryRow(ctx, `SELECT repeat_days, EXISTS (SELECT 1 FROM cards WHERE repeat_from=$1) FROM cards WHERE id=$1`, cardID).
		Scan(&repeat, &hasNext); err != nil {
		return err
	}
	if repeat == nil || hasNext {
		return nil
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO cards (column_id, lane_id, title, description, kind, assignee_id, created_by, label_id,
		                   repeat_days, repeat_from, due_date, position)
		SELECT first.id, c.lane_id, c.title, c.description, c.kind, c.assignee_id, c.created_by, c.label_id,
		       c.repeat_days, c.id, $2,
		       (SELECT COALESCE(MAX(position),0)+1000 FROM cards WHERE column_id=first.id)
		FROM cards c
		JOIN columns col ON col.id = c.column_id
		JOIN LATERAL (SELECT id FROM columns WHERE board_id=col.board_id ORDER BY position, id LIMIT 1) first ON true
		WHERE c.id=$1`, cardID, nextDue(time.Now(), *repeat))
	return err
}
