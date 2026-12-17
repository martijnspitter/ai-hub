package daemon

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The scratch folder (#814). A talk-mode turn (an answer, or a command's) in a thread whose repo this machine can't clone
// (private, no access for the git credentials of the person who runs the daemon) or has no checkout of doesn't need the
// repo to be useful: /standup in a channel bound to a private repo reads the thread, not the code. So the turn runs in an
// empty folder of the daemon's own, and its prompt says there is no checkout of the repo (Recipe.WithNoCheckoutNote).
//
// **One folder per thread**, <managed clones' root>/.scratch/<thread id>: a thread's talk sessions share it, so a resumed
// session goes back to the folder its harness session was started in (a harness keys its sessions by folder), and one
// thread's files never reach another thread. A scan of the clones skips it (a dot folder), and nothing but the agent's own
// talk-mode scratch work is ever in it: never a checkout, never another repo's home (the agent would read the wrong code).
// An empty folder per thread costs nothing, so there is no clean-up.
//
// **Work mode never falls back**: a work session has to be in the repo (a worktree of it), so it is refused in the thread
// (cloneError.refusalBody, noCheckoutError.refusalBody). **The clone is not retried for every turn**: a session that
// started in the scratch folder is resumed there without asking; a new session (the old one went idle) tries the clone again.
const scratchDir = ".scratch"

// scratchFallback is the thread's scratch home for a talk-mode turn whose home couldn't be picked because this machine
// can't clone the thread's repo or has no checkout of it. ok is false for any other error, for work mode, and when the
// folder can't be made (the turn is refused as before). Why the clone failed goes in the log, never in a message.
func (d *Daemon) scratchFallback(ctx context.Context, err error, threadID string, mode client.WakeMode) (Home, bool) {
	if mode == client.WakeModeWork {
		return Home{}, false
	}
	var failed *cloneError
	var none *noCheckoutError
	var repo string
	switch {
	case errors.As(err, &failed):
		repo = failed.repo
		d.log.InfoContext(ctx, "couldn't clone the thread's repo; the turn works in a scratch folder", "thread", threadID, "repo", repo, "reason", failed.reason)
	case errors.As(err, &none):
		repo = none.repo
		d.log.InfoContext(ctx, "this runner has no checkout of the thread's repo; the turn works in a scratch folder", "thread", threadID, "repo", repo)
	default:
		return Home{}, false
	}
	dir, ok := d.scratchOf(threadID)
	if !ok {
		return Home{}, false
	}
	if mkErr := os.MkdirAll(dir, 0o700); mkErr != nil {
		d.log.WarnContext(ctx, "couldn't make the thread's scratch folder", "thread", threadID, "error", mkErr)
		return Home{}, false
	}
	return Home{Dir: dir, missing: repo}, true
}

// startInScratch starts the turn's session in the thread's scratch folder when err is one the fallback covers, else
// returns err (claimed is the zero value then).
func (d *Daemon) startInScratch(ctx context.Context, err error, threadID string, mode client.WakeMode) (claimed, error) {
	home, ok := d.scratchFallback(ctx, err, threadID, mode)
	if !ok {
		return claimed{}, err
	}
	return d.start(ctx, threadID, mode, home, "")
}

// resumeScratch is the thread's scratch home for a talk session without a repo that started in it, found: the folder
// exists and the thread still names a repo. A thread that no longer names one, or has no scratch folder, is not found.
func (d *Daemon) resumeScratch(ctx context.Context, threadID, channelID string, mode client.WakeMode) (Home, bool, error) {
	if mode == client.WakeModeWork {
		return Home{}, false, nil
	}
	dir, ok := d.scratchOf(threadID)
	if !ok {
		return Home{}, false, nil
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return Home{}, false, nil
	}
	want, _, err := d.wantedRepo(ctx, threadID, channelID)
	if err != nil || want == "" {
		return Home{}, false, err
	}
	return Home{Dir: dir, missing: want}, true, nil
}

// scratchOf is the thread's scratch folder; false for an id that isn't a single, plain folder name.
func (d *Daemon) scratchOf(threadID string) (string, bool) {
	if threadID == "" || filepath.Base(threadID) != threadID || !filepath.IsLocal(threadID) {
		return "", false
	}
	return filepath.Join(d.managedRoot(), scratchDir, threadID), true
}
