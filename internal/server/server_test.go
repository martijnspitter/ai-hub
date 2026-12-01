package server_test

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"

	"github.com/martijnspitter/ai-hub/internal/platform/config"
	"github.com/martijnspitter/ai-hub/internal/platform/testpg"
	"github.com/martijnspitter/ai-hub/internal/server"
)

func TestServeAgainstRealPostgres(t *testing.T) {
	cfg := config.Defaults()
	cfg.Dev = true
	cfg.Database.URL = testpg.Start(t)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	s, err := server.New(ctx, cfg, logger)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	defer s.Close()

	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- s.Serve(ctx, ln) }()

	base := "http://" + ln.Addr().String()
	for _, path := range []string{"/healthz", "/readyz"} {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+path, http.NoBody)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s: status %d", path, resp.StatusCode)
		}
	}

	// Restarting against the same database is a no-op for migrations and keeps the instance id.
	s2, err := server.New(ctx, cfg, logger)
	if err != nil {
		t.Fatalf("second start: %v", err)
	}
	s2.Close()
	if s2.InstanceID != s.InstanceID {
		t.Fatalf("instance id changed: %s -> %s", s.InstanceID, s2.InstanceID)
	}

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("serve: %v", err)
	}
}
