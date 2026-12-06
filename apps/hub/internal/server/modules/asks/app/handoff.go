package app

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/store"
	inboxapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Handoffs (#173, glossary): someone asks another agent to take on work and that agent's owner accepts, by answering
// an approval card (work, talk or decline) or, after a plan in talk mode, with the go-ahead. Work for someone else
// needs a connected runner that reports isolation (#182): the owner can't accept as work without one.

// Thread is the thread a handoff is made in, as the requester sees it.
type Thread struct {
	ID      string
	SpaceID string
	Direct  bool // in a direct conversation: only its participants can read it
}

// ThreadOf resolves a message to its thread for an actor who must be able to see it (messaging).
type ThreadOf func(ctx context.Context, a auth.Actor, ref string) (Thread, error)

// Isolation is the hub's guard for work for someone else (#182): it fails with a kernel error
// (isolated_runner_required) unless the agent has a connected runner that reports isolation. The identity module
// implements it.
type Isolation interface {
	RequireIsolatedRunner(ctx context.Context, agentID string) error
}

// HandoffView is a handoff with the people it names resolved.
type HandoffView struct {
	Handoff   store.Handoff
	State     string // what it comes to now: a requested handoff whose approval card expired is declined
	Requester auth.Profile
	Agent     auth.Profile
	Owner     auth.Profile
}

// handoffEvent gives a handoff's events the scope of the agent's unit (ADR-0005): the agent and its owner see them.
func handoffEvent(handoffID, agentID string, e kernel.Event) eventstore.NewEvent {
	return eventstore.NewEvent{Subject: "handoff:" + handoffID, Scope: inboxapp.ActorScope(agentID), Data: e}
}

func toHandoff(r store.Handoff) domain.Handoff {
	return domain.Handoff{
		Exists: true, ID: r.ID, RequesterID: r.RequesterID, AgentID: r.AgentID, OwnerID: r.OwnerID, State: r.State, Mode: r.Mode,
	}
}

// RequestHandoff is a request to hand work to an agent.
type RequestHandoff struct {
	Agent     string // the agent's handle: bob/agent
	ThreadRef string // any message in the thread to make it in
	What      string
	Repo      string
}

// handoffWorkOffered is whether the owner can accept as work now: their agent has a connected isolated runner.
func (s *Service) handoffWorkOffered(ctx context.Context, agentID string) (bool, error) {
	err := s.Isolation.RequireIsolatedRunner(ctx, agentID)
	var ke *kernel.Error
	switch {
	case err == nil:
		return true, nil
	case errors.As(err, &ke) && ke.Code == "isolated_runner_required":
		return false, nil
	}
	return false, err
}

// RequestHandoff asks an agent to take on a piece of work in a thread of a channel. Its owner gets an approval card
// in their direct conversation with their agent: work (only offered while their agent has a connected isolated
// runner, and the card says why when it isn't), talk (plan first) or decline.
func (s *Service) RequestHandoff(ctx context.Context, a auth.Actor, idemKey string, in RequestHandoff) (HandoffView, error) {
	agentIDs, err := s.resolveHandles(ctx, []string{in.Agent})
	if err != nil {
		return HandoffView{}, err
	}
	agentID := agentIDs[0]
	thread, err := s.ThreadOf(ctx, a, in.ThreadRef)
	if err != nil {
		return HandoffView{}, err
	}
	if thread.Direct {
		return HandoffView{}, domain.ErrHandoffPrivateThread
	}
	unit, err := s.Directory.Unit(ctx, a.ID)
	if err != nil {
		return HandoffView{}, err
	}
	profiles, err := s.resolve(ctx, []string{a.ID, agentID})
	if err != nil {
		return HandoffView{}, err
	}
	agent := profiles[agentID]
	ownerID := ""
	if agent.OnBehalfOf != nil {
		ownerID = agent.OnBehalfOf.ID
		profiles[ownerID] = *agent.OnBehalfOf
	}
	handoffID, askID, cardID := kernel.NewID("hnd"), kernel.NewID("ask"), kernel.NewID("msg")
	requested, err := domain.RequestHandoff(domain.NewHandoff{
		HandoffID: handoffID, AskID: askID, CardMessageID: cardID, RequesterID: a.ID, AgentID: agentID, OwnerID: ownerID,
		RequesterOwns: slices.Contains(unit, agentID), ThreadID: thread.ID, SpaceID: thread.SpaceID, Repo: in.Repo, What: in.What,
	})
	if err != nil {
		return HandoffView{}, err
	}
	work, err := s.handoffWorkOffered(ctx, agentID)
	if err != nil {
		return HandoffView{}, err
	}
	now := s.Clock.Now()
	expires := now.Add(WakeAskExpiry)
	ask := domain.NewAsk{
		ID: askID, Kind: domain.KindChoice, Question: handoffQuestion(requested, profiles[a.ID], askID, work),
		Options: handoffOptions(work), AskedBy: agentID, AskedFor: []string{ownerID}, ExpiresAt: &expires, Consequence: handoffConsequence(work),
	}
	hubCards, err := openCard(ask, profiles)
	if err != nil {
		return HandoffView{}, err
	}
	card, err := handoffCard(requested.HandoffID, domain.HandoffRequested, "", requested.What, requested.Repo, "", "", profiles[a.ID], agent)
	if err != nil {
		return HandoffView{}, err
	}
	hash := eventstore.HashRequest(in.Agent, in.ThreadRef, in.What, in.Repo)
	out, err := eventstore.Execute(ctx, s.events, a.Command("request_handoff", idemKey, hash),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			placed, err := s.Threads.PostDirectAs(ctx, tx, agentID, ask.AskedFor, kernel.NewID("spc"), kernel.NewID("msg"), ask.Question, ask.AskedFor, hubCards)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			created := ask.Created(placed.MessageID, placed.ThreadID, placed.SpaceID, nil)
			events := append(slices.Clone(placed.Events), askEvent(ask.ID, placed.Scope, created), handoffEvent(handoffID, agentID, requested))
			// The requester's view of the handoff (#187): a hub card in the thread, updated in place from here on.
			shown, err := s.Threads.PostNoticeWithCards(ctx, tx, thread.ID, cardID, handoffCardBody(profiles[a.ID], agent), nil, []cards.Card{card})
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events = append(events, shown.Events...)
			return eventstore.Decision[string]{Events: events, Result: handoffID}, nil
		})
	if err != nil {
		return HandoffView{}, err
	}
	return s.Handoff(ctx, a, out.Result)
}

