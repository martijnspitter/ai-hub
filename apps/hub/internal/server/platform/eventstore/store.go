package eventstore

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

const (
	// appendLockKey serializes appends so seq order equals commit order:
	// a reader following the cursor never skips an event committed later with a lower seq.
	appendLockKey = 0x4855425f45565453 // "HUB_EVTS"
	// NotifyChannel is the Postgres channel that carries the latest seq after each commit.
	NotifyChannel = "hub_events"
	// maxPolicyDepth bounds policy chains (a policy reacting to a policy's event, …).
	maxPolicyDepth = 8
)

// Projector updates read models inside the command's transaction. It must be deterministic, so that Rebuild can
// replay the log into the read models it owns and get the same result.
type Projector interface {
	Name() string
	Project(ctx context.Context, tx pgx.Tx, e Recorded) error
	// Reset empties the projector's read models before Rebuild replays the log into them.
	Reset(ctx context.Context, tx pgx.Tx) error
}

// Policy reacts to an event inside the same transaction with follow-up events
// (e.g. a mention creates an inbox item). Follow-ups are authored by SystemActor.
type Policy interface {
	Name() string
	React(ctx context.Context, tx pgx.Tx, e Recorded) ([]NewEvent, error)
}

// Guard inspects events before they are stored. The secret guard (ADR-0012) implements it.
type Guard interface {
	Check(events []NewEvent) error
}

// Options configure a Store.
type Options struct {
	Projectors []Projector
	Policies   []Policy
	Guard      Guard
	Upcasters  []Upcaster // every event type's version chain; see Upcaster
	Clock      kernel.Clock
	Logger     *slog.Logger
	// OnAppend is called with the number of events after each command that committed some (metrics). Optional.
	OnAppend func(events int)
}

// Store is the event log plus the write path.
type Store struct {
	pool       *pgxpool.Pool
	projectors []Projector
	policies   []Policy
	guard      Guard
	versions   versions
	clock      kernel.Clock
	logger     *slog.Logger
	onAppend   func(events int)
}

// New creates a Store. It panics if opts.Upcasters don't form a chain from version 1 for every type: that is a
// wiring mistake, which any test that builds the Store finds.
func New(pool *pgxpool.Pool, opts Options) *Store {
	versions, err := newVersions(opts.Upcasters)
	if err != nil {
		panic("eventstore: " + err.Error())
	}
	s := &Store{
		pool: pool, projectors: opts.Projectors, policies: opts.Policies, guard: opts.Guard, versions: versions,
		clock: opts.Clock, logger: opts.Logger, onAppend: opts.OnAppend,
	}
	if s.clock == nil {
		s.clock = kernel.SystemClock{}
	}
	if s.logger == nil {
		s.logger = slog.New(slog.DiscardHandler)
	}
	return s
}

// Command describes who is doing what, for provenance and idempotency.
type Command struct {
	ActorID        string // usr_… / agt_…
	Via            Via
	Operation      string // the API operationId, e.g. "post_message"
	IdempotencyKey string // from the Idempotency-Key header; empty means no replay protection
	RequestHash    string // fingerprint of the request body; reusing a key for a different request is rejected
	CorrelationID  string // optional; defaults to the first event's id
}

// Decision is what a command's decide function returns: events to append, content of earlier events to redact,
// and a result for the caller.
type Decision[R any] struct {
	Events     []NewEvent
	Redactions []Redaction // recorded by the first of Events, which must exist
	Result     R
}

// Redaction blanks content of earlier events: the top-level payload keys Fields (to "", [], {} or null) of every
// event of Type about Subject whose payload contains Match (e.g. {"message_id": "msg_…"}). The log stays
// append-only otherwise: the redacted events keep everything else, and events.redacted_by names the event that
// recorded the redaction (the command's first event, e.g. message.deleted). Readers, upcasters and Rebuild see the
// blanked payload, so they must accept it.
type Redaction struct {
	Type    string
	Subject string
	Match   map[string]any // may nest: {"answers": {"ask_id": "ask_…"}}
	Fields  []string
}

// Outcome is the result of Execute.
type Outcome[R any] struct {
	Result   R
	Events   []Recorded // empty on replay
	LastSeq  int64      // seq of the last event written (or of the original request on replay)
	Replayed bool       // true when the Idempotency-Key was seen before and the stored result is returned
}

