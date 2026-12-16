// Package app implements the onboarding use cases (#260): reading a person's "Get started" checklist and dismissing it.
// The checklist is derived from a read model that other modules' events fill (store.Projector); only the dismissal is
// a fact of this module.
package app

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/onboarding/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/onboarding/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// CLIAccess says whether a person signed in with `hub login`. Credentials aren't events, so identity answers it.
type CLIAccess interface {
	HasCLIToken(ctx context.Context, userID string) (bool, error)
}

// Machine is a runner of a person's agent: what the proof steps need to know about it (identity reports it; its setup is
// what the daemon last said).
type Machine struct {
	ID, Name string
	// Presence is the runner's: working, idle or offline.
	Presence   string
	LastSeenAt *time.Time
	// Harnesses are the harnesses it can run; SetupVersion and Checks are what its daemon reported of its setup.
	Harnesses    []string
	SetupVersion string
	Checks       []SetupCheck
}

// SetupCheck is one check of a machine's setup as its daemon reported it.
type SetupCheck struct{ ID, Status, Fix string }

// Machines are the runners of a person's agent. Identity owns them, the server wires one in.
type Machines interface {
	// ActiveRunners are the agent's runners that aren't revoked, oldest first.
	ActiveRunners(ctx context.Context, agentID string) ([]Machine, error)
}

// Config is what the checklist's commands are built from.
type Config struct {
	// HubURL is the hub's public URL; Version its release version ("" for a dev or untagged build).
	HubURL, Version string
}

// Service is the onboarding module's application service.
type Service struct {
	events  *eventstore.Store
	q       *store.Queries
	cli     CLIAccess
	runners Machines
	cfg     Config
}

// New creates the service.
func New(events *eventstore.Store, pool *pgxpool.Pool, cli CLIAccess, runners Machines, cfg Config) *Service {
	return &Service{events: events, q: store.New(pool), cli: cli, runners: runners, cfg: cfg}
}

var errNoProgress = kernel.NotFound("onboarding_not_found", "there is no checklist for you yet",
	"It appears once you have signed in; if you have, ask an admin to run hub admin rebuild onboarding.")

// View is a person's checklist with everything a client needs to draw it.
type View struct {
	HubURL, Version string
	Checklist       domain.Checklist
	// Commands per item key, from the hub's URL and version.
	Commands map[string][]domain.Command
}

// Get returns a's own checklist. Only people have one (the operation is x-person-only): there is no way to name
// anyone else's.
func (s *Service) Get(ctx context.Context, a auth.Actor) (View, error) {
	row, err := s.q.ProgressOfUser(ctx, a.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return View{}, errNoProgress
	}
	if err != nil {
		return View{}, err
	}
	people, err := s.q.CountPeople(ctx)
	if err != nil {
		return View{}, err
	}
	signedInCLI, err := s.cli.HasCLIToken(ctx, a.ID)
	if err != nil {
		return View{}, err
	}
	list := domain.Build(store.ProgressOf(row), domain.Context{People: int(people), CLISignedIn: signedInCLI})
	v := View{HubURL: s.cfg.HubURL, Version: s.cfg.Version, Checklist: list, Commands: map[string][]domain.Command{}}
	for _, it := range list.Items {
		v.Commands[it.Key] = domain.CommandsFor(it.Key, s.cfg.HubURL, s.cfg.Version)
	}
	return v, nil
}

// Proof returns what the hub knows about the proof steps of a's checklist (#800): the machine, the agent running, and the
// test message. Like Get it is a's own and nobody else's. It reads the runners now, so it is live: the same call answers
// differently when the machine goes offline.
func (s *Service) Proof(ctx context.Context, a auth.Actor) (domain.Proof, error) {
	row, err := s.q.ProgressOfUser(ctx, a.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Proof{}, errNoProgress
	}
	if err != nil {
		return domain.Proof{}, err
	}
	signedInCLI, err := s.cli.HasCLIToken(ctx, a.ID)
	if err != nil {
		return domain.Proof{}, err
	}
	var machines []domain.Machine
	if row.AgentID != "" {
		runners, err := s.runners.ActiveRunners(ctx, row.AgentID)
		if err != nil {
			return domain.Proof{}, err
		}
		machines = machinesOf(runners)
	}
	return domain.BuildProof(store.ProgressOf(row), domain.ProofContext{
		CLISignedIn: signedInCLI, Machines: machines, HubURL: s.cfg.HubURL, Release: s.cfg.Version,
	}), nil
}

func machinesOf(runners []Machine) []domain.Machine {
	out := make([]domain.Machine, len(runners))
	for i, r := range runners {
		m := domain.Machine{
			ID: r.ID, Name: r.Name, Online: r.Presence != "" && r.Presence != "offline", LastSeenAt: r.LastSeenAt,
			SetupVersion: r.SetupVersion, Checks: make([]domain.SetupCheck, len(r.Checks)),
		}
		if len(r.Harnesses) > 0 {
			m.Harness = r.Harnesses[0]
		}
		for j, c := range r.Checks {
			m.Checks[j] = domain.SetupCheck{ID: c.ID, Status: c.Status, Fix: c.Fix}
		}
		out[i] = m
	}
	return out
}

// Dismiss hides a's checklist for good and returns it.
func (s *Service) Dismiss(ctx context.Context, a auth.Actor, idemKey string) (View, error) {
	_, err := eventstore.Execute(ctx, s.events, a.Command("dismiss_onboarding", idemKey, eventstore.HashRequest(a.ID)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[struct{}], error) {
			row, err := store.New(tx).ProgressOfUser(ctx, a.ID)
			if errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[struct{}]{}, errNoProgress
			}
			if err != nil {
				return eventstore.Decision[struct{}]{}, err
			}
			events, err := domain.Dismiss(store.ProgressOf(row))
			if err != nil {
				return eventstore.Decision[struct{}]{}, err
			}
			out := make([]eventstore.NewEvent, len(events))
			for i, e := range events {
				out[i] = eventstore.NewEvent{Subject: "onboarding:" + a.ID, Scope: auth.ActorScope(a.ID), Data: e}
			}
			return eventstore.Decision[struct{}]{Events: out}, nil
		})
	if err != nil {
		return View{}, err
	}
	return s.Get(ctx, a)
}