// handoffCardBody is the text of the message that carries a handoff's card, for clients that don't draw cards.
func handoffCardBody(requester, agent auth.Profile) string {
	return fmt.Sprintf("Handoff: %s (@%s) asks %s (@%s) to take on some work.", requester.DisplayName, requester.Handle, agent.DisplayName, agent.Handle)
}

// handoffCard is a handoff's handoff@1 card (#187): where it stands, made to pass the card check whatever the
// handoff holds (one-line text, only an http(s) pull request).
func handoffCard(id, state, mode, what, repo, prURL, summary string, requester, agent auth.Profile) (cards.Card, error) {
	return cards.HandoffV1{
		HandoffID: id, State: state, Mode: mode, What: what, Repo: repo, PRURL: prURL, Summary: summary,
		Requester: cardHandoffActor(requester), Agent: cardHandoffActor(agent),
	}.Sanitized().Card()
}

func cardHandoffActor(p auth.Profile) cards.HandoffV1Actor {
	return cards.HandoffV1Actor{ID: p.ID, Handle: p.Handle, DisplayName: p.DisplayName}
}

// updateHandoffCard shows a handoff's new state on its card in the thread, in the command's transaction (the hub's
// update, messaging's message.card_updated). Handoffs from before the card have none.
func (s *Service) updateHandoffCard(ctx context.Context, tx pgx.Tx, row store.Handoff, requester, agent auth.Profile, state, mode, prURL, summary string) ([]eventstore.NewEvent, error) {
	if row.CardMessageID == "" {
		return nil, nil
	}
	card, err := handoffCard(row.ID, state, mode, row.What, row.Repo, prURL, summary, requester, agent)
	if err != nil {
		return nil, err
	}
	return s.Threads.UpdateHubCard(ctx, tx, row.CardMessageID, card)
}

func handoffOptions(work bool) []string {
	if work {
		return []string{domain.HandoffAnswerWork, domain.HandoffAnswerTalk, domain.HandoffAnswerDecline}
	}
	return []string{domain.HandoffAnswerTalk, domain.HandoffAnswerDecline}
}