type storedResponse struct {
	Result  json.RawMessage `json:"result"`
	LastSeq int64           `json:"last_seq"`
}

// Execute runs decide and appends its events in one transaction (see package doc).
// decide may read through tx; it must not write. Domain errors (kernel.Error) roll everything back.
func Execute[R any](ctx context.Context, s *Store, cmd Command, decide func(ctx context.Context, tx pgx.Tx) (Decision[R], error)) (Outcome[R], error) {
	var out Outcome[R]
	if cmd.ActorID == "" {
		return out, errors.New("eventstore: command without actor")
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if cmd.IdempotencyKey != "" {
			stored, err := claimIdempotencyKey(ctx, tx, cmd)
			if err != nil {
				return err
			}
			if stored != nil {
				out.Replayed = true
				out.LastSeq = stored.LastSeq
				return json.Unmarshal(stored.Result, &out.Result)
			}
		}

		d, err := decide(ctx, tx)
		if err != nil {
			return err
		}
		for _, e := range d.Events {
			if err := e.validate(); err != nil {
				return err
			}
		}
		if s.guard != nil {
			if err := s.guard.Check(d.Events); err != nil {
				return err
			}
		}
		recs, err := s.appendAndProject(ctx, tx, cmd, d.Events)
		if err != nil {
			return err
		}
		if err := redact(ctx, tx, recs, d.Redactions); err != nil {
			return err
		}
		out.Result = d.Result
		out.Events = recs
		if len(recs) > 0 {
			out.LastSeq = recs[len(recs)-1].Seq
			if _, err := tx.Exec(ctx, "SELECT pg_notify($1, $2)", NotifyChannel, strconv.FormatInt(out.LastSeq, 10)); err != nil {
				return fmt.Errorf("notify: %w", err)
			}
		}
		if cmd.IdempotencyKey != "" {
			return storeResponse(ctx, tx, cmd, d.Result, out.LastSeq)
		}
		return nil
	})
	if err != nil {
		return Outcome[R]{}, err
	}
	if len(out.Events) > 0 && s.onAppend != nil {
		s.onAppend(len(out.Events))
	}
	return out, nil
}

// LockAppends takes the append lock early, in a decide func, for a decision that must see the log as it will be when its
// events are appended: no other command commits between the reads and the append (Execute takes the same lock again
// later, which costs nothing). Hold it only for a few reads through tx: every write in the hub waits meanwhile. Use it
// when the state read is changed by commands that don't lock their row first (the timers that close threads, #287);
// commands that lock their own row first (LockMessage, LockSession) don't need it.
func LockAppends(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", int64(appendLockKey)); err != nil {
		return fmt.Errorf("acquire append lock: %w", err)
	}
	return nil
}

type pending struct {
	event       NewEvent
	actorID     string
	causationID string
}

func (s *Store) appendAndProject(ctx context.Context, tx pgx.Tx, cmd Command, events []NewEvent) ([]Recorded, error) {
	if len(events) == 0 {
		return nil, nil
	}
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", int64(appendLockKey)); err != nil {
		return nil, fmt.Errorf("acquire append lock: %w", err)
	}
	now := s.clock.Now()
	correlation := cmd.CorrelationID

	queue := make([]pending, len(events))
	for i, e := range events {
		queue[i] = pending{event: e, actorID: cmd.ActorID}
	}
	var all []Recorded
	for depth := 0; len(queue) > 0; depth++ {
		if depth > maxPolicyDepth {
			return nil, fmt.Errorf("eventstore: policy chain deeper than %d (loop?)", maxPolicyDepth)
		}
		round := make([]Recorded, 0, len(queue))
		for _, p := range queue {
			if v, current := kernel.VersionOf(p.event.Data), s.versions.current(p.event.Data.EventType()); v != current {
				return nil, fmt.Errorf("eventstore: %s is written as version %d, but its current version is %d "+
					"(bump EventVersion and register an upcaster together)", p.event.Data.EventType(), v, current)
			}
			rec, err := insert(ctx, tx, p, cmd.Via, now, &correlation)
			if err != nil {
				return nil, err
			}
			for _, pr := range s.projectors {
				if err := pr.Project(ctx, tx, rec); err != nil {
					return nil, fmt.Errorf("projector %s on %s: %w", pr.Name(), rec.Type, err)
				}
			}
			round = append(round, rec)
		}
		all = append(all, round...)

		var next []pending
		for _, rec := range round {
			for _, pol := range s.policies {
				follow, err := pol.React(ctx, tx, rec)
				if err != nil {
					return nil, fmt.Errorf("policy %s on %s: %w", pol.Name(), rec.Type, err)
				}
				for _, f := range follow {
					if err := f.validate(); err != nil {
						return nil, err
					}
					next = append(next, pending{event: f, actorID: SystemActor, causationID: rec.ID})
				}
			}
		}
		if s.guard != nil && len(next) > 0 {
			follow := make([]NewEvent, len(next))
			for i, p := range next {
				follow[i] = p.event
			}
			if err := s.guard.Check(follow); err != nil {
				return nil, err
			}
		}
		queue = next
	}
	return all, nil
}

