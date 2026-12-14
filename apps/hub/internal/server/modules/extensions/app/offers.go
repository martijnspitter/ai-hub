package app

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// The hub's extensions (ADR-0038 amendment 1, point 3; #738): the default set and what admins offer, with a switch per command.
// Only an admin, acting as themselves, changes them; every change is an org-wide event, so it is in the log and on everyone's
// stream (the prompts are anyone's to read: list_commands carries them).

// HubExtension is one of the hub's extensions as an admin reads it: the default set (Default) or an offered one, with every
// command, its prompt and its switch.
type HubExtension struct {
	ID            string
	Name          string
	Version       string
	MinHubVersion string
	Default       bool
	OfferedBy     string
	OfferedAt     *time.Time
	Commands      []HubCommand
}

// HubCommand is one command of a hub extension.
type HubCommand struct {
	Command domain.Command
	Prompt  string
	Enabled bool
}

// hubSubject is the subject of the events about the hub's extension id.
func hubSubject(id string) string { return "hub_extension:" + id }

// hubCatalog reads the hub's extensions through q: the default set first, then the offered ones by id, each command with its switch.
func (s *Service) hubCatalog(ctx context.Context, q *store.Queries) ([]HubExtension, error) {
	offRows, err := q.ListCommandsOff(ctx)
	if err != nil {
		return nil, err
	}
	off := map[[2]string]bool{}
	for _, r := range offRows {
		off[[2]string{r.ExtensionID, r.CommandID}] = true
	}
	def := HubExtension{ID: s.hub.ID, Name: s.hub.Name, Version: s.hub.Version, Default: true, Commands: []HubCommand{}}
	for _, c := range s.hub.Commands {
		def.Commands = append(def.Commands, HubCommand{Command: c, Prompt: s.hub.Prompts[c.ID], Enabled: !off[[2]string{s.hub.ID, c.ID}]})
	}
	out := []HubExtension{def}
	rows, err := q.ListHubExtensions(ctx)
	if err != nil {
		return nil, err
	}
	cmds, err := q.ListHubExtensionCommands(ctx)
	if err != nil {
		return nil, err
	}
	byID := map[string]int{}
	for _, r := range rows {
		at := r.OfferedAt
		byID[r.ID] = len(out)
		out = append(out, HubExtension{
			ID: r.ID, Name: r.Name, Version: r.Version, MinHubVersion: r.MinHubVersion, OfferedBy: r.OfferedBy, OfferedAt: &at, Commands: []HubCommand{},
		})
	}
	for _, c := range cmds {
		cmd, err := commandOf(c.ID, c.Kind, c.Title, c.Description, c.Effects, c.Args)
		if err != nil {
			return nil, err
		}
		i, ok := byID[c.ExtensionID]
		if !ok {
			continue
		}
		out[i].Commands = append(out[i].Commands, HubCommand{Command: cmd, Prompt: c.Prompt, Enabled: !off[[2]string{c.ExtensionID, c.ID}]})
	}
	return out, nil
}

// hubExtension is the hub's extension id as hubCatalog reads it.
func (s *Service) hubExtension(ctx context.Context, id string) (HubExtension, error) {
	all, err := s.hubCatalog(ctx, s.q)
	if err != nil {
		return HubExtension{}, err
	}
	for _, h := range all {
		if h.ID == id {
			return h, nil
		}
	}
	return HubExtension{}, domain.ErrHubExtensionNotFound
}

