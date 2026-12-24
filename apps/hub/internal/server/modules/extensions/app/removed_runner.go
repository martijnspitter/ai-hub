package app

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/store"
	identityevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/events"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// RemovedRunnerRuns ends the command runs a removed runner leaves running (#877): only the runner that took a run ends it (#848),
// and a removed one never comes back. A reactor on identity's runner.revoked, which every way of removing a runner writes (its
// owner, a deactivated owner, an admin revoking a person's credentials), and not an in-transaction policy:
//   - each run is ended as any other write on it is, its row locked before the append lock, so it can't deadlock with the run's
//     own finish or result, which a policy (under the append lock already) would;
//   - a new reactor reads the log from the start, so a hub that upgrades also ends the runs of runners removed before.
//
// Delivered again it finds the run ended and writes nothing; a rebuild runs no reactor.
func (s *Service) RemovedRunnerRuns() eventstore.Reactor { return removedRunnerRuns{s} }

type removedRunnerRuns struct{ s *Service }

// Name implements eventstore.Reactor.
func (removedRunnerRuns) Name() string { return "extensions.removed_runner_runs" }

// Handle implements eventstore.Reactor.
func (r removedRunnerRuns) Handle(ctx context.Context, e eventstore.Recorded) error {
	if e.Type != identityevents.TypeRunnerRevoked {
		return nil
	}
	var revoked identityevents.RunnerRevoked
	if err := e.Decode(&revoked); err != nil {
		return err
	}
	ids, err := r.s.q.RunningInvocationsOfRunner(ctx, store.RunningInvocationsOfRunnerParams{AgentID: revoked.AgentID, RunnerID: revoked.RunnerID})
	if err != nil {
		return err
	}
	var errs []error
	for _, id := range ids {
		errs = append(errs, r.s.endOfRemovedRunner(ctx, revoked, id, e.CorrelationID))
	}
	return errors.Join(errs...)
}

// endOfRemovedRunner ends one run of a removed runner as the hub (domain.EndOfRemovedRunner, decided again under the row's
// lock), and its result card's frame with it.
func (s *Service) endOfRemovedRunner(ctx context.Context, revoked identityevents.RunnerRevoked, invocationID, correlationID string) error {
	cmd := eventstore.Command{ActorID: eventstore.SystemActor, Operation: "end_run_of_removed_runner", CorrelationID: correlationID}
	_, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		row, err := store.New(tx).LockInvocation(ctx, store.LockInvocationParams{ID: invocationID, AgentID: revoked.AgentID})
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		inv, err := domainInvocation(row)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		events, err := domain.EndOfRemovedRunner(inv, revoked.RunnerID)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		card, err := s.cardOfEnd(ctx, tx, inv, events)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		return eventstore.Decision[string]{Events: append(ofInvocation(row, events), card...)}, nil
	})
	return err
}
