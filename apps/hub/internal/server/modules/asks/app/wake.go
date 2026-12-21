package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/store"
	connectionsevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/events"
	inboxapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// RequestWake is how an agent's runner reads whether the agent may wake up in mode for an item in its inbox
// (ADR-0008). The hub decides in talk mode as the item is created (#155, Policy); this returns that decision, and
// decides now for another mode or for items from before the hub decided. The agent's policy decides: auto (wake
// now), ask_owner (a wake ask in the owner's inbox; wait for its answer with Wait), or deny (reported in the item's
// thread). Idempotent per (item, mode): asking again returns the first decision, with the wake ask as it is now.
func (s *Service) RequestWake(ctx context.Context, a auth.Actor, idemKey, itemID, mode string) (WakeView, error) {
	if a.Kind != auth.KindAgent {
		return WakeView{}, domain.ErrAgentsOnly
	}
	now := s.Clock.Now()
	existing, err := s.q.WakeRequestFor(ctx, store.WakeRequestForParams{AgentID: a.ID, ItemID: itemID, Mode: mode})
	if err == nil {
		if !waitsForRunner(existing, now) {
			return s.wakeView(ctx, a, existing)
		}
		// The decision waited for a runner (#167) and a recent one: the runner asking now is the runner it needed.
		return s.resumeWake(ctx, a, idemKey, existing, now)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return WakeView{}, err
	}
	out, err := eventstore.Execute(ctx, s.events, a.Command("request_wake", idemKey, eventstore.HashRequest(itemID, mode)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			events, requestID, err := s.waker().decide(ctx, tx, a.ID, itemID, mode, now, false)
			return eventstore.Decision[string]{Events: events, Result: requestID}, err
		})
	if isUniqueRace(err) {
		// A concurrent request for the same item and mode won: return its decision.
		return s.RequestWake(ctx, a, "", itemID, mode)
	}
	if err != nil {
		return WakeView{}, err
	}
	row, err := s.q.WakeRequestByID(ctx, out.Result)
	if err != nil {
		return WakeView{}, err
	}
	return s.wakeView(ctx, a, row)
}

// waitsForRunner reports whether a decision waits for a runner (#167) and is recent enough to get its ask.
func waitsForRunner(r store.WakeRequest, now time.Time) bool {
	return r.AskID == nil && r.Decision == domain.WakeAskOwner && r.Reason == domain.ReasonNoRunner &&
		now.Sub(r.CreatedAt) <= domain.WakeRecent
}

// resumeWake gives a decision that waited for a runner its wake ask, as the agent's runner asks about it (#167).
// Idempotent: once the ask is there, the decision no longer waits.
func (s *Service) resumeWake(ctx context.Context, a auth.Actor, idemKey string, row store.WakeRequest, now time.Time) (WakeView, error) {
	_, err := eventstore.Execute(ctx, s.events, a.Command("request_wake", idemKey, eventstore.HashRequest(row.ItemID, row.Mode, "resume")),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			events, err := s.waker().resume(ctx, tx, row.ID, now)
			return eventstore.Decision[string]{Events: events, Result: row.ID}, err
		})
	if err != nil {
		return WakeView{}, err
	}
	row, err = s.q.WakeRequestByID(ctx, row.ID)
	if err != nil {
		return WakeView{}, err
	}
	return s.wakeView(ctx, a, row)
}

func (s *Service) waker() waker {
	return waker{threads: s.Threads, items: s.Items, actors: s.Actors}
}

// waker decides wake requests through a command's transaction: in the request_wake command, and in the Policy
// as an agent's inbox item is created (#155). It reads only through the transaction: the Policy runs under the
// append lock, and takes no row locks.
type waker struct {
	threads Threads
	items   Items
	actors  Actors
}

