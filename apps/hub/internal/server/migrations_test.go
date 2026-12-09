package server_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
	"github.com/martijnspitter/ai-hub/apps/hub/migrations"
)

// rowCounts returns how many rows every table holds.
func rowCounts(t *testing.T, pool *pgxpool.Pool) map[string]int {
	t.Helper()
	ctx := context.Background()
	rows, err := pool.Query(ctx, `SELECT tablename FROM pg_tables WHERE schemaname = 'public'`)
	if err != nil {
		t.Fatal(err)
	}
	tables, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]int{}
	for _, table := range tables {
		var n int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM "+pgx.Identifier{table}.Sanitize()).Scan(&n); err != nil {
			t.Fatal(err)
		}
		out[table] = n
	}
	return out
}

// Migrations are forward-only and keep existing data (ADR-0015, ADR-0025). Every testdata/migrations/<version>.sql
// holds data written by the hub at that schema version: load it into a database at that version, start the current
// hub (which applies every later migration), and check that no row was lost, the people who were there can carry
// on, and the log still replays into the same read models.
func TestMigrationsKeepTheDataOfEarlierReleases(t *testing.T) {
	t.Parallel()
	fixtures, err := filepath.Glob("testdata/migrations/*.sql")
	if err != nil || len(fixtures) == 0 {
		t.Fatalf("no data fixtures in testdata/migrations (%v)", err)
	}
	for _, fixture := range fixtures {
		name := strings.TrimSuffix(filepath.Base(fixture), ".sql")
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			version, err := strconv.ParseInt(name, 10, 64)
			if err != nil {
				t.Fatalf("fixture %s: name it after its schema version, e.g. 00007.sql", fixture)
			}
			data, err := os.ReadFile(fixture)
			if err != nil {
				t.Fatal(err)
			}
			databaseURL := testpg.EmptyDatabase(t)
			pool := openPool(t, databaseURL)
			sqlDB := stdlib.OpenDBFromPool(pool)
			t.Cleanup(func() { _ = sqlDB.Close() })
			provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := provider.UpTo(ctx, version); err != nil {
				t.Fatalf("migrate to %d: %v", version, err)
			}
			if _, err := pool.Exec(ctx, string(data)); err != nil {
				t.Fatalf("load %s: %v", fixture, err)
			}
			loaded := rowCounts(t, pool)

			// Apply every later migration here and count right after, before the server starts: a started server
			// sweeps idempotency keys past their retention (the fixture's are old), which races a later count (#611).
			if _, err := provider.Up(ctx); err != nil {
				t.Fatalf("migrate to the latest version: %v", err)
			}
			migrated := rowCounts(t, pool)
			base, _ := startServerOn(t, true, databaseURL) // finds the schema current
			for table, n := range loaded {
				if table != "goose_db_version" && migrated[table] < n {
					t.Errorf("%s: %d rows before the migrations, %d after", table, n, migrated[table])
				}
			}

			// The first person (admin) signs in again and carries on in the thread they started.
			anna, me := signIn(t, base, "anna@acme.test", "Anna Adams", false)
			if me.User.Handle != "anna" || me.User.Role != client.Admin {
				t.Fatalf("anna after the migrations: %+v", me.User)
			}
			threads, _ := anna.ListThreadsWithResponse(ctx, "dev", &client.ListThreadsParams{})
			if threads.JSON200 == nil || len(threads.JSON200.Data) == 0 {
				t.Fatalf("list_threads in #dev: %d %s", threads.StatusCode(), threads.Body)
			}
			reply(t, anna, threads.JSON200.Data[0].Id, "picking this up again after the upgrade")

			before := readModels(t, pool)
			if r := rebuild(t, anna, "all"); r.JSON200 == nil {
				t.Fatalf("rebuild all: %d %s", r.StatusCode(), r.Body)
			}
			if after := readModels(t, pool); !reflect.DeepEqual(after, before) {
				t.Fatalf("the log no longer replays into the migrated read models:\nmigrated %v\nrebuilt  %v", before, after)
			}
		})
	}
}
