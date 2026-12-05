package store

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// Projector keeps swarms and swarm_sub_agents in step with the log (in the command's transaction).
type Projector struct{}

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "swarms" }

// Project implements eventstore.Projector.
func (Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	q := New(tx)
	switch e.Type {
	case domain.TypeSwarmStarted:
		var ev domain.SwarmStarted
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.InsertSwarm(ctx, InsertSwarmParams{
			ID: ev.SwarmID, AgentID: ev.AgentID, Title: ev.Title, ChannelID: ev.ChannelID, MaxSubAgents: int32(ev.MaxSubAgents), KeyHash: ev.KeyHash,
			CreatedAt: e.OccurredAt, Seq: e.Seq, ThreadID: nonEmpty(ev.ThreadID),
		})
	case domain.TypeSubAgentAdded:
		var ev domain.SubAgentAdded
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.InsertSubAgent(ctx, InsertSubAgentParams{
			SwarmID: ev.SwarmID, Number: int32(ev.Number), ThreadID: ev.ThreadID, Brief: ev.Brief, CreatedAt: e.OccurredAt,
		})
	case domain.TypeSubAgentStarted:
		var ev domain.SubAgentStarted
		if err := e.Decode(&ev); err != nil {
			return err
		}
		var runner *string
		if ev.RunnerID != "" {
			runner = &ev.RunnerID
		}
		return q.SetSubAgentRunning(ctx, SetSubAgentRunningParams{SwarmID: ev.SwarmID, Number: int32(ev.Number), RunnerID: runner, UpdatedAt: e.OccurredAt})
	case domain.TypeSubAgentStopRequested:
		var ev domain.SubAgentStopRequested
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetSubAgentStopping(ctx, SetSubAgentStoppingParams{SwarmID: ev.SwarmID, Number: int32(ev.Number), UpdatedAt: e.OccurredAt})
	case domain.TypeSubAgentFinished:
		var ev domain.SubAgentFinished
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetSubAgentFinished(ctx, SetSubAgentFinishedParams{
			SwarmID: ev.SwarmID, Number: int32(ev.Number), State: ev.State, Reason: optional(ev.Reason), CostUsd: ev.CostUSD,
			InputTokens: ev.InputTokens, OutputTokens: ev.OutputTokens, UpdatedAt: e.OccurredAt,
		})
	case domain.TypeSwarmStopped:
		var ev domain.SwarmStopped
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetSwarmStopped(ctx, SetSwarmStoppedParams{ID: ev.SwarmID, UpdatedAt: e.OccurredAt})
	case domain.TypeSettingsUpdated:
		var ev domain.SettingsUpdated
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetSettings(ctx, SetSettingsParams{
			AgentID: ev.AgentID, Model: ev.Model, SubAgentModel: ev.SubAgentModel, MaxSubAgents: int32(ev.MaxSubAgents), UpdatedAt: e.OccurredAt,
		})
	}
	return nil
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// Reset implements eventstore.Projector.
func (Projector) Reset(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, `DELETE FROM swarm_sub_agents`); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM swarms`); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `DELETE FROM swarm_settings`)
	return err
}

// Projectors is everything this module projects.
func Projectors() []eventstore.Projector { return []eventstore.Projector{Projector{}} }

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