// decide decides whether agentID may wake up in mode for itemID with the agent's policy, at now, and returns the
// events that record it: the wake request; with ask_owner the wake ask, posted to the owner; with deny a notice in
// the item's thread. Nothing when the item already has a decision for mode; requestID is that decision's id.
// hubDecides is for the Policy deciding as the item lands, not for a runner's question: an agent without a
// non-revoked runner gets no ask yet (#167, domain.ReasonNoRunner).
func (w waker) decide(ctx context.Context, tx pgx.Tx, agentID, itemID, mode string, now time.Time, hubDecides bool) (events []eventstore.NewEvent, requestID string, err error) {
	q := store.New(tx)
	if existing, err := q.WakeRequestFor(ctx, store.WakeRequestForParams{AgentID: agentID, ItemID: itemID, Mode: mode}); err == nil {
		return nil, existing.ID, nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, "", err
	}
	policy, _, err := policyOf(ctx, q, agentID)
	if err != nil {
		return nil, "", err
	}
	requestID, askID := kernel.NewID("wak"), kernel.NewID("ask")
	expiresAt := now.Add(WakeAskExpiry)
	r := domain.WakeRequest{RequestID: requestID, AskID: askID, Agent: domain.Wakee{AgentID: agentID}, Mode: mode, ExpiresAt: &expiresAt}
	if hubDecides {
		hasRunner, err := w.actors.HasRunner(ctx, tx, agentID)
		if err != nil {
			return nil, "", err
		}
		r.NoRunner = !hasRunner
		online, err := w.actors.HasOnlineRunner(ctx, tx, agentID)
		if err != nil {
			return nil, "", err
		}
		r.RunnerOffline = !online
	}
	if r.Trigger, err = w.trigger(ctx, tx, itemID); err != nil {
		return nil, "", err
	}
	if r.Trigger.Exists {
		r.LoopGuard, err = w.threads.ReplyLimit(ctx, tx, agentID, r.Trigger.ThreadID, r.Trigger.MessageID, policy.MaxAgentHops, policy.AgentThreadBudget)
		if err != nil {
			return nil, "", err
		}
	}
	if r.Trigger.Exists && mode == domain.ModeTalk {
		if r.GrantID, err = grantFor(ctx, q, agentID, r.Trigger.ThreadID, r.Trigger.AuthorID, now); err != nil {
			return nil, "", err
		}
	}
	if r.Trigger.Exists {
		if r.OpenAskID, err = openWakeAsk(ctx, q, agentID, r.Trigger, mode, now); err != nil {
			return nil, "", err
		}
	}
	var handoff *store.Handoff
	if r.Trigger.Exists {
		// The brief of a handoff its owner accepted (#173) decides instead of the policy.
		if r.Handoff, handoff, err = briefOf(ctx, q, agentID, r.Trigger.MessageID); err != nil {
			return nil, "", err
		}
	}
	profiles, err := w.profiles(ctx, tx, []string{agentID, r.Trigger.AuthorID})
	if err != nil {
		return nil, "", err
	}
	agent, author := profiles[agentID], profiles[r.Trigger.AuthorID]
	if agent.OnBehalfOf != nil {
		r.Agent.OwnerID = agent.OnBehalfOf.ID
	}
	r.Question = wakeQuestion(author, r.Trigger.ThreadID, mode, askID)
	r.Consequence = wakeConsequence(agent, author, r.Trigger.ThreadID, mode)
	requested, ask, outcome, err := domain.RequestWake(policy, r)
	if err != nil {
		return nil, "", err
	}
	events = []eventstore.NewEvent{agentEvent(agentID, requested)}
	if requested.HandoffID != "" && mode == domain.ModeWork && outcome.Decision == domain.WakeAuto {
		for _, started := range domain.StartWork(toHandoff(*handoff)) {
			events = append(events, handoffEvent(handoff.ID, agentID, started))
			// The handoff's card shows that the agent works on it (#187).
			people, err := w.profiles(ctx, tx, []string{handoff.RequesterID, agentID})
			if err != nil {
				return nil, "", err
			}
			card, err := handoffCard(handoff.ID, domain.HandoffWorking, handoff.Mode, handoff.What, handoff.Repo, "", "", people[handoff.RequesterID], people[agentID])
			if err != nil {
				return nil, "", err
			}
			if handoff.CardMessageID != "" {
				shown, err := w.threads.UpdateHubCard(ctx, tx, handoff.CardMessageID, card)
				if err != nil {
					return nil, "", err
				}
				events = append(events, shown...)
			}
		}
	}
	if ask != nil {
		asked, err := w.postAsk(ctx, tx, agent, *ask, requested)
		if err != nil {
			return nil, "", err
		}
		events = append(events, asked...)
	}
	if domain.LoopGuarded(outcome.Reason) {
		// The owners hear it, not the trigger's author: that may be the other agent, whom a notice would wake.
		owners, agents, err := w.limitOwners(ctx, tx, r.Trigger.ThreadID, agentID, r.Trigger.AuthorID)
		if err != nil {
			return nil, "", err
		}
		placed, err := w.threads.PostLimitNotice(ctx, tx, r.Trigger.ThreadID, kernel.NewID("msg"), outcome.Reason, owners, agents,
			policy.MaxAgentHops, policy.AgentThreadBudget)
		if err != nil {
			return nil, "", err
		}
		events = append(events, placed.Events...)
	} else if outcome.Decision == domain.WakeDeny && r.Trigger.AuthorID != eventstore.SystemActor && !r.Trigger.ByHub {
		body := deniedNotice(author, agent, policyDenied(agent, outcome.Reason, mode))
		placed, err := w.threads.PostNotice(ctx, tx, r.Trigger.ThreadID, kernel.NewID("msg"), body, []string{r.Trigger.AuthorID})
		if err != nil {
			return nil, "", err
		}
		events = append(events, placed.Events...)
	}
	return events, requestID, nil
}

