package main

import (
	"testing"
	"testing/fstest"
)

func TestParseMigrationName(t *testing.T) {
	cases := map[string]int{"001_baseline.sql": 1, "012_photos.sql": 12, "1_x.sql": 1}
	for name, want := range cases {
		if v, ok := parseMigrationName(name); !ok || v != want {
			t.Errorf("%s: got %d,%v want %d", name, v, ok, want)
		}
	}
	for _, bad := range []string{"baseline.sql", "001-x.sql", "001_x.txt", "000_zero.sql", "x_y.sql"} {
		if _, ok := parseMigrationName(bad); ok {
			t.Errorf("%s should be rejected", bad)
		}
	}
}

func TestListMigrationsOrderAndDuplicates(t *testing.T) {
	fsys := fstest.MapFS{
		"migrations/010_c.sql": {}, "migrations/002_b.sql": {}, "migrations/001_a.sql": {},
	}
	m, err := listMigrations(fsys)
	if err != nil || len(m) != 3 || m[0].Version != 1 || m[1].Version != 2 || m[2].Version != 10 {
		t.Fatalf("got %v, %v", m, err)
	}
	fsys["migrations/002_dup.sql"] = &fstest.MapFile{}
	if _, err := listMigrations(fsys); err == nil {
		t.Error("duplicate version should fail")
	}
}

// The real embedded set must be well-formed and start at 1 with no gaps.
func TestEmbeddedMigrations(t *testing.T) {
	m, err := listMigrations(migrationFS)
	if err != nil {
		t.Fatal(err)
	}
	for i, mg := range m {
		if mg.Version != i+1 {
			t.Errorf("migration %s: expected version %d (no gaps)", mg.Name, i+1)
		}
	}
}
