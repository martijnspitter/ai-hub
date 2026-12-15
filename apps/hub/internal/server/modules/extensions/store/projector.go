package store

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// Projector keeps extensions, extension_commands and command_invocations, and the hub's offered extensions and switches
// (hub_extensions, hub_extension_commands, hub_extension_versions, hub_commands_off; #738), in step with the log (in the
// command's transaction).
type Projector struct{ router *eventstore.Router[*Queries] }

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "extensions" }

// NewProjector registers one handler per event type it projects.
func NewProjector() Projector {
	r := eventstore.NewRouter(func(tx pgx.Tx) *Queries { return New(tx) })
	eventstore.On(r, domain.TypeExtensionRegistered, onRegistered)
	eventstore.On(r, domain.TypeExtensionUnlinked, func(ctx context.Context, q *Queries, _ eventstore.Recorded, ev domain.ExtensionUnlinked) error {
		return q.DeleteExtension(ctx, DeleteExtensionParams{UserID: ev.UserID, ID: ev.ExtensionID})
	})
	eventstore.On(r, domain.TypeCommandInvoked, onInvoked)
	eventstore.On(r, domain.TypeCommandStarted, func(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.CommandStarted) error {
		var runner *string
		if ev.RunnerID != "" {
			runner = &ev.RunnerID
		}
		return q.MarkInvocationStarted(ctx, MarkInvocationStartedParams{ID: ev.InvocationID, RunnerID: runner, StartedAt: &e.OccurredAt})
	})
	eventstore.On(r, domain.TypeCommandFinished, func(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.CommandFinished) error {
		return q.MarkInvocationFinished(ctx, MarkInvocationFinishedParams{ID: ev.InvocationID, State: ev.State, Reason: ev.Reason, FinishedAt: &e.OccurredAt})
	})
	eventstore.On(r, domain.TypeCommandResultPosted, func(ctx context.Context, q *Queries, _ eventstore.Recorded, ev domain.CommandResultPosted) error {
		return q.SetInvocationResult(ctx, SetInvocationResultParams{ID: ev.InvocationID, ResultMessageID: &ev.MessageID})
	})
	eventstore.On(r, domain.TypeExtensionOffered, onOffered)
	eventstore.On(r, domain.TypeExtensionWithdrawn, func(ctx context.Context, q *Queries, _ eventstore.Recorded, ev domain.ExtensionWithdrawn) error {
		if err := q.ForgetCommandsOff(ctx, ev.ExtensionID); err != nil {
			return err
		}
		return q.DeleteHubExtension(ctx, ev.ExtensionID)
	})
	eventstore.On(r, domain.TypeCommandTurnedOff, func(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.CommandTurnedOff) error {
		return q.TurnCommandOff(ctx, TurnCommandOffParams{ExtensionID: ev.ExtensionID, CommandID: ev.CommandID, TurnedOffBy: e.ActorID, TurnedOffAt: e.OccurredAt})
	})
	eventstore.On(r, domain.TypeCommandTurnedOn, func(ctx context.Context, q *Queries, _ eventstore.Recorded, ev domain.CommandTurnedOn) error {
		return q.TurnCommandOn(ctx, TurnCommandOnParams{ExtensionID: ev.ExtensionID, CommandID: ev.CommandID})
	})
	return Projector{router: r}
}

// Project implements eventstore.Projector.
func (p Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	return p.router.Project(ctx, tx, e)
}

// Types lists the event types it handles (pinned by a test).
func (p Projector) Types() []string { return p.router.Types() }

// Reset implements eventstore.Projector.
func (Projector) Reset(ctx context.Context, tx pgx.Tx) error {
	for _, table := range []string{
		"command_invocations", "extension_commands", "extensions",
		"hub_commands_off", "hub_extension_commands", "hub_extensions", "hub_extension_versions",
	} {
		if _, err := tx.Exec(ctx, `DELETE FROM `+table); err != nil {
			return err
		}
	}
	return nil
}

// Projectors is everything this module projects.
func Projectors() []eventstore.Projector { return []eventstore.Projector{NewProjector()} }

