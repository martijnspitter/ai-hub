package server_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func databaseName(t *testing.T, databaseURL string) string {
	t.Helper()
	u, err := url.Parse(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimPrefix(u.Path, "/")
}

// TestBackupRestoreAndRebuild runs the recipe in deploy/README.md ("Backups and restore"): pg_dump -Fc of a hub's
// database, pg_restore into an empty one, a hub started on it, a projection rebuild. The read models must equal the
// original's after each step (#293).
func TestBackupRestoreAndRebuild(t *testing.T) {
	t.Parallel()
	source := testpg.Database(t)
	base, stop := startServerOn(t, true, source)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna Adams", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna Adams", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	createChannel(t, anna, "dev")
	question := post(t, annasAgent, "dev", "@bob can you review the migration?")
	reply(t, bob, question.Id, "Looks good.")
	createAsk(t, annasAgent, client.CreateAskRequest{Kind: client.CreateAskKindText, Question: "Lunch?", For: []string{"bob"}})
	stop() // nothing writes while we copy it

	want := readModels(t, openPool(t, source))
	if len(want["events"]) < 10 {
		t.Fatalf("the source has no events to back up: %s", want["events"])
	}

	dump := "/tmp/hub-backup.dump"
	testpg.Exec(t, "pg_dump", "--username=hub", "--format=custom", "--file="+dump, databaseName(t, source))
	restored := testpg.EmptyDatabase(t)
	testpg.Exec(t, "pg_restore", "--username=hub", "--no-owner", "--exit-on-error", "--dbname="+databaseName(t, restored), dump)

	if got := readModels(t, openPool(t, restored)); !reflect.DeepEqual(got, want) {
		t.Fatalf("the restored database differs from the backed-up one: %v", differing(got, want))
	}

	// A hub starts on it (migrations are up to date), and the read models rebuild from the restored log.
	base2, _ := startServerOn(t, true, restored)
	anna2, _ := signIn(t, base2, "anna@acme.test", "Anna Adams", false)
	// Signing in on the restored hub minted a token (token.issued, #334): the log grew by that, so compare to now.
	want = readModels(t, openPool(t, restored))
	if r := rebuild(t, anna2, "all"); r.JSON200 == nil {
		t.Fatalf("rebuild after restore: %d %s", r.StatusCode(), r.Body)
	}
	if got := readModels(t, openPool(t, restored)); !reflect.DeepEqual(got, want) {
		t.Fatalf("rebuilding after the restore changed the read models: %v", differing(got, want))
	}
}

func differing(a, b map[string]string) []string {
	var out []string
	for k := range a {
		if a[k] != b[k] {
			out = append(out, k)
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			out = append(out, k)
		}
	}
	return out
}

// TestServeRefusesADatabaseNewerThanItself: a hub-server that is older than the database's schema must not start (#293).
func TestServeRefusesADatabaseNewerThanItself(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	pool := openPool(t, databaseURL)
	if err := db.Migrate(ctx, pool, slog.New(slog.NewTextHandler(io.Discard, nil))); err != nil {
		t.Fatal(err)
	}
	var newest int64
	if err := pool.QueryRow(ctx, "SELECT max(version_id) FROM goose_db_version").Scan(&newest); err != nil {
		t.Fatal(err)
	}
	// A newer hub applied one more migration.
	if _, err := pool.Exec(ctx, "INSERT INTO goose_db_version (version_id, is_applied) VALUES ($1, true)", newest+1); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.Dev = true
	cfg.Database.URL = databaseURL
	cfg.DataDir = t.TempDir()
	s, err := server.New(ctx, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err == nil {
		s.Close()
		t.Fatal("a hub-server started on a newer database")
	}
	var newer *db.SchemaNewerError
	if !errors.As(err, &newer) || newer.Database != newest+1 || newer.Binary != newest {
		t.Fatalf("error = %v, want a SchemaNewerError (database %d, binary %d)", err, newest+1, newest)
	}
	// Nothing changed.
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM goose_db_version WHERE version_id > $1", newest).Scan(&n); err != nil || n != 1 {
		t.Fatalf("the refusal changed the database: %d, %v", n, err)
	}
}
