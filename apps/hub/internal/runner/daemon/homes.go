package daemon

import (
	"context"
	"fmt"
	"slices"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// A daemon can have several homes (#518): one folder per repo it serves. Each wake picks its home by the repo cascade
// the hub also uses to route a thread to a runner (#291): the thread's repo, else its channel's, else the agent's
// preferred repo, else the first home. Work mode runs in a worktree of that home, talk mode in the home itself, and a
// thread whose repo no home has gets a refusal in the thread instead of a session in the wrong folder.

// Home is one folder the daemon works from, and the repos it is a checkout of.
type Home struct {
	Dir   string   // the folder: never leaves this machine (ADR-0013)
	Repos []string // its git remotes as normalised remotes, origin first; empty for a folder that isn't a git repo or has none
}

// repo is the repo the home's sessions work in by default: its first remote's.
func (h Home) repo() string {
	if len(h.Repos) == 0 {
		return ""
	}
	return h.Repos[0]
}

// homes are the folders this daemon works from: Homes, else the single Home (and its Repo).
func (d *Daemon) homes() []Home {
	if len(d.cfg.Homes) > 0 {
		return d.cfg.Homes
	}
	h := Home{Dir: d.cfg.Home}
	if d.cfg.Repo != "" {
		h.Repos = []string{d.cfg.Repo}
	}
	return []Home{h}
}

// inventoryRepos are the repos the runner reports: its inventory's and every home's, as normalised remotes.
func (d *Daemon) inventoryRepos() []string {
	repos := []string{}
	if d.cfg.Runner != nil {
		repos = append(repos, d.cfg.Runner.Repos...)
	}
	for _, h := range d.homes() {
		for _, r := range h.Repos {
			if !slices.Contains(repos, r) {
				repos = append(repos, r)
			}
		}
	}
	return repos
}

// homeFor is the home that has the repo; for "" the first one.
func (d *Daemon) homeFor(repo string) (Home, bool) {
	homes := d.homes()
	if repo == "" {
		return homes[0], true
	}
	for _, h := range homes {
		if slices.Contains(h.Repos, repo) {
			return h, true
		}
	}
	return Home{}, false
}

// noCheckoutError is a thread whose repo none of the daemon's homes has.
type noCheckoutError struct{ repo string }

func (e *noCheckoutError) Error() string {
	return "this runner has no checkout of " + client.ShortRepo(e.repo) + " (" + e.repo + ")"
}

// refusalBody is what the daemon says in a thread it won't start a session for. Only the normalised remote: never a
// local path (ADR-0013).
func (e *noCheckoutError) refusalBody() string {
	return fmt.Sprintf("This runner has no checkout of `%s`, so I didn't start a session for this thread. "+
		"Run the daemon with a home that is a checkout of it (`hub daemon --home <folder>`), or ask me again from a runner that has it.",
		e.repo)
}

// pickHome is the home a thread's turn works in, and the repo its session records. The thread's own repo or its
// channel's that no home has is an error (noCheckoutError): the daemon doesn't guess. The agent's preferred repo is
// only a preference: without a checkout of it the first home takes the thread.
func (d *Daemon) pickHome(ctx context.Context, threadID, channelID string) (Home, string, error) {
	want, soft, err := d.wantedRepo(ctx, threadID, channelID)
	if err != nil {
		return Home{}, "", err
	}
	h, ok := d.homeFor(want)
	switch {
	case ok && want != "":
		return h, want, nil
	case ok || soft:
		h, _ = d.homeFor("")
		return h, h.repo(), nil
	}
	return Home{}, "", &noCheckoutError{repo: want}
}

// wantedRepo is the repo the cascade names for the thread, "" for none. soft says it is the agent's preferred repo.
func (d *Daemon) wantedRepo(ctx context.Context, threadID, channelID string) (repo string, soft bool, err error) {
	if len(d.homes()) == 1 && d.homes()[0].repo() == "" && d.cfg.Runner == nil {
		return "", false, nil // a single folder that names no repo: nothing to choose between (the simple path)
	}
	one := 1
	if resp, err := d.cfg.API.GetThreadWithResponse(ctx, threadID, &client.GetThreadParams{Limit: &one}); err != nil {
		return "", false, err
	} else if resp.JSON200 != nil && resp.JSON200.Thread.Repo != nil && *resp.JSON200.Thread.Repo != "" {
		return *resp.JSON200.Thread.Repo, false, nil
	}
	if channelID != "" {
		if resp, err := d.cfg.API.GetChannelWithResponse(ctx, channelID); err != nil {
			return "", false, err
		} else if resp.JSON200 != nil && resp.JSON200.Repo != nil && *resp.JSON200.Repo != "" {
			return *resp.JSON200.Repo, false, nil
		}
	}
	agentID, err := d.agentID(ctx)
	if err != nil {
		return "", false, err
	}
	resp, err := d.cfg.API.GetAgentProfileWithResponse(ctx, agentID)
	if err != nil {
		return "", false, err
	}
	if resp.JSON200 != nil && resp.JSON200.PreferredRepo != nil {
		return *resp.JSON200.PreferredRepo, true, nil
	}
	return "", false, nil
}

// agentID is the id of the agent the daemon acts as, asked once.
func (d *Daemon) agentID(ctx context.Context) (string, error) {
	d.mu.Lock()
	id := d.agent
	d.mu.Unlock()
	if id != "" {
		return id, nil
	}
	resp, err := d.cfg.API.GetMeWithResponse(ctx, &client.GetMeParams{})
	if err != nil {
		return "", err
	}
	if resp.JSON200 == nil {
		return "", problemError("get_me", resp.StatusCode(), resp.ApplicationproblemJSONDefault)
	}
	d.mu.Lock()
	d.agent = resp.JSON200.Agent.Id
	d.mu.Unlock()
	return resp.JSON200.Agent.Id, nil
}

// refuseThread says in the thread that this runner can't work on its repo, once per message it was woken for.
func (d *Daemon) refuseThread(ctx context.Context, threadID, key string, e *noCheckoutError) {
	resp, err := d.cfg.API.ReplyToThreadWithResponse(ctx, threadID, &client.ReplyToThreadParams{IdempotencyKey: "no-checkout-" + key},
		client.ReplyToThreadRequest{Body: e.refusalBody()})
	if err == nil && resp.JSON201 == nil {
		err = problemError("reply_to_thread", resp.StatusCode(), resp.ApplicationproblemJSONDefault)
	}
	if err != nil && ctx.Err() == nil {
		d.log.WarnContext(ctx, "couldn't say in the thread that this runner has no checkout of its repo", "thread", threadID, "error", err)
	}
}
