package daemon

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Placements (#603, ADR-0013 amendment 2): where this runner works in each repo of the org's list. The owner may choose
// a folder per repo on the hub (`hub runner repos set`); the daemon follows it without a restart, validates it, tells
// the hub what it found and works in it.
//
// **How it follows (item 2 of the brief): its status poll, not the event stream.** A folder is a local path, so its
// events are visible to the owner's person token only (scope owner:<id>), which a runner token is not: the stream
// would never show them to the daemon. So with every status report (every StatusEvery and whenever turns start or end)
// the daemon reads its own placements (list_runner_repo_placements, with its runner token) and applies them before it
// reports its inventory: a change takes effect within one status interval, and the first read comes before the
// first turn. A new session for a repo reads them again before it picks its folder (freshPlacements, #699), so a
// message sees the folder the owner chose before it.
//
// **The environment wins:** a repo that a home from --home / HUB_DAEMON_HOMES / --repos-dir (Home.Explicit) is a
// checkout of keeps that home for this run, whatever the hub prefers; the placement is reported `environment`.
// `automatic` is today's behaviour: the daemon's own homes. Reports carry a result, never a path.

// placementState is what the hub's placements made of this daemon: homes it works in, with their own lock.
type placementState struct {
	mu    sync.RWMutex
	homes []Home   // validated folders of placements, in the order the hub listed them
	org   []string // every repo of the org's list, as the last read has it (nil before the first read)
	auto  []string // those whose placement is automatic
}

// automatic is whether the repo is on the org's list with the placement automatic.
func (p *placementState) automatic(repo string) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return slices.Contains(p.auto, repo)
}

// automatics are the repos with the placement automatic.
func (p *placementState) automatics() []string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return slices.Clone(p.auto)
}

func (p *placementState) get() []Home {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return slices.Clone(p.homes)
}

func (p *placementState) set(homes []Home, org, auto []string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.homes, p.org, p.auto = homes, org, auto
}

// placementsEnabled is whether this daemon reads placements: only a runner has them.
func (d *Daemon) placementsEnabled() bool { return d.cfg.Runner != nil && d.cfg.RunnerID != "" }

// listPlacements reads every placement of this runner.
func (d *Daemon) listPlacements(ctx context.Context) ([]client.RunnerRepoPlacement, error) {
	var out []client.RunnerRepoPlacement
	after := ""
	for {
		params := &client.ListRunnerRepoPlacementsParams{}
		if after != "" {
			params.After = &after
		}
		resp, err := d.cfg.API.ListRunnerRepoPlacementsWithResponse(ctx, d.cfg.RunnerID, params)
		if err != nil {
			return nil, err
		}
		if resp.JSON200 == nil {
			return nil, problemError("list_runner_repo_placements", resp.StatusCode(), resp.ApplicationproblemJSONDefault)
		}
		out = append(out, resp.JSON200.Data...)
		if resp.JSON200.NextCursor == nil || *resp.JSON200.NextCursor == "" {
			return out, nil
		}
		after = *resp.JSON200.NextCursor
	}
}

// syncPlacements reads the placements, applies them (the homes of the folders that are fine) and returns the checks the
// hub doesn't have yet. A failure keeps what was applied before: the owner's choice stays in force while the hub
// can't be reached.
func (d *Daemon) syncPlacements(ctx context.Context) []placementCheck {
	if !d.placementsEnabled() {
		return nil
	}
	org, checks, ok := d.applyPlacements(ctx)
	if !ok {
		return nil
	}
	d.syncManaged(ctx, org)
	return checks
}

// freshPlacements re-reads the placements before a new session picks its folder for repo (#699): a folder the owner
// chose just before the message must count, and the status poll applies it only within one interval. On a stale list
// the daemon would clone a repo the owner had just given a folder, or refuse one they had. A folder named to this run
// wins whatever the hub says, so it needs no read.
func (d *Daemon) freshPlacements(ctx context.Context, repo string) {
	if repo == "" || !d.placementsEnabled() || d.explicitHomeFor(repo) {
		return
	}
	d.applyPlacements(ctx) // its checks go to the hub with the next status report
}

// applyPlacements reads the placements and applies them: the homes of the folders that are fine, the org's list and
// the automatic repos. It returns the org's list and the checks the hub doesn't have yet; ok is false when the read
// failed, which keeps what was applied before.
func (d *Daemon) applyPlacements(ctx context.Context) (org []string, checks []placementCheck, ok bool) {
	placements, err := d.listPlacements(ctx)
	if err != nil {
		if ctx.Err() == nil {
			d.log.WarnContext(ctx, "couldn't read where the owner wants this runner to work", "error", err)
		}
		return nil, nil, false
	}
	var homes []Home
	org, auto := []string{}, []string{}
	for _, p := range placements {
		org = append(org, p.Repo)
		if p.Mode == client.RepoPlacementAutomatic {
			auto = append(auto, p.Repo)
		}
		check, home := d.placementResult(ctx, p)
		if home != nil && !slices.ContainsFunc(homes, func(h Home) bool { return h.Dir == home.Dir }) {
			homes = append(homes, *home)
		}
		if check != "" && (p.Check == nil || string(*p.Check) != check) {
			checks = append(checks, placementCheck{repoID: p.RepoId, check: check})
		}
	}
	if !slices.EqualFunc(homes, d.placed.get(), func(a, b Home) bool { return a.Dir == b.Dir && slices.Equal(a.Repos, b.Repos) }) {
		d.log.InfoContext(ctx, "the folders this runner works in changed", "from_the_hub", len(homes))
	}
	d.placed.set(homes, org, auto)
	return org, checks, true
}

