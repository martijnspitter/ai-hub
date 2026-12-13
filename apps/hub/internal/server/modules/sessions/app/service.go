// Package app implements the thread session use cases (ADR-0006): listing an agent's sessions, starting a new one
// for a thread, and holding and releasing them, so one process runs a session at a time.
package app

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/secretguard"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/sweeper"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// ThreadRoot resolves any message in a thread the actor can see to the thread's id (its root message), or fails
// with the messaging module's not-found error. The messaging module implements it.
type ThreadRoot func(ctx context.Context, a auth.Actor, ref string) (string, error)

// Runners is what the sessions module knows about an agent's runners (#139). The identity module implements it.
type Runners interface {
	// RunnerRepos are the repos a runner reported (normalised remotes).
	RunnerRepos(ctx context.Context, runnerID string) ([]string, error)
	// RunnerServes are the org repos a runner can work in (#603): the ones it has and those it clones at the first wake.
	RunnerServes(ctx context.Context, runnerID string) ([]string, error)
	// ConnectedRunners are the agent's runners that aren't revoked or offline.
	ConnectedRunners(ctx context.Context, agentID string) ([]string, error)
	// RunnerCanOpenViews are the viewers a connected runner's daemon can open a session's live view in (#706): none when it
	// is revoked, offline or unknown.
	RunnerCanOpenViews(ctx context.Context, runnerID string) ([]string, error)
}

// Service is the sessions module's application service.
type Service struct {
	events     *eventstore.Store
	q          *store.Queries
	directory  auth.Directory
	runners    Runners
	threadRoot ThreadRoot
	clock      kernel.Clock

	triggers  auth.SessionTriggers // what triggered a thread's turns: the hub's wake and handoff records (asks)
	tokens    auth.SessionTokens   // the token store (identity)
	subAgents SubAgents            // sub-agents' state, for their tokens (swarms)
	// invocations says who asked for a command run, for its turn's token (extensions); nil: no command run mints.
	invocations Invocations
	cascade     RepoCascade // where a new thread's repo comes from (#291)
}

// SubAgents is what the sessions module knows about swarms' sub-agents: a session on a sub-agent's brief thread is the
// sub-agent's (ADR-0034). The swarms module implements it.
type SubAgents interface {
	// BriefOfThread says whether the thread is the brief of one of the agent's sub-agents, and whether it still runs.
	BriefOfThread(ctx context.Context, agentID, threadID string) (isBrief, running bool, err error)
	// LeadWakeAllowed says whether the swarm is the agent's, working, started from this thread, with a sub-agent that
	// ended since the previous lead-wake mint (nil: never).
	LeadWakeAllowed(ctx context.Context, agentID, swarmID, threadID string, since *time.Time) (bool, error)
}

// Invocations is what the sessions module knows about command runs (ADR-0038): the extensions module implements it.
type Invocations interface {
	// CommandTrigger is who asked for the invocation, found only when it is the agent's, running, and in this thread.
	CommandTrigger(ctx context.Context, agentID, threadID, invocationID string) (invokerID string, found bool, err error)
}

// WithInvocations wires command runs: a turn that runs an invocation may mint its token.
func WithInvocations(i Invocations) Option { return func(s *Service) { s.invocations = i } }

// Option configures the service.
type Option func(*Service)

// WithSessionTokens wires what minting a session token needs: the trigger records, the token store and swarms.
func WithSessionTokens(triggers auth.SessionTriggers, tokens auth.SessionTokens, subAgents SubAgents) Option {
	return func(s *Service) { s.triggers, s.tokens, s.subAgents = triggers, tokens, subAgents }
}

// New creates the service. directory resolves agents and units, runners the agent's runners (both identity);
// clock says when holds expire (nil: the system clock).
func New(events *eventstore.Store, pool *pgxpool.Pool, directory auth.Directory, runners Runners, threadRoot ThreadRoot, clock kernel.Clock, opts ...Option) *Service {
	if clock == nil {
		clock = kernel.SystemClock{}
	}
	s := &Service{events: events, q: store.New(pool), directory: directory, runners: runners, threadRoot: threadRoot, clock: clock}
	for _, o := range opts {
		o(s)
	}
	return s
}

