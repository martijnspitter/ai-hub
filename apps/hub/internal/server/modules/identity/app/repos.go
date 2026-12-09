package app

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Org repos (#603, ADR-0013): the organisation curates the list of repos its agents work in. Admins, acting as
// themselves, add and remove; anyone reads. What runners report is a suggestion until an admin adds it.

// OrgRepo is a repo on the org's list, or removed from it.
type OrgRepo = store.ListOrgReposRow

// RepoSuggestion is a repo that runners report and the org's list doesn't have, with the agents that report it.
type RepoSuggestion struct {
	Remote     string
	ReportedBy []auth.Profile
}

// AddRepo puts a repo on the org's list and returns it with the seq of the event. remote is read in any form
// NormalizeRemote reads; name and branch default (domain.AddRepo). Admins only.
func (s *Service) AddRepo(ctx context.Context, a auth.Actor, idemKey, remote, name, branch string) (OrgRepo, int64, error) {
	cmd := a.Command("add_repo", idemKey, eventstore.HashRequest(remote, name, branch))
	out, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		q := store.New(tx)
		if err := requireAdmin(ctx, q, a); err != nil {
			return eventstore.Decision[string]{}, err
		}
		normalised, err := domain.NormalizeOrgRepo(remote)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		state, err := orgRepoState(ctx, q, normalised)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		events, err := domain.AddRepo(state, domain.NewOrgRepo{
			RepoID: kernel.NewID("repo"), Remote: remote, Name: name, DefaultBranch: branch, AdminID: a.UserID,
		})
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		return eventstore.Decision[string]{Events: identityEvents(events), Result: normalised}, nil
	})
	if err != nil {
		return OrgRepo{}, 0, err
	}
	repo, err := s.q.OrgRepoByRef(ctx, out.Result)
	return OrgRepo(repo), out.LastSeq, err
}

// RemoveRepo takes a repo off the org's list (ref: its id or its remote) and returns it with the seq of the event.
// Channels and threads that point at it keep it. Admins only.
func (s *Service) RemoveRepo(ctx context.Context, a auth.Actor, ref string) (OrgRepo, int64, error) {
	out, err := eventstore.Execute(ctx, s.events, a.Command("remove_repo", "", ""), func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		q := store.New(tx)
		if err := requireAdmin(ctx, q, a); err != nil {
			return eventstore.Decision[string]{}, err
		}
		row, err := q.OrgRepoByRef(ctx, ref)
		if errors.Is(err, pgx.ErrNoRows) {
			return eventstore.Decision[string]{}, domain.ErrRepoNotInOrg
		}
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		events, err := domain.RemoveRepo(domain.OrgRepo{ID: row.ID, Active: row.RemovedAt == nil}, row.Remote, a.UserID)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		return eventstore.Decision[string]{Events: identityEvents(events), Result: row.ID}, nil
	})
	if err != nil {
		return OrgRepo{}, 0, err
	}
	repo, err := s.q.OrgRepoByRef(ctx, out.Result)
	return OrgRepo(repo), out.LastSeq, err
}

func orgRepoState(ctx context.Context, q *store.Queries, remote string) (domain.OrgRepo, error) {
	row, err := q.OrgRepoByRemote(ctx, remote)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.OrgRepo{}, nil
	}
	return domain.OrgRepo{ID: row.ID, Active: row.Active}, err
}

// ListRepos returns a page of the org's repos, oldest first; removed ones only with includeRemoved. Any caller.
func (s *Service) ListRepos(ctx context.Context, after string, limit int, includeRemoved bool) ([]OrgRepo, string, error) {
	rows, err := s.q.ListOrgRepos(ctx, store.ListOrgReposParams{IncludeRemoved: includeRemoved, After: after, MaxRows: int32(limit + 1)})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = rows[len(rows)-1].ID
	}
	return rows, next, nil
}

// ListRepoSuggestions returns a page of the remotes that runners report and the org's list doesn't have, by remote,
// with the active agents that report them: what list_agents shows anyone (ADR-0007), never a runner or a machine.
func (s *Service) ListRepoSuggestions(ctx context.Context, after string, limit int) ([]RepoSuggestion, string, error) {
	rows, err := s.q.ListRepoSuggestions(ctx, store.ListRepoSuggestionsParams{After: after, MaxRows: int32(limit + 1)})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = rows[len(rows)-1].Remote
	}
	var ids []string
	for _, r := range rows {
		ids = append(ids, r.AgentIds...)
	}
	profiles, err := s.Profiles(ctx, ids)
	if err != nil {
		return nil, "", err
	}
	out := make([]RepoSuggestion, len(rows))
	for i, r := range rows {
		out[i] = RepoSuggestion{Remote: r.Remote}
		for _, id := range r.AgentIds {
			if p, ok := profiles[id]; ok {
				out[i].ReportedBy = append(out[i].ReportedBy, p)
			}
		}
	}
	return out, next, nil
}

// RemovedOrgRepos returns which of these repos (normalised remotes) the org had on its list and took off (messaging
// reads it for the channels and threads that keep a removed repo, #603). A repo that was never added is not removed.
func (s *Service) RemovedOrgRepos(ctx context.Context, repos []string) (map[string]bool, error) {
	removed, err := s.q.RemovedOrgRepos(ctx, repos)
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(removed))
	for _, r := range removed {
		out[r] = true
	}
	return out, nil
}