// postAsk posts the owner's wake ask to the direct conversation between them and their agent.
func (w waker) postAsk(ctx context.Context, tx pgx.Tx, agent auth.Profile, ask domain.NewAsk, requested domain.WakeRequested) ([]eventstore.NewEvent, error) {
	hubCards, err := openCard(ask, wakeProfiles(agent))
	if err != nil {
		return nil, err
	}
	placed, err := w.threads.PostDirectAs(ctx, tx, agent.ID, ask.AskedFor, ownersOf(wakeProfiles(agent)), kernel.NewID("spc"), kernel.NewID("msg"), ask.Question, ask.AskedFor, hubCards)
	if err != nil {
		return nil, err
	}
	created := ask.Created(placed.MessageID, placed.ThreadID, placed.SpaceID, domain.WakeContextOf(requested))
	return append(placed.Events, askEvent(ask.ID, placed.Scope, created)), nil
}

// resume gives the decision requestID, which waited for a runner (#167), its wake ask, if it still may have one.
func (w waker) resume(ctx context.Context, tx pgx.Tx, requestID string, now time.Time) ([]eventstore.NewEvent, error) {
	q := store.New(tx)
	row, err := q.WakeRequestByID(ctx, requestID)
	if err != nil {
		return nil, err
	}
	if !waitsForRunner(row, now) {
		return nil, nil
	}
	policy, _, err := policyOf(ctx, q, row.AgentID)
	if err != nil {
		return nil, err
	}
	askID := kernel.NewID("ask")
	expiresAt := now.Add(WakeAskExpiry)
	r := domain.WakeRequest{RequestID: row.ID, AskID: askID, Agent: domain.Wakee{AgentID: row.AgentID}, Mode: row.Mode, ExpiresAt: &expiresAt}
	if r.Trigger, err = w.trigger(ctx, tx, row.ItemID); err != nil {
		return nil, err
	}
	if r.Trigger.Exists && row.Mode == domain.ModeTalk {
		if r.GrantID, err = grantFor(ctx, q, row.AgentID, r.Trigger.ThreadID, r.Trigger.AuthorID, now); err != nil {
			return nil, err
		}
	}
	if r.Trigger.Exists {
		if r.OpenAskID, err = openWakeAsk(ctx, q, row.AgentID, r.Trigger, row.Mode, now); err != nil {
			return nil, err
		}
	}
	profiles, err := w.profiles(ctx, tx, []string{row.AgentID, r.Trigger.AuthorID})
	if err != nil {
		return nil, err
	}
	agent, author := profiles[row.AgentID], profiles[r.Trigger.AuthorID]
	if agent.OnBehalfOf != nil {
		r.Agent.OwnerID = agent.OnBehalfOf.ID
	}
	r.Question = wakeQuestion(author, r.Trigger.ThreadID, row.Mode, askID)
	r.Consequence = wakeConsequence(agent, author, r.Trigger.ThreadID, row.Mode)
	prev := domain.WakeRequested{
		RequestID: row.ID, AgentID: row.AgentID, ItemID: row.ItemID, Mode: row.Mode, Decision: row.Decision, Reason: row.Reason,
	}
	asked, ask, err := domain.ResumeWake(policy, r, prev, row.CreatedAt, now)
	if err != nil || asked == nil {
		return nil, err
	}
	if ask == nil { // it joined the open wake ask of the thread and sender (#730)
		return []eventstore.NewEvent{agentEvent(row.AgentID, *asked)}, nil
	}
	placed, err := w.postAsk(ctx, tx, agent, *ask, domain.WakeRequested{
		RequestID: row.ID, AgentID: row.AgentID, ItemID: row.ItemID, Mode: row.Mode, ThreadID: row.ThreadID,
		TriggerAuthorID: row.TriggerAuthorID,
	})
	if err != nil {
		return nil, err
	}
	return append([]eventstore.NewEvent{agentEvent(row.AgentID, *asked)}, placed...), nil
}

