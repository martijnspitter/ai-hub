package server_test

// Measurements for #511 (docs/reviews/2026-12/measurements.md): the cost of SSE fan-out and of Rebuild under the
// append lock. They are benchmarks, so `make test-go` (which runs tests only in effect: go test without -bench)
// skips them; `make bench` runs them. They start a real hub and a real Postgres (Docker).

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

var benchKeys atomic.Int64

func benchKey() string { return fmt.Sprintf("bench-%d", benchKeys.Add(1)) }

// benchHub starts a dev hub on a fresh database and returns its base URL and a pool on the same database.
func benchHub(b *testing.B) (string, *pgxpool.Pool) {
	b.Helper()
	url := testpg.Database(b)
	cfg := config.Defaults()
	cfg.Dev = true
	cfg.Database.URL = url
	cfg.DataDir = b.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	s, err := server.New(ctx, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		cancel()
		b.Fatal(err)
	}
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		cancel()
		b.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- s.Serve(ctx, ln) }()
	b.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			b.Error(err)
		}
		s.Close()
	})
	pool, err := db.Open(context.Background(), url)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(pool.Close)
	return "http://" + ln.Addr().String(), pool
}

// benchPerson signs a person in and returns a client for them.
func benchPerson(b *testing.B, base, email, name string) *client.ClientWithResponses {
	b.Helper()
	anon, err := client.NewClientWithResponses(base+"/v1", client.WithCredentials(client.Credentials{}))
	if err != nil {
		b.Fatal(err)
	}
	n := name
	resp, err := anon.CreateDevTokenWithResponse(context.Background(),
		client.DevTokenRequest{Email: openapi_types.Email(email), DisplayName: &n})
	if err != nil || resp.JSON201 == nil {
		b.Fatalf("sign in: %v", err)
	}
	c, err := client.NewClientWithResponses(base+"/v1", client.WithCredentials(client.Credentials{Token: resp.JSON201.Token}))
	if err != nil {
		b.Fatal(err)
	}
	return c
}

func benchPost(c *client.ClientWithResponses, channel, body string) error {
	resp, err := c.PostMessageWithResponse(context.Background(), channel, &client.PostMessageParams{IdempotencyKey: benchKey()},
		client.PostMessageRequest{Body: body})
	if err != nil {
		return err
	}
	if resp.JSON201 == nil {
		return fmt.Errorf("post_message: %d %s", resp.StatusCode(), resp.Body)
	}
	return nil
}

func benchHead(b *testing.B, pool *pgxpool.Pool) int64 {
	b.Helper()
	var seq int64
	if err := pool.QueryRow(context.Background(), "SELECT coalesce(max(seq), 0) FROM events").Scan(&seq); err != nil {
		b.Fatal(err)
	}
	return seq
}

// transactions is how many transactions the database has finished (every autocommit statement is one). Postgres
// flushes an idle connection's statistics only after about 10 s, so wait before reading.
func transactions(b *testing.B, pool *pgxpool.Pool) int64 {
	b.Helper()
	time.Sleep(11 * time.Second)
	var n int64
	if err := pool.QueryRow(context.Background(),
		"SELECT xact_commit + xact_rollback FROM pg_stat_database WHERE datname = current_database()").Scan(&n); err != nil {
		b.Fatal(err)
	}
	return n - 1 // this query itself
}

// cpu is the CPU time (user + system) this process has used: the hub and the clients, which share it here.
func cpu() time.Duration {
	var ru syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	return sorted[min(len(sorted)-1, int(float64(len(sorted))*p))]
}

// BenchmarkSSEFanout posts b.N events one at a time to a hub with N open streams and waits until every stream has
// it: the delivery latency (from before the POST to the last of the streams), the database transactions per event
// (against an idle window of the same streams, so heartbeats don't count), and the CPU the process spent per event.
func BenchmarkSSEFanout(b *testing.B) {
	for _, streams := range []int{0, 10, 50} {
		b.Run(fmt.Sprintf("streams=%d", streams), func(b *testing.B) { benchFanout(b, streams) })
	}
}

