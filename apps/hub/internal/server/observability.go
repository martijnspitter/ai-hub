package server

import (
	"context"
	"net"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/httpserver"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/metrics"
)

// Metrics (#294): what an operator of a hosted hub watches. Prometheus text format, from the stdlib registry in
// platform/metrics. Label values are bounded: operation ids from the spec, status codes, reactor names. Never a
// path, an id or an actor.
//
//	hub_http_requests_total{operation,status}          requests served ("none": not an API operation)
//	hub_http_request_duration_seconds{operation}       latency histogram
//	hub_sse_connections                                open event streams
//	hub_events_appended_total                          events written to the log
//	hub_reactor_lag_events{reactor}                    events a reactor still has to process
//	hub_inbox_long_poll_waiters                        agents waiting in `hub inbox next --wait`
//	hub_runners_online                                 runners connected (not revoked, not offline)
type observability struct {
	reg      *metrics.Registry
	requests *metrics.Counter
	duration *metrics.Histogram
	streams  *metrics.Gauge
	appended *metrics.Counter
	waiters  *metrics.Gauge
}

func newObservability() *observability {
	reg := metrics.New()
	return &observability{
		reg:      reg,
		requests: reg.Counter("hub_http_requests_total", "HTTP requests served, by API operation and status code.", "operation", "status"),
		duration: reg.Histogram("hub_http_request_duration_seconds", "HTTP request latency by API operation (streams count when they end).",
			[]float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30}, "operation"),
		streams:  reg.Gauge("hub_sse_connections", "Open event streams (SSE)."),
		appended: reg.Counter("hub_events_appended_total", "Events appended to the event log."),
		waiters:  reg.Gauge("hub_inbox_long_poll_waiters", "Agents waiting for an inbox item in a long poll."),
	}
}

// observeRequest is the httpserver observer: one count and one latency per request.
func (o *observability) observeRequest(r httpserver.Request) {
	op := r.Operation
	if op == "" {
		op = "none"
	}
	o.requests.Inc(op, statusLabel(r.Status))
	o.duration.Observe(r.Duration.Seconds(), op)
}

func statusLabel(status int) string {
	return string([]byte{byte('0' + status/100%10), byte('0' + status/10%10), byte('0' + status%10)})
}

// collectFromDatabase registers the gauges read at scrape time.
func (o *observability) collectFromDatabase(pool *pgxpool.Pool) {
	o.reg.Collect("hub_reactor_lag_events", "Events each reactor still has to process (head of the log minus its checkpoint).",
		func(ctx context.Context) []metrics.Sample {
			rows, err := pool.Query(ctx, `SELECT name, greatest((SELECT coalesce(max(seq), 0) FROM events) - seq, 0) FROM reactor_checkpoints ORDER BY name`)
			if err != nil {
				return nil
			}
			defer rows.Close()
			var out []metrics.Sample
			for rows.Next() {
				var name string
				var lag int64
				if rows.Scan(&name, &lag) == nil {
					out = append(out, metrics.Sample{Labels: map[string]string{"reactor": name}, Value: float64(lag)})
				}
			}
			return out
		})
	o.reg.Collect("hub_runners_online", "Runners that are connected: not revoked and not offline.",
		func(ctx context.Context) []metrics.Sample {
			var n int64
			if pool.QueryRow(ctx, `SELECT count(*) FROM runners WHERE revoked_at IS NULL AND presence <> 'offline'`).Scan(&n) != nil {
				return nil
			}
			return []metrics.Sample{{Value: float64(n)}}
		})
}

// annotateRequests tells the access log and the metrics which operation a request is and who calls it. It runs
// first, so requests an operation refuses (no credentials, incompatible client) are counted under their operation.
func annotateRequests() api.StrictMiddlewareFunc {
	return func(next api.StrictHandlerFunc, operationID string) api.StrictHandlerFunc {
		name := snakeOperation(operationID)
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request, req any) (any, error) {
			kind := ""
			if a, ok := auth.FromContext(ctx); ok {
				kind = actorKind(a)
			}
			httpserver.Annotate(ctx, name, kind)
			return next(ctx, w, r, req)
		}
	}
}

// actorKind is how the request log names the caller: what its token is, never who it is.
func actorKind(a auth.Actor) string {
	switch {
	case a.Session != nil:
		return "session"
	case a.RunnerID != "":
		return "runner"
	case a.Credential != "":
		return string(a.Credential)
	}
	return ""
}

// snakeOperation maps a generated operation name (GetServerInfo) back to the spec's operationId (get_server_info).
func snakeOperation(name string) string {
	out := make([]byte, 0, len(name)+4)
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c >= 'A' && c <= 'Z' {
			if i > 0 {
				out = append(out, '_')
			}
			c += 'a' - 'A'
		}
		out = append(out, c)
	}
	return string(out)
}

// MetricsHandler serves GET /metrics.
func (s *Server) MetricsHandler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", s.obs.reg.Handler())
	return mux
}

// ServeMetrics serves /metrics on ln, an internal address, until ctx is cancelled. Nothing is served on the public
// port. To put metrics behind admin auth on the main port instead, drop this and the listener in Run, and mount
// `h.Handle("GET /metrics", …)` in New behind a wrapper that requires an admin's person token.
func (s *Server) ServeMetrics(ctx context.Context, ln net.Listener) error {
	srv := &http.Server{Handler: s.MetricsHandler(), ReadHeaderTimeout: 10 * time.Second}
	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ln) }()
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		grace, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		return srv.Shutdown(grace)
	}
}
