package app

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/sweeper"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/runnerauth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/setuphealth"
)

// Runners (#11, ADR-0006, ADR-0011): an owner registers a runner's public key; the runner trades signed assertions
// for short-lived agent tokens, which act only as its agent and stop working the moment the runner is revoked
// (ActiveTokenByHash checks the runner on every request).

// RunnerTokenTTL is how long a token a runner got for an assertion stays valid; the runner gets a new one before.
const RunnerTokenTTL = time.Hour

// RunnerTokenRetention is how long the hub keeps a runner's tokens after they expired (#139): a runner renews its
// token every hour, so it would leave 24 a day. Each runner's most recently used token stays: it says when the
// runner was last seen.
const RunnerTokenRetention = 24 * time.Hour

// RunnerStaleAfter is how long a connected runner may go without using any of its tokens before the hub marks it
// offline. Runners report their status every 30 seconds.
const RunnerStaleAfter = 90 * time.Second

// WithInstanceID sets this hub's instance id: the audience runner assertions must name.
func WithInstanceID(id string) Option { return func(s *Service) { s.instanceID = id } }

// WithHub says this hub's public URL and release version ("" for a dev or untagged build, which has no release to compare a
// daemon's version with and no installer): what the verdict on a runner's setup is derived from (RunnerView.Health, #813).
func WithHub(publicURL, release string) Option {
	return func(s *Service) { s.hubURL, s.release = publicURL, release }
}

// ErrInvalidRunnerAssertion is every refusal of create_runner_token: the caller learns nothing about which check
// failed.
var ErrInvalidRunnerAssertion = kernel.Unauthenticated("invalid_runner_assertion",
	"the runner assertion is invalid, expired, replayed, or its runner is revoked",
	"Sign a new assertion for this hub (aud = instance_id from GET /v1/info). If the runner was revoked, register it again with `hub daemon login`.")

// RunnerView is a runner with when it was last seen (when it last used one of its tokens) and the hub's verdict on its setup.
type RunnerView struct {
	Runner     store.Runner
	LastSeenAt *time.Time
	// Health is derived when the runner is read, from what its daemon reported and this hub's release: never stored.
	Health setuphealth.Health
}

func runnerEvent(e kernel.Event) eventstore.NewEvent {
	var runnerID, agentID, scope string
	switch ev := e.(type) {
	case domain.RunnerRegistered:
		runnerID, agentID = ev.RunnerID, ev.AgentID
	case domain.RunnerInventoryReported:
		runnerID, agentID = ev.RunnerID, ev.AgentID
	case domain.RunnerRevoked:
		runnerID, agentID = ev.RunnerID, ev.AgentID
	case domain.RunnerPresenceChanged:
		runnerID, scope = ev.RunnerID, "org"
	case domain.RunnerKeepAwakeSet:
		runnerID, agentID = ev.RunnerID, ev.AgentID
	case domain.RunnerKeepingAwakeChanged:
		runnerID, agentID = ev.RunnerID, ev.AgentID
	case domain.RepoDiscovered:
		// Org-wide metadata (a remote, no content); it names an agent, never a runner or a machine.
		return eventstore.NewEvent{Subject: "repo:" + ev.RepoID, Scope: "org", Data: e}
	}
	if scope == "" {
		scope = auth.ActorScope(agentID)
	}
	return eventstore.NewEvent{Subject: "runner:" + runnerID, Scope: scope, Data: e}
}

func runnerEvents(events []kernel.Event) []eventstore.NewEvent {
	out := make([]eventstore.NewEvent, len(events))
	for i, e := range events {
		out[i] = runnerEvent(e)
	}
	return out
}

func toRunner(r store.Runner) domain.Runner {
	return domain.Runner{
		Exists: true, ID: r.ID, AgentID: r.AgentID, Presence: r.Presence, Revoked: r.RevokedAt != nil,
		Harnesses: r.Harnesses, Repos: r.Repos, CanServe: r.CanServe, CanOpenViews: r.CanOpenViews, ManagedBytes: r.ManagedClonesBytes, Isolation: r.Isolation, IsolationVersion: r.IsolationVersion,
		KeepAwake: r.KeepAwake, KeepingAwake: r.KeepingAwake, Setup: SetupOf(r.Setup),
	}
}

