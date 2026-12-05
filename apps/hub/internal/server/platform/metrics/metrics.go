// Package metrics is a tiny Prometheus text-format (0.0.4) registry: counters, gauges, histograms and values
// collected at scrape time. It exists so the hub needs no client library for a handful of metrics.
package metrics

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Registry holds metrics and serves them.
type Registry struct {
	mu      sync.Mutex
	metrics []metric // in registration order
}

type metric interface {
	write(ctx context.Context, b *bytes.Buffer)
}

// New creates an empty registry.
func New() *Registry { return &Registry{} }

func (r *Registry) add(m metric) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.metrics = append(r.metrics, m)
}

// Handler serves the registry in Prometheus text format.
func (r *Registry) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r.mu.Lock()
		ms := append([]metric(nil), r.metrics...)
		r.mu.Unlock()
		var b bytes.Buffer
		ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
		defer cancel()
		for _, m := range ms {
			m.write(ctx, &b)
		}
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = w.Write(b.Bytes())
	})
}

// series holds one value per label combination.
type series[V any] struct {
	name, help, kind string
	labels           []string
	mu               sync.Mutex
	values           map[string]*entry[V]
}

type entry[V any] struct {
	labelValues []string
	v           V
}

func (s *series[V]) get(labelValues []string, zero func() V) *entry[V] {
	if len(labelValues) != len(s.labels) {
		panic(fmt.Sprintf("metrics: %s takes %d label values, got %d", s.name, len(s.labels), len(labelValues)))
	}
	key := strings.Join(labelValues, "\xff")
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.values[key]
	if !ok {
		e = &entry[V]{labelValues: append([]string(nil), labelValues...), v: zero()}
		s.values[key] = e
	}
	return e
}

// sorted returns the entries in label order, for stable output.
func (s *series[V]) sorted() []*entry[V] {
	out := make([]*entry[V], 0, len(s.values))
	for _, e := range s.values {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.Join(out[i].labelValues, "\xff") < strings.Join(out[j].labelValues, "\xff")
	})
	return out
}

func header(b *bytes.Buffer, name, help, kind string) {
	fmt.Fprintf(b, "# HELP %s %s\n# TYPE %s %s\n", name, escapeHelp(help), name, kind)
}

// Counter is a counter with labels.
type Counter struct{ s *series[float64] }

// Counter registers a counter.
func (r *Registry) Counter(name, help string, labels ...string) *Counter {
	c := &Counter{s: &series[float64]{name: name, help: help, kind: "counter", labels: labels, values: map[string]*entry[float64]{}}}
	r.add(c)
	return c
}

// Inc adds one.
func (c *Counter) Inc(labelValues ...string) { c.Add(1, labelValues...) }

// Add adds n (not negative).
func (c *Counter) Add(n float64, labelValues ...string) {
	e := c.s.get(labelValues, func() float64 { return 0 })
	c.s.mu.Lock()
	e.v += n
	c.s.mu.Unlock()
}

func (c *Counter) write(_ context.Context, b *bytes.Buffer) {
	header(b, c.s.name, c.s.help, "counter")
	c.s.mu.Lock()
	defer c.s.mu.Unlock()
	for _, e := range c.s.sorted() {
		writeSample(b, c.s.name, c.s.labels, e.labelValues, "", "", e.v)
	}
}

// Gauge is a gauge with labels.
type Gauge struct{ s *series[float64] }

// Gauge registers a gauge.
func (r *Registry) Gauge(name, help string, labels ...string) *Gauge {
	g := &Gauge{s: &series[float64]{name: name, help: help, kind: "gauge", labels: labels, values: map[string]*entry[float64]{}}}
	r.add(g)
	return g
}

// Inc adds one.
func (g *Gauge) Inc(labelValues ...string) { g.Add(1, labelValues...) }

// Dec subtracts one.
func (g *Gauge) Dec(labelValues ...string) { g.Add(-1, labelValues...) }

// Add adds n, which may be negative.
func (g *Gauge) Add(n float64, labelValues ...string) {
	e := g.s.get(labelValues, func() float64 { return 0 })
	g.s.mu.Lock()
	e.v += n
	g.s.mu.Unlock()
}

