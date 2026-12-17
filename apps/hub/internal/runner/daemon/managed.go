package daemon

import (
	"context"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/termsafe"
)

// Managed clones (#603, ADR-0013 amendment 2): a repo whose placement on this runner is `automatic` and that no folder
// of this runner is a checkout of is cloned by the daemon at the first wake for it, into
// <user cache>/ai-hub/repos/<host>/<owner>/<name>, and reused after that.
//
// **The owner's own git credentials.** The daemon runs `git clone` as the person who runs it, with their environment:
// their ssh agent and keys, their credential helper. Nothing goes through the hub, no token is put in an argument,
// a URL or a log (the URL it builds has no credentials in it), and git may not prompt (a daemon has no one to answer).
// It tries https first, then ssh, and says what each said when both fail.
//
// **A failed clone** (#814): a work-mode wake is refused in the thread in the hub's words (never git's: the reason is in the log);
// a talk-mode or command turn works in an empty scratch folder instead (scratch.go). The next wake tries again. **Before each turn** the clone is fetched, so a worktree starts from the remote's current branch.
// A clone is never edited: sessions work in worktrees of it (worktree.go), and talk mode reads it.
//
// **Clean-up.** A clone whose repo left the org's list is deleted after CloneGrace (default 7 days), when none of its
// worktrees is left (worktree clean-up, #258, removes the finished, merged ones first; unmerged or unpushed work is never
// deleted with a clone). Only folders under the clones' own root are ever deleted: a folder the owner chose never is.
// **Disk usage** of all clones is reported with the status, in bytes.

const (
	managedHostLimit     = 6 // folders deep a clone can be under the root (host/owner/name, or deeper with subgroups)
	removedMarker        = "ai-hub-removed-from-org"
	usageEvery           = 10 * time.Minute
	defaultCloneGrace    = 7 * 24 * time.Hour
	cloneTimeout         = 15 * time.Minute
	fetchTimeout         = 2 * time.Minute
	maxCloneReason       = 300
	partialDir           = ".partial"
	trashDir             = ".trash" // under the root: clones renamed here are being deleted (#705); a scan never takes it for a repo
	managedHomeEnvPrefix = "HUB_"
)

// managedState is the daemon's managed clones: which exist, a lock per repo, and the disk they use.
type managedState struct {
	mu      sync.Mutex
	clones  map[string]string      // repo → folder, as found at the last scan and made since
	locks   map[string]*sync.Mutex // repo → the lock of cloning and fetching it
	bytes   int64
	bytesAt time.Time
	stale   bool // a clone was made or removed since bytes was measured
}

func (m *managedState) lock(repo string) *sync.Mutex {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.locks == nil {
		m.locks = map[string]*sync.Mutex{}
	}
	if m.locks[repo] == nil {
		m.locks[repo] = &sync.Mutex{}
	}
	return m.locks[repo]
}

func (m *managedState) dirOf(repo string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	dir, ok := m.clones[repo]
	return dir, ok
}

func (m *managedState) put(repo, dir string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.clones == nil {
		m.clones = map[string]string{}
	}
	m.clones[repo], m.stale = dir, true
}

func (m *managedState) replace(clones map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(clones) != len(m.clones) {
		m.stale = true
	}
	m.clones = clones
}

// homes are the clones as homes, in a stable order.
func (m *managedState) homes() []Home {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Home
	for repo, dir := range m.clones {
		out = append(out, Home{Dir: dir, Repos: []string{repo}, Managed: true})
	}
	slices.SortFunc(out, func(a, b Home) int { return strings.Compare(a.Dir, b.Dir) })
	return out
}

// managedRoot is the folder of the managed clones, with symlinks resolved.
func (d *Daemon) managedRoot() string {
	root := d.cfg.ReposRoot
	if root == "" {
		cache, err := os.UserCacheDir()
		if err != nil {
			cache = os.TempDir()
		}
		root = filepath.Join(cache, "ai-hub", "repos")
	}
	if real, err := filepath.EvalSymlinks(root); err == nil {
		return real
	}
	return root
}

// managedDirOf is where the repo's clone lives (<root>/<host>/<owner>/<name>); false for a remote that doesn't make a
// folder strictly under the root.
func (d *Daemon) managedDirOf(repo string) (string, bool) {
	rel := filepath.FromSlash(repo)
	if repo == "" || !filepath.IsLocal(rel) || strings.HasPrefix(repo, ".") || strings.Count(repo, "/") < 2 {
		return "", false
	}
	return filepath.Join(d.managedRoot(), rel), true
}

