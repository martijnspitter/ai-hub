// Package testpg provides real Postgres databases for integration tests (ADR-0015: no DB mocks). Requires Docker.
package testpg

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// Image is the Postgres image used in tests; keep in sync with deploy/docker-compose.yml.
const Image = "postgres:18-alpine"

var shared struct {
	once sync.Once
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
