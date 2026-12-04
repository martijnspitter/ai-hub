package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestServer() *Server {
	return New(slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestHealthz(t *testing.T) {
	rr := httptest.NewRecorder()
	newTestServer().Handler().ServeHTTP(rr, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", http.NoBody))
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d", rr.Code)
	}
	if rr.Header().Get(RequestIDHeader) == "" {
		t.Fatal("missing request id header")
	}
}

func TestReadyzReportsFailingCheck(t *testing.T) {
	s := newTestServer()
	s.AddReadinessCheck("ok", func(context.Context) error { return nil })
	s.AddReadinessCheck("database", func(context.Context) error { return errors.New("down") })
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/readyz", http.NoBody))
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rr.Code)
	}
	var body readiness
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Checks["database"] != "failing" || body.Checks["ok"] != "ok" {
		t.Fatalf("checks = %v", body.Checks)
	}
}

func TestInboundRequestIDIsKeptWhenValid(t *testing.T) {
	cases := map[string]bool{"abc-123": true, "bad id with spaces": false}
	for id, keep := range cases {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", http.NoBody)
		req.Header.Set(RequestIDHeader, id)
		rr := httptest.NewRecorder()
		newTestServer().Handler().ServeHTTP(rr, req)
		if got := rr.Header().Get(RequestIDHeader) == id; got != keep {
			t.Errorf("id %q kept = %v, want %v", id, got, keep)
		}
	}
}

func TestPanicBecomesProblem(t *testing.T) {
	s := newTestServer()
	s.Handle("GET /boom", http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }))
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/boom", http.NoBody))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "application/problem+json" {
		t.Fatalf("content type = %q", ct)
	}
}