// SetupOf reads a runner's setup column; a column that can't be read counts as never reported.
func SetupOf(raw []byte) domain.RunnerSetup {
	var s domain.RunnerSetup
	_ = json.Unmarshal(raw, &s)
	return s
}

// runnerAgentOf is the agent whose runners a manages or sees: itself with an agent token, a person's own agent.
func (s *Service) runnerAgentOf(ctx context.Context, q *store.Queries, a auth.Actor) (string, error) {
	if a.Kind == auth.KindAgent {
		return a.ID, nil
	}
	agent, err := q.PersonalAgentOf(ctx, &a.UserID)
	if err != nil {
		return "", fmt.Errorf("personal agent of %s: %w", a.UserID, err)
	}
	return agent.ID, nil
}

// RegisterRunner registers a runner for the actor's personal agent with its public key. Owner-only
// (auth.RequirePerson): the runner's tokens act as the agent.
func (s *Service) RegisterRunner(ctx context.Context, a auth.Actor, idemKey, name, publicKey string) (RunnerView, error) {
	if name == "" {
		name = "runner"
	}
	cmd := a.Command("register_runner", idemKey, eventstore.HashRequest(name, publicKey))
	out, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		q := store.New(tx)
		agentID, err := s.runnerAgentOf(ctx, q, a)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		id := kernel.NewID("run")
		events, err := domain.RegisterRunner(domain.NewRunner{RunnerID: id, AgentID: agentID, UserID: a.UserID, Name: name, PublicKey: publicKey})
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		return eventstore.Decision[string]{Events: runnerEvents(events), Result: id}, nil
	})
	if err != nil {
		return RunnerView{}, err
	}
	return s.runnerView(ctx, out.Result)
}

func (s *Service) runnerView(ctx context.Context, id string) (RunnerView, error) {
	r, err := s.q.RunnerByID(ctx, id)
	if err != nil {
		return RunnerView{}, err
	}
	views, err := s.withLastSeen(ctx, []store.Runner{r})
	if err != nil {
		return RunnerView{}, err
	}
	return views[0], nil
}

func (s *Service) withLastSeen(ctx context.Context, runners []store.Runner) ([]RunnerView, error) {
	ids := make([]string, len(runners))
	for i, r := range runners {
		ids[i] = r.ID
	}
	seen, err := s.q.RunnersLastSeen(ctx, ids)
	if err != nil {
		return nil, err
	}
	at := make(map[string]time.Time, len(seen))
	for _, row := range seen {
		at[row.RunnerID] = row.LastSeenAt
	}
	out := make([]RunnerView, len(runners))
	for i, r := range runners {
		out[i] = RunnerView{Runner: r, Health: s.healthOf(r)}
		if t, ok := at[r.ID]; ok {
			out[i].LastSeenAt = &t
		}
	}
	return out, nil
}

// healthOf is the hub's verdict on a runner's setup (#813), from its daemon's report and this hub's release.
func (s *Service) healthOf(r store.Runner) setuphealth.Health {
	setup := SetupOf(r.Setup)
	reported := make([]setuphealth.SetupCheck, len(setup.Checks))
	for i, c := range setup.Checks {
		reported[i] = setuphealth.SetupCheck{ID: c.ID, Status: c.Status, Fix: c.Fix}
	}
	return setuphealth.HealthOf(setup.Version, reported, s.hubURL, s.release)
}

// ListRunners returns a page of the runners of a's agent that aren't revoked, oldest first. The cursor is a runner id.
func (s *Service) ListRunners(ctx context.Context, a auth.Actor, after string, limit int) ([]RunnerView, string, error) {
	agentID, err := s.runnerAgentOf(ctx, s.q, a)
	if err != nil {
		return nil, "", err
	}
	rows, err := s.q.ActiveRunnersOfAgent(ctx, store.ActiveRunnersOfAgentParams{AgentID: agentID, After: after, MaxRows: int32(limit + 1)})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = rows[len(rows)-1].ID
	}
	views, err := s.withLastSeen(ctx, rows)
	return views, next, err
}

