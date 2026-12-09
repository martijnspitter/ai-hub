package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// ErrUnknownRepo is a repo that isn't on the org's list: a preferred repo is one of the org's repos (#291, #603).
var ErrUnknownRepo = kernel.Invalid("unknown_repo", "this repo is not on the org's list",
	"Pick one from `hub repos`; an admin adds one with `hub admin repos add <remote>` (repos that runners report are only suggestions until then).")

// AgentProfile is an agent's profile as everyone sees it (#172): what its owner wrote, who it acts for, and the
// repos its runners report.
type AgentProfile struct {
	Agent store.Agent
	Owner *store.User // personal agents only
	Repos []string
}

// ProfileChange is what an owner changes in their agent's profile; nil fields stay.
type ProfileChange = domain.ProfileChange

// UpdateAgentProfile changes the profile of the actor's personal agent. Owner-only (auth.RequirePerson in the
// handler): an agent never writes its own profile.
func (s *Service) UpdateAgentProfile(ctx context.Context, a auth.Actor, idemKey string, change ProfileChange) (AgentProfile, error) {
	cmd := a.Command("set_agent_profile", idemKey, eventstore.HashRequest(change))
	id, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		if change.Name != nil {
			// A name is decided against every other name: no other command may commit between reading them and the
			// append, or two owners could both take "Ziggy" (#402).
			if err := eventstore.LockAppends(ctx, tx); err != nil {
				return eventstore.Decision[string]{}, err
			}
		}
		agent, err := store.New(tx).PersonalAgentOf(ctx, &a.UserID)
		if err != nil {
			return eventstore.Decision[string]{}, fmt.Errorf("personal agent of %s: %w", a.UserID, err)
		}
		profile := domain.Profile{Description: agent.Description, Expertise: agent.Expertise, Tags: agent.Tags, PreferredRepo: agent.PreferredRepo, CustomName: agent.CustomName}
		if change.Name != nil { // only a name change needs to know the names around it
			owner, err := store.New(tx).UserByID(ctx, a.UserID)
			if err != nil {
				return eventstore.Decision[string]{}, fmt.Errorf("owner %s: %w", a.UserID, err)
			}
			names, err := store.New(tx).TakenNames(ctx, agent.ID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			taken := make(map[string]bool, len(names))
			for _, n := range names {
				taken[domain.FoldName(n)] = true
			}
			// Another agent's mention name is as taken as its name (#610).
			others, err := store.New(tx).OtherCustomNames(ctx, agent.ID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			for _, n := range others {
				if m := domain.MentionName(n); m != "" {
					taken[m] = true
				}
			}
			profile.Owner = domain.NameContext{OwnerName: owner.DisplayName, Taken: taken}
		}
		events, err := domain.UpdateProfile(agent.ID, profile, change)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		// A preferred repo that changes must be one the hub knows (a runner reported it, #291); clearing it needs none.
		for _, e := range events {
			if p, ok := e.(domain.AgentProfileUpdated); ok && p.PreferredRepo != "" && p.PreferredRepo != agent.PreferredRepo {
				if known, err := store.New(tx).ActiveOrgRepos(ctx, []string{p.PreferredRepo}); err != nil {
					return eventstore.Decision[string]{}, err
				} else if len(known) == 0 {
					return eventstore.Decision[string]{}, ErrUnknownRepo
				}
			}
		}
		out := make([]eventstore.NewEvent, len(events))
		for i, e := range events {
			out[i] = eventstore.NewEvent{Subject: "agent:" + agent.ID, Scope: "org", Data: e}
		}
		return eventstore.Decision[string]{Events: out, Result: agent.ID}, nil
	})
	if err != nil {
		return AgentProfile{}, err
	}
	return s.AgentProfile(ctx, id.Result)
}

// AgentProfile returns an agent's profile.
func (s *Service) AgentProfile(ctx context.Context, id string) (AgentProfile, error) {
	agent, err := s.Agent(ctx, id)
	if err != nil {
		return AgentProfile{}, err
	}
	return s.profileOf(ctx, agent)
}

func (s *Service) profileOf(ctx context.Context, agent store.Agent) (AgentProfile, error) {
	repos, err := s.q.AgentRepos(ctx, agent.ID)
	if err != nil {
		return AgentProfile{}, err
	}
	out := AgentProfile{Agent: agent, Repos: repos}
	if agent.OwnerUserID != nil {
		owner, err := s.q.UserByID(ctx, *agent.OwnerUserID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return AgentProfile{}, err
		}
		if err == nil {
			out.Owner = &owner
		}
	}
	return out, nil
}

// AgentFilter narrows FindAgents; empty fields match every agent.
type AgentFilter struct {
	Expertise string // a tag, or text in the description or expertise
	Repo      string // a reported remote, in full or its last path segments
}

// FindAgents lists the active agents matching the filter with their profiles, oldest first.
func (s *Service) FindAgents(ctx context.Context, f AgentFilter, after string, limit int) ([]AgentProfile, string, error) {
	rows, err := s.q.FindAgents(ctx, store.FindAgentsParams{After: after, Expertise: f.Expertise, Repo: f.Repo, MaxRows: int32(limit + 1)})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = rows[len(rows)-1].ID
	}
	out := make([]AgentProfile, len(rows))
	for i, agent := range rows {
		if out[i], err = s.profileOf(ctx, agent); err != nil {
			return nil, "", err
		}
	}
	return out, next, nil
}