func insert(ctx context.Context, tx pgx.Tx, p pending, via Via, now time.Time, correlation *string) (Recorded, error) {
	payload, err := json.Marshal(p.event.Data)
	if err != nil {
		return Recorded{}, fmt.Errorf("marshal %s: %w", p.event.Data.EventType(), err)
	}
	viaJSON, err := json.Marshal(via)
	if err != nil {
		return Recorded{}, err
	}
	rec := Recorded{
		ID:          kernel.NewID("evt"),
		Type:        p.event.Data.EventType(),
		Version:     kernel.VersionOf(p.event.Data),
		ActorID:     p.actorID,
		Via:         via,
		Subject:     p.event.Subject,
		Scope:       p.event.Scope,
		CausationID: p.causationID,
		Payload:     payload,
	}
	if *correlation == "" {
		*correlation = rec.ID
	}
	rec.CorrelationID = *correlation

	var causation *string
	if rec.CausationID != "" {
		causation = &rec.CausationID
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO events (id, type, version, occurred_at, actor_id, via, subject, scope, causation_id, correlation_id, payload)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING seq, occurred_at`,
		rec.ID, rec.Type, rec.Version, now, rec.ActorID, viaJSON, rec.Subject, rec.Scope, causation, rec.CorrelationID, payload,
	).Scan(&rec.Seq, &rec.OccurredAt)
	if err != nil {
		return Recorded{}, fmt.Errorf("insert %s: %w", rec.Type, err)
	}
	return rec, nil
}

func claimIdempotencyKey(ctx context.Context, tx pgx.Tx, cmd Command) (*storedResponse, error) {
	tag, err := tx.Exec(ctx, `
		INSERT INTO idempotency_keys (actor_id, key, operation, request_hash) VALUES ($1, $2, $3, $4)
		ON CONFLICT (actor_id, key) DO NOTHING`, cmd.ActorID, cmd.IdempotencyKey, cmd.Operation, cmd.RequestHash)
	if err != nil {
		return nil, fmt.Errorf("claim idempotency key: %w", err)
	}
	if tag.RowsAffected() == 1 {
		return nil, nil // first time: execute
	}
	// Seen before. A concurrent first request has committed by now (the insert waited for it).
	var operation, hash string
	var response []byte
	err = tx.QueryRow(ctx, `SELECT operation, request_hash, response FROM idempotency_keys WHERE actor_id = $1 AND key = $2`,
		cmd.ActorID, cmd.IdempotencyKey).Scan(&operation, &hash, &response)
	if err != nil {
		return nil, fmt.Errorf("read idempotency key: %w", err)
	}
	if operation != cmd.Operation || (hash != cmd.RequestHash && hash != redactedRequestHash) {
		return nil, kernel.Invalid("idempotency_key_reused",
			"this Idempotency-Key was already used for a different request",
			"Generate a new Idempotency-Key for every distinct request; reuse a key only to retry the same request.")
	}
	var stored storedResponse
	if err := json.Unmarshal(response, &stored); err != nil {
		return nil, fmt.Errorf("decode stored response: %w", err)
	}
	return &stored, nil
}

// redactedRequestHash replaces the request fingerprint of a command whose events were redacted (it hashes their
// content, see redact_events): a retry with its key replays the stored result.
const redactedRequestHash = "redacted"

// redact applies a command's redactions through redact_events, the only way the log lets an event change
// (migration 00012), recorded by the command's first event.
func redact(ctx context.Context, tx pgx.Tx, recs []Recorded, redactions []Redaction) error {
	if len(redactions) == 0 {
		return nil
	}
	if len(recs) == 0 {
		return errors.New("eventstore: a redaction needs an event that records it")
	}
	for _, r := range redactions {
		match, err := json.Marshal(r.Match)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "SELECT redact_events($1, $2, $3, $4, $5)", r.Type, r.Subject, match, r.Fields, recs[0].ID); err != nil {
			return fmt.Errorf("redact %s about %s: %w", r.Type, r.Subject, err)
		}
	}
	return nil
}

func storeResponse(ctx context.Context, tx pgx.Tx, cmd Command, result any, lastSeq int64) error {
	raw, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("marshal result for replay: %w", err)
	}
	resp, err := json.Marshal(storedResponse{Result: raw, LastSeq: lastSeq})
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE idempotency_keys SET response = $3 WHERE actor_id = $1 AND key = $2`, cmd.ActorID, cmd.IdempotencyKey, resp)
	return err
}

