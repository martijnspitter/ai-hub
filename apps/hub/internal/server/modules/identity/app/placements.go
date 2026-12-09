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

// Runner repo placements (#603, ADR-0013 amendment 2): where a runner works in each repo of the org's list. The owner
// chooses (a person token), the runner's daemon reports what it found (its runner token). The folder is a local path:
// the one the hub keeps, read only by the runner's owner and that runner, announced on the event stream to the owner's
// person token only (scope owner:<id>), and redacted from the log when replaced, cleared or the runner is revoked.

// ErrPlacementsForbidden is every agent token but the runner's own asking for a runner's placements.
var ErrPlacementsForbidden = kernel.Forbidden("placements_owner_and_runner_only",
	"only the runner's owner, with a person token, and the runner's own daemon read where it works",
	"Ask your owner to run `hub runner repos`; a daemon reads its own placements with its runner token.")

// PlacementView is one repo's placement for a runner, with the folder the caller is allowed to see (the owner and
// the runner itself are the only callers).
type PlacementView = store.ListRunnerRepoPlacementsRow

// ownerScope is the visibility scope of events only a person sees, never their agent (ADR-0027); asks.OwnerScope's form.
func ownerScope(userID string) string { return "owner:" + userID }

func placementEvents(r store.Runner, events []kernel.Event) []eventstore.NewEvent {
	out := make([]eventstore.NewEvent, len(events))
	for i, e := range events {
		out[i] = eventstore.NewEvent{Subject: "runner:" + r.ID, Scope: ownerScope(r.UserID), Data: e}
	}
	return out
}

// folderRedactions blank the folder of the events that recorded one: of one repo (repoID, and the folder replaced)
// or, with repoID empty, of every repo of the runner (it was revoked).
func folderRedactions(runnerID, repoID, folder string) []eventstore.Redaction {
	match := map[string]any{}
	if repoID != "" {
		match["repo_id"], match["folder"] = repoID, folder
	}
	return []eventstore.Redaction{{Type: domain.TypeRunnerRepoPlacementSet, Subject: "runner:" + runnerID, Match: match, Fields: []string{"folder"}}}
}

// revokedRunnerRedactions are the folders of the runners that events revoke: they go with the runner.
func revokedRunnerRedactions(events []kernel.Event) []eventstore.Redaction {
	var out []eventstore.Redaction
	for _, e := range events {
		if ev, ok := e.(domain.RunnerRevoked); ok {
			out = append(out, folderRedactions(ev.RunnerID, "", "")...)
		}
	}
	return out
}

// placementRunner is the runner whose placements a is allowed to read: the owner's own runner with a person token, or
// the runner a runner token is for. Anything else is refused (and hides other people's runners).
func (s *Service) placementRunner(ctx context.Context, q *store.Queries, a auth.Actor, runnerID string) (store.Runner, error) {
	if a.Kind == auth.KindAgent && (a.RunnerID == "" || a.RunnerID != runnerID || a.Credential != auth.CredentialAgent) {
		return store.Runner{}, ErrPlacementsForbidden
	}
	row, err := q.RunnerByID(ctx, runnerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Runner{}, domain.ErrRunnerNotFound
	}
	if err != nil {
		return store.Runner{}, err
	}
	if row.RevokedAt != nil || (a.Kind != auth.KindAgent && row.UserID != a.UserID) {
		return store.Runner{}, domain.ErrRunnerNotFound
	}
	return row, nil
}

// ListRunnerRepoPlacements returns a page of the placements of a runner, one per repo on the org's list, oldest repo first.
func (s *Service) ListRunnerRepoPlacements(ctx context.Context, a auth.Actor, runnerID, after string, limit int) ([]PlacementView, string, error) {
	if _, err := s.placementRunner(ctx, s.q, a, runnerID); err != nil {
		return nil, "", err
	}
	rows, err := s.q.ListRunnerRepoPlacements(ctx, store.ListRunnerRepoPlacementsParams{RunnerID: runnerID, After: after, MaxRows: int32(limit + 1)})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = rows[len(rows)-1].RepoID
	}
	return rows, next, nil
}

func currentPlacement(ctx context.Context, q *store.Queries, runnerID, repoID string) (domain.Placement, error) {
	row, err := q.RunnerRepoPlacementOf(ctx, store.RunnerRepoPlacementOfParams{RunnerID: runnerID, RepoID: repoID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Placement{}, nil
	}
	return domain.Placement{Mode: row.Mode, Folder: row.Folder, Check: row.CheckResult}, err
}

// SetRunnerRepoPlacement chooses where one of the runners of a's agent works in a repo (repoRef: its id or remote):
// automatic, or a folder. Owner-only (x-person-only). Replacing or clearing a folder redacts the old one from the log.
func (s *Service) SetRunnerRepoPlacement(ctx context.Context, a auth.Actor, idemKey, runnerID, repoRef, mode, folder string) (PlacementView, error) {
	if a.Kind == auth.KindAgent {
		return PlacementView{}, ErrPlacementsForbidden // the spec says x-person-only; this is the second lock
	}
	cmd := a.Command("set_runner_repo_placement", idemKey, eventstore.HashRequest(runnerID, repoRef, mode, folder))
	out, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		q := store.New(tx)
		runner, err := s.placementRunner(ctx, q, a, runnerID)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		repo, err := q.OrgRepoByRef(ctx, repoRef)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return eventstore.Decision[string]{}, domain.ErrRepoNotInOrg
		case err != nil:
			return eventstore.Decision[string]{}, err
		}
		cur, err := currentPlacement(ctx, q, runnerID, repo.ID)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		events, err := domain.SetRepoPlacement(toRunner(runner), repo.ID, repo.RemovedAt == nil, cur, mode, folder)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		d := eventstore.Decision[string]{Events: placementEvents(runner, events), Result: repo.ID}
		if len(events) > 0 && cur.Folder != "" {
			d.Redactions = folderRedactions(runnerID, repo.ID, cur.Folder)
		}
		return d, nil
	})
	if err != nil {
		return PlacementView{}, err
	}
	row, err := s.q.RunnerRepoPlacementView(ctx, store.RunnerRepoPlacementViewParams{RunnerID: runnerID, RepoID: out.Result})
	return PlacementView(row), err
}

// PlacementCheck is what a daemon found for a repo.
type PlacementCheck struct {
	RepoID string
	Check  string
}

// ReportRunnerRepoPlacements records what the runner behind a's token found at its folders. A repo that isn't on the
// org's list, or a placement that changed meanwhile, is skipped. Like a status report, it is idempotent by nature.
func (s *Service) ReportRunnerRepoPlacements(ctx context.Context, a auth.Actor, checks []PlacementCheck) error {
	if a.RunnerID == "" || a.Credential != auth.CredentialAgent {
		return domain.ErrRunnerTokenRequired
	}
	cmd := a.Command("report_runner_repo_placements", "", "")
	_, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		q := store.New(tx)
		runner, err := q.RunnerByID(ctx, a.RunnerID)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		var events []kernel.Event
		for _, c := range checks {
			repo, err := q.OrgRepoByRef(ctx, c.RepoID)
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			cur, err := currentPlacement(ctx, q, runner.ID, repo.ID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			evs, err := domain.CheckRepoPlacement(toRunner(runner), repo.ID, repo.RemovedAt == nil, cur, c.Check)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events = append(events, evs...)
		}
		return eventstore.Decision[string]{Events: placementEvents(runner, events), Result: a.RunnerID}, nil
	})
	return err
}