// errRepoNotReported is a session repo the starting runner didn't report: a runner's sessions work in its repos.
var errRepoNotReported = kernel.Invalid("invalid_repo", "this runner didn't report the session's repo",
	"Report the repo in the runner's inventory first (report_runner_status; hub daemon reports its --workdir's remotes).")

// SessionView is a thread session with its agent resolved.
type SessionView struct {
	Session store.ThreadSession
	Agent   auth.Profile
	Now     time.Time // when it was read: a hold that expired by then is shown as nobody's
}

// HeldBy is who holds the session at the time it was read, or "" for nobody.
func (v SessionView) HeldBy() string { return toSession(v.Session).HeldBy(v.Now) }

var (
	errInvalidCursor = kernel.Invalid("invalid_cursor", "the cursor is not valid", "Pass next_cursor from the previous page unchanged.")
	errInvalidState  = kernel.Invalid("invalid_thread_session_state", "unknown thread session state",
		"Use starting, working, waiting, idle or ended.")
	errNoAgent = kernel.NotFound("agent_not_found", "you have no personal agent", "Every person gets one when they first sign in.")
)

// agentOf is the agent whose sessions a sees: itself with an agent token, a person's own agent otherwise.
func (s *Service) agentOf(ctx context.Context, a auth.Actor) (string, error) {
	if a.Kind == auth.KindAgent {
		return a.ID, nil
	}
	unit, err := s.directory.Unit(ctx, a.ID)
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(unit, func(id string) bool { return id != a.ID })
	if i < 0 {
		return "", errNoAgent
	}
	return unit[i], nil
}

// List returns the sessions of a's agent in any of states (all but ended when empty), optionally of one thread,
// newest first. The cursor is a seq.
func (s *Service) List(ctx context.Context, a auth.Actor, threadID string, states []string, after string, limit int) ([]SessionView, string, error) {
	if len(states) == 0 {
		states = domain.OpenStates
	}
	for _, st := range states {
		if !slices.Contains(domain.AllStates, st) {
			return nil, "", errInvalidState
		}
	}
	before := int64(math.MaxInt64)
	if after != "" {
		var err error
		if before, err = strconv.ParseInt(after, 10, 64); err != nil {
			return nil, "", errInvalidCursor
		}
	}
	agentID, err := s.agentOf(ctx, a)
	if err != nil {
		return nil, "", err
	}
	params := store.ListSessionsParams{AgentID: agentID, States: states, BeforeSeq: before, MaxRows: int32(limit + 1)}
	if threadID != "" {
		params.ThreadID = &threadID
	}
	rows, err := s.q.ListSessions(ctx, params)
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = strconv.FormatInt(rows[len(rows)-1].Seq, 10)
	}
	views, err := s.views(ctx, agentID, rows)
	return views, next, err
}

// ThreadsOfOtherRunners lists the agent's threads whose open session another connected runner started: the inbox
// module skips them for runnerID's next_inbox_item (#139), so a thread's items reach the machine that holds its
// harness session. A thread whose runner went offline or was revoked is anyone's again.
func (s *Service) ThreadsOfOtherRunners(ctx context.Context, agentID, runnerID string) ([]string, error) {
	rows, err := s.q.OpenSessionRunners(ctx, store.OpenSessionRunnersParams{AgentID: agentID, RunnerID: runnerID})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	connected, err := s.runners.ConnectedRunners(ctx, agentID)
	if err != nil {
		return nil, err
	}
	var threads []string
	for _, r := range rows {
		if slices.Contains(connected, r.RunnerID) {
			threads = append(threads, r.ThreadID)
		}
	}
	return threads, nil
}

// RepoCascade is what choosing a runner for a new thread by its repo needs from other modules (#291).
type RepoCascade struct {
	// ThreadRepos gives, for each thread, the repo it or else its channel has (messaging); threads with none are left out.
	ThreadRepos func(ctx context.Context, threadIDs []string) (map[string]string, error)
	// PreferredRepo is the repo the agent's owner prefers new threads to work in (identity), "" for none.
	PreferredRepo func(ctx context.Context, agentID string) (string, error)
}

// WithRepoCascade lets ThreadsForOtherRunners route new threads by their repo.
func WithRepoCascade(c RepoCascade) Option { return func(s *Service) { s.cascade = c } }