// scanManaged finds the clones under the root: a folder with a .git, whose path below the root is the repo's remote.
func (d *Daemon) scanManaged() map[string]string {
	root := d.managedRoot()
	found := map[string]string{}
	_ = filepath.WalkDir(root, func(path string, e fs.DirEntry, err error) error {
		if err != nil || !e.IsDir() || path == root {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil || strings.HasPrefix(rel, ".") {
			return filepath.SkipDir // .partial: a clone under way
		}
		if _, err := os.Stat(filepath.Join(path, ".git")); err == nil {
			found[filepath.ToSlash(rel)] = path
			return filepath.SkipDir
		}
		if strings.Count(rel, string(filepath.Separator)) >= managedHostLimit {
			return filepath.SkipDir
		}
		return nil
	})
	return found
}

// cloneError is a clone that failed. The reason is git's own words (scrubbed of secrets and paths): for the daemon's log
// only, never for a message (#814); a thread is told in the hub's words (refusalBody).
type cloneError struct{ repo, reason string }

func (e *cloneError) Error() string { return "can't clone " + e.repo + ": " + e.reason }

// refusalBody is what the daemon says in a thread it won't start a work session for: the repo and what to do about it,
// never git's error, a path or a secret.
func (e *cloneError) refusalBody() string {
	return fmt.Sprintf("Your agent's machine can't reach `%s` (it is private, or the git credentials of the person who runs the daemon have no access to it), "+
		"so I didn't start a work session for this thread. "+
		"Ask for access to the repo, or choose a folder for it with `hub runner repos set`, or ask from a channel bound to a repo you can read; "+
		"the next message in this thread tries again.", client.ShortRepo(e.repo))
}

// isAutomatic is whether the owner's placement for the repo on this runner is `automatic` (and the repo is on the org's list).
func (d *Daemon) isAutomatic(repo string) bool { return d.placed.automatic(repo) }

// managedHome is the clone of the repo, cloned first when there is none. It is only for a repo whose placement is
// automatic; a failure is a *cloneError.
func (d *Daemon) managedHome(ctx context.Context, repo string) (Home, error) {
	dir, ok := d.managedDirOf(repo)
	if !ok {
		return Home{}, &cloneError{repo: repo, reason: "its remote isn't a repo the daemon can clone"}
	}
	l := d.managed.lock(repo)
	l.Lock()
	defer l.Unlock()
	if have, ok := d.managed.dirOf(repo); ok {
		return Home{Dir: have, Repos: []string{repo}, Managed: true}, nil
	}
	if err := d.clone(ctx, repo, dir); err != nil {
		return Home{}, err
	}
	d.managed.put(repo, dir)
	d.log.InfoContext(ctx, "cloned a repo of the org for this runner", "repo", repo)
	return Home{Dir: dir, Repos: []string{repo}, Managed: true}, nil
}

// cloneURLs are the URLs the daemon tries, in order: https, then ssh. The owner's git configuration decides whether
// either works. None has credentials in it.
func (d *Daemon) cloneURLs(repo string) []string {
	if d.cfg.CloneURLs != nil {
		return d.cfg.CloneURLs(repo)
	}
	host, path, _ := strings.Cut(repo, "/")
	return []string{"https://" + repo + ".git", "git@" + host + ":" + path + ".git"}
}

// gitEnv is the environment of the daemon's own git commands: the owner's (their ssh agent, credential helper and git
// configuration), without the hub's credentials, and without any prompt a daemon couldn't answer.
func (d *Daemon) gitEnv() []string {
	var env []string
	hasSSH := false
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, managedHomeEnvPrefix) {
			continue
		}
		hasSSH = hasSSH || strings.HasPrefix(kv, "GIT_SSH_COMMAND=") || strings.HasPrefix(kv, "GIT_SSH=")
		env = append(env, kv)
	}
	env = append(env, "GIT_TERMINAL_PROMPT=0")
	if !hasSSH {
		env = append(env, "GIT_SSH_COMMAND=ssh -o BatchMode=yes")
	}
	return env
}

// clone clones the repo into dir through a folder of its own (.partial), so a failed clone leaves nothing behind.
func (d *Daemon) clone(ctx context.Context, repo, dir string) error {
	root := d.managedRoot()
	tmp := filepath.Join(root, partialDir, uuid.NewString())
	if err := os.MkdirAll(filepath.Dir(tmp), 0o700); err != nil {
		return &cloneError{repo: repo, reason: "couldn't make the folder for it"}
	}
	var reasons []string
	for _, url := range d.cloneURLs(repo) {
		cctx, cancel := context.WithTimeout(ctx, cloneTimeout)
		cmd := exec.CommandContext(cctx, "git", "clone", "--quiet", url, tmp)
		cmd.Env, cmd.Stdin = d.gitEnv(), nil
		out, err := cmd.CombinedOutput()
		cancel()
		if err == nil {
			return d.putInPlace(repo, tmp, dir)
		}
		_ = os.RemoveAll(tmp)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		reasons = append(reasons, d.cloneReason(url, string(out)))
	}
	return &cloneError{repo: repo, reason: strings.Join(reasons, "; ")}
}