func benchFanout(b *testing.B, streams int) {
	base, pool := benchHub(b)
	anna := benchPerson(b, base, "anna@acme.test", "Anna")
	if resp, err := anna.CreateChannelWithResponse(context.Background(), &client.CreateChannelParams{IdempotencyKey: benchKey()},
		client.CreateChannelRequest{Name: "dev"}); err != nil || resp.JSON201 == nil {
		b.Fatalf("create_channel: %v", err)
	}

	// Each stream reports the time its copy of a message arrived, as the time since the message was made.
	arrived := make(chan time.Duration, streams*4+1)
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	for i := range streams {
		person := anna
		if i%2 == 1 { // half the streams are other people, so Visibility is decided per stream
			person = benchPerson(b, base, fmt.Sprintf("p%d@acme.test", i), fmt.Sprintf("Person %d", i))
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = client.FollowEvents(ctx, person.ClientInterface, benchHead(b, pool), func(e client.Event) error {
				if e.Type != "message.posted" {
					return nil
				}
				body, _ := e.Payload["body"].(string)
				sent, err := strconv.ParseInt(body, 10, 64)
				if err == nil {
					arrived <- time.Duration(time.Now().UnixNano() - sent)
				}
				return nil
			})
		}()
	}
	b.Cleanup(func() { cancel(); wg.Wait() })

	// post returns how long the POST took and how long until the last stream had the event (both from before the POST).
	post := func() (posted, delivered time.Duration) {
		start := time.Now()
		if err := benchPost(anna, "dev", strconv.FormatInt(start.UnixNano(), 10)); err != nil {
			b.Fatal(err)
		}
		posted = time.Since(start)
		for range streams {
			select {
			case d := <-arrived:
				delivered = max(delivered, d)
			case <-time.After(30 * time.Second):
				b.Fatal("a stream never got the event")
			}
		}
		return posted, max(delivered, posted)
	}
	post() // warm-up: every stream is subscribed once it has the first event

	// An idle window longer than the 20 s heartbeat: what the open streams cost with nothing happening.
	const idle = 22 * time.Second
	txIdle := transactions(b, pool)
	cpuIdle := cpu()
	time.Sleep(idle)
	txIdle = transactions(b, pool) - txIdle
	cpuIdle = cpu() - cpuIdle
	headBefore := benchHead(b, pool)
	tx0 := transactions(b, pool)
	cpu0 := cpu()
	var latencies, posts []time.Duration
	b.ResetTimer()
	for range b.N {
		posted, delivered := post()
		posts = append(posts, posted)
		latencies = append(latencies, delivered)
	}
	b.StopTimer()
	cpuUsed := cpu() - cpu0
	tx := transactions(b, pool) - tx0
	events := benchHead(b, pool) - headBefore

	b.ReportMetric(float64(txIdle)/idle.Seconds(), "idle-tx/s")
	b.ReportMetric(float64(cpuIdle.Milliseconds())/idle.Seconds(), "idle-cpu-ms/s")
	slices.Sort(latencies)
	slices.Sort(posts)
	b.ReportMetric(float64(percentile(latencies, 0.5).Microseconds())/1000, "p50-ms")
	b.ReportMetric(float64(percentile(latencies, 0.95).Microseconds())/1000, "p95-ms")
	b.ReportMetric(float64(percentile(posts, 0.5).Microseconds())/1000, "post-p50-ms")
	b.ReportMetric(float64(tx)/float64(b.N), "tx/post")
	b.ReportMetric(float64(events)/float64(b.N), "events/post")
	b.ReportMetric(float64(cpuUsed.Microseconds())/1000/float64(b.N), "cpu-ms/post")
}

// BenchmarkRebuild replays logs of 10k and 100k events into the read models and measures events/s and how long
// a writer waits for the append lock meanwhile. Run it with -benchtime=1x: building the log is the slow part.
func BenchmarkRebuild(b *testing.B) {
	base, pool := benchHub(b)
	anna := benchPerson(b, base, "anna@acme.test", "Anna") // the first person: admin
	if resp, err := anna.CreateChannelWithResponse(context.Background(), &client.CreateChannelParams{IdempotencyKey: benchKey()},
		client.CreateChannelRequest{Name: "dev"}); err != nil || resp.JSON201 == nil {
		b.Fatalf("create_channel: %v", err)
	}
	for _, target := range []int64{10_000, 100_000} {
		b.Run(fmt.Sprintf("events=%d", target), func(b *testing.B) {
			grow(b, pool, anna, target)
			b.ResetTimer()
			for range b.N {
				benchRebuild(b, pool, anna)
			}
		})
	}
}

// grow posts messages (16 at a time) until the log holds target events.
func grow(b *testing.B, pool *pgxpool.Pool, c *client.ClientWithResponses, target int64) {
	b.Helper()
	b.StopTimer()
	defer b.StartTimer()
	for {
		missing := target - benchHead(b, pool)
		if missing <= 0 {
			return
		}
		var next atomic.Int64
		var wg sync.WaitGroup
		for range 16 {
			wg.Go(func() {
				for next.Add(1) <= missing {
					if err := benchPost(c, "dev", "some words to project, about as long as a status update from an agent"); err != nil {
						b.Error(err)
						return
					}
				}
			})
		}
		wg.Wait()
		if b.Failed() {
			b.FailNow()
		}
	}
}

func benchRebuild(b *testing.B, pool *pgxpool.Pool, c *client.ClientWithResponses) {
	b.Helper()
	events := benchHead(b, pool)

	// A writer and a reader running the whole time; their slowest request says how long the lock held them up.
	var slowestWrite, slowestRead atomic.Int64
	var writes atomic.Int64
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			start := time.Now()
			if err := benchPost(c, "dev", "written during the rebuild"); err != nil {
				b.Error(err)
				return
			}
			writes.Add(1)
			slowestWrite.Store(max(slowestWrite.Load(), int64(time.Since(start))))
		}
	})
	wg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			start := time.Now()
			if _, err := c.GetBootstrapWithResponse(context.Background(), &client.GetBootstrapParams{}); err != nil {
				b.Error(err)
				return
			}
			slowestRead.Store(max(slowestRead.Load(), int64(time.Since(start))))
			time.Sleep(20 * time.Millisecond)
		}
	})
	time.Sleep(200 * time.Millisecond) // both are running

	cpu0 := cpu()
	start := time.Now()
	resp, err := c.RebuildProjectionsWithResponse(context.Background(), &client.RebuildProjectionsParams{IdempotencyKey: benchKey()},
		client.RebuildProjectionsRequest{Projection: "all"})
	took := time.Since(start)
	cpuUsed := cpu() - cpu0
	close(stop)
	wg.Wait()
	if err != nil || resp.JSON200 == nil {
		b.Fatalf("rebuild: %v %s", err, resp.Body)
	}
	b.ReportMetric(float64(resp.JSON200.Events)/took.Seconds(), "events/s")
	b.ReportMetric(float64(took.Milliseconds()), "rebuild-ms")
	b.ReportMetric(float64(slowestWrite.Load())/1e6, "slowest-write-ms")
	b.ReportMetric(float64(slowestRead.Load())/1e6, "slowest-read-ms")
	b.ReportMetric(float64(cpuUsed.Milliseconds()), "cpu-ms")
	b.ReportMetric(float64(events), "log-events")
}