func (g *Gauge) write(_ context.Context, b *bytes.Buffer) {
	header(b, g.s.name, g.s.help, "gauge")
	g.s.mu.Lock()
	defer g.s.mu.Unlock()
	if len(g.s.labels) == 0 && len(g.s.values) == 0 {
		writeSample(b, g.s.name, nil, nil, "", "", 0)
		return
	}
	for _, e := range g.s.sorted() {
		writeSample(b, g.s.name, g.s.labels, e.labelValues, "", "", e.v)
	}
}

// Histogram is a histogram with labels.
type Histogram struct {
	s       *series[*hist]
	buckets []float64
}

type hist struct {
	counts []uint64 // per bucket, not cumulative
	count  uint64
	sum    float64
}

// Histogram registers a histogram with the given upper bounds (ascending).
func (r *Registry) Histogram(name, help string, buckets []float64, labels ...string) *Histogram {
	h := &Histogram{buckets: buckets, s: &series[*hist]{name: name, help: help, kind: "histogram", labels: labels, values: map[string]*entry[*hist]{}}}
	r.add(h)
	return h
}

// Observe records one value.
func (h *Histogram) Observe(v float64, labelValues ...string) {
	e := h.s.get(labelValues, func() *hist { return &hist{counts: make([]uint64, len(h.buckets))} })
	h.s.mu.Lock()
	defer h.s.mu.Unlock()
	for i, ub := range h.buckets {
		if v <= ub {
			e.v.counts[i]++
			break
		}
	}
	e.v.count++
	e.v.sum += v
}

func (h *Histogram) write(_ context.Context, b *bytes.Buffer) {
	header(b, h.s.name, h.s.help, "histogram")
	h.s.mu.Lock()
	defer h.s.mu.Unlock()
	for _, e := range h.s.sorted() {
		var cum uint64
		for i, ub := range h.buckets {
			cum += e.v.counts[i]
			writeSample(b, h.s.name+"_bucket", h.s.labels, e.labelValues, "le", formatFloat(ub), float64(cum))
		}
		writeSample(b, h.s.name+"_bucket", h.s.labels, e.labelValues, "le", "+Inf", float64(e.v.count))
		writeSample(b, h.s.name+"_sum", h.s.labels, e.labelValues, "", "", e.v.sum)
		writeSample(b, h.s.name+"_count", h.s.labels, e.labelValues, "", "", float64(e.v.count))
	}
}

// Sample is one value of a collected gauge.
type Sample struct {
	Labels map[string]string
	Value  float64
}

type collected struct {
	name, help string
	fn         func(context.Context) []Sample
}

// Collect registers a gauge whose samples are computed at every scrape (a query, a queue length). A failing
// collector returns no samples; the scrape still works.
func (r *Registry) Collect(name, help string, fn func(context.Context) []Sample) {
	r.add(&collected{name: name, help: help, fn: fn})
}

func (c *collected) write(ctx context.Context, b *bytes.Buffer) {
	header(b, c.name, c.help, "gauge")
	samples := c.fn(ctx)
	for _, s := range samples {
		keys := make([]string, 0, len(s.Labels))
		for k := range s.Labels {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		vals := make([]string, len(keys))
		for i, k := range keys {
			vals[i] = s.Labels[k]
		}
		writeSample(b, c.name, keys, vals, "", "", s.Value)
	}
}

func writeSample(b *bytes.Buffer, name string, labels, values []string, extraKey, extraVal string, v float64) {
	b.WriteString(name)
	if len(labels) > 0 || extraKey != "" {
		b.WriteByte('{')
		for i, l := range labels {
			if i > 0 {
				b.WriteByte(',')
			}
			fmt.Fprintf(b, `%s="%s"`, l, escapeLabel(values[i]))
		}
		if extraKey != "" {
			if len(labels) > 0 {
				b.WriteByte(',')
			}
			fmt.Fprintf(b, `%s="%s"`, extraKey, extraVal)
		}
		b.WriteByte('}')
	}
	b.WriteByte(' ')
	b.WriteString(formatFloat(v))
	b.WriteByte('\n')
}

func formatFloat(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }

func escapeLabel(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`).Replace(s)
}

func escapeHelp(s string) string { return strings.NewReplacer(`\`, `\\`, "\n", `\n`).Replace(s) }