// putInPlace moves a finished clone to its folder.
func (d *Daemon) putInPlace(repo, tmp, dir string) error {
	err := os.MkdirAll(filepath.Dir(dir), 0o700)
	if err == nil {
		err = os.Rename(tmp, dir)
	}
	if err != nil {
		_ = os.RemoveAll(tmp)
		return &cloneError{repo: repo, reason: "couldn't put it in place"}
	}
	return nil
}

var urlUserinfo = regexp.MustCompile(`://[^/\s@]+@`)

// cloneReason is what git said, fit for a thread: the scheme it tried, the lines that say what went wrong, no
// credentials in a URL, no local path, no control characters, short.
func (d *Daemon) cloneReason(url, out string) string {
	var lines []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		for _, p := range []string{"fatal: ", "remote: ", "error: ", "ssh: "} {
			if rest, ok := strings.CutPrefix(line, p); ok {
				lines = append(lines, rest)
				break
			}
		}
	}
	if len(lines) == 0 {
		lines = []string{"git failed"}
	}
	reason := strings.Join(lines, " ")
	reason = urlUserinfo.ReplaceAllString(reason, "://")
	for _, local := range []string{d.managedRoot(), os.TempDir()} {
		reason = strings.ReplaceAll(reason, local, "<folder>")
	}
	reason = strings.TrimSpace(termsafe.Sanitize(reason))
	if r := []rune(reason); len(r) > maxCloneReason {
		reason = string(r[:maxCloneReason]) + "…"
	}
	scheme := "ssh"
	if strings.HasPrefix(url, "http") {
		scheme = "https"
	} else if strings.HasPrefix(url, "/") || strings.HasPrefix(url, "file:") {
		scheme = "git"
	}
	return scheme + ": " + reason
}

// fetchManaged brings the clone up to date before a turn: fetch, then fast-forward its branch (nothing else ever
// changes it, so this is always a fast-forward). A failure (offline) is logged: the turn works with what the clone has.
func (d *Daemon) fetchManaged(ctx context.Context, home Home) {
	if !home.Managed {
		return
	}
	l := d.managed.lock(home.repo())
	l.Lock()
	defer l.Unlock()
	fctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	cmd := exec.CommandContext(fctx, "git", "-C", home.Dir, "fetch", "--quiet", "--prune", "origin")
	cmd.Env = d.gitEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		if ctx.Err() == nil {
			d.log.WarnContext(ctx, "couldn't fetch a managed clone; working with what it has", "repo", home.repo(), "reason", d.cloneReason("", string(out)))
		}
		return
	}
	if _, err := d.wt.git(fctx, home.Dir, "merge", "--ff-only", "--quiet", "@{upstream}"); err != nil && ctx.Err() == nil {
		d.log.DebugContext(ctx, "a managed clone's branch didn't fast-forward", "repo", home.repo(), "error", err)
	}
}

// syncManaged refreshes what the daemon knows of its clones after the placements were read: finds them on disk, cleans
// up those of repos that left the org's list, and measures the disk they use. org is the org's list as this runner read it.
func (d *Daemon) syncManaged(ctx context.Context, org []string) {
	d.managed.replace(d.scanManaged())
	d.cleanManaged(ctx, org)
}

// cleanManaged deletes the clones of repos that are no longer on the org's list once CloneGrace has passed since the
// daemon first saw them gone, and only when no worktree of theirs is left. It looks under the managed root only.
func (d *Daemon) cleanManaged(ctx context.Context, org []string) {
	grace := d.cfg.CloneGrace
	if grace <= 0 {
		grace = defaultCloneGrace
	}
	d.managed.mu.Lock()
	clones := maps.Clone(d.managed.clones)
	d.managed.mu.Unlock()
	for repo, dir := range clones {
		marker := filepath.Join(dir, ".git", removedMarker)
		if slices.Contains(org, repo) {
			_ = os.Remove(marker)
			continue
		}
		since, err := readMarker(marker)
		if err != nil {
			_ = os.WriteFile(marker, []byte(d.now().UTC().Format(time.RFC3339)), 0o600)
			d.log.InfoContext(ctx, "a managed clone's repo left the org's list; deleting the clone after the grace period unless it is added back",
				"repo", repo, "grace", grace.String())
			continue
		}
		if d.now().Sub(since) < grace {
			continue
		}
		d.deleteManaged(ctx, repo, dir)
	}
}

