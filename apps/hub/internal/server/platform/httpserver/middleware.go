package httpserver

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"runtime/debug"
	"sync"
	"time"
)

// RequestIDHeader carries the request id in both directions.
const RequestIDHeader = "X-Request-ID"

type ctxKey int

const (
	requestIDKey ctxKey = iota
	requestHostKey
	requestInfoKey
)

// Request is what the access log and the observer know about a finished request. Never a body, a header or a query.
type Request struct {
	Method    string
	Path      string
	Operation string // the API operationId, "" when the request matched none (web app, health, unknown routes)
	ActorKind string // person, agent, runner, session; "" for anonymous requests
	Status    int
	Duration  time.Duration
	RequestID string
}

// requestInfo is filled in by whatever knows the operation and the actor while the request runs.
type requestInfo struct {
	mu                   sync.Mutex
	operation, actorKind string
}

// Annotate says which operation a request is and who calls it, for the access log and the observer. A no-op outside
// a request served by Server.
func Annotate(ctx context.Context, operation, actorKind string) {
	info, _ := ctx.Value(requestInfoKey).(*requestInfo)
	if info == nil {
		return
	}
	info.mu.Lock()
	defer info.mu.Unlock()
	info.operation, info.actorKind = operation, actorKind
}

var validRequestID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// RequestID returns the request id stored in ctx, or "".
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string)
	return id
}

// RequestHost returns the Host the request was sent to (e.g. localhost:8080), or "". Handlers that build absolute
// URLs from it must check it: clients choose it.
func RequestHost(ctx context.Context) string {
	host, _ := ctx.Value(requestHostKey).(string)
	return host
}

func requestHost(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestHostKey, r.Host)))
	})
}

func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(RequestIDHeader)
		if !validRequestID.MatchString(id) {
			id = newRequestID()
		}
		w.Header().Set(RequestIDHeader, id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey, id)))
	})
}

func newRequestID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// statusRecorder captures the status code; Unwrap keeps http.ResponseController (flush for SSE) working.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func accessLog(logger *slog.Logger, observer func(Request), next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		info := &requestInfo{}
		r = r.WithContext(context.WithValue(r.Context(), requestInfoKey, info))
		rec := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(rec, r)
		info.mu.Lock()
		operation, actorKind := info.operation, info.actorKind
		info.mu.Unlock()
		status := rec.status
		if status == 0 {
			status = http.StatusOK
		}
		req := Request{
			Method: r.Method, Path: r.URL.Path, Operation: operation, ActorKind: actorKind, Status: status,
			Duration: time.Since(start), RequestID: RequestID(r.Context()),
		}
		level := slog.LevelInfo
		if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
			level = slog.LevelDebug
		}
		// Only what is listed here: never the body, headers (Authorization, cookies) or the query string, which
		// may carry a token.
		attrs := []any{
			"method", req.Method, "path", req.Path, "status", req.Status,
			"duration_ms", float64(req.Duration.Microseconds()) / 1000, "request_id", req.RequestID,
		}
		if operation != "" {
			attrs = append(attrs, "operation", operation)
		}
		if actorKind != "" {
			attrs = append(attrs, "actor_kind", actorKind)
		}
		logger.Log(r.Context(), level, "http request", attrs...)
		if observer != nil {
			observer(req)
		}
	})
}

func recoverer(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			if err, ok := rec.(error); ok && errors.Is(err, http.ErrAbortHandler) {
				panic(rec)
			}
			id := RequestID(r.Context())
			logger.ErrorContext(r.Context(), "panic in handler", "panic", rec, "request_id", id, "stack", string(debug.Stack()))
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"type":"about:blank","title":"Internal Server Error","status":500,"code":"internal",` +
				`"hint":"Retry the request. If it keeps failing, report request id ` + id + `."}`))
		}()
		next.ServeHTTP(w, r)
	})
}
