package app

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

var _ auth.SessionTriggers = (*Service)(nil)

// SessionTrigger is what triggered the agent's latest approved turn in a thread, read from the hub's own wake and
// handoff records (ADR-0034 decision 1 and 3): never from anything a client says. The newest approved wake request is
// the trigger; the modes it was granted are those of the approved wake requests for the same inbox item (an owner
// who approved a work wake only as talk grants talk). A handoff's work is triggered by who handed it off; any other
// wake by the author of the waking message. Found is false when the thread has no approved wake.
func (s *Service) SessionTrigger(ctx context.Context, agentID, threadID string) (auth.SessionTrigger, error) {
	rows, err := s.q.ApprovedWakesOfThread(ctx, store.ApprovedWakesOfThreadParams{AgentID: agentID, ThreadID: threadID})
	if err != nil || len(rows) == 0 {
		return auth.SessionTrigger{}, err
	}
	latest := rows[0]
	out := auth.SessionTrigger{Found: true, ItemID: latest.ItemID, ActorID: latest.TriggerAuthorID}
	for _, r := range rows {
		if r.ItemID != latest.ItemID {
			continue
		}
		mode := r.Mode
		if mode == domain.ModeWork && r.AskAnswer != nil && *r.AskAnswer == domain.AnswerApproveTalk {
			mode = domain.ModeTalk
		}
		out.Modes = append(out.Modes, mode)
	}
	handoff, err := s.q.HandoffOfBrief(ctx, store.HandoffOfBriefParams{AgentID: agentID, Column2: latest.MessageID})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return auth.SessionTrigger{}, err
	}
	if err == nil {
		out.HandoffID, out.ActorID = handoff.ID, handoff.RequesterID
	}
	return out, nil
}

// TurnTrigger is what triggered the turn that runs for these inbox items of the thread, read from the hub's own wake
// and handoff records (ADR-0034 decision 1): never from anything a client says. Every item must be one the agent's
// wake was approved for in this thread, or Found is false. Each item has its trigger actor (a handoff's requester, else
// the author of the waking message); ActorIDs lists the distinct ones in order. The modes are those every item was
// approved for: a turn runs in work mode only when each of its items was approved for work.
func (s *Service) TurnTrigger(ctx context.Context, agentID, threadID string, itemIDs []string) (auth.SessionTrigger, error) {
	if len(itemIDs) == 0 {
		return auth.SessionTrigger{}, nil
	}
	rows, err := s.q.ApprovedWakesOfItems(ctx, store.ApprovedWakesOfItemsParams{AgentID: agentID, ThreadID: threadID, ItemIds: itemIDs})
	if err != nil {
		return auth.SessionTrigger{}, err
	}
	out := auth.SessionTrigger{Found: true}
	for n, id := range itemIDs {
		if slices.Contains(itemIDs[:n], id) {
			continue
		}
		var modes []string
		actor, found := "", false
		for _, r := range rows {
			if r.ItemID != id {
				continue
			}
			if !found {
				found, actor = true, r.TriggerAuthorID
				handoff, err := s.q.HandoffOfBrief(ctx, store.HandoffOfBriefParams{AgentID: agentID, Column2: r.MessageID})
				if err != nil && !errors.Is(err, pgx.ErrNoRows) {
					return auth.SessionTrigger{}, err
				}
				if err == nil {
					actor, out.HandoffID = handoff.RequesterID, handoff.ID
				}
			}
			mode := r.Mode
			if mode == domain.ModeWork && r.AskAnswer != nil && *r.AskAnswer == domain.AnswerApproveTalk {
				mode = domain.ModeTalk
			}
			if !slices.Contains(modes, mode) {
				modes = append(modes, mode)
			}
		}
		if !found {
			return auth.SessionTrigger{}, nil // one item with no approved wake: nothing to derive a scope from
		}
		if !slices.Contains(out.ActorIDs, actor) {
			out.ActorIDs = append(out.ActorIDs, actor)
		}
		if n == 0 {
			out.Modes = modes
		} else {
			out.Modes = slices.DeleteFunc(out.Modes, func(m string) bool { return !slices.Contains(modes, m) })
		}
	}
	out.ItemID, out.ActorID = itemIDs[len(itemIDs)-1], out.ActorIDs[0]
	return out, nil
}