// handoffConsequence is what each answer does, on the approval card (one line, at most 300 characters). Without a
// connected isolated runner it says why work is missing and how to turn isolation on (#182).
func handoffConsequence(work bool) string {
	if work {
		return "Work: your agent may change code for them, isolated. Talk: it only replies with a plan, and you give the go-ahead. Decline: nothing runs."
	}
	return "No work: none of your agent's runners reports isolation (start hub daemon --isolation nono|srt). Talk: it only replies with a plan; give the go-ahead once isolation is on. Decline: nothing runs."
}

func handoffQuestion(h domain.HandoffRequestedEvent, requester auth.Profile, askID string, work bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s (@%s) asks me to take on this work (thread %s):\n\n%s\n", requester.DisplayName, requester.Handle, h.ThreadID, h.What)
	if h.Repo != "" {
		fmt.Fprintf(&b, "\nRepo: %s\n", h.Repo)
	}
	if work {
		b.WriteString("\nwork: I do it, isolated, and may change code. talk: I reply with a plan and you give the go-ahead. decline: nothing runs.")
	} else {
		b.WriteString("\nWork is off: none of your runners reports isolation (start `hub daemon --isolation nono` or srt). talk: I reply with a plan and you give the go-ahead once it is on. decline: nothing runs.")
	}
	fmt.Fprintf(&b, "\n\nAnswer with: hub ask answer %s %s", askID, strings.Join(handoffOptions(work), "|"))
	return b.String()
}

// handoffBrief is the hub's message that hands the agent the work, in the handoff's thread.
func handoffBrief(h store.Handoff, requester, agent auth.Profile, mode string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "@%s handoff %s from %s (@%s):\n\n%s\n", agent.Handle, h.ID, requester.DisplayName, requester.Handle, h.What)
	if h.Repo != "" {
		fmt.Fprintf(&b, "\nRepo: %s\n", h.Repo)
	}
	if mode == domain.ModeWork {
		fmt.Fprintf(&b, "\nYour owner accepted it as work: you may change code, in an isolated worktree. When you are done, open a pull request and report it with `hub handoff finish %s --done --pr <url>`; if you can't, `hub handoff finish %s --failed --summary \"why\"`.", h.ID, h.ID)
	} else {
		fmt.Fprintf(&b, "\nYour owner accepted it for talk only: reply in this thread with a plan (what you would change, and where), and change nothing. They give the go-ahead with `hub handoff go-ahead %s`.", h.ID)
	}
	return b.String()
}

func handoffDeclinedNotice(h store.Handoff, requester, agent auth.Profile) string {
	return fmt.Sprintf("@%s %s's owner declined handoff %s.", requester.Handle, agent.DisplayName, h.ID)
}

func handoffFinishedNotice(h store.Handoff, requester, agent auth.Profile, outcome, prURL, summary string) string {
	var b strings.Builder
	if outcome == domain.HandoffDone {
		fmt.Fprintf(&b, "@%s %s finished handoff %s.", requester.Handle, agent.DisplayName, h.ID)
		if prURL != "" {
			fmt.Fprintf(&b, " Pull request: %s", prURL)
		}
	} else {
		fmt.Fprintf(&b, "@%s %s couldn't finish handoff %s.", requester.Handle, agent.DisplayName, h.ID)
	}
	if summary != "" {
		fmt.Fprintf(&b, "\n\n%s", summary)
	}
	return b.String()
}

// handoffPeople are the profiles of the people a handoff names.
func (s *Service) handoffPeople(ctx context.Context, h store.Handoff) (requester, agent, owner auth.Profile, err error) {
	profiles, err := s.resolve(ctx, []string{h.RequesterID, h.AgentID, h.OwnerID})
	return profiles[h.RequesterID], profiles[h.AgentID], profiles[h.OwnerID], err
}