// placementCheck is one result for the hub.
type placementCheck struct{ repoID, check string }

// placementResult is what the daemon says about one placement ("" for nothing to say) and the home it makes.
func (d *Daemon) placementResult(ctx context.Context, p client.RunnerRepoPlacement) (check string, home *Home) {
	if d.explicitHomeFor(p.Repo) {
		return CheckEnvironment, nil
	}
	if p.Mode != client.RepoPlacementFolder || p.Folder == nil {
		return "", nil
	}
	dir, check, remotes := ValidateFolder(ctx, *p.Folder, p.Repo)
	if check != CheckOK {
		return check, nil
	}
	return check, &Home{Dir: dir, Repos: remotes}
}

// reportChecks tells the hub what the daemon found.
func (d *Daemon) reportChecks(ctx context.Context, checks []placementCheck) {
	if len(checks) == 0 {
		return
	}
	body := client.ReportRunnerRepoPlacementsRequest{}
	for _, c := range checks {
		body.Checks = append(body.Checks, struct {
			Check  client.RepoPlacementCheck `json:"check"`
			RepoId string                    `json:"repo_id"`
		}{Check: client.RepoPlacementCheck(c.check), RepoId: c.repoID})
	}
	resp, err := d.cfg.API.ReportRunnerRepoPlacementsWithResponse(ctx, &client.ReportRunnerRepoPlacementsParams{IdempotencyKey: "placements-" + uuid.NewString()}, body)
	if err == nil && resp.StatusCode() != 204 {
		err = problemError("report_runner_repo_placements", resp.StatusCode(), resp.ApplicationproblemJSONDefault)
	}
	if err != nil && ctx.Err() == nil {
		d.log.WarnContext(ctx, "couldn't report what this runner found at its folders", "error", err)
	}
}

// What the daemon found at a folder (the values report_runner_repo_placements takes).
const (
	CheckOK              = "ok"
	CheckNotFound        = "not_found"
	CheckNotARepo        = "not_a_repo"
	CheckDifferentRemote = "different_remote"
	CheckEnvironment     = "environment"
)

// ValidateFolder checks the folder the owner chose for repo: it exists, is a git repo, and one of its remotes is
// the repo. It returns the folder as the daemon will use it (~ expanded, symlinks resolved), what it found, and the
// folder's remotes (normalised, origin first) when it is fine. The folder never appears in the result's text.
func ValidateFolder(ctx context.Context, folder, repo string) (dir, check string, remotes []string) {
	dir, err := expandFolder(folder)
	if err != nil {
		return "", CheckNotFound, nil
	}
	info, err := os.Stat(dir)
	switch {
	case err != nil:
		return "", CheckNotFound, nil
	case !info.IsDir():
		return "", CheckNotARepo, nil
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	if err := exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "--git-dir").Run(); err != nil {
		return "", CheckNotARepo, nil
	}
	remotes = RemotesOf(ctx, dir)
	if !slices.Contains(remotes, repo) {
		return "", CheckDifferentRemote, nil
	}
	return dir, CheckOK, remotes
}

var errNoHome = errors.New("no home directory")

// expandFolder is the absolute folder a placement names: ~ and ~/… are under the user's home.
func expandFolder(folder string) (string, error) {
	if folder == "~" || strings.HasPrefix(folder, "~/") {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return "", errNoHome
		}
		folder = filepath.Join(home, strings.TrimPrefix(folder, "~"))
	}
	if !filepath.IsAbs(folder) {
		return "", errors.New("not absolute")
	}
	return filepath.Clean(folder), nil
}

// RemotesOf are the git remotes of the checkout at dir as normalised remotes, origin first; none outside a git
// checkout. (The hub CLI reads its --home folders with it too.)
func RemotesOf(ctx context.Context, dir string) []string {
	repos := []string{}
	out, err := exec.CommandContext(ctx, "git", "-C", dir, "remote").Output()
	if err != nil {
		return repos
	}
	remotes := strings.Fields(string(out))
	if i := slices.Index(remotes, "origin"); i > 0 {
		remotes[0], remotes[i] = remotes[i], remotes[0]
	}
	for _, remote := range remotes {
		url, err := exec.CommandContext(ctx, "git", "-C", dir, "remote", "get-url", remote).Output()
		if err != nil {
			continue
		}
		if repo, ok := NormalizeRemote(string(url)); ok && !slices.Contains(repos, repo) {
			repos = append(repos, repo)
		}
	}
	return repos
}