// repoSets are the org repos a runner has checked out and those it can serve (clones at the first wake, #603).
type repoSets struct{ has, serves []string }

// rank is how well the runner suits a thread of the repo: 2 for one that has a checkout of it, 1 for one that can serve
// it (placement automatic), 0 otherwise (#603, #291).
func (r repoSets) rank(repo string) int {
	switch {
	case slices.Contains(r.has, repo):
		return 2
	case slices.Contains(r.serves, repo):
		return 1
	}
	return 0
}

func (s *Service) runnerRepoSets(ctx context.Context, runnerID string) (repoSets, error) {
	has, err := s.runners.RunnerRepos(ctx, runnerID)
	if err != nil {
		return repoSets{}, err
	}
	serves, err := s.runners.RunnerServes(ctx, runnerID)
	return repoSets{has: has, serves: serves}, err
}

// runnerAccepts is whether a session of the runner may name the repo: one it has, or one it can serve (it clones it at
// the first wake, so the hub hears of it only after the session started).
func (s *Service) runnerAccepts(ctx context.Context, runnerID, repo string) (bool, error) {
	sets, err := s.runnerRepoSets(ctx, runnerID)
	return sets.rank(repo) > 0, err
}

// ThreadsForOtherRunners lists, of the agent's threads in threadIDs, those a connected runner other than runnerID
// should take because it suits the thread's repo better than runnerID does (#291, #603): one that has a checkout of it
// beats one that can serve it (placement automatic: it clones it at the first wake), which beats one that can't. The
// inbox skips them for runnerID's next_inbox_item. A thread's repo is the first that is set of its own, its channel's and the agent's preferred repo;
// only the agent's own runners are looked at, so nothing of another person's runners or repos matters. Threads with no
// repo, or a repo no other connected runner suits better, are anyone's (whoever polls first), and so is a
// thread that has an open session: that is routed to the runner that holds it (ThreadsOfOtherRunners).
func (s *Service) ThreadsForOtherRunners(ctx context.Context, agentID, runnerID string, threadIDs []string) ([]string, error) {
	if len(threadIDs) == 0 || s.cascade.ThreadRepos == nil {
		return nil, nil
	}
	connected, err := s.runners.ConnectedRunners(ctx, agentID)
	if err != nil {
		return nil, err
	}
	others := slices.DeleteFunc(slices.Clone(connected), func(id string) bool { return id == runnerID })
	if len(others) == 0 {
		return nil, nil
	}
	mine, err := s.runnerRepoSets(ctx, runnerID)
	if err != nil {
		return nil, err
	}
	var otherSets []repoSets
	for _, id := range others {
		sets, err := s.runnerRepoSets(ctx, id)
		if err != nil {
			return nil, err
		}
		otherSets = append(otherSets, sets)
	}
	open, err := s.q.ThreadsWithOpenSession(ctx, store.ThreadsWithOpenSessionParams{AgentID: agentID, ThreadIds: threadIDs})
	if err != nil {
		return nil, err
	}
	repoOf, err := s.cascade.ThreadRepos(ctx, threadIDs)
	if err != nil {
		return nil, err
	}
	preferred, preferredKnown := "", false
	var skip []string
	for _, id := range threadIDs {
		if slices.Contains(open, id) {
			continue
		}
		repo := repoOf[id]
		if repo == "" {
			if !preferredKnown && s.cascade.PreferredRepo != nil {
				if preferred, err = s.cascade.PreferredRepo(ctx, agentID); err != nil {
					return nil, err
				}
			}
			preferredKnown = true
			repo = preferred
		}
		if repo != "" && slices.ContainsFunc(otherSets, func(o repoSets) bool { return o.rank(repo) > mine.rank(repo) }) {
			skip = append(skip, id)
		}
	}
	return skip, nil
}

// Start is a request to start a new session for a thread.
type Start struct {
	ThreadRef string // any message in the thread
	Harness   string
	ResumeID  string
	Mode      string
	Holder    string
	Hold      time.Duration
	Repo      string // optional: the repo it works in, a normalised remote
}

