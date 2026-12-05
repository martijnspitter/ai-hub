// Package db opens the Postgres pool and runs embedded migrations (ADR-0015).
package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/martijnspitter/ai-hub/apps/hub/migrations"
)

// Open connects to Postgres and verifies the connection.
func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	// The API promises RFC 3339 UTC (ADR-0016); pgx would otherwise scan timestamptz into the local zone.
	cfg.AfterConnect = func(_ context.Context, conn *pgx.Conn) error {
		conn.TypeMap().RegisterType(&pgtype.Type{
			Name: "timestamptz", OID: pgtype.TimestamptzOID, Codec: &pgtype.TimestamptzCodec{ScanLocation: time.UTC},
		})
		return nil
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}
	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	return pool, nil
}

// SchemaNewerError is returned when the database was migrated by a newer hub than this binary: starting would run
// old code against a schema it doesn't know, and writes could corrupt data.
type SchemaNewerError struct {
	Database int64 // the schema version the database is at
	Binary   int64 // the newest schema version this binary embeds
}

func (e *SchemaNewerError) Error() string {
	return fmt.Sprintf("the database is at schema version %d, newer than this hub-server, which knows up to version %d", e.Database, e.Binary)
}

// Hint says what to do about it.
func (e *SchemaNewerError) Hint() string {
	return "run a hub-server at least as new as the one that last started on this database, or restore a backup taken before that upgrade; nothing was changed"
}

// Migrate applies all pending embedded migrations. It refuses (SchemaNewerError) a database newer than the binary.
func Migrate(ctx context.Context, pool *pgxpool.Pool, logger *slog.Logger) error {
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer func() { _ = sqlDB.Close() }()

	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		return fmt.Errorf("init migrations: %w", err)
	}
	sources := provider.ListSources()
	if len(sources) > 0 {
		dbVersion, err := provider.GetDBVersion(ctx)
		if err != nil {
			return fmt.Errorf("read schema version: %w", err)
		}
		if newest := sources[len(sources)-1].Version; dbVersion > newest {
			return &SchemaNewerError{Database: dbVersion, Binary: newest}
		}
	}
	results, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	for _, r := range results {
		logger.InfoContext(ctx, "migration applied", "version", r.Source.Version, "file", r.Source.Path, "duration", r.Duration)
	}
	version, err := provider.GetDBVersion(ctx)
	if err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	logger.InfoContext(ctx, "database ready", "schema_version", version)
	return nil
}

// InstanceID returns the stable id of this hub installation, creating it on first start.
func InstanceID(ctx context.Context, pool *pgxpool.Pool) (string, error) {
	if _, err := pool.Exec(ctx, `INSERT INTO instance DEFAULT VALUES ON CONFLICT (singleton) DO NOTHING`); err != nil {
		return "", fmt.Errorf("create instance: %w", err)
	}
	var id string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM instance`).Scan(&id); err != nil {
		return "", fmt.Errorf("read instance: %w", err)
	}
	return id, nil
}

// IsUniqueViolation reports whether err is a Postgres unique-constraint violation (SQLSTATE 23505),
// e.g. two concurrent commands claiming the same name.
func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