// ActiveRunners are the runners of an agent that aren't revoked, oldest first, each with when it was last seen: what the
// Get started checklist proves its steps from (#800). A person's agent has a handful of them at most.
func (s *Service) ActiveRunners(ctx context.Context, agentID string) ([]RunnerView, error) {
	rows, err := s.q.ActiveRunnersOfAgent(ctx, store.ActiveRunnersOfAgentParams{AgentID: agentID, After: "", MaxRows: 50})
	if err != nil {
		return nil, err
	}
	return s.withLastSeen(ctx, rows)
}

// RevokeRunner revokes one of the runners of a's agent: its tokens stop working with the next request. Owner-only
// (auth.RequirePerson).
func (s *Service) RevokeRunner(ctx context.Context, a auth.Actor, runnerID string) error {
	_, err := eventstore.Execute(ctx, s.events, a.Command("revoke_runner", "", ""), func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		q := store.New(tx)
		agentID, err := s.runnerAgentOf(ctx, q, a)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		var r domain.Runner
		switch row, err := q.RunnerOfAgent(ctx, store.RunnerOfAgentParams{ID: runnerID, AgentID: agentID}); {
		case err == nil:
			r = toRunner(row)
		case !errors.Is(err, pgx.ErrNoRows):
			return eventstore.Decision[string]{}, err
		}
		events, err := domain.RevokeRunner(r)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		return eventstore.Decision[string]{Events: runnerEvents(events), Redactions: revokedRunnerRedactions(events), Result: runnerID}, nil
	})
	return err
}

// SetRunnerSettings changes the settings of one of the runners of a's agent: the keep-awake setting, when keepAwake
// isn't nil (#572). Owner-only (x-person-only in the spec, ADR-0027). A runner that doesn't exist, is revoked or
// isn't the actor's agent's is runner_not_found. Setting what is already there records nothing.
func (s *Service) SetRunnerSettings(ctx context.Context, a auth.Actor, idemKey, runnerID string, keepAwake *bool) (RunnerView, error) {
	req := "-"
	if keepAwake != nil {
		req = fmt.Sprint(*keepAwake)
	}
	cmd := a.Command("set_runner_settings", idemKey, eventstore.HashRequest(runnerID, req))
	_, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		q := store.New(tx)
		agentID, err := s.runnerAgentOf(ctx, q, a)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		var r domain.Runner
		switch row, err := q.RunnerOfAgent(ctx, store.RunnerOfAgentParams{ID: runnerID, AgentID: agentID}); {
		case err == nil:
			r = toRunner(row)
		case !errors.Is(err, pgx.ErrNoRows):
			return eventstore.Decision[string]{}, err
		}
		var events []kernel.Event
		if keepAwake != nil {
			if events, err = domain.SetKeepAwake(r, *keepAwake); err != nil {
				return eventstore.Decision[string]{}, err
			}
		} else if !r.Exists || r.Revoked {
			return eventstore.Decision[string]{}, domain.ErrRunnerNotFound
		}
		return eventstore.Decision[string]{Events: runnerEvents(events), Result: runnerID}, nil
	})
	if err != nil {
		return RunnerView{}, err
	}
	return s.runnerView(ctx, runnerID)
}

// RunnerToken is an agent token a runner got for its assertion, and the agent's owner.
type RunnerToken struct {
	AgentToken
	Owner store.User
}

