package testpg_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
)

func count(t *testing.T, url, query string) int {
	t.Helper()
	ctx := context.Background()
	c, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close(ctx) }()
	var n int
	if err := c.QueryRow(ctx, query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestDatabasesAreIndependentAndMigrated(t *testing.T) {
	a, b := testpg.Database(t), testpg.Database(t)
	if a == b {
		t.Fatal("two calls returned the same database")
	}
	tables := `SELECT count(*) FROM pg_tables WHERE schemaname = 'public'`
	na, nb := count(t, a, tables), count(t, b, tables)
	if na < 10 || na != nb {
		t.Fatalf("expected the full schema in both, got %d and %d tables", na, nb)
	}
	ctx := context.Background()
	c, err := pgx.Connect(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close(ctx) }()
	if _, err := c.Exec(ctx, `INSERT INTO instance DEFAULT VALUES`); err != nil {
		t.Fatal(err)
	}
	if n := count(t, b, `SELECT count(*) FROM instance`); n != 0 {
		t.Fatalf("a write in one database showed in the other: %d rows", n)
	}
	if n := count(t, testpg.EmptyDatabase(t), tables); n != 0 {
		t.Fatalf("EmptyDatabase has %d tables", n)
	}
}