// answerHandoff is the owner's answer to a handoff's approval card, inside the answer_ask command: it decides the
// handoff, refuses work without a connected isolated runner, and tells the agent (the brief) or the requester
// (declined) in the handoff's thread.
func (s *Service) answerHandoff(ctx context.Context, tx pgx.Tx, row store.Handoff, ownerID, answer string) ([]eventstore.NewEvent, error) {
	briefID := kernel.NewID("msg")
	decided, err := domain.AnswerHandoff(toHandoff(row), ownerID, answer, briefID)
	if err != nil {
		return nil, err
	}
	return s.handoffDecided(ctx, tx, row, decided, briefID)
}

// handoffDecided turns the decision on a handoff into its events and the notice in its thread.
func (s *Service) handoffDecided(ctx context.Context, tx pgx.Tx, row store.Handoff, decided kernel.Event, briefID string) ([]eventstore.NewEvent, error) {
	requester, agent, _, err := s.handoffPeople(ctx, row)
	if err != nil {
		return nil, err
	}
	events := []eventstore.NewEvent{handoffEvent(row.ID, row.AgentID, decided)}
	var notice string
	var mentions []string
	switch ev := decided.(type) {
	case domain.HandoffAcceptedEvent:
		if ev.Mode == domain.ModeWork {
			if err := s.Isolation.RequireIsolatedRunner(ctx, row.AgentID); err != nil {
				return nil, err
			}
		}
		notice, mentions = handoffBrief(row, requester, agent, ev.Mode), []string{row.AgentID}
	case domain.HandoffDeclinedEvent:
		notice, mentions = handoffDeclinedNotice(row, requester, agent), []string{row.RequesterID}
	}
	placed, err := s.Threads.PostNotice(ctx, tx, row.ThreadID, briefID, notice, mentions)
	if err != nil {
		return nil, err
	}
	state, mode := domain.HandoffDeclined, ""
	if ev, ok := decided.(domain.HandoffAcceptedEvent); ok {
		state, mode = domain.HandoffAccepted, ev.Mode
	}
	shown, err := s.updateHandoffCard(ctx, tx, row, requester, agent, state, mode, "", "")
	if err != nil {
		return nil, err
	}
	return append(append(events, placed.Events...), shown...), nil
}