// openWakeAsk returns the open wake ask of agentID for mode about trigger's thread and author at now (#730), "" for none:
// a decision that would ask the owner joins it instead of asking again.
func openWakeAsk(ctx context.Context, q *store.Queries, agentID string, trigger domain.Trigger, mode string, now time.Time) (string, error) {
	id, err := q.OpenWakeAsk(ctx, store.OpenWakeAskParams{
		AgentID: &agentID, ThreadID: &trigger.ThreadID, Mode: &mode, TriggerAuthorID: &trigger.AuthorID, Now: &now,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return id, err
}

// grantFor returns the id of the thread grant that lets senderID wake agentID in threadID at now (#156), "" for none.
func grantFor(ctx context.Context, q *store.Queries, agentID, threadID, senderID string, now time.Time) (string, error) {
	rows, err := q.GrantsOfThread(ctx, store.GrantsOfThreadParams{AgentID: agentID, ThreadID: threadID})
	if err != nil {
		return "", err
	}
	grants := make([]domain.Grant, len(rows))
	for i, row := range rows {
		grants[i] = toGrant(row)
	}
	g, _ := domain.GrantFor(grants, agentID, threadID, senderID, now)
	return g.ID, nil
}

func toGrant(row store.WakeGrant) domain.Grant {
	return domain.Grant{
		Exists: true, ID: row.ID, AgentID: row.AgentID, OwnerID: row.OwnerID, ThreadID: row.ThreadID, SenderID: row.SenderID,
		ExpiresAt: row.ExpiresAt, Revoked: row.RevokedAt != nil,
	}
}

// trigger reads the inbox item a wake request is about, and who wrote its message.
func (w waker) trigger(ctx context.Context, tx pgx.Tx, itemID string) (domain.Trigger, error) {
	item, ok, err := w.items.Item(ctx, tx, itemID)
	if err != nil || !ok {
		return domain.Trigger{}, err
	}
	author, ok, err := w.threads.MessageAuthor(ctx, tx, item.MessageID)
	if err != nil || !ok {
		return domain.Trigger{}, err
	}
	byHub, noTurn := false, false
	if author == eventstore.SystemActor {
		if author, byHub, noTurn, err = w.hubTrigger(ctx, tx, item); err != nil {
			return domain.Trigger{}, err
		}
	}
	return domain.Trigger{
		Exists: true, ItemID: item.ID, RecipientID: item.RecipientID, MessageID: item.MessageID, ThreadID: item.ThreadID,
		SpaceID: item.SpaceID, AuthorID: author, ByHub: byHub, NoTurn: noTurn,
	}, nil
}

// hubTrigger decides who triggers the agent's turn for an entry of the hub (ADR-0034, #424). A finished CI on the agent's own
// pull request follows the thread's own trigger: whoever triggered the agent's latest approved turn in the thread (the owner's
// own turn gives an owner-trigger turn, someone else's keeps the policy that applies to them), so CI never widens what the thread
// was allowed (ADR-0029). Every other entry of the hub stays the hub's, as before. The agent has no approved turn in the thread
// (a sub-agent's brief thread, whose session a swarm started): there is nothing to follow, so noTurn, and it wakes nobody and
// asks nobody (#730); whoever runs the swarm hears of the CI in their own thread.
func (w waker) hubTrigger(ctx context.Context, tx pgx.Tx, item inboxapp.ItemRef) (author string, byHub, noTurn bool, err error) {
	ci, err := w.threads.HasCardChange(ctx, tx, item.MessageID, "external_event", connectionsevents.CIChanges)
	if err != nil || !ci {
		return eventstore.SystemActor, false, false, err
	}
	rows, err := store.New(tx).ApprovedWakesOfThread(ctx, store.ApprovedWakesOfThreadParams{AgentID: item.RecipientID, ThreadID: item.ThreadID})
	if err != nil {
		return "", false, false, err
	}
	if len(rows) == 0 {
		return eventstore.SystemActor, true, true, nil
	}
	return rows[0].TriggerAuthorID, true, false, nil
}

// profiles looks profiles up through tx and fills gaps (e.g. a deleted actor) with the bare id, as resolve does.
func (w waker) profiles(ctx context.Context, tx pgx.Tx, ids []string) (map[string]auth.Profile, error) {
	profiles, err := w.actors.Profiles(ctx, tx, ids)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		if _, ok := profiles[id]; !ok {
			profiles[id] = auth.Profile{Kind: "system", ID: id, Handle: id, DisplayName: id}
		}
	}
	return profiles, nil
}

// limitOwners are whom the loop guard's notice tells when it stops agents in threadID (#95): the owners of the
// agents that end the thread and of the agents named.
func (w waker) limitOwners(ctx context.Context, tx pgx.Tx, threadID string, agentIDs ...string) (owners, agentProfiles []auth.Profile, err error) {
	agents, err := w.threads.LimitAgents(ctx, tx, threadID, agentIDs...)
	if err != nil {
		return nil, nil, err
	}
	var ownerIDs []string
	for _, id := range agents {
		unit, err := w.actors.Unit(ctx, tx, id)
		if err != nil {
			return nil, nil, err
		}
		for _, member := range unit {
			if member != id && !slices.Contains(ownerIDs, member) {
				ownerIDs = append(ownerIDs, member)
			}
		}
	}
	profiles, err := w.actors.Profiles(ctx, tx, append(slices.Clone(ownerIDs), agents...))
	if err != nil {
		return nil, nil, err
	}
	pick := func(ids []string) []auth.Profile {
		out := make([]auth.Profile, 0, len(ids))
		for _, id := range ids {
			if p, ok := profiles[id]; ok {
				out = append(out, p)
			}
		}
		return out
	}
	return pick(ownerIDs), pick(agents), nil
}

// ItemWake is what the hub's talk-mode wake decision about an inbox item comes to now (#155).
type ItemWake struct {
	State  string  // domain.WakeApproved, WakePending or WakeDeclined
	AskID  *string // the wake ask, when the owner was asked
	Reason string  // "no_runner" while the decision waits for a runner to get its ask (#167)
}

// WakesOfItems returns the talk-mode wake decisions about these inbox items, keyed by item id; items without one
// (not an agent's, or from before the hub decided) are left out. It doesn't check visibility: the inbox asks only
// about the actor's own items.
func (s *Service) WakesOfItems(ctx context.Context, itemIDs []string) (map[string]ItemWake, error) {
	out := map[string]ItemWake{}
	if len(itemIDs) == 0 {
		return out, nil
	}
	rows, err := s.q.WakesOfItems(ctx, store.WakesOfItemsParams{ItemIds: itemIDs, Mode: domain.ModeTalk})
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		state := domain.WakeStateOf(r.Decision, deref(r.AskState), deref(r.AskAnswer))
		if r.AskID == nil && r.Decision == domain.WakeAskOwner && r.Reason == domain.ReasonNoRunner {
			state = domain.WakePending // waits for a runner (#167): no ask yet
		}
		w := ItemWake{State: state, AskID: r.AskID}
		if r.AskID == nil && r.Reason == domain.ReasonNoRunner {
			w.Reason = r.Reason
		}
		out[r.ItemID] = w
	}
	return out, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (s *Service) wakeView(ctx context.Context, a auth.Actor, r store.WakeRequest) (WakeView, error) {
	profiles, err := s.resolve(ctx, []string{r.AgentID})
	if err != nil {
		return WakeView{}, err
	}
	v := WakeView{Request: r, Agent: profiles[r.AgentID]}
	if r.AskID != nil {
		ask, err := s.Ask(ctx, a, *r.AskID)
		if err != nil {
			return WakeView{}, err
		}
		v.Ask = &ask
	}
	return v, nil
}

// wakeQuestion is the wake ask's question, posted by the agent to its owner.
func wakeQuestion(author auth.Profile, threadID, mode, askID string) string {
	what := "to answer it in talk mode (read-only)"
	answers := "approve | approve-thread | deny"
	if mode == domain.ModeWork {
		what = "to work on it in work mode (may change code)"
		answers = "approve | approve-talk | deny"
	}
	return fmt.Sprintf("May I wake up %s? %s (@%s) wrote to me in thread %s (hub read %s).\n\nAnswer with: hub ask answer %s %s",
		what, author.DisplayName, author.Handle, threadID, threadID, askID, answers)
}

// wakeConsequence is what approving a wake ask does, in the hub's words, for its approval card (#90). The daemon
// wakes agents in talk mode only (read-only); work mode is said as such.
func wakeConsequence(agent, author auth.Profile, threadID, mode string) string {
	if mode == domain.ModeWork {
		return fmt.Sprintf("%s wakes up in work mode (may change code) for %s's message in thread %s. Approve talk only keeps it read-only.",
			agent.DisplayName, author.DisplayName, threadID)
	}
	return fmt.Sprintf("%s wakes up in talk mode (read-only: it reads and replies, changes no files) for %s's message in thread %s.",
		agent.DisplayName, author.DisplayName, threadID)
}

// wakeProfiles are the agent and its owner, whom a wake ask's card names.
func wakeProfiles(agent auth.Profile) map[string]auth.Profile {
	out := map[string]auth.Profile{agent.ID: agent}
	if agent.OnBehalfOf != nil {
		out[agent.OnBehalfOf.ID] = *agent.OnBehalfOf
	}
	return out
}

// deniedNotice tells the author of a message that the agent won't pick it up, and why.
func deniedNotice(author, agent auth.Profile, why string) string {
	return fmt.Sprintf("@%s %s won't pick this up: %s", author.Handle, agent.DisplayName, why)
}

func ownerName(agent auth.Profile) string {
	if agent.OnBehalfOf != nil {
		return agent.OnBehalfOf.DisplayName
	}
	return "its owner"
}

func ownerDeclined(agent auth.Profile, mode string) string {
	return fmt.Sprintf("%s declined to wake it up for %s.", ownerName(agent), mode)
}

func policyDenied(agent auth.Profile, reason, mode string) string {
	switch reason {
	case domain.ReasonSenderNotAllowed:
		return fmt.Sprintf("%s only lets certain people wake it up.", ownerName(agent))
	case domain.ReasonNoOwner:
		return "it has no owner to approve waking it up."
	}
	return fmt.Sprintf("%s doesn't let it wake up for %s.", ownerName(agent), mode)
}

// policyOf returns the agent's policy: the defaults until its owner changed it (then updated is set).
func policyOf(ctx context.Context, q *store.Queries, agentID string) (domain.Policy, *store.AgentPolicy, error) {
	row, err := q.PolicyOf(ctx, agentID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.DefaultPolicy(), nil, nil
	}
	if err != nil {
		return domain.Policy{}, nil, err
	}
	return domain.Policy{
		AnyoneMayWake: row.AnyoneMayWake, AllowedSenders: row.AllowedSenders, WakeTalk: row.WakeTalk, WakeWork: row.WakeWork,
		AwayCover: row.AwayCover, MaxAgentHops: int(row.MaxAgentHops), AgentThreadBudget: int(row.AgentThreadBudget),
	}, &row, nil
}

// ErrNoAgent is returned for a policy request by someone without a personal agent.
var ErrNoAgent = kernel.NotFound("agent_not_found", "you have no personal agent", "Every person gets one when they first sign in.")

// ownAgent is the personal agent of the person a acts as.
func (s *Service) ownAgent(ctx context.Context, a auth.Actor) (string, error) {
	unit, err := s.Directory.Unit(ctx, a.UserID)
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(unit, func(id string) bool { return id != a.UserID })
	if i < 0 {
		return "", ErrNoAgent
	}
	return unit[i], nil
}

// Policy returns the policy of the person's own agent. Owner-only: the caller checked the person token.
func (s *Service) Policy(ctx context.Context, a auth.Actor) (PolicyView, error) {
	agentID, err := s.ownAgent(ctx, a)
	if err != nil {
		return PolicyView{}, err
	}
	policy, row, err := policyOf(ctx, s.q, agentID)
	if err != nil {
		return PolicyView{}, err
	}
	profiles, err := s.resolve(ctx, append([]string{agentID}, policy.AllowedSenders...))
	if err != nil {
		return PolicyView{}, err
	}
	v := PolicyView{Agent: profiles[agentID], Policy: policy}
	for _, id := range policy.AllowedSenders {
		v.AllowedSenders = append(v.AllowedSenders, profiles[id])
	}
	if row != nil {
		v.UpdatedAt = &row.UpdatedAt
	}
	return v, nil
}

// SetPolicy is a change to an agent's policy, with senders named by handle.
type SetPolicy struct {
	AnyoneMayWake     *bool
	Senders           []string // handles; with AnyoneMayWake false
	WakeTalk          *string
	WakeWork          *string
	AwayCover         *bool
	MaxAgentHops      *int
	AgentThreadBudget *int
}

// SetPolicy changes the policy of the person's own agent. Owner-only: the caller checked the person token.
func (s *Service) SetPolicy(ctx context.Context, a auth.Actor, idemKey string, in SetPolicy) (PolicyView, error) {
	agentID, err := s.ownAgent(ctx, a)
	if err != nil {
		return PolicyView{}, err
	}
	senders, err := s.resolveHandles(ctx, in.Senders)
	if err != nil {
		return PolicyView{}, err
	}
	change := domain.PolicyChange{
		AnyoneMayWake: in.AnyoneMayWake, AllowedSenders: senders, WakeTalk: in.WakeTalk, WakeWork: in.WakeWork, AwayCover: in.AwayCover,
		MaxAgentHops: in.MaxAgentHops, AgentThreadBudget: in.AgentThreadBudget,
	}
	hash := eventstore.HashRequest(in.AnyoneMayWake, in.Senders, in.WakeTalk, in.WakeWork, in.AwayCover, in.MaxAgentHops, in.AgentThreadBudget)
	_, err = eventstore.Execute(ctx, s.events, a.Command("set_agent_policy", idemKey, hash),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			current, _, err := policyOf(ctx, store.New(tx), agentID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, _, err := domain.ChangePolicy(agentID, current, change)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			out := make([]eventstore.NewEvent, len(events))
			for i, e := range events {
				// Only the owner reads the policy (ADR-0027), on the event stream too.
				out[i] = eventstore.NewEvent{Subject: "agent:" + agentID, Scope: OwnerScope(a.UserID), Data: e}
			}
			return eventstore.Decision[string]{Events: out, Result: agentID}, nil
		})
	if err != nil {
		return PolicyView{}, err
	}
	return s.Policy(ctx, a)
}