func readMarker(path string) (time.Time, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return time.Time{}, err
	}
	return time.Parse(time.RFC3339, strings.TrimSpace(string(b)))
}

// deleteManaged removes one clone that is under the root and has no worktree left; unmerged work in a worktree keeps it.
func (d *Daemon) deleteManaged(ctx context.Context, repo, dir string) {
	l := d.managed.lock(repo)
	l.Lock()
	defer l.Unlock()
	root := d.managedRoot() + string(filepath.Separator)
	if real, err := filepath.EvalSymlinks(dir); err != nil || !strings.HasPrefix(real+string(filepath.Separator), root) || real+string(filepath.Separator) == root {
		d.log.WarnContext(ctx, "not deleting a clone that isn't under the managed clones' folder", "repo", repo)
		return
	}
	list, err := d.wt.git(ctx, dir, "worktree", "list", "--porcelain")
	if err != nil || strings.Count(list, "worktree ") > 1 {
		d.log.InfoContext(ctx, "keeping the clone of a repo that left the org's list: a worktree of a thread still uses it", "repo", repo)
		return
	}
	// Two steps (#705): a rename is atomic, so a daemon killed mid-delete leaves a whole clone or a folder in the trash,
	// never a half clone with a .git that a scan would take for the repo's clone.
	trash := filepath.Join(d.managedRoot(), trashDir, filepath.Base(dir)+"-"+uuid.NewString())
	err = os.MkdirAll(filepath.Dir(trash), 0o700)
	if err == nil {
		err = os.Rename(dir, trash)
	}
	if err != nil {
		d.log.WarnContext(ctx, "couldn't delete the clone of a repo that left the org's list", "repo", repo, "error", err)
		return
	}
	d.pruneEmptyParents(filepath.Dir(dir))
	d.managed.mu.Lock()
	delete(d.managed.clones, repo)
	d.managed.stale = true
	d.managed.mu.Unlock()
	if err := d.removeAll(trash); err != nil {
		d.log.WarnContext(ctx, "couldn't finish deleting the clone of a repo that left the org's list; the next start does", "repo", repo, "error", err)
		return
	}
	d.log.InfoContext(ctx, "deleted the clone of a repo that left the org's list (the grace period passed and no worktree used it)", "repo", repo)
}

// cleanTrash finishes what a stopped daemon left: the deletes (the trash folder) and the clones killed partway (.partial).
// At the start no clone runs yet, so everything in .partial is dead. It lists both folders at once, before any clone or
// delete can start, and removes in the background (a big clone takes a while), so it never holds up the start.
// It keeps the folders themselves: removing .trash could race with a deleteManaged that just made it and not yet renamed.
func (d *Daemon) cleanTrash(ctx context.Context) {
	var paths []string
	for _, name := range []string{trashDir, partialDir} {
		dir := filepath.Join(d.managedRoot(), name)
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			paths = append(paths, filepath.Join(dir, e.Name()))
		}
	}
	if len(paths) == 0 {
		return
	}
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		d.guard("finish deleting clones", func() {
			for _, p := range paths {
				if ctx.Err() != nil {
					return
				}
				if err := d.removeAll(p); err != nil {
					d.log.WarnContext(ctx, "couldn't remove what a stopped daemon left of a clone", "path", p, "error", err)
				}
			}
		})
		d.managed.mu.Lock()
		d.managed.stale = true
		d.managed.mu.Unlock()
	}()
}

// pruneEmptyParents removes empty <owner> and <host> folders up to, not including, the root.
func (d *Daemon) pruneEmptyParents(dir string) {
	root := d.managedRoot()
	for dir != root && strings.HasPrefix(dir, root+string(filepath.Separator)) {
		if err := os.Remove(dir); err != nil { // fails while it isn't empty
			return
		}
		dir = filepath.Dir(dir)
	}
}

// managedBytes is the disk the clones use, in bytes: measured at most every usageEvery, and again after a clone was made
// or removed.
func (d *Daemon) managedBytes() int64 {
	d.managed.mu.Lock()
	fresh := !d.managed.stale && !d.managed.bytesAt.IsZero() && d.now().Sub(d.managed.bytesAt) < usageEvery
	n := d.managed.bytes
	d.managed.mu.Unlock()
	if fresh {
		return n
	}
	var total int64
	_ = filepath.WalkDir(d.managedRoot(), func(_ string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return nil
		}
		if info, err := e.Info(); err == nil && info.Mode().IsRegular() {
			total += info.Size()
		}
		return nil
	})
	d.managed.mu.Lock()
	d.managed.bytes, d.managed.bytesAt, d.managed.stale = total, d.now(), false
	d.managed.mu.Unlock()
	return total
}