// onRegistered replaces the installer's catalog for the extension: linking again is how a changed manifest reaches the hub.
func onRegistered(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ExtensionRegistered) error {
	if err := q.DeleteExtension(ctx, DeleteExtensionParams{UserID: ev.UserID, ID: ev.ExtensionID}); err != nil {
		return err
	}
	if err := q.InsertExtension(ctx, InsertExtensionParams{
		UserID: ev.UserID, ID: ev.ExtensionID, Name: ev.Name, Version: ev.Version, MinHubVersion: ev.MinHubVersion, RegisteredAt: e.OccurredAt,
	}); err != nil {
		return err
	}
	for i, c := range ev.Commands {
		args, err := json.Marshal(nonNil(c.Args))
		if err != nil {
			return err
		}
		if err := q.InsertCommand(ctx, InsertCommandParams{
			UserID: ev.UserID, ExtensionID: ev.ExtensionID, ID: c.ID, Position: int32(i), Kind: c.Kind, Title: c.Title,
			Description: c.Description, Effects: c.Effects, Args: args, Output: outputJSON(c.Output),
		}); err != nil {
			return err
		}
	}
	return nil
}

// onOffered replaces the offered extension: its catalog and prompts, who offered this version and when. Its switches stay.
func onOffered(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ExtensionOffered) error {
	if err := q.UpsertHubExtension(ctx, UpsertHubExtensionParams{
		ID: ev.ExtensionID, Name: ev.Name, Version: ev.Version, MinHubVersion: ev.MinHubVersion, OfferedBy: e.ActorID, OfferedAt: e.OccurredAt,
	}); err != nil {
		return err
	}
	if err := q.UpsertHubExtensionVersion(ctx, UpsertHubExtensionVersionParams{ID: ev.ExtensionID, Version: ev.Version}); err != nil {
		return err
	}
	if err := q.DeleteHubExtensionCommands(ctx, ev.ExtensionID); err != nil {
		return err
	}
	for i, c := range ev.Commands {
		args, err := json.Marshal(nonNil(c.Args))
		if err != nil {
			return err
		}
		if err := q.InsertHubExtensionCommand(ctx, InsertHubExtensionCommandParams{
			ExtensionID: ev.ExtensionID, ID: c.ID, Position: int32(i), Kind: c.Kind, Title: c.Title, Description: c.Description,
			Effects: c.Effects, Args: args, Prompt: c.Prompt, Output: outputJSON(c.Output),
		}); err != nil {
			return err
		}
	}
	return nil
}

func onInvoked(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.CommandInvoked) error {
	if ev.Args == nil {
		ev.Args = map[string]string{}
	}
	args, err := json.Marshal(ev.Args)
	if err != nil {
		return err
	}
	if ev.References == nil {
		ev.References = map[string]domain.Reference{}
	}
	refs, err := json.Marshal(ev.References)
	if err != nil {
		return err
	}
	var thread *string
	if ev.ThreadID != "" {
		thread = &ev.ThreadID
	}
	source := domain.SourceLinked
	if ev.Source == domain.SourceHub {
		source = domain.SourceHub
	}
	return q.InsertInvocation(ctx, InsertInvocationParams{
		ID: ev.InvocationID, UserID: ev.UserID, ExtensionID: ev.ExtensionID, CommandID: ev.CommandID, Kind: ev.Kind, Effects: ev.Effects,
		AgentID: ev.AgentID, InvokerID: ev.InvokerID, ThreadID: thread, Args: args, EventID: e.ID, CreatedAt: e.OccurredAt, Scope: e.Scope,
		Source: source, ExtensionVersion: ev.ExtensionVersion, Refs: refs, Output: outputJSON(ev.Output),
	})
}

// outputJSON is a declared output as its column holds it: NULL (nil) when the command declares none.
func outputJSON(o *domain.Output) []byte {
	if o == nil {
		return nil
	}
	b, _ := json.Marshal(o) // plain strings and bools: it can't fail
	return b
}

func nonNil(a []domain.Arg) []domain.Arg {
	if a == nil {
		return []domain.Arg{}
	}
	return a
}
