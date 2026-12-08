# Measurements: SSE fan-out and Rebuild (#511)

Row G5 of the architecture review (`docs/reviews/2026-12-architecture-review.md` §4.G) and findings W3, W4 and E5 in
[`server.md`](server.md) were reasoned, not measured. This page has the numbers and a verdict for each.

**Machine:** Apple M5 Pro (18 cores), 64 GB, macOS, Go 1.27, Postgres 18-alpine in Docker (`fsync=off`, as the test
helpers start it), hub and clients in one process on loopback. A real deployment has a network and a disk between hub and
database, so absolute numbers there are worse; the shapes (what scales with what) are the point.

**Commands** (benchmarks live in `apps/hub/internal/server/bench_test.go`; they are not part of `make test-go` or `make check`):

```sh
make bench BENCH=SSEFanout BENCHTIME=200x   # 3 min
make bench BENCH=Rebuild                    # 9 min, most of it building the 100k log through the API
```

## 1. SSE fan-out (W4)

One hub, one channel. S streams are open (half are other people, so each stream has its own actor). One event is posted
at a time and the benchmark waits until every stream has it; 200 events per run. Latency is measured from before the
POST to the arrival of the **last** stream's copy (so it includes the POST itself).

| Streams | POST p50 | Delivered to all, p50 | p95 | DB transactions per post | Process CPU per post | Idle: tx/s, CPU |
|---:|---:|---:|---:|---:|---:|---|
| 0 | 2.5 ms | 2.5 ms | 8.3 ms | 7 | 1.3 ms | 0.5 tx/s |
| 10 | 4.7 ms | 4.9 ms | 9.4 ms | 37 | 3.4 ms | 1.5 tx/s |
| 50 | 16.8 ms | 18.9 ms | 49.4 ms | 158 | 9.3 ms | 5.5 tx/s, 0.9 ms/s |

- One post is one event (`events/post` = 1.0). A post costs 7 transactions by itself (auth, idempotency, the append).
- Each stream costs **~3 queries per event** (`TokenWorks`, `ReadAfter`, `Profiles`): (158 − 7) / 50 ≈ 3. Linear in streams × events, as W4 reasoned.
- Heartbeats: 50 idle streams cost 5.5 transactions a second (2 per stream every 20 s). Nothing.
- The CPU column is the whole test process: hub, 50 SSE clients decoding JSON and the load generator. The hub's own share is smaller.
- The POST gets slower with many streams (2.5 → 17 ms p50) because the 50 readers' queries compete with the writer for the pool and Postgres, not because of a lock: reads don't take the append lock.
- Not measured: events with a non-org scope that need a visibility lookup per stream (W4's "≥ 4·N"); the channel messages here showed ~3.

**Verdict: fine at our scale.** 50 simultaneous viewers get an event in 19 ms (p50), 49 ms (p95), at ~160 queries per
post: a team of 50 posting 10 events a second would be ~1,600 queries/s, which a small Postgres serves. It is linear, so it
grows with people × writes; the thing to watch is the 17 ms POST latency, not delivery. If a hub ever has several hundred
streams, the fix is one shared tail reader that fans events out in memory (one `ReadAfter` per commit, not per stream).
No issue to file now.

## 2. Rebuild under the append lock (E5)

`POST /v1/admin/rebuild` with `all` on a log of N events (posted through the API, 16 at a time), while one writer posts
in a loop and one reader calls bootstrap every 20 ms. The slowest request of each says how long the lock held it.

| Log | Rebuild | Events/s | Process CPU | Slowest write | Slowest read |
|---:|---:|---:|---:|---:|---:|
| 10,000 | 18.4 s | 544 | 2.7 s | 18.4 s | 125 ms |
| 100,000 | 267 s (4 min 27 s) | 375 | 35 s | 266.8 s | 63 ms |

- **Writes are blocked for the whole rebuild** (slowest write ≈ rebuild time), as designed. Reads are not (read models keep their old snapshot).
- Throughput is **375 to 544 events/s**, and it falls as the log grows. It is not CPU-bound (35 s of CPU in 267 s): it is
  round trips, projectors doing several statements per event one at a time inside one transaction.
- The existing `TestRebuildReproduces…` (a toy log) is a correctness test and says nothing about this.

**Verdict: needs X; file an issue.** At 10k events a maintenance window is 18 s: fine. At 100k, writes stop for 4½ minutes,
and the rate drops with size, so 1M events would be over an hour. `server.New` also rebuilds on start when onboarding
rows are missing (`backfillOnboarding`), so a start can hit it. When the log nears ~50k events (about a minute), do one of:
batch the projector writes per batch of events (multi-row inserts, `COPY`), or rebuild into shadow tables outside the append
lock and swap, catching up the tail under the lock. That is a design change (it touches the determinism rule for projectors
in the eventstore `AGENTS.md`), so not built here. Interim: log progress per batch (E5 already suggests it). Nothing
needs doing for today's logs.

## 3. Session-token rules (W3)

Maintenance only, no measurement: the rules are in `x-session-scope` in `packages/api/openapi.yaml`, the thread
extractors and operation-name special cases in `apps/hub/internal/server/session_scope.go`, and the tests that tie
them together (`TestEveryOperationDeclaresSessionScopeOrIsDenied`, `session_scope_internal_test.go`). No change.

## 4. Regression checks

`fanout_test.go` (runs in `make test-go`): 50 streams each get one event within 10 s, and a rebuild
of a 1,000-event log finishes within 20 s. Both bounds are far above what the benchmarks show, so they
fail on a pathology (a lost wake-up, a quadratic replay) and not on a slow CI. They do not detect the 100k problem; only
`make bench` does.
