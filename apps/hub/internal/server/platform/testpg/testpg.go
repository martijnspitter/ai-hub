// Package testpg provides real Postgres databases for integration tests (ADR-0015: no DB mocks). Requires Docker.
package testpg

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/url"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// Image is the Postgres image used in tests; keep in sync with deploy/docker-compose.yml.
const Image = "postgres:18-alpine"

var shared struct {
	once sync.Once
	ctr  *postgres.PostgresContainer
	url  string
	err  error
}

// Database returns the URL of a fresh, empty database. All tests in one test binary share a single
// container (started on first use, removed when the process exits); each call gets its own database,
// dropped when the test ends.
func Database(t *testing.T) string {
	t.Helper()
	shared.once.Do(func() {
		ctr, err := postgres.Run(context.Background(), Image,
			postgres.WithDatabase("postgres"),
			postgres.WithUsername("hub"),
			postgres.WithPassword("hub"),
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

	ctx := context.Background()
	admin, err := pgx.Connect(ctx, shared.url)
	if err != nil {
		t.Fatalf("connect to test postgres: %v", err)
	}
	defer func() { _ = admin.Close(ctx) }()

	b := make([]byte, 6)
	_, _ = rand.Read(b)
	name := "t_" + hex.EncodeToString(b)
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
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

	u, err := url.Parse(shared.url)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	return u.String()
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
