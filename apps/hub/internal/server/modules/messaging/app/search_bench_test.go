package app_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
)

// TestSearchLatencyOnGeneratedData is the on-demand benchmark of #288 (target: p95 under 100 ms on 1M messages; it logs what is over, it doesn't fail). It is not
// part of `make check`; run it with
//
//	SEARCH_BENCH=1 go test ./internal/server/modules/messaging/app -run TestSearchLatencyOnGeneratedData -v -timeout 30m
//
// SEARCH_BENCH_ROWS changes the size (default 1000000). The data is generated in the read model with SQL: one channel, a
// few direct conversations, five messages a thread, words drawn from 5000 with Zipf's law, like natural text (w0 is in about 60% of the messages: a stop word), and one rare
// code in a thousand messages. It measures the query itself, the scope included (a person, and a `thread` session).
func TestSearchLatencyOnGeneratedData(t *testing.T) {
	if os.Getenv("SEARCH_BENCH") == "" {
		t.Skip("on-demand benchmark: set SEARCH_BENCH=1")
	}
	rows := 1_000_000
	if v, err := strconv.Atoi(os.Getenv("SEARCH_BENCH_ROWS")); err == nil && v > 0 {
		rows = v
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, testpg.Database(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool, slog.New(slog.NewTextHandler(io.Discard, nil))); err != nil {
		t.Fatal(err)
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	start := time.Now()
	exec(`INSERT INTO spaces (id, kind, name, created_by, created_at, last_seq) VALUES ('spc_chan', 'channel', 'bench', 'usr_a', now(), $1)`, rows)
	for i := 0; i < 20; i++ {
		id := fmt.Sprintf("spc_dm%d", i)
		exec(`INSERT INTO spaces (id, kind, created_by, created_at, last_seq) VALUES ($1, 'direct', 'usr_a', now(), 0)`, id)
		exec(`INSERT INTO space_members (space_id, actor_id, joined_at) VALUES ($1, 'usr_a', now()), ($1, $2, now())`, id, fmt.Sprintf("usr_x%d", i))
	}
	// Thread k has messages 5k+1 … 5k+5; one in five threads is in a direct conversation (the sixteenth part of the
	// 20 conversations is Anna's: usr_a is in all of them, so a person sees everything but a stranger sees only the channel).
	exec(`INSERT INTO messages (id, thread_id, space_id, author_id, body, created_at, seq)
		SELECT 'msg_' || i, 'msg_' || (i - (i - 1) % 5),
		       CASE WHEN ((i - 1) / 5) % 5 = 0 THEN 'spc_dm' || (((i - 1) / 5) % 20) ELSE 'spc_chan' END,
		       'usr_a',
		       (SELECT string_agg('w' || (floor(power(5000, random()))::int - 1), ' ') FROM generate_series(1, 12) WHERE i > 0)
		         || CASE WHEN i % 1000 = 0 THEN ' see ENG-' || (i / 1000) ELSE '' END,
		       now() - (i * interval '1 second'), i
		FROM generate_series(1, $1) AS i`, rows)
	exec(`INSERT INTO threads (id, space_id, reply_count, last_activity_at, last_seq)
		SELECT m.id, m.space_id, 4, m.created_at, m.seq + 4 FROM messages m WHERE m.id = m.thread_id`)
	exec(`ANALYZE`)
	t.Logf("generated %d messages in %s", rows, time.Since(start).Round(time.Second))

	person := store.SearchThreadsParams{Broad: true, UnitA: []string{"usr_a"}, UnitB: []string{"usr_a"}, MoreUnits: []string{}, OwnThreads: []string{}, AuthorIds: []string{}, Code1: "%", Code2: "%", Code3: "%", MaxRows: 11, Candidates: app.SearchCandidates}
	stranger := person
	stranger.UnitA, stranger.UnitB = []string{"usr_s"}, []string{"usr_s"}
	session := person // a `thread` session: the agent's unit and a trigger who can't see the direct conversations
	session.UnitB = []string{"usr_s"}
	session.OwnThreads = []string{"msg_1"}

	cases := []struct {
		name  string
		who   store.SearchThreadsParams
		query func(p *store.SearchThreadsParams)
	}{
		{"stop word (60% of messages)", person, func(p *store.SearchThreadsParams) { p.Tsq = "w0" }},
		{"common word (10%)", person, func(p *store.SearchThreadsParams) { p.Tsq = "w9" }},
		{"two common words", person, func(p *store.SearchThreadsParams) { p.Tsq = "w9 w14" }},
		{"mid-frequency word (1%)", person, func(p *store.SearchThreadsParams) { p.Tsq = "w99" }},
		{"mid-frequency words", person, func(p *store.SearchThreadsParams) { p.Tsq = "w99 w300" }},
		{"rare word", person, func(p *store.SearchThreadsParams) { p.Tsq = "w3000" }},
		{"phrase", person, func(p *store.SearchThreadsParams) { p.Tsq = `"w9 w14"` }},
		{"code", person, func(p *store.SearchThreadsParams) { p.Code1 = "%ENG-42%" }},
		{"word in a channel", person, func(p *store.SearchThreadsParams) { p.Tsq, p.InSpace = "w99", "bench" }},
		{"word as a stranger", stranger, func(p *store.SearchThreadsParams) { p.Tsq = "w99" }},
		{"word in a thread session", session, func(p *store.SearchThreadsParams) { p.Tsq = "w99" }},
	}
	for _, c := range cases {
		p := c.who
		c.query(&p)
		var took []time.Duration
		var found int
		for i := 0; i < 30; i++ {
			began := time.Now()
			var q store.DBTX = pool
			if os.Getenv("SEARCH_BENCH_EXPLAIN") != "" && i == 0 {
				q = explaining{pool, t}
			}
			got, err := store.New(q).SearchThreads(ctx, p)
			if err != nil {
				t.Fatal(err)
			}
			took = append(took, time.Since(began))
			found = len(got)
		}
		slices.Sort(took)
		p50, p95 := took[len(took)/2], took[len(took)*95/100]
		t.Logf("%-26s %2d threads  p50 %-8s p95 %s", c.name, found, p50.Round(time.Millisecond/10), p95.Round(time.Millisecond/10))
		if p95 > 100*time.Millisecond { // a target to watch, not a gate: it depends on the machine and on Postgres' plan choice
			t.Logf("%s: p95 %s is over the 100 ms target", c.name, p95)
		}
	}
}

// explaining prints the query plan of what it runs (SEARCH_BENCH_EXPLAIN=1), to see where a slow search goes.
type explaining struct {
	*pgxpool.Pool
	t *testing.T
}

func (e explaining) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	plan, err := e.Pool.Query(ctx, "EXPLAIN (ANALYZE, BUFFERS) "+sql, args...)
	if err != nil {
		return nil, err
	}
	defer plan.Close()
	var out strings.Builder
	for plan.Next() {
		var line string
		_ = plan.Scan(&line)
		out.WriteString(line + "\n")
	}
	e.t.Logf("plan:\n%s", out.String())
	return e.Pool.Query(ctx, sql, args...)
}
