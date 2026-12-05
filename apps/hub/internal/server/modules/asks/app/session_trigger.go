package app

import (
	"context"
	"errors"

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