// isOffered says whether the hub offers an extension under id.
func isOffered(ctx context.Context, q *store.Queries, id string) (bool, error) {
	_, err := q.HubExtensionByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// HubExtensions lists the hub's extensions with every command and its switch: admins only.
func (s *Service) HubExtensions(ctx context.Context, a auth.Actor) ([]HubExtension, error) {
	if err := s.admins.RequireAdmin(ctx, a); err != nil {
		return nil, err
	}
	return s.hubCatalog(ctx, s.q)
}

// Offer offers a prompt extension to the org, with its prompts by command id: admins only. Offering an id again replaces it.
func (s *Service) Offer(ctx context.Context, a auth.Actor, idemKey string, m extmanifest.Manifest, prompts map[string]string) (HubExtension, error) {
	if err := s.admins.RequireAdmin(ctx, a); err != nil {
		return HubExtension{}, err
	}
	_, err := eventstore.Execute(ctx, s.events, a.Command("offer_extension", idemKey, eventstore.HashRequest(m, prompts)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			q := store.New(tx)
			if err := q.LockHubExtensions(ctx); err != nil {
				return eventstore.Decision[string]{}, err
			}
			st, err := offerState(ctx, q, m.ID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.Offer(m, prompts, st)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			return eventstore.Decision[string]{Events: orgEvents(m.ID, events), Result: m.ID}, nil
		})
	if err != nil {
		return HubExtension{}, err
	}
	return s.hubExtension(ctx, m.ID)
}

func offerState(ctx context.Context, q *store.Queries, id string) (domain.OfferState, error) {
	count, err := q.CountHubExtensions(ctx)
	if err != nil {
		return domain.OfferState{}, err
	}
	st := domain.OfferState{Offered: int(count)}
	if ext, err := q.HubExtensionByID(ctx, id); err == nil {
		st.Current = ext.Version
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return domain.OfferState{}, err
	}
	if v, err := q.HubExtensionVersion(ctx, id); err == nil {
		st.Highest = v
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return domain.OfferState{}, err
	}
	return st, nil
}

// Withdraw takes an offered extension off the hub: admins only. The default set can't be withdrawn.
func (s *Service) Withdraw(ctx context.Context, a auth.Actor, idemKey, extensionID string) error {
	if err := s.admins.RequireAdmin(ctx, a); err != nil {
		return err
	}
	_, err := eventstore.Execute(ctx, s.events, a.Command("withdraw_extension", idemKey, eventstore.HashRequest(extensionID)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			q := store.New(tx)
			if err := q.LockHubExtensions(ctx); err != nil {
				return eventstore.Decision[string]{}, err
			}
			current := ""
			if ext, err := q.HubExtensionByID(ctx, extensionID); err == nil {
				current = ext.Version
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.Withdraw(extensionID, current)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			return eventstore.Decision[string]{Events: orgEvents(extensionID, events), Result: extensionID}, nil
		})
	return err
}

// SetEnabled turns one of the hub's commands off or on for everyone, the default set's included: admins only.
func (s *Service) SetEnabled(ctx context.Context, a auth.Actor, idemKey, extensionID, commandID string, enabled bool) (HubExtension, error) {
	if err := s.admins.RequireAdmin(ctx, a); err != nil {
		return HubExtension{}, err
	}
	_, err := eventstore.Execute(ctx, s.events, a.Command("set_command_enabled", idemKey, eventstore.HashRequest(extensionID, commandID, enabled)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			q := store.New(tx)
			if err := q.LockHubExtensions(ctx); err != nil {
				return eventstore.Decision[string]{}, err
			}
			cmd, err := s.hubCommandOf(ctx, q, extensionID, commandID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			off, err := q.IsCommandOff(ctx, store.IsCommandOffParams{ExtensionID: extensionID, CommandID: commandID})
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.SetEnabled(extensionID, cmd, off, enabled)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			return eventstore.Decision[string]{Events: orgEvents(extensionID, events), Result: extensionID}, nil
		})
	if err != nil {
		return HubExtension{}, err
	}
	return s.hubExtension(ctx, extensionID)
}

// hubCommandOf is the command of one of the hub's extensions (the default set or an offered one), nil when it has none.
func (s *Service) hubCommandOf(ctx context.Context, q *store.Queries, extensionID, commandID string) (*domain.Command, error) {
	if extensionID == domain.HubExtensionID {
		return s.hub.Command(commandID), nil
	}
	row, err := q.GetHubExtensionCommand(ctx, store.GetHubExtensionCommandParams{ExtensionID: extensionID, ID: commandID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	cmd, err := commandOf(row.ID, row.Kind, row.Title, row.Description, row.Effects, row.Args)
	return &cmd, err
}

// orgEvents puts the hub's extension changes in the org's scope: everyone has these commands, so everyone hears of them.
func orgEvents(id string, events []kernel.Event) []eventstore.NewEvent {
	out := make([]eventstore.NewEvent, len(events))
	for i, e := range events {
		out[i] = eventstore.NewEvent{Subject: hubSubject(id), Scope: "org", Data: e}
	}
	return out
}
