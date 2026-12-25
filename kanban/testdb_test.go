package main

import (
	"context"
	"os"
	"strings"
	"testing"
)

// newTestApp gives each test a fresh schema in the throwaway database named by
// KANBAN_TEST_DSN. It refuses any DSN that is not dbname=kanban_test, so a test
// can never run against the live board.
func newTestApp(t *testing.T) *App {
	t.Helper()
	dsn := os.Getenv("KANBAN_TEST_DSN")
	if dsn == "" {
		t.Skip("KANBAN_TEST_DSN not set")
	}
	if !strings.Contains(dsn, "dbname=kanban_test") {
		t.Fatalf("KANBAN_TEST_DSN must use dbname=kanban_test, got %q", dsn)
	}
	ctx := context.Background()
	a, err := newApp(ctx, dsn, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.db.Close)
	if _, err := a.db.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatal(err)
	}
	if err := a.initSchema(ctx); err != nil {
		t.Fatal(err)
	}
	return a
}

// mustExec runs SQL in a test and fails on error.
func mustExec(t *testing.T, a *App, sql string, args ...any) {
	t.Helper()
	if _, err := a.db.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

// mustInt runs a query returning one int.
func mustInt(t *testing.T, a *App, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := a.db.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return n
}
