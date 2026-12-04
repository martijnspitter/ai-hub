// Package app implements the agent memory use cases (#84): reading an agent's memory and adding, correcting and
// removing its entries. The agent's unit (the person and their personal agent) is who reads and writes it.
package app

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/memory/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/memory/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Service is the memory module's application service.
type Service struct {
	events    *eventstore.Store
	q         *store.Queries
	directory auth.Directory
}

// New creates the service. directory resolves the agent's unit and the authors of entries (identity).
func New(events *eventstore.Store, pool *pgxpool.Pool, directory auth.Directory) *Service {
	return &Service{events: events, q: store.New(pool), directory: directory}
}

var errNoAgent = kernel.NotFound("agent_not_found", "you have no personal agent", "Every person gets one when they first sign in.")

// ActorScope is the visibility scope of an agent's memory events: its unit sees them (ADR-0005), as for its inbox.
func ActorScope(agentID string) string { return "actor:" + agentID }

// Entry is a memory entry with its author resolved.
type Entry struct {
	Entry  store.AgentMemoryEntry
	Author auth.Profile
}

// agentOf is the agent whose memory a reads and writes: itself with an agent token, a person's own agent otherwise.
// Nobody else has access: there is no way to name another agent's memory.
func (s *Service) agentOf(ctx context.Context, a auth.Actor) (string, error) {
	if a.Kind == auth.KindAgent {
		return a.ID, nil
	}
	unit, err := s.directory.Unit(ctx, a.ID)
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(unit, func(id string) bool { return id != a.ID })
	if i < 0 {
		return "", errNoAgent
	}
	return unit[i], nil
}

// List returns a's agent's entries, oldest first.
func (s *Service) List(ctx context.Context, a auth.Actor, after string, limit int) ([]Entry, string, error) {
	agentID, err := s.agentOf(ctx, a)
	if err != nil {
		return nil, "", err
	}
	rows, err := s.q.ListEntries(ctx, store.ListEntriesParams{AgentID: agentID, After: after, MaxRows: int32(limit + 1)})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = rows[len(rows)-1].ID
	}
	entries, err := s.entries(ctx, rows)
	return entries, next, err
}

// Add adds an entry to a's agent's memory.
func (s *Service) Add(ctx context.Context, a auth.Actor, idemKey, text string) (Entry, error) {
	agentID, err := s.agentOf(ctx, a)
	if err != nil {
		return Entry{}, err
	}
	id := kernel.NewID("mem")
	out, err := eventstore.Execute(ctx, s.events, a.Command("add_memory_entry", idemKey, eventstore.HashRequest(text)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			count, err := store.New(tx).CountEntries(ctx, agentID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.Add(agentID, id, text, int(count))
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			return eventstore.Decision[string]{Events: toEvents(agentID, events), Result: id}, nil
		})
	if err != nil {
		return Entry{}, err
	}
	return s.entry(ctx, agentID, out.Result)
}

// Edit changes the text of one of a's agent's entries; ifMatch is the version the caller read.
func (s *Service) Edit(ctx context.Context, a auth.Actor, idemKey, entryID string, ifMatch int, text string) (Entry, error) {
	agentID, err := s.agentOf(ctx, a)
	if err != nil {
		return Entry{}, err
	}
	_, err = eventstore.Execute(ctx, s.events, a.Command("edit_memory_entry", idemKey, eventstore.HashRequest(entryID, ifMatch, text)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			e, err := lockEntry(ctx, tx, agentID, entryID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.Edit(e, text, ifMatch)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			return eventstore.Decision[string]{Events: toEvents(agentID, events), Result: entryID}, nil
		})
	if err != nil {
		return Entry{}, err
	}
	return s.entry(ctx, agentID, entryID)
}

// Delete removes one of a's agent's entries. What it said is blanked in the events that hold it (domain.ContentFields).
func (s *Service) Delete(ctx context.Context, a auth.Actor, idemKey, entryID string) error {
	agentID, err := s.agentOf(ctx, a)
	if err != nil {
		return err
	}
	_, err = eventstore.Execute(ctx, s.events, a.Command("delete_memory_entry", idemKey, eventstore.HashRequest(entryID)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			e, err := lockEntry(ctx, tx, agentID, entryID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.Delete(e)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			return eventstore.Decision[string]{Events: toEvents(agentID, events), Redactions: contentRedactions(agentID, entryID), Result: entryID}, nil
		})
	return err
}

func (s *Service) entry(ctx context.Context, agentID, entryID string) (Entry, error) {
	row, err := s.q.EntryOfAgent(ctx, store.EntryOfAgentParams{ID: entryID, AgentID: agentID})
	if errors.Is(err, pgx.ErrNoRows) {
		return Entry{}, domain.ErrEntryNotFound
	}
	if err != nil {
		return Entry{}, err
	}
	entries, err := s.entries(ctx, []store.AgentMemoryEntry{row})
	if err != nil {
		return Entry{}, err
	}
	return entries[0], nil
}

func (s *Service) entries(ctx context.Context, rows []store.AgentMemoryEntry) ([]Entry, error) {
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.AuthorID
	}
	profiles, err := s.directory.Profiles(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, len(rows))
	for i, r := range rows {
		author, ok := profiles[r.AuthorID]
		if !ok {
			author = auth.Profile{Kind: "user", ID: r.AuthorID, Handle: r.AuthorID, DisplayName: r.AuthorID}
		}
		out[i] = Entry{Entry: r, Author: author}
	}
	return out, nil
}

func lockEntry(ctx context.Context, tx pgx.Tx, agentID, entryID string) (domain.Entry, error) {
	row, err := store.New(tx).LockEntry(ctx, store.LockEntryParams{ID: entryID, AgentID: agentID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Entry{}, nil
	}
	if err != nil {
		return domain.Entry{}, err
	}
	return domain.Entry{Exists: true, ID: row.ID, AgentID: row.AgentID, Text: row.Text, Version: int(row.Version)}, nil
}

func toEvents(agentID string, events []kernel.Event) []eventstore.NewEvent {
	out := make([]eventstore.NewEvent, len(events))
	for i, e := range events {
		out[i] = eventstore.NewEvent{Subject: subject(agentID), Scope: ActorScope(agentID), Data: e}
	}
	return out
}

func subject(agentID string) string { return "memory:" + agentID }

// contentRedactions blank what an entry said in every event about it that holds it (domain.ContentFields).
func contentRedactions(agentID, entryID string) []eventstore.Redaction {
	out := make([]eventstore.Redaction, 0, len(domain.ContentFields))
	for typ, fields := range domain.ContentFields {
		out = append(out, eventstore.Redaction{Type: typ, Subject: subject(agentID), Match: map[string]string{"entry_id": entryID}, Fields: fields})
	}
	return out
}
