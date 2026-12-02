package app

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/modules/asks/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/modules/asks/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
)

// RequestWake is how an agent's runner asks whether the agent may wake up in mode for an item in its inbox
// (ADR-0008). The agent's policy decides: auto (wake now), ask_owner (a wake ask in the owner's inbox; wait for
// its answer with Wait), or deny (reported in the item's thread). Idempotent per (item, mode): asking again returns
// the first decision, with the wake ask as it is now.
func (s *Service) RequestWake(ctx context.Context, a auth.Actor, idemKey, itemID, mode string) (WakeView, error) {
	if a.Kind != auth.KindAgent {
		return WakeView{}, domain.ErrAgentsOnly
	}
	existing, err := s.q.WakeRequestFor(ctx, store.WakeRequestForParams{AgentID: a.ID, ItemID: itemID, Mode: mode})
	if err == nil {
		return s.wakeView(ctx, a, existing)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return WakeView{}, err
	}

	policy, _, err := s.policyOf(ctx, s.q, a.ID)
	if err != nil {
		return WakeView{}, err
	}
	// What the texts need to say, read before the command (no pool reads while it holds the append lock).
	var (
		trigger   domain.Trigger
		loopGuard string
	)
	if err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if trigger, err = s.trigger(ctx, tx, itemID); err != nil || !trigger.Exists {
			return err
		}
		loopGuard, err = s.Threads.ReplyLimit(ctx, tx, a.ID, trigger.ThreadID, trigger.MessageID, policy.MaxAgentHops, policy.AgentThreadBudget)
		return err
	}); err != nil {
		return WakeView{}, err
	}
	var owners []auth.Profile // whom the loop guard's notice tells
	if loopGuard != "" {
		if owners, err = s.LimitOwners(ctx, trigger.ThreadID, a.ID, trigger.AuthorID); err != nil {
			return WakeView{}, err
		}
	}
	profiles, err := s.resolve(ctx, []string{a.ID, trigger.AuthorID})
	if err != nil {
		return WakeView{}, err
	}
	agent := profiles[a.ID]
	wakee := domain.Wakee{AgentID: a.ID}
	if agent.OnBehalfOf != nil {
		wakee.OwnerID = agent.OnBehalfOf.ID
	}
	author := profiles[trigger.AuthorID]
	requestID, askID := kernel.NewID("wak"), kernel.NewID("ask")
	expiresAt := s.Clock.Now().Add(WakeAskExpiry)
	r := domain.WakeRequest{
		RequestID: requestID, AskID: askID, Agent: wakee, Mode: mode, ExpiresAt: &expiresAt,
		Question:    wakeQuestion(author, trigger.ThreadID, mode, askID),
		Consequence: wakeConsequence(agent, author, trigger.ThreadID, mode),
	}
	messageID, spaceID, noticeID := kernel.NewID("msg"), kernel.NewID("spc"), kernel.NewID("msg")

	out, err := eventstore.Execute(ctx, s.events, a.Command("request_wake", idemKey, eventstore.HashRequest(itemID, mode)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			q := store.New(tx)
			if existing, err := q.WakeRequestFor(ctx, store.WakeRequestForParams{AgentID: a.ID, ItemID: itemID, Mode: mode}); err == nil {
				return eventstore.Decision[string]{Result: existing.ID}, nil
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[string]{}, err
			}
			if r.Trigger, err = s.trigger(ctx, tx, itemID); err != nil {
				return eventstore.Decision[string]{}, err
			}
			if r.Trigger.AuthorID != trigger.AuthorID {
				return eventstore.Decision[string]{}, fmt.Errorf("wake request: the author of item %s changed", itemID)
			}
			if r.Trigger.Exists {
				r.LoopGuard, err = s.Threads.ReplyLimit(ctx, tx, a.ID, r.Trigger.ThreadID, r.Trigger.MessageID, policy.MaxAgentHops, policy.AgentThreadBudget)
				if err != nil {
					return eventstore.Decision[string]{}, err
				}
			}
			requested, ask, outcome, err := domain.RequestWake(policy, r)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events := []eventstore.NewEvent{agentEvent(a.ID, requested)}
			if ask != nil {
				// The owner's wake ask goes to the direct conversation between them and their agent.
				hubCards, err := openCard(*ask, wakeProfiles(agent))
				if err != nil {
					return eventstore.Decision[string]{}, err
				}
				placed, err := s.Threads.PostDirectAs(ctx, tx, a.ID, ask.AskedFor, spaceID, messageID, ask.Question, ask.AskedFor, hubCards)
				if err != nil {
					return eventstore.Decision[string]{}, err
				}
				created := ask.Created(placed.MessageID, placed.ThreadID, placed.SpaceID, domain.WakeContextOf(requested))
				events = append(append(events, placed.Events...), askEvent(ask.ID, placed.Scope, created))
			}
			if domain.LoopGuarded(outcome.Reason) {
				// The owners hear it, not the trigger's author: that may be the other agent, whom a notice would wake.
				placed, err := s.Threads.PostLimitNotice(ctx, tx, r.Trigger.ThreadID, noticeID, outcome.Reason, owners,
					policy.MaxAgentHops, policy.AgentThreadBudget)
				if err != nil {
					return eventstore.Decision[string]{}, err
				}
				events = append(events, placed.Events...)
			} else if outcome.Decision == domain.WakeDeny && r.Trigger.AuthorID != eventstore.SystemActor {
				body := deniedNotice(author, agent, policyDenied(agent, outcome.Reason, mode))
				placed, err := s.Threads.PostNotice(ctx, tx, r.Trigger.ThreadID, noticeID, body, []string{r.Trigger.AuthorID})
				if err != nil {
					return eventstore.Decision[string]{}, err
				}
				events = append(events, placed.Events...)
			}
			return eventstore.Decision[string]{Events: events, Result: requestID}, nil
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

// trigger reads the inbox item a wake request is about, and who wrote its message.
func (s *Service) trigger(ctx context.Context, tx pgx.Tx, itemID string) (domain.Trigger, error) {
	item, ok, err := s.Items.Item(ctx, tx, itemID)
	if err != nil || !ok {
		return domain.Trigger{}, err
	}
	author, ok, err := s.Threads.MessageAuthor(ctx, tx, item.MessageID)
	if err != nil || !ok {
		return domain.Trigger{}, err
	}
	return domain.Trigger{
		Exists: true, ItemID: item.ID, RecipientID: item.RecipientID, MessageID: item.MessageID, ThreadID: item.ThreadID,
		SpaceID: item.SpaceID, AuthorID: author,
	}, nil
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
	answers := "approve | deny"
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
func (s *Service) policyOf(ctx context.Context, q *store.Queries, agentID string) (domain.Policy, *store.AgentPolicy, error) {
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
	policy, row, err := s.policyOf(ctx, s.q, agentID)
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
			current, _, err := s.policyOf(ctx, store.New(tx), agentID)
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
