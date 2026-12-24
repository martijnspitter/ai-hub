// Package testpg provides real Postgres databases for integration tests (ADR-0015: no DB mocks). Requires Docker.
package testpg

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"log/slog"
	"net/url"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/migrations"
)

// Image is the Postgres image used in tests; keep in sync with deploy/docker-compose.yml.
const Image = "postgres:18-alpine"

var shared struct {
	once sync.Once
	ctr  *postgres.PostgresContainer
	url  string
	err  error

	tplOnce sync.Once
	tplName string
	tplErr  error
}

// start starts the shared container on first use.
func start(t testing.TB) {
	t.Helper()
	shared.once.Do(func() {
		ctr, err := postgres.Run(context.Background(), Image,
			postgres.WithDatabase("postgres"),
			postgres.WithUsername("hub"),
			postgres.WithPassword("hub"),
			// Tests run in parallel and every test server has its own pool: the default of 100 connections runs out.
			// Raising the limit (rather than capping pools or -parallel) keeps the tests and the server's pool config as production.
			testcontainers.WithCmd("postgres", "-c", "max_connections=2000", "-c", "fsync=off"),
			// No password check: every test server opens new connections, and SCRAM's key derivation costs the client
			// seconds of CPU under the race detector (#880). The container is throwaway and listens for this process's tests.
			testcontainers.WithEnv(map[string]string{"POSTGRES_HOST_AUTH_METHOD": "trust"}),
			postgres.BasicWaitStrategies(),
		)
		if err != nil {
			shared.err = err
			return
		}
		shared.ctr = ctr
		shared.url, shared.err = ctr.ConnectionString(context.Background(), "sslmode=disable")
	})
	if shared.err != nil {
		t.Fatalf("start postgres (is Docker running?): %v", shared.err)
	}
}

// migrationsHash names the template after the content of the migrations, so a new or edited migration gets a new template.
func migrationsHash() (string, error) {
	h := sha256.New()
	err := fs.WalkDir(migrations.FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(migrations.FS, path)
		if err != nil {
			return err
		}
		h.Write([]byte(path))
		h.Write([]byte{0})
		h.Write(data)
		h.Write([]byte{0})
		return nil
	})
	return hex.EncodeToString(h.Sum(nil))[:12], err
}

func withURLDatabase(raw, name string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	u.Path = "/" + name
	return u.String(), nil
}

// template returns the name of the migrated template database, creating it once per test binary. Nobody may be
// connected to it when it is cloned, so the migrating pool is closed before it is returned and it is never handed out.
func template(ctx context.Context) (string, error) {
	shared.tplOnce.Do(func() { shared.tplName, shared.tplErr = createTemplate(ctx) })
	return shared.tplName, shared.tplErr
}

func createTemplate(ctx context.Context) (string, error) {
	sum, err := migrationsHash()
	if err != nil {
		return "", err
	}
	name := "tpl_" + sum
	admin, err := pgx.Connect(ctx, shared.url)
	if err != nil {
		return "", err
	}
	defer func() { _ = admin.Close(ctx) }()
	// The lock makes this safe if several processes share one Postgres.
	if _, err := admin.Exec(ctx, "SELECT pg_advisory_lock(hashtext($1))", name); err != nil {
		return "", err
	}
	defer func() { _, _ = admin.Exec(ctx, "SELECT pg_advisory_unlock(hashtext($1))", name) }()
	var exists bool
	if err := admin.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1 AND datistemplate)", name).Scan(&exists); err != nil {
		return "", err
	}
	if exists {
		return name, nil
	}
	if _, err := admin.Exec(ctx, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)"); err != nil { // a half-made one
		return "", err
	}
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		return "", err
	}
	tplURL, err := withURLDatabase(shared.url, name)
	if err != nil {
		return "", err
	}
	pool, err := db.Open(ctx, tplURL)
	if err != nil {
		return "", err
	}
	err = db.Migrate(ctx, pool, slog.New(slog.DiscardHandler))
	pool.Close()
	if err != nil {
		return "", err
	}
	if _, err := admin.Exec(ctx, "ALTER DATABASE "+name+" WITH IS_TEMPLATE true"); err != nil {
		return "", err
	}
	return name, nil
}

// Database returns the URL of a fresh database with the full, current schema (all migrations applied, no rows). All
// tests in one test binary share a single container (started on first use, removed when the process exits); the
// migrations run once into a template database and each call clones it, so it costs milliseconds. The database is
// dropped when the test ends. Use EmptyDatabase for a test that needs no schema or an old one.
func Database(t testing.TB) string {
	t.Helper()
	return create(t, true)
}

// EmptyDatabase returns the URL of a fresh database with no schema at all, for tests that migrate it themselves
// (to an old version) or restore a dump into it.
func EmptyDatabase(t testing.TB) string {
	t.Helper()
	return create(t, false)
}

func create(t testing.TB, migrated bool) string {
	t.Helper()
	start(t)
	ctx := context.Background()
	stmt := ""
	if migrated {
		tpl, err := template(ctx)
		if err != nil {
			t.Fatalf("create the template database: %v", err)
		}
		stmt = " TEMPLATE " + tpl
	}
	admin, err := pgx.Connect(ctx, shared.url)
	if err != nil {
		t.Fatalf("connect to test postgres: %v", err)
	}
	defer func() { _ = admin.Close(ctx) }()

	b := make([]byte, 6)
	_, _ = rand.Read(b)
	name := "t_" + hex.EncodeToString(b)
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name+stmt); err != nil {
		t.Fatalf("create test database: %v", err)
	}
	t.Cleanup(func() {
		c, err := pgx.Connect(context.Background(), shared.url)
		if err != nil {
			return
		}
		defer func() { _ = c.Close(context.Background()) }()
		_, _ = c.Exec(context.Background(), "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
	})
	u, err := withURLDatabase(shared.url, name)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// Exec runs a command inside the shared Postgres container (pg_dump, pg_restore, in the container's trusted local
// socket, so no password is needed) and returns its output. Call Database first. It fails the test on a non-zero exit.
func Exec(t *testing.T, cmd ...string) string {
	t.Helper()
	if shared.ctr == nil {
		t.Fatal("testpg.Exec needs testpg.Database first")
	}
	code, r, err := shared.ctr.Exec(context.Background(), cmd, tcexec.Multiplexed())
	if err != nil {
		t.Fatalf("exec %v: %v", cmd, err)
	}
	out, _ := io.ReadAll(r)
	if code != 0 {
		t.Fatalf("exec %v exited %d: %s", cmd, code, out)
	}
	return string(out)
}

// Start is kept for tests that want their own container. Prefer Database.
func Start(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	ctr, err := postgres.Run(ctx, Image,
		postgres.WithDatabase("hub"),
		postgres.WithUsername("hub"),
		postgres.WithPassword("hub"),
		postgres.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, ctr)
	if err != nil {
		t.Fatalf("start postgres (is Docker running?): %v", err)
	}
	u, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("postgres connection string: %v", err)
	}
	return u
}
