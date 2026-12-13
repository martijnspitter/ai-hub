package app

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Watching a session live (#706). The owner (a person token) asks the runner that ran their agent's session to open a
// terminal view of it; the runner's daemon (its runner token) lists the requests for its own sessions and answers.
// The events carry the owner's scope (owner:<id>): the owner's person token sees them on the stream, the agent never,
// and the daemon reads its requests through list_runner_view_requests, filtered by the runner id of its token.

// ViewRequestTTL is how long a request waits for its runner: a daemon that returns later doesn't open tabs nobody waits
// for. ViewJoinWindow is how long asking again for the same session joins the request that is still waiting.
const (
	ViewRequestTTL = 2 * time.Minute
	ViewJoinWindow = 30 * time.Second
)

// ownerScope is the visibility scope of events only a person sees, never their agent (ADR-0027): asks.OwnerScope's form.
func ownerScope(userID string) string { return "owner:" + userID }

func viewEvent(runnerID, ownerID string, e kernel.Event) eventstore.NewEvent {
	return eventstore.NewEvent{Subject: "runner:" + runnerID, Scope: ownerScope(ownerID), Data: e}
}

// OpenView is the owner's request to watch one of their agent's sessions live on the machine that ran it. Person tokens
// only (the spec's x-person-only and here): the agent never decides what is shown on its owner's screen. A session that
// isn't the owner's agent's doesn't exist for them (404); 409 runner_cannot_open_views when its runner reports no viewer.
func (s *Service) OpenView(ctx context.Context, a auth.Actor, idemKey, sessionID string) (store.SessionViewRequest, error) {
	if a.Credential != auth.CredentialPerson {
		return store.SessionViewRequest{}, auth.ErrPersonOnly
	}
	agentID, err := s.agentOf(ctx, a)
	if err != nil {
		return store.SessionViewRequest{}, err
	}
	// The runner's report is read before the transaction: a second pool connection is never taken while one is held.
	row, err := s.q.SessionByID(ctx, sessionID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && row.AgentID != agentID) {
		return store.SessionViewRequest{}, domain.ErrNotFound
	}
	if err != nil {
		return store.SessionViewRequest{}, err
	}
	var viewers []string
	if row.RunnerID != nil {
		if viewers, err = s.runners.RunnerCanOpenViews(ctx, *row.RunnerID); err != nil {
			return store.SessionViewRequest{}, err
		}
	}
	out, err := eventstore.Execute(ctx, s.events, a.Command("open_session_view", idemKey, eventstore.HashRequest(sessionID)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			q := store.New(tx)
			locked, err := q.LockSession(ctx, sessionID)
			if errors.Is(err, pgx.ErrNoRows) || (err == nil && locked.AgentID != agentID) {
				return eventstore.Decision[string]{}, domain.ErrNotFound
			}
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.RequestView(toSession(locked), viewers, a.UserID, kernel.NewID("vwr"))
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			if waiting, err := q.WaitingViewOfSession(ctx, store.WaitingViewOfSessionParams{SessionID: sessionID, RequestedAt: s.clock.Now().Add(-ViewJoinWindow)}); err == nil {
				return eventstore.Decision[string]{Result: waiting.ID}, nil // asking again joins the request that waits
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[string]{}, err
			}
			out := make([]eventstore.NewEvent, len(events))
			requestID := ""
			for i, e := range events {
				ev := e.(domain.RunnerViewRequested)
				out[i], requestID = viewEvent(ev.RunnerID, a.UserID, e), ev.RequestID
			}
			return eventstore.Decision[string]{Events: out, Result: requestID}, nil
		})
	if err != nil {
		return store.SessionViewRequest{}, err
	}
	return s.q.ViewRequestByID(ctx, out.Result)
}

// WaitingViews are the requests for sessions the calling runner ran that nobody answered yet, oldest first, at most
// ViewRequestTTL old. Only the runner's own token (the handler requires one): another runner's request is never in it.
func (s *Service) WaitingViews(ctx context.Context, a auth.Actor, limit int) ([]store.SessionViewRequest, error) {
	if a.Credential != auth.CredentialAgent || a.RunnerID == "" || a.Session != nil {
		return nil, auth.ErrRunnerOnly
	}
	return s.q.WaitingViewRequests(ctx, store.WaitingViewRequestsParams{RunnerID: a.RunnerID, Since: s.clock.Now().Add(-ViewRequestTTL), MaxRows: int32(limit)})
}

// AnswerView records what the calling runner's daemon did with one of its requests. Answering again changes nothing.
func (s *Service) AnswerView(ctx context.Context, a auth.Actor, idemKey, id, result, notice string) (store.SessionViewRequest, error) {
	if a.Credential != auth.CredentialAgent || a.RunnerID == "" || a.Session != nil {
		return store.SessionViewRequest{}, auth.ErrRunnerOnly
	}
	_, err := eventstore.Execute(ctx, s.events, a.Command("answer_runner_view_request", idemKey, eventstore.HashRequest(id, result, notice)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			row, err := store.New(tx).LockViewRequest(ctx, id)
			if errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[string]{}, domain.ErrViewRequestNotFound
			}
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.AnswerView(domain.ViewRequest{Exists: true, ID: row.ID, SessionID: row.SessionID, RunnerID: row.RunnerID, OwnerID: row.OwnerID, State: row.State}, a.RunnerID, result, CleanNote(notice))
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			out := make([]eventstore.NewEvent, len(events))
			for i, e := range events {
				out[i] = viewEvent(row.RunnerID, row.OwnerID, e)
			}
			return eventstore.Decision[string]{Events: out, Result: id}, nil
		})
	if err != nil {
		return store.SessionViewRequest{}, err
	}
	return s.q.ViewRequestByID(ctx, id)
}
