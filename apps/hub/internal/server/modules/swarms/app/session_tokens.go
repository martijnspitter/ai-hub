package app

import (
	"context"
	"errors"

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