// Start binds a new session to the thread for a's agent, held by in.Holder, ending the thread's current one.
// Agent tokens only. The mode is the hub's, not the caller's (ADR-0034 decision 3): an absent one takes the mode the
// thread's wake was approved for, one that wasn't granted is 403 mode_not_granted.
func (s *Service) Start(ctx context.Context, a auth.Actor, idemKey string, in Start) (SessionView, error) {
	if a.Kind != auth.KindAgent {
		return SessionView{}, domain.ErrAgentsOnly
	}
	threadID, err := s.threadRoot(ctx, a, in.ThreadRef)
	if err != nil {
		return SessionView{}, err
	}
	if in.Repo != "" && a.RunnerID != "" {
		if ok, err := s.runnerAccepts(ctx, a.RunnerID, in.Repo); err != nil {
			return SessionView{}, err
		} else if !ok {
			return SessionView{}, errRepoNotReported
		}
	}
	if in.Mode, err = s.grantedMode(ctx, a.ID, threadID, in.Mode); err != nil {
		return SessionView{}, err
	}
	sessionID := kernel.NewID("ses")
	hash := eventstore.HashRequest(threadID, in.Harness, in.ResumeID, in.Mode, in.Holder, in.Hold, in.Repo)
	out, err := eventstore.Execute(ctx, s.events, a.Command("start_thread_session", idemKey, hash),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			current := domain.Session{}
			row, err := store.New(tx).LockOpenSessionOfThread(ctx, store.LockOpenSessionOfThreadParams{AgentID: a.ID, ThreadID: threadID})
			if err == nil {
				current = toSession(row)
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.StartSession(current, domain.Start{
				SessionID: sessionID, AgentID: a.ID, ThreadID: threadID, Harness: in.Harness, ResumeID: in.ResumeID,
				Mode: in.Mode, Holder: in.Holder, Hold: in.Hold, Repo: in.Repo, RunnerID: a.RunnerID,
			}, s.clock.Now())
			return decision(a.ID, sessionID, events, err)
		})
	if db.IsUniqueViolation(err) {
		return SessionView{}, domain.ErrHeld // another process started one for the thread at the same moment
	}
	if err != nil {
		return SessionView{}, err
	}
	return s.Session(ctx, a, out.Result)
}

// MaxNote is how many characters of a session's note the hub keeps.
const MaxNote = 500

// CleanNote makes text fit for a session's note: secret-looking values redacted (ADR-0012: the hub decides, whatever
// the daemon sent), control characters other than newlines dropped, and truncated to MaxNote characters.
func CleanNote(text string) string {
	text = secretguard.Redact(text)
	text = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, text)
	text = strings.TrimSpace(text)
	if r := []rune(text); len(r) > MaxNote {
		text = string(r[:MaxNote-1]) + "…"
	}
	return text
}

// HeldMode is the mode of the session a's agent is running a turn in for the thread of ref, and its id: the hub's
// own record of the thread's session, never anything the client says (#184). It is "" when the agent has no session
// for the thread, or none that runs a turn (idle, ended, or its hold expired): then the write has no known mode.
func (s *Service) HeldMode(ctx context.Context, a auth.Actor, ref string) (sessionID, mode string) {
	if a.Kind != auth.KindAgent {
		return "", ""
	}
	threadID, err := s.threadRoot(ctx, a, ref)
	if err != nil {
		return "", ""
	}
	row, err := s.q.HeldSessionOfThread(ctx, store.HeldSessionOfThreadParams{AgentID: a.ID, ThreadID: threadID})
	if err != nil {
		return "", ""
	}
	if toSession(row).HeldBy(s.clock.Now()) == "" || !slices.Contains([]string{domain.StateStarting, domain.StateWorking, domain.StateWaiting}, row.State) {
		return "", ""
	}
	return row.ID, row.Mode
}

// Hold gives holder the session for hold and reports state, with a note on why. Agent tokens only.
func (s *Service) Hold(ctx context.Context, a auth.Actor, idemKey, id, holder, state, note string, hold time.Duration) (SessionView, error) {
	if a.Kind != auth.KindAgent {
		return SessionView{}, domain.ErrAgentsOnly
	}
	note = CleanNote(note)
	return s.change(ctx, a, "hold_thread_session", idemKey, eventstore.HashRequest(id, holder, state, note, hold), id,
		func(sess domain.Session, now time.Time) ([]kernel.Event, error) {
			return domain.Hold(sess, holder, state, note, hold, now)
		})
}

