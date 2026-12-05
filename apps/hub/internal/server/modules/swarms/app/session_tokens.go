package app

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/store"
)

// BriefOfThread says whether the thread is the brief thread of one of the agent's sub-agents (ADR-0034: a session on
// a brief thread is a sub-agent's, and its token is `brief`), and whether that sub-agent still runs: it does while its
// swarm is at work and it has been taken and not stopped, finished or failed. The hub's own records, never the daemon's
// word.
func (s *Service) BriefOfThread(ctx context.Context, agentID, threadID string) (isBrief, running bool, err error) {
	row, err := s.q.SubAgentOfThread(ctx, store.SubAgentOfThreadParams{AgentID: agentID, ThreadID: threadID})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	return true, row.State == domain.SubRunning && row.SwarmState == domain.StateWorking, nil
}

// LeadWakeAllowed says whether the hub's swarm record allows a lead wake for the agent in this thread (ADR-0034
// decision 2): the swarm is the agent's, is working, was started from this thread, and one of its sub-agents ended since
// the previous lead-wake mint (nil: never minted). A runner can't claim a wake the records don't show.
func (s *Service) LeadWakeAllowed(ctx context.Context, agentID, swarmID, threadID string, since *time.Time) (bool, error) {
	return s.q.LeadWakeAllowed(ctx, store.LeadWakeAllowedParams{ID: swarmID, AgentID: agentID, ThreadID: &threadID, Since: since})
}
