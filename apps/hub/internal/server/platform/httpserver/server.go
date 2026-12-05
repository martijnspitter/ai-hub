// Package httpserver provides the hub's HTTP server: routing, middleware, health and readiness.
package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"sort"
	"sync"
	"time"
)

// Check reports whether a dependency is ready. It must respect ctx.
type Check func(ctx context.Context) error

// Server is the hub's HTTP server.
type Server struct {
	mux    *http.ServeMux
	logger *slog.Logger

	mu       sync.RWMutex
	checks   map[string]Check
	observer func(Request)
}

// Observe calls fn after every request, with what the access log line says (metrics). Set it before serving.
func (s *Server) Observe(fn func(Request)) { s.observer = fn }

// New creates a server with /healthz and /readyz registered.
func New(logger *slog.Logger) *Server {
	s := &Server{mux: http.NewServeMux(), logger: logger, checks: map[string]Check{}}
	s.mux.HandleFunc("GET /healthz", s.healthz)
	s.mux.HandleFunc("GET /readyz", s.readyz)
	return s
}

// AddReadinessCheck registers a named check used by /readyz.
func (s *Server) AddReadinessCheck(name string, c Check) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.checks[name] = c
}

// Handle registers a handler on the server's mux (Go 1.22+ patterns).
func (s *Server) Handle(pattern string, h http.Handler) {
	s.mux.Handle(pattern, h)
}

// Handler returns the mux wrapped in the standard middleware chain.
func (s *Server) Handler() http.Handler {
	return requestID(requestHost(accessLog(s.logger, s.observer, recoverer(s.logger, s.mux))))
}

type stoppingKey struct{}

// Stopping returns a channel that is closed when the server starts shutting down. Shutdown waits for handlers to
// return but doesn't cancel their contexts, so long-lived handlers (the SSE stream) must return when it closes.
func Stopping(ctx context.Context) <-chan struct{} {
	ch, _ := ctx.Value(stoppingKey{}).(chan struct{})
	return ch
}

// Serve serves on ln until ctx is cancelled, then shuts down gracefully.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	stopping := make(chan struct{})
	srv := &http.Server{
		Handler: s.Handler(),
		BaseContext: func(net.Listener) context.Context {
			return context.WithValue(context.Background(), stoppingKey{}, stopping)
		},
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
		// No WriteTimeout: SSE streams are long-lived (ADR-0016).
		ErrorLog: slog.NewLogLogger(s.logger.Handler(), slog.LevelWarn),
	}
	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ln) }()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
		defer cancel()
		s.logger.InfoContext(ctx, "shutting down")
		close(stopping)
		return srv.Shutdown(shutdownCtx)
	}
}

func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type readiness struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks"`
}

func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	names := make([]string, 0, len(s.checks))
	for name := range s.checks {
		names = append(names, name)
	}
	s.mu.RUnlock()
	sort.Strings(names)

	res := readiness{Status: "ready", Checks: map[string]string{}}
	for _, name := range names {
		s.mu.RLock()
		check := s.checks[name]
		s.mu.RUnlock()
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		err := check(ctx)
		cancel()
		if err != nil {
			res.Status = "not_ready"
			res.Checks[name] = "failing"
			s.logger.WarnContext(r.Context(), "readiness check failed", "check", name, "error", err)
			continue
		}
		res.Checks[name] = "ok"
	}
	status := http.StatusOK
	if res.Status != "ready" {
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, res)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