// GoAheadHandoff is the owner's go-ahead for a handoff they accepted for talk only (plan first): the agent may now
// do the work. Owner-only: the caller checked the person token. It needs a connected isolated runner.
func (s *Service) GoAheadHandoff(ctx context.Context, a auth.Actor, idemKey, handoffID string) (HandoffView, error) {
	if _, err := s.Handoff(ctx, a, handoffID); err != nil {
		return HandoffView{}, err
	}
	_, err := eventstore.Execute(ctx, s.events, a.Command("go_ahead_handoff", idemKey, eventstore.HashRequest(handoffID)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			row, err := lockHandoff(ctx, tx, handoffID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			briefID := kernel.NewID("msg")
			decided, err := domain.GoAhead(toHandoff(row), a.UserID, briefID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := s.handoffDecided(ctx, tx, row, decided, briefID)
			return eventstore.Decision[string]{Events: events, Result: handoffID}, err
		})
	if err != nil {
		return HandoffView{}, err
	}
	return s.Handoff(ctx, a, handoffID)
}

// FinishHandoff records how the handoff went, reported by the agent that was asked, and tells the requester in the
// handoff's thread.
func (s *Service) FinishHandoff(ctx context.Context, a auth.Actor, idemKey, handoffID, outcome, prURL, summary string) (HandoffView, error) {
	if _, err := s.Handoff(ctx, a, handoffID); err != nil {
		return HandoffView{}, err
	}
	hash := eventstore.HashRequest(handoffID, outcome, prURL, summary)
	_, err := eventstore.Execute(ctx, s.events, a.Command("finish_handoff", idemKey, hash),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			row, err := lockHandoff(ctx, tx, handoffID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			decided, err := domain.FinishHandoff(toHandoff(row), a.ID, outcome, prURL, summary)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			finished := decided.(domain.HandoffFinishedEvent)
			requester, agent, _, err := s.handoffPeople(ctx, row)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			placed, err := s.Threads.PostNotice(ctx, tx, row.ThreadID, kernel.NewID("msg"),
				handoffFinishedNotice(row, requester, agent, finished.Outcome, finished.PRURL, finished.Summary), []string{row.RequesterID})
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			shown, err := s.updateHandoffCard(ctx, tx, row, requester, agent, finished.Outcome, row.Mode, finished.PRURL, finished.Summary)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events := append([]eventstore.NewEvent{handoffEvent(row.ID, row.AgentID, decided)}, placed.Events...)
			return eventstore.Decision[string]{Events: append(events, shown...), Result: handoffID}, nil
		})
	if err != nil {
		return HandoffView{}, err
	}
	return s.Handoff(ctx, a, handoffID)
}

func lockHandoff(ctx context.Context, tx pgx.Tx, id string) (store.Handoff, error) {
	row, err := store.New(tx).LockHandoff(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Handoff{}, domain.ErrHandoffNotFound
	}
	return row, err
}

// canSeeHandoff: the requester, the agent asked and its owner, and their units.
func (s *Service) canSeeHandoff(ctx context.Context, a auth.Actor, h store.Handoff) (bool, error) {
	unit, err := s.Directory.Unit(ctx, a.ID)
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(unit, func(id string) bool { return id == h.RequesterID || id == h.AgentID || id == h.OwnerID }), nil
}

// Handoff returns a handoff the actor made, was asked, or whose agent they own.
func (s *Service) Handoff(ctx context.Context, a auth.Actor, id string) (HandoffView, error) {
	row, err := s.q.HandoffByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return HandoffView{}, domain.ErrHandoffNotFound
	}
	if err != nil {
		return HandoffView{}, err
	}
	if ok, err := s.canSeeHandoff(ctx, a, row); err != nil || !ok {
		if err == nil {
			err = domain.ErrHandoffNotFound
		}
		return HandoffView{}, err
	}
	views, err := s.handoffViews(ctx, []store.Handoff{row})
	if err != nil {
		return HandoffView{}, err
	}
	return views[0], nil
}

// Handoffs returns a page of the handoffs the actor's unit made, was asked or owns, newest first. The cursor is a seq.
func (s *Service) Handoffs(ctx context.Context, a auth.Actor, after string, limit int) ([]HandoffView, string, error) {
	before := int64(math.MaxInt64)
	if after != "" {
		var err error
		if before, err = strconv.ParseInt(after, 10, 64); err != nil {
			return nil, "", errInvalidCursor
		}
	}
	unit, err := s.Directory.Unit(ctx, a.ID)
	if err != nil {
		return nil, "", err
	}
	rows, err := s.q.ListHandoffs(ctx, store.ListHandoffsParams{ActorIds: unit, BeforeSeq: before, MaxRows: int32(limit + 1)})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = strconv.FormatInt(rows[len(rows)-1].Seq, 10)
	}
	views, err := s.handoffViews(ctx, rows)
	return views, next, err
}

func (s *Service) handoffViews(ctx context.Context, rows []store.Handoff) ([]HandoffView, error) {
	var ids []string
	for _, r := range rows {
		ids = append(ids, r.RequesterID, r.AgentID, r.OwnerID)
	}
	profiles, err := s.resolve(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]HandoffView, len(rows))
	for i, r := range rows {
		state := r.State
		if state == domain.HandoffRequested {
			ask, err := s.q.AskByID(ctx, r.AskID)
			if err != nil {
				return nil, err
			}
			state = domain.HandoffStateNow(state, ask.State)
		}
		out[i] = HandoffView{Handoff: r, State: state, Requester: profiles[r.RequesterID], Agent: profiles[r.AgentID], Owner: profiles[r.OwnerID]}
	}
	return out, nil
}

// briefOf is the handoff whose brief a wake request's trigger is, for the wake decision.
func briefOf(ctx context.Context, q *store.Queries, agentID, messageID string) (*domain.HandoffBrief, *store.Handoff, error) {
	row, err := q.HandoffOfBrief(ctx, store.HandoffOfBriefParams{AgentID: agentID, Column2: messageID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	return &domain.HandoffBrief{ID: row.ID, State: row.State, Mode: row.Mode}, &row, nil
}

// HandoffsOfThread returns the handoffs made in a thread, newest first. It doesn't check visibility: the caller has checked
// that the actor can read the thread (the thread overview, #364), where a handoff's request is a message anyway.
func (s *Service) HandoffsOfThread(ctx context.Context, threadID string) ([]HandoffView, error) {
	rows, err := s.q.HandoffsOfThread(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return s.handoffViews(ctx, rows)
}