// Release ends holder's hold, leaving the session idle or ended (with the reason it ended on its own, #286). The agent releases what it holds; its owner may
// end a session nobody holds (a restart).
func (s *Service) Release(ctx context.Context, a auth.Actor, idemKey, id, holder, state, reason string) (SessionView, error) {
	return s.change(ctx, a, "release_thread_session", idemKey, eventstore.HashRequest(id, holder, state, reason), id,
		func(sess domain.Session, now time.Time) ([]kernel.Event, error) {
			return domain.Release(sess, holder, state, reason, now)
		})
}

// ReportUsage records what a turn of the session used (#297), from its holder. Agent tokens only. Numbers only: the
// parameters have no room for content, and the domain checks the model is an identifier.
func (s *Service) ReportUsage(ctx context.Context, a auth.Actor, idemKey, id, holder string, u domain.Usage) error {
	if a.Kind != auth.KindAgent {
		return domain.ErrAgentsOnly
	}
	_, err := s.change(ctx, a, "report_thread_session_usage", idemKey, eventstore.HashRequest(id, holder, u), id,
		func(sess domain.Session, now time.Time) ([]kernel.Event, error) {
			return domain.ReportUsage(sess, holder, u, now)
		})
	return err
}

// ReportActedBeforeSaying records that a turn a person's message started acted before saying what it would do (#608),
// from its holder. Agent tokens only. The tool's name is all it carries: the domain checks it is an identifier.
func (s *Service) ReportActedBeforeSaying(ctx context.Context, a auth.Actor, idemKey, id, holder, tool string) error {
	if a.Kind != auth.KindAgent {
		return domain.ErrAgentsOnly
	}
	_, err := s.change(ctx, a, "report_thread_session_acted_before_saying", idemKey, eventstore.HashRequest(id, holder, tool), id,
		func(sess domain.Session, now time.Time) ([]kernel.Event, error) {
			return domain.ReportActedBeforeSaying(sess, holder, tool, now)
		})
	return err
}

// Stop is the owner's request to stop a session's running turn (#191): its holder is asked to, a session nobody holds
// ends at once. Person tokens only (the handler and the spec's x-person-only): the agent never decides this.
func (s *Service) Stop(ctx context.Context, a auth.Actor, idemKey, id string) (SessionView, error) {
	if a.Credential != auth.CredentialPerson {
		return SessionView{}, auth.ErrPersonOnly
	}
	return s.change(ctx, a, "stop_thread_session", idemKey, eventstore.HashRequest(id), id,
		domain.RequestStop)
}

func (s *Service) change(ctx context.Context, a auth.Actor, op, idemKey, hash, id string, decide func(domain.Session, time.Time) ([]kernel.Event, error)) (SessionView, error) {
	agentID, err := s.agentOf(ctx, a)
	if err != nil {
		return SessionView{}, err
	}
	_, err = eventstore.Execute(ctx, s.events, a.Command(op, idemKey, hash),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			row, err := store.New(tx).LockSession(ctx, id)
			if errors.Is(err, pgx.ErrNoRows) || (err == nil && row.AgentID != agentID) {
				return eventstore.Decision[string]{}, domain.ErrNotFound
			}
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := decide(toSession(row), s.clock.Now())
			return decision(row.AgentID, row.ID, events, err)
		})
	if err != nil {
		return SessionView{}, err
	}
	return s.Session(ctx, a, id)
}

// Session returns one of the sessions of a's agent; others don't exist for a.
func (s *Service) Session(ctx context.Context, a auth.Actor, id string) (SessionView, error) {
	agentID, err := s.agentOf(ctx, a)
	if err != nil {
		return SessionView{}, err
	}
	row, err := s.q.SessionByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && row.AgentID != agentID) {
		return SessionView{}, domain.ErrNotFound
	}
	if err != nil {
		return SessionView{}, err
	}
	views, err := s.views(ctx, agentID, []store.ThreadSession{row})
	if err != nil {
		return SessionView{}, err
	}
	return views[0], nil
}