// IssueRunnerToken trades a runner's signed assertion for a short-lived agent token: the assertion must be signed
// with the runner's registered key, name this hub as its audience, be valid now and not used before; the runner
// must not be revoked and its owner not deactivated. The token acts only as the runner's agent.
func (s *Service) IssueRunnerToken(ctx context.Context, assertion string) (RunnerToken, error) {
	now := s.clock.Now()
	a, err := runnerauth.Parse(assertion)
	if err != nil {
		return RunnerToken{}, ErrInvalidRunnerAssertion
	}
	r, err := s.q.RunnerByID(ctx, a.Issuer)
	if errors.Is(err, pgx.ErrNoRows) {
		return RunnerToken{}, ErrInvalidRunnerAssertion
	}
	if err != nil {
		return RunnerToken{}, err
	}
	key, err := base64.RawURLEncoding.DecodeString(r.PublicKey)
	if err != nil {
		return RunnerToken{}, fmt.Errorf("runner %s public key: %w", r.ID, err)
	}
	if err := a.Verify(ed25519.PublicKey(key), s.instanceID, now); err != nil || r.RevokedAt != nil {
		return RunnerToken{}, ErrInvalidRunnerAssertion
	}
	owner, err := s.q.UserByID(ctx, r.UserID)
	if err != nil {
		return RunnerToken{}, err
	}
	if owner.DeactivatedAt != nil {
		return RunnerToken{}, ErrInvalidRunnerAssertion
	}
	fresh, err := s.q.InsertRunnerAssertion(ctx, store.InsertRunnerAssertionParams{RunnerID: r.ID, Jti: a.ID, ExpiresAt: a.Expires()})
	if err != nil {
		return RunnerToken{}, err
	}
	if fresh == 0 {
		return RunnerToken{}, ErrInvalidRunnerAssertion // a replay
	}
	agent, err := s.q.AgentByID(ctx, r.AgentID)
	if err != nil {
		return RunnerToken{}, err
	}
	token, hash, err := newToken()
	if err != nil {
		return RunnerToken{}, err
	}
	out := RunnerToken{
		AgentToken: AgentToken{
			IssuedToken: IssuedToken{Token: token, ID: kernel.NewID("tok"), Name: r.Name, ExpiresAt: now.Add(RunnerTokenTTL)},
			Agent:       agent,
		},
		Owner: owner,
	}
	runnerID := r.ID
	cmd := eventstore.Command{
		ActorID: agent.ID, Via: eventstore.Via{Credential: string(auth.CredentialAgent), RunnerID: runnerID}, Operation: "create_runner_token",
	}
	_, err = eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		if err := store.New(tx).InsertRunnerToken(ctx, store.InsertRunnerTokenParams{
			ID: out.ID, UserID: r.UserID, AgentID: &agent.ID, RunnerID: &runnerID, TokenHash: hash, Name: out.Name, ExpiresAt: out.ExpiresAt,
		}); err != nil {
			return eventstore.Decision[string]{}, fmt.Errorf("store runner token: %w", err)
		}
		ev := domain.TokenIssued{
			TokenID: out.ID, Kind: domain.TokenKindRunner, UserID: r.UserID, AgentID: agent.ID, RunnerID: runnerID, Name: out.Name, ExpiresAt: out.ExpiresAt,
		}
		return eventstore.Decision[string]{Events: []eventstore.NewEvent{tokenEvent(ev)}, Result: out.ID}, nil
	})
	if err != nil {
		return RunnerToken{}, err
	}
	return out, nil
}

// ReportRunnerStatus records the presence and inventory the runner behind a's token reports. Only with a token
// from IssueRunnerToken. A report is idempotent by nature (repeating it changes nothing), and runners send one
// every 30 seconds, so its Idempotency-Key isn't stored: that would keep a row per heartbeat forever.
func (s *Service) ReportRunnerStatus(ctx context.Context, a auth.Actor, presence string, inv domain.Inventory) (RunnerView, error) {
	if a.RunnerID == "" || a.Credential != auth.CredentialAgent {
		return RunnerView{}, domain.ErrRunnerTokenRequired
	}
	cmd := a.Command("report_runner_status", "", "")
	_, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		var r domain.Runner
		switch row, err := store.New(tx).RunnerByID(ctx, a.RunnerID); {
		case err == nil:
			r = toRunner(row)
		case !errors.Is(err, pgx.ErrNoRows):
			return eventstore.Decision[string]{}, err
		}
		known, err := store.New(tx).KnownRepos(ctx, append(append([]string{}, r.Repos...), inv.Repos...))
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		events, err := domain.ReportStatus(r, presence, inv, domain.Discovery{Known: known, NewRepoID: func() string { return kernel.NewID("repo") }})
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		return eventstore.Decision[string]{Events: runnerEvents(events), Result: a.RunnerID}, nil
	})
	if err != nil {
		return RunnerView{}, err
	}
	return s.runnerView(ctx, a.RunnerID)
}

// AgentPresence is an agent's presence through its runners that aren't revoked, and when it last changed (nil for
// an agent that never had a runner).
func (s *Service) AgentPresence(ctx context.Context, agentID string) (string, *time.Time, error) {
	if _, err := s.Agent(ctx, agentID); err != nil {
		return "", nil, err
	}
	rows, err := s.q.PresenceOfAgent(ctx, agentID)
	if err != nil {
		return "", nil, err
	}
	presences := make([]string, len(rows))
	for i, r := range rows {
		presences[i] = r.Presence
	}
	if len(rows) == 0 {
		return domain.PresenceOffline, nil, nil
	}
	return domain.AgentPresence(presences), &rows[0].PresenceChangedAt, nil
}

