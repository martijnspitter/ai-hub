package metrics_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/metrics"
)

func scrape(t *testing.T, r *metrics.Registry) string {
	t.Helper()
	rec := httptest.NewRecorder()
	r.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", http.NoBody))
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/plain; version=0.0.4") {
		t.Fatalf("scrape: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	return rec.Body.String()
}

func TestTextFormat(t *testing.T) {
	r := metrics.New()
	c := r.Counter("hub_things_total", "Things done.", "operation", "status")
	c.Inc("post_message", "200")
	c.Inc("post_message", "200")
	c.Add(3, "get_thread", "404")
	g := r.Gauge("hub_open", "Open things.")
	g.Inc()
	g.Inc()
	g.Dec()
	h := r.Histogram("hub_took_seconds", "Time taken.", []float64{0.1, 1}, "operation")
	h.Observe(0.05, "a")
	h.Observe(0.5, "a")
	h.Observe(5, "a")
	r.Collect("hub_lag", "Lag.", func(context.Context) []metrics.Sample {
		return []metrics.Sample{{Labels: map[string]string{"reactor": `we"ird\`}, Value: 7}}
	})

	out := scrape(t, r)
	for _, want := range []string{
		"# HELP hub_things_total Things done.\n# TYPE hub_things_total counter\n",
		`hub_things_total{operation="get_thread",status="404"} 3` + "\n",
		`hub_things_total{operation="post_message",status="200"} 2` + "\n",
		"# TYPE hub_open gauge\nhub_open 1\n",
		"# TYPE hub_took_seconds histogram\n",
		`hub_took_seconds_bucket{operation="a",le="0.1"} 1` + "\n",
		`hub_took_seconds_bucket{operation="a",le="1"} 2` + "\n",
		`hub_took_seconds_bucket{operation="a",le="+Inf"} 3` + "\n",
		`hub_took_seconds_sum{operation="a"} 5.55` + "\n",
		`hub_took_seconds_count{operation="a"} 3` + "\n",
		"# TYPE hub_lag gauge\n" + `hub_lag{reactor="we\"ird\\"} 7` + "\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}