func (s *Service) views(ctx context.Context, agentID string, rows []store.ThreadSession) ([]SessionView, error) {
	profiles, err := s.directory.Profiles(ctx, []string{agentID})
	if err != nil {
		return nil, err
	}
	agent, ok := profiles[agentID]
	if !ok {
		agent = auth.Profile{Kind: "agent", ID: agentID, Handle: agentID, DisplayName: agentID}
	}
	now := s.clock.Now()
	out := make([]SessionView, len(rows))
	for i, r := range rows {
		out[i] = SessionView{Session: r, Agent: agent, Now: now}
	}
	return out, nil
}

func toSession(row store.ThreadSession) domain.Session {
	sess := domain.Session{Exists: true, ID: row.ID, AgentID: row.AgentID, ThreadID: row.ThreadID, Harness: row.Harness, State: row.State, UpdatedAt: row.UpdatedAt}
	if row.RunnerID != nil {
		sess.RunnerID = *row.RunnerID
	}
	if row.Holder != nil && row.HeldUntil != nil {
		sess.Holder, sess.HeldUntil = *row.Holder, *row.HeldUntil
	}
	return sess
}

func decision(agentID, sessionID string, events []kernel.Event, err error) (eventstore.Decision[string], error) {
	if err != nil {
		return eventstore.Decision[string]{}, err
	}
	out := make([]eventstore.NewEvent, len(events))
	for i, e := range events {
		subject := sessionID
		switch ev := e.(type) {
		case domain.SessionReleased:
			subject = ev.SessionID
		case domain.SessionHeld:
			subject = ev.SessionID
		case domain.SessionStopRequested:
			subject = ev.SessionID
		case domain.SessionUsageReported:
			subject = ev.SessionID
		case domain.SessionActedBeforeSaying:
			subject = ev.SessionID
		}
		out[i] = eventstore.NewEvent{Subject: "thread_session:" + subject, Scope: auth.ActorScope(agentID), Data: e}
	}
	return eventstore.Decision[string]{Events: out, Result: sessionID}, nil
}

// sweepBatch is how many idle sessions one sweep ends at most; the next one takes the rest.
const sweepBatch = 100

// EndIdle is the hub's safety net for sessions nobody resumes (#286): it ends the idle sessions not updated for limit,
// with the reason idle_timeout, and returns how many. It coordinates and runs nothing (ADR-0006), and decides on each
// session again under its lock (domain.EndIfIdle), so one that became active since the sweep looked is left alone.
func (s *Service) EndIdle(ctx context.Context, limit time.Duration) (int, error) {
	now := s.clock.Now()
	ids, err := s.q.IdleSessionsBefore(ctx, store.IdleSessionsBeforeParams{UpdatedAt: now.Add(-limit), Limit: sweepBatch})
	if err != nil {
		return 0, err
	}
	n := 0
	for _, id := range ids {
		out, err := eventstore.Execute(ctx, s.events, eventstore.Command{ActorID: eventstore.SystemActor, Operation: "end_idle_thread_session"},
			func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[int], error) {
				row, err := store.New(tx).LockSession(ctx, id)
				if errors.Is(err, pgx.ErrNoRows) {
					return eventstore.Decision[int]{}, nil
				}
				if err != nil {
					return eventstore.Decision[int]{}, err
				}
				events := domain.EndIfIdle(toSession(row), limit, s.clock.Now())
				d, err := decision(row.AgentID, row.ID, events, nil)
				return eventstore.Decision[int]{Events: d.Events, Result: len(events)}, err
			})
		if err != nil {
			return n, err
		}
		n += out.Result
	}
	return n, nil
}

// RunIdleSweep ends idle sessions past limit now and every interval until ctx is cancelled.
func (s *Service) RunIdleSweep(ctx context.Context, limit, interval time.Duration, logger *slog.Logger) {
	sweeper.Every(ctx, interval, func(ctx context.Context) {
		if n, err := s.EndIdle(ctx, limit); err != nil && ctx.Err() == nil {
			logger.ErrorContext(ctx, "ending idle thread sessions failed", "error", err)
		} else if n > 0 {
			logger.InfoContext(ctx, "ended idle thread sessions", "count", n, "idle_for", limit.String())
		}
	})
}