// RunnerRepos are the repos a runner reported (sessions: a runner's sessions work in its repos, #139); none for
// a runner that doesn't exist.
func (s *Service) RunnerRepos(ctx context.Context, runnerID string) ([]string, error) {
	r, err := s.q.RunnerByID(ctx, runnerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return r.Repos, err
}

// RunnerCanOpenViews are the viewers a runner's daemon can open a session's live view in (#706); none for a runner that
// doesn't exist, is revoked or isn't connected: a view request goes to a daemon that can answer it.
func (s *Service) RunnerCanOpenViews(ctx context.Context, runnerID string) ([]string, error) {
	r, err := s.q.RunnerByID(ctx, runnerID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (r.RevokedAt != nil || r.Presence == domain.PresenceOffline)) {
		return nil, nil
	}
	return r.CanOpenViews, err
}

// RunnerServes are the org repos a runner can work in (#603): the ones it has and those it clones at the first wake;
// none for a runner that doesn't exist.
func (s *Service) RunnerServes(ctx context.Context, runnerID string) ([]string, error) {
	r, err := s.q.RunnerByID(ctx, runnerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return r.CanServe, err
}

// ConnectedRunners are the agent's runners that aren't revoked or offline (sessions: routing a thread to the runner
// that holds its session, #139).
func (s *Service) ConnectedRunners(ctx context.Context, agentID string) ([]string, error) {
	return s.q.ConnectedRunnersOfAgent(ctx, agentID)
}

// RequireIsolatedRunner is the guard for work for someone else (#152, ADR-0029): it fails with
// domain.ErrIsolatedRunnerRequired unless the agent has a connected runner that reports isolation (nono or srt).
func (s *Service) RequireIsolatedRunner(ctx context.Context, agentID string) error {
	ok, err := s.q.HasIsolatedRunner(ctx, agentID)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrIsolatedRunnerRequired
	}
	return nil
}

// MarkStaleRunnersOffline marks connected runners offline that haven't used any of their tokens for
// RunnerStaleAfter: they stopped without saying so. It also forgets expired assertion ids.
func (s *Service) MarkStaleRunnersOffline(ctx context.Context) (int, error) {
	if err := s.q.DeleteExpiredRunnerAssertions(ctx); err != nil {
		return 0, err
	}
	cutoff := s.clock.Now().Add(-RunnerStaleAfter)
	stale, err := s.q.StaleRunners(ctx, cutoff)
	if err != nil || len(stale) == 0 {
		return 0, err
	}
	cmd := eventstore.Command{ActorID: eventstore.SystemActor, Operation: "mark_runners_offline"}
	out, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[int], error) {
		rows, err := store.New(tx).StaleRunners(ctx, cutoff) // again, in the transaction: one may have reported since
		if err != nil {
			return eventstore.Decision[int]{}, err
		}
		var events []kernel.Event
		for _, r := range rows {
			events = append(events, domain.MarkOffline(toRunner(r))...)
		}
		return eventstore.Decision[int]{Events: runnerEvents(events), Result: len(events)}, nil
	})
	return out.Result, err
}

// DeleteExpiredRunnerTokens deletes runner tokens that expired more than RunnerTokenRetention ago, keeping each
// runner's most recently used one, and returns how many.
func (s *Service) DeleteExpiredRunnerTokens(ctx context.Context) (int64, error) {
	return s.q.DeleteExpiredRunnerTokens(ctx, s.clock.Now().Add(-RunnerTokenRetention))
}

// RunRunnerSweep marks stale runners offline every interval until ctx is cancelled.
func (s *Service) RunRunnerSweep(ctx context.Context, interval time.Duration, logger *slog.Logger) {
	sweeper.Every(ctx, interval, func(ctx context.Context) {
		if _, err := s.MarkStaleRunnersOffline(ctx); err != nil && ctx.Err() == nil {
			logger.ErrorContext(ctx, "marking stale runners offline failed", "error", err)
		}
	})
}
