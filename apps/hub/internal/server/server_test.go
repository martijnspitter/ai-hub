package server_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func TestServeAgainstRealPostgres(t *testing.T) {
	t.Parallel()
	cfg := config.Defaults()
	cfg.Dev = true
	cfg.Database.URL = testpg.Database(t)
	cfg.DataDir = t.TempDir()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	s, err := server.New(ctx, cfg, logger)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	defer s.Close()
	if !s.ReconcilesInBackground() {
		t.Fatal("a hub built without options doesn't reconcile linked items in the background")
	}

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

	// The spec-first API: generated Go client against the generated server.
	c, err := client.NewClientWithResponses(base + "/v1")
	if err != nil {
		t.Fatal(err)
	}
	info, err := c.GetServerInfoWithResponse(ctx)
	if err != nil {
		t.Fatalf("get_server_info: %v", err)
	}
	if info.JSON200 == nil || !info.JSON200.Dev || info.JSON200.InstanceId.String() != s.InstanceID || info.JSON200.ApiVersion == "" {
		t.Fatalf("get_server_info: status %d, body %s", info.StatusCode(), info.Body)
	}
	spec, err := c.GetOpenapiSpecWithResponse(ctx)
	if err != nil || spec.JSON200 == nil || (*spec.JSON200)["openapi"] != "3.1.0" {
		t.Fatalf("get_openapi_spec: %v, status %d", err, spec.StatusCode())
	}

	// Unknown operations return a problem, not plain text.
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/nope", http.NoBody)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var p client.Problem
	_ = json.NewDecoder(resp.Body).Decode(&p)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound || resp.Header.Get("Content-Type") != "application/problem+json" || p.Code != "not_found" || p.Hint == nil {
		t.Fatalf("unknown route: status %d, content type %q, problem %+v", resp.StatusCode, resp.Header.Get("Content-Type"), p)
	}

	// Built without options, the hub checked and offers the hub extension it embeds (other tests hand it in).
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	commands, err := anna.ListCommandsWithResponse(ctx)
	if err != nil || commands.JSON200 == nil || len(commands.JSON200.Data) == 0 || commands.JSON200.Data[0].ExtensionId != "hub" {
		t.Fatalf("list_commands: %v, status %d, body %s", err, commands.StatusCode(), commands.Body)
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

// embedded is what a hub reads from the binary, read once for the test binary: the same for every hub, and reading and
// checking it costs a test that starts one a third of a second of CPU under the race detector (#880).
// TestServeAgainstRealPostgres covers a hub that reads it itself.
var embedded = sync.OnceValues(server.LoadEmbedded)

func withEmbedded(t *testing.T) server.Option {
	t.Helper()
	e, err := embedded()
	if err != nil {
		t.Fatal(err)
	}
	return server.WithEmbedded(e)
}

// startServer runs a hub against a fresh database and returns its base URL.
func startServer(t *testing.T, dev bool) string {
	t.Helper()
	base, _ := startServerOn(t, dev, testpg.Database(t))
	return base
}

// startServerOn runs a hub against databaseURL and returns its base URL and a func that stops it
// (waiting for Serve to return); the test's cleanup stops it too.
func startServerOn(t *testing.T, dev bool, databaseURL string) (string, func()) {
	t.Helper()
	return startServerWith(t, dev, databaseURL, func(*config.Config) {})
}

// startServerWith is startServerOn with configure changing the configuration first.
func startServerWith(t *testing.T, dev bool, databaseURL string, configure func(*config.Config)) (string, func()) {
	t.Helper()
	return startServerOptions(t, dev, databaseURL, configure)
}

// startServerOptions is startServerWith with server options (what only a test reaches, like the push client).
func startServerOptions(t *testing.T, dev bool, databaseURL string, configure func(*config.Config), opts ...server.Option) (string, func()) {
	t.Helper()
	cfg := config.Defaults()
	cfg.Dev = dev
	cfg.Database.URL = databaseURL
	cfg.DataDir = t.TempDir()
	configure(&cfg) // a test that restarts a hub, or reads the data directory, sets cfg.DataDir itself
	ctx, cancel := context.WithCancel(context.Background())
	// No background reconciliation: a test that reconciles reconciles by hand (reconcileNow), and a tick between its
	// setup and its own pass would take what it expects to find (#745).
	opts = append([]server.Option{server.WithoutReconcileLoop(), withEmbedded(t)}, opts...)
	s, err := server.New(ctx, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), opts...)
	if err != nil {
		cancel()
		t.Fatalf("new server: %v", err)
	}
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- s.Serve(ctx, ln) }()
	var once sync.Once
	stop := func() {
		once.Do(func() {
			cancel()
			if err := <-done; err != nil {
				t.Error(err)
			}
			s.Close()
		})
	}
	t.Cleanup(stop)
	base := "http://" + ln.Addr().String()
	servers.Store(base, s)
	return base, stop
}

// servers are the servers tests started, by base URL: a test that needs a sweep now (expireNow) reaches its server.
var servers sync.Map

// expireNow runs the hub's expiry sweep (asks, scope requests) now and returns what it ended.
func expireNow(t *testing.T, base string) int {
	t.Helper()
	s, ok := servers.Load(base)
	if !ok {
		t.Fatalf("no server at %s", base)
	}
	n, err := s.(*server.Server).ExpireAsks(context.Background())
	if err != nil {
		t.Fatalf("expire asks: %v", err)
	}
	return n
}
