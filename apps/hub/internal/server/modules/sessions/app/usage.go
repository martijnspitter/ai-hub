package app

import (
	"context"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// DefaultUsageWindow is how far back a usage read looks when it isn't told.
const DefaultUsageWindow = 7 * 24 * time.Hour

// UsageView is what an agent's sessions used in a window (#297): numbers only, summed from the turns the daemon
// reported.
type UsageView struct {
	Agent     auth.Profile
	Since     time.Time
	Until     time.Time
	Total     store.UsageTotalRow
	ByDay     []store.UsageByDayRow
	BySession []store.UsageBySessionRow
	BySwarm   []store.UsageBySwarmRow
}

// Usage reads the usage of a's agent (an agent its own, a person their agent's) between since and until, optionally
// of one swarm. A zero since is seven days before until; a zero until is now.
func (s *Service) Usage(ctx context.Context, a auth.Actor, since, until time.Time, swarmID string) (UsageView, error) {
	agentID, err := s.agentOf(ctx, a)
	if err != nil {
		return UsageView{}, err
	}
	if until.IsZero() {
		until = s.clock.Now().Add(time.Second) // a turn reported this very second counts
	}
	if since.IsZero() {
		since = until.Add(-DefaultUsageWindow)
	}
	var swarm *string
	if swarmID != "" {
		swarm = &swarmID
	}
	v := UsageView{Since: since, Until: until}
	if v.Total, err = s.q.UsageTotal(ctx, store.UsageTotalParams{AgentID: agentID, Since: since, Until: until, SwarmID: swarm}); err != nil {
		return UsageView{}, err
	}
	if v.ByDay, err = s.q.UsageByDay(ctx, store.UsageByDayParams{AgentID: agentID, Since: since, Until: until, SwarmID: swarm}); err != nil {
		return UsageView{}, err
	}
	if v.BySession, err = s.q.UsageBySession(ctx, store.UsageBySessionParams{AgentID: agentID, Since: since, Until: until, SwarmID: swarm}); err != nil {
		return UsageView{}, err
	}
	if v.BySwarm, err = s.q.UsageBySwarm(ctx, store.UsageBySwarmParams{AgentID: agentID, Since: since, Until: until, SwarmID: swarm}); err != nil {
		return UsageView{}, err
	}
	profiles, err := s.directory.Profiles(ctx, []string{agentID})
	if err != nil {
		return UsageView{}, err
	}
	v.Agent = profiles[agentID]
	if v.Agent.ID == "" {
		v.Agent = auth.Profile{Kind: "agent", ID: agentID, Handle: agentID, DisplayName: agentID}
	}
	return v, nil
}
