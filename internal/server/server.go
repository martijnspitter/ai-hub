// Package server is the composition root for `hub serve`: it wires platform pieces and modules together.
package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/internal/platform/config"
	"github.com/martijnspitter/ai-hub/internal/platform/db"
	"github.com/martijnspitter/ai-hub/internal/platform/eventstore"
	"github.com/martijnspitter/ai-hub/internal/platform/httpserver"
	"github.com/martijnspitter/ai-hub/internal/platform/secretguard"
)

// Server is a fully wired hub server.
type Server struct {
	cfg    config.Config
	logger *slog.Logger
	pool   *pgxpool.Pool
	http   *httpserver.Server
	events *eventstore.Store
	wake   *eventstore.Listener
	runner *eventstore.Runner

	// InstanceID identifies this hub installation.
	InstanceID string
}

// New connects to the database, applies migrations and builds the HTTP server.
func New(ctx context.Context, cfg config.Config, logger *slog.Logger) (*Server, error) {
	pool, err := db.Open(ctx, cfg.Database.URL)
	if err != nil {
		return nil, err
	}
	if err := db.Migrate(ctx, pool, logger); err != nil {
		pool.Close()
		return nil, err
	}
	instanceID, err := db.InstanceID(ctx, pool)
	if err != nil {
		pool.Close()
		return nil, err
	}

	h := httpserver.New(logger)
	h.AddReadinessCheck("database", func(ctx context.Context) error { return pool.Ping(ctx) })

	system, err := newSystemHandlers(instanceID, cfg.Dev)
	if err != nil {
		pool.Close()
		return nil, err
	}
	mountAPI(h, logger, apiHandlers{systemHandlers: system})

	// Modules register their projectors, policies and reactors here as they land.
	events := eventstore.New(pool, eventstore.Options{Guard: secretguard.Guard{}, Logger: logger})
	wake := eventstore.NewListener(pool, logger)
	runner := eventstore.NewRunner(events, nil, eventstore.RunnerOptions{Wake: wake, Logger: logger})

	return &Server{cfg: cfg, logger: logger, pool: pool, http: h, events: events, wake: wake, runner: runner, InstanceID: instanceID}, nil
}

// Serve serves HTTP on ln until ctx is cancelled.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	s.logger.InfoContext(ctx, "hub listening",
		"addr", ln.Addr().String(),
		"public_url", s.cfg.HTTP.PublicURL,
		"dev", s.cfg.Dev,
		"instance_id", s.InstanceID,
	)
	bg, stop := context.WithCancel(ctx)
	defer stop()
	go func() { _ = s.wake.Run(bg) }()
	go func() {
		if err := s.runner.Run(bg); err != nil {
			s.logger.ErrorContext(bg, "reactors stopped", "error", err)
		}
	}()
	return s.http.Serve(ctx, ln)
}

// Close releases resources.
func (s *Server) Close() {
	s.pool.Close()
}

// Run builds the server, listens on cfg.HTTP.Addr and serves until ctx is cancelled.
func Run(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	s, err := New(ctx, cfg, logger)
	if err != nil {
		return err
	}
	defer s.Close()

	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", cfg.HTTP.Addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", cfg.HTTP.Addr, err)
	}
	return s.Serve(ctx, ln)
}