// ReadAfter returns up to limit events with seq > after, in order, upcast to their current versions.
func (s *Store) ReadAfter(ctx context.Context, after int64, limit int) ([]Recorded, error) {
	return s.readAfter(ctx, s.pool, after, limit)
}

// querier is a pool or a transaction.
type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func (s *Store) readAfter(ctx context.Context, q querier, after int64, limit int) ([]Recorded, error) {
	return s.readRows(ctx, q, `
		SELECT seq, id, type, version, occurred_at, actor_id, via, subject, scope, coalesce(causation_id, ''), correlation_id, payload
		FROM events WHERE seq > $1 ORDER BY seq LIMIT $2`, after, limit)
}

// ReadTypesBefore returns up to limit events of the given types, newest first, with seq < before (0: from the
// newest), upcast to their current versions. It ignores scopes: callers decide who may see what (the admin audit
// log, #294).
func (s *Store) ReadTypesBefore(ctx context.Context, types []string, before int64, limit int) ([]Recorded, error) {
	return s.readRows(ctx, s.pool, `
		SELECT seq, id, type, version, occurred_at, actor_id, via, subject, scope, coalesce(causation_id, ''), correlation_id, payload
		FROM events WHERE type = ANY($1) AND ($2::bigint = 0 OR seq < $2) ORDER BY seq DESC LIMIT $3`, types, before, limit)
}

func (s *Store) readRows(ctx context.Context, q querier, sql string, args ...any) ([]Recorded, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("read events: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Recorded, error) {
		var r Recorded
		var via []byte
		if err := row.Scan(&r.Seq, &r.ID, &r.Type, &r.Version, &r.OccurredAt, &r.ActorID, &via, &r.Subject, &r.Scope, &r.CausationID, &r.CorrelationID, &r.Payload); err != nil {
			return r, err
		}
		if err := json.Unmarshal(via, &r.Via); err != nil {
			return r, fmt.Errorf("decode via of seq %d: %w", r.Seq, err)
		}
		return r, s.versions.upcast(&r)
	})
}

// Head returns the seq of the last committed event (0 for an empty log). Appends are serialized, so every
// event committed later has a higher seq: reading after Head never skips one.
func (s *Store) Head(ctx context.Context) (int64, error) {
	var seq int64
	if err := s.pool.QueryRow(ctx, `SELECT coalesce(max(seq), 0) FROM events`).Scan(&seq); err != nil {
		return 0, fmt.Errorf("read head seq: %w", err)
	}
	return seq, nil
}

// IdempotencyKeyRetention is how long the hub remembers an Idempotency-Key (#139): a retry with the same key within
// it returns the original result; after it, the key is forgotten (packages/api/AGENTS.md).
const IdempotencyKeyRetention = 7 * 24 * time.Hour

// ForgetIdempotencyKeys deletes the idempotency keys stored before before, and returns how many.
func (s *Store) ForgetIdempotencyKeys(ctx context.Context, before time.Time) (int64, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM idempotency_keys WHERE created_at < $1`, before)
	if err != nil {
		return 0, fmt.Errorf("forget idempotency keys: %w", err)
	}
	return tag.RowsAffected(), nil
}

// HashRequest fingerprints a request for Idempotency-Key reuse detection: same key, different hash → rejected.
func HashRequest(parts ...any) string {
	raw, _ := json.Marshal(parts)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
