package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// gitRepo is a real git repository in a temp dir.
type gitRepo struct {
	t   *testing.T
	dir string
}

// signedInAgentWithRepo is signedInAgentInThread plus a repository with a base commit on main and a feature branch, and git
// kept to its defaults (no user config) for the hub CLI as well.
func signedInAgentWithRepo(t *testing.T) (thread string, r *gitRepo) {
	t.Helper()
	thread = signedInAgentInThread(t)
	for k, v := range map[string]string{"GIT_CONFIG_GLOBAL": "/dev/null", "GIT_CONFIG_SYSTEM": "/dev/null", "GIT_CONFIG_NOSYSTEM": "1"} {
		setenv(t, k, v)
	}
	r = &gitRepo{t: t, dir: t.TempDir()}
	r.git("init", "-q", "-b", "main")
	r.write("src/app.go", appSource("func App() {}"))
	r.write("pnpm-lock.yaml", "lockfileVersion: 9\n")
	r.write("assets/logo.png", "PNG\x00old")
	r.commit("initial")
	r.git("checkout", "-q", "-b", "agent/export-retry")
	return thread, r
}

// appSource is a file of ten lines and the given last one.
func appSource(last string) string {
	return "package src\n\n// App is the entry point of the web app.\n// It wires the routes.\n// It starts the jobs.\n// It never blocks.\n// It is small.\n// It is tested.\n\n" + last + "\n"
}

func (r *gitRepo) git(args ...string) string {
	r.t.Helper()
	cmd := exec.CommandContext(r.t.Context(), "git", args...)
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Anna", "GIT_AUTHOR_EMAIL=anna@acme.test", "GIT_COMMITTER_NAME=Anna", "GIT_COMMITTER_EMAIL=anna@acme.test")
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		r.t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, errOut.String())
	}
	return strings.TrimSpace(out.String())
}

func (r *gitRepo) write(name, content string) {
	r.t.Helper()
	p := filepath.Join(r.dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		r.t.Fatal(err)
	}
}

func (r *gitRepo) commit(msg string) string {
	r.t.Helper()
	r.git("add", "-A")
	r.git("-c", "commit.gpgsign=false", "commit", "-q", "-m", msg)
	return r.git("rev-parse", "HEAD")
}

// document is the diff the hub holds for artifact id, as the CLI sent it (the hub stores what it takes).
func storedDiff(t *testing.T, id string) client.DiffContentV1 {
	t.Helper()
	code, out, errOut := run(t, "artifact", "get", id)
	var doc client.DiffContentV1
	if code != ExitOK || json.Unmarshal([]byte(out), &doc) != nil {
		t.Fatalf("artifact get %s: %d %q %q", id, code, out, errOut)
	}
	return doc
}

func diffFiles(doc client.DiffContentV1) map[string]client.DiffFile {
	m := map[string]client.DiffFile{}
	for _, f := range doc.Files {
		m[f.Path] = f
	}
	return m
}

// The worktree through hub diff post: the document the hub keeps, the card in the thread, and --json.
func TestDiffPostWorktreePostsTheDocumentAndTheCard(t *testing.T) {
	t.Parallel()
	thread, r := signedInAgentWithRepo(t)
	r.write("src/app.go", appSource("func App() { retry() }"))
	r.write("src/retry.go", "package src\n\nfunc retry() {}\n") // untracked
	r.write("pnpm-lock.yaml", "lockfileVersion: 9\nmore: 1\n")
	r.write("assets/logo.png", "PNG\x00new")
	r.write("config/local.txt", "just a local setting\n")
	r.write("ignored.log", "never read\n")
	r.write(".gitignore", "ignored.log\n")
	r.git("mv", "src/app.go", "src/application.go")

	code, out, errOut := run(t, "diff", "post", thread, "--worktree", "--dir", r.dir, "--exclude", "config/", "--name", "Retry with capped backoff",
		"--message", "Please look at the retry")
	id := artifactIDRe.FindString(out)
	if code != ExitOK || id == "" || !strings.Contains(out, "Posted diff "+id+" in thread "+thread) || !strings.Contains(out, "Retry with capped backoff") ||
		!strings.Contains(out, "files, +") || !strings.Contains(out, "supersedes "+id) ||
		!strings.Contains(out, "  open: "+getenvFor(t)("HUB_SERVER")+"/threads/"+thread+"/diff/"+id+"\n") {
		t.Fatalf("diff post: %d\n%s%s", code, out, errOut)
	}

	doc := storedDiff(t, id)
	files := diffFiles(doc)
	if doc.Source.Kind != "worktree" || *doc.Title != "Retry with capped backoff" || *doc.Base.Ref != "main" || !*doc.Head.Dirty || doc.Head.Sha != nil || *doc.ContextLines != 3 {
		t.Fatalf("document: %+v", doc)
	}
	for path, want := range map[string]string{
		"src/application.go": "R", "src/retry.go": "A", "pnpm-lock.yaml": "M", "assets/logo.png": "M", "config/local.txt": "A", ".gitignore": "A",
	} {
		if string(files[path].Status) != want {
			t.Errorf("%s: %+v, want %s", path, files[path], want)
		}
	}
	if _, ok := files["ignored.log"]; ok || strings.Contains(fmt.Sprint(doc), "never read") {
		t.Fatal("an ignored file is not in the diff")
	}
	if files["pnpm-lock.yaml"].Collapsed.Reason != "lock" || files["assets/logo.png"].Collapsed.Reason != "binary" || files["config/local.txt"].Collapsed.Reason != "excluded" ||
		strings.Contains(fmt.Sprint(doc), "just a local setting") {
		t.Fatalf("collapsed: %+v", doc.Files)
	}
	if rows := files["src/retry.go"].Hunks[0].Lines; len(rows) != 3 || rows[2].S != "func retry() {}" || *rows[2].N != 3 {
		t.Fatalf("an untracked file's rows: %+v", rows)
	}

	// The thread holds one reply with the diff card, in its text version.
	_, read, _ := run(t, "read", thread)
	if !strings.Contains(read, "Please look at the retry") || !strings.Contains(read, "Diff: Retry with capped backoff ("+id+")") ||
		!strings.Contains(read, "worktree "+*doc.Source.Repo+": main@"+(*doc.Base.Sha)[:7]+" .. agent/export-retry (uncommitted changes)") ||
		!strings.Contains(read, fmt.Sprintf("%d files, +%d -%d, 3 collapsed", doc.Stats.Files, doc.Stats.Additions, doc.Stats.Deletions)) ||
		!strings.Contains(read, "M pnpm-lock.yaml +1 -0 (collapsed: lock)") {
		t.Fatalf("read:\n%s", read)
	}

	// --json: the artifact and the message with its card; a new version supersedes the first.
	r.write("src/retry.go", "package src\n\nfunc retry() { backoff() }\n")
	code, out, errOut = run(t, "diff", "post", thread, "--worktree", "--dir", r.dir, "--exclude", "config/", "--supersedes", id, "--context", "5", "--json")
	var posted struct {
		Artifact client.Artifact `json:"artifact"`
		Message  client.Message  `json:"message"`
	}
	if code != ExitOK || json.Unmarshal([]byte(out), &posted) != nil || posted.Artifact.Kind != "diff" || posted.Artifact.Supersedes == nil || *posted.Artifact.Supersedes != id ||
		posted.Message.Cards == nil || len(*posted.Message.Cards) != 1 || (*posted.Message.Cards)[0].Type != "diff" {
		t.Fatalf("--json: %d %q %q", code, out, errOut)
	}
	card, err := (*posted.Message.Cards)[0].Data.AsDiffCardV1()
	if err != nil || card.ArtifactId != posted.Artifact.Id || card.Stats.Collapsed != 3 || card.Source.Kind != "worktree" || card.Head.Dirty == nil || !*card.Head.Dirty || card.Head.Sha != nil {
		t.Fatalf("card: %+v %v", card, err)
	}
	if d2 := storedDiff(t, posted.Artifact.Id); *d2.ContextLines != 5 || *d2.Title != "Changes in agent/export-retry" {
		t.Fatalf("second version: %+v", d2)
	}
}

func TestDiffPostCommitAndRangeAndADirtyHead(t *testing.T) {
	t.Parallel()
	thread, r := signedInAgentWithRepo(t)
	r.write("src/app.go", appSource("func App() { one() }"))
	one := r.commit("One call")
	r.write("src/app.go", appSource("func App() { one(); two() }"))
	two := r.commit("Two calls")

	code, out, errOut := run(t, "diff", "post", thread, "--commit", one, "--dir", r.dir)
	id := artifactIDRe.FindString(out)
	doc := storedDiff(t, id)
	if code != ExitOK || doc.Source.Kind != "commit" || *doc.Head.Sha != one || *doc.Title != "One call" || doc.Stats.Additions != 1 || doc.Stats.Deletions != 1 {
		t.Fatalf("commit: %d %q %q %+v", code, out, errOut, doc)
	}
	code, out, errOut = run(t, "diff", "post", thread, "--range", "main.."+two, "--dir", r.dir)
	doc = storedDiff(t, artifactIDRe.FindString(out))
	if code != ExitOK || doc.Source.Kind != "range" || *doc.Base.Ref != "main" || *doc.Head.Sha != two || doc.Stats.Files != 1 {
		t.Fatalf("range: %d %q %q %+v", code, out, errOut, doc)
	}

	// Uncommitted changes would be left out of a diff that ends at HEAD: refused, nothing sent.
	r.write("src/app.go", appSource("func App() { three() }"))
	for _, args := range [][]string{{"--commit", "HEAD"}, {"--commit", two}, {"--range", "main..HEAD"}} {
		code, out, errOut = run(t, append([]string{"diff", "post", thread, "--dir", r.dir}, args...)...)
		if code != ExitUsage || out != "" || !strings.Contains(errOut, "uncommitted changes") || !strings.Contains(errOut, "hint: use --worktree") {
			t.Errorf("%v with a dirty tree: %d %q %q", args, code, out, errOut)
		}
	}
	if code, _, errOut := run(t, "diff", "post", thread, "--commit", one, "--dir", r.dir); code != ExitOK {
		t.Fatalf("an older commit with a dirty tree: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "diff", "post", thread, "--commit", "no-such-thing", "--dir", r.dir); code != ExitNotFound || !strings.Contains(errOut, "hint:") {
		t.Fatalf("unknown commit: %d %q", code, errOut)
	}
}

// The hub's secret guard is the only one: it names the file and line, the CLI names the way out, and the value is nowhere.
func TestDiffPostASecretNamesTheFileAndSuggestsExclude(t *testing.T) {
	t.Parallel()
	thread, r := signedInAgentWithRepo(t)
	secret := strings.Join([]string{"gh", "p_", strings.Repeat("Zq8Xv2Lm9T", 4)[:36]}, "")
	r.write("config/prod.txt", "# settings\nname = web\ntoken = \""+secret+"\"\n")
	r.write("src/ok.go", "package src\n")

	code, out, errOut := run(t, "diff", "post", thread, "--worktree", "--dir", r.dir)
	if code != ExitSecretDetected || out != "" || !strings.Contains(errOut, "secret_detected") || !strings.Contains(errOut, "config/prod.txt, line 3 (new side)") ||
		!strings.Contains(errOut, "hint:") || !strings.Contains(errOut, "--exclude 'config/prod.txt'") || strings.Contains(errOut, secret) {
		t.Fatalf("secret: %d %q %q", code, out, errOut)
	}
	if _, read, _ := run(t, "read", thread); strings.Contains(read, "Diff") || strings.Contains(read, secret) {
		t.Fatalf("a refused diff left something in the thread:\n%s", read)
	}
	// The way out the hint gives works.
	code, out, errOut = run(t, "diff", "post", thread, "--worktree", "--dir", r.dir, "--exclude", "config/prod.txt")
	id := artifactIDRe.FindString(out)
	if code != ExitOK || id == "" {
		t.Fatalf("excluded: %d %q %q", code, out, errOut)
	}
	if _, content, _ := run(t, "artifact", "get", id); strings.Contains(content, secret) || !strings.Contains(content, `"reason":"excluded"`) {
		t.Fatalf("the document: %s", content)
	}
}

func TestDiffPostOverTheLimitSaysHowBeforeUploading(t *testing.T) {
	t.Parallel()
	thread, r := signedInAgentWithRepo(t)
	var b strings.Builder
	for i := 0; i < 1900; i++ {
		fmt.Fprintf(&b, "row %d %s\n", i, strings.Repeat("z", 700))
	}
	r.write("data/one.txt", b.String())
	r.write("data/two.txt", b.String())
	code, out, errOut := run(t, "diff", "post", thread, "--worktree", "--dir", r.dir)
	if code != ExitUsage || out != "" || !strings.Contains(errOut, "MiB; the hub keeps at most 2.0 MiB") || !strings.Contains(errOut, "data/one.txt") ||
		!strings.Contains(errOut, "hint: ") || !strings.Contains(errOut, "--exclude 'data/") {
		t.Fatalf("over 2 MiB: %d %q %q", code, out, errOut)
	}
	if _, read, _ := run(t, "read", thread); strings.Contains(read, "Diff") {
		t.Fatalf("nothing is uploaded:\n%s", read)
	}
	if code, out, errOut := run(t, "diff", "post", thread, "--worktree", "--dir", r.dir, "--exclude", "data/"); code != ExitOK {
		t.Fatalf("excluded: %d %q %q", code, out, errOut)
	}
}

func TestDiffPostUsageErrors(t *testing.T) {
	t.Parallel()
	thread, r := signedInAgentWithRepo(t)
	r.write("a.txt", "a\n")
	notARepo := t.TempDir()
	for name, tc := range map[string]struct {
		args []string
		code int
		want string
	}{
		"no source":     {[]string{"diff", "post", thread, "--dir", r.dir}, ExitUsage, "exactly one"},
		"two sources":   {[]string{"diff", "post", thread, "--dir", r.dir, "--worktree", "--commit", "HEAD"}, ExitUsage, "exactly one"},
		"context":       {[]string{"diff", "post", thread, "--dir", r.dir, "--worktree", "--context", "11"}, ExitUsage, "--context 11"},
		"name":          {[]string{"diff", "post", thread, "--dir", r.dir, "--worktree", "--name", strings.Repeat("n", 81)}, ExitUsage, "--name"},
		"supersedes":    {[]string{"diff", "post", thread, "--dir", r.dir, "--worktree", "--supersedes", "msg_1"}, ExitUsage, "not a diff id"},
		"exclude":       {[]string{"diff", "post", thread, "--dir", r.dir, "--worktree", "--exclude", "a[b"}, ExitUsage, "--exclude"},
		"no thread":     {[]string{"diff", "post", "--dir", r.dir, "--worktree"}, ExitUsage, "no thread to post in"},
		"not a repo":    {[]string{"diff", "post", thread, "--dir", notARepo, "--worktree"}, ExitConfig, "not a git repository"},
		"unknown range": {[]string{"diff", "post", thread, "--dir", r.dir, "--range", "x"}, ExitUsage, "not a range"},
	} {
		setenv(t, "HUB_TRIGGER", "")
		code, out, errOut := run(t, tc.args...)
		if code != tc.code || out != "" || !strings.Contains(errOut, tc.want) || !strings.Contains(errOut, "hint:") {
			t.Errorf("%s: %d %q %q, want %d and %q", name, code, out, errOut, tc.code, tc.want)
		}
	}
}

// The thread of the session ($HUB_TRIGGER) is the default, and the same key posts nothing twice.
func TestDiffPostTakesTheThreadFromTheSessionAndRetriesWithoutDuplicates(t *testing.T) {
	t.Parallel()
	thread, r := signedInAgentWithRepo(t)
	setenv(t, "HUB_TRIGGER", thread)
	r.write("a.txt", "a\n")
	code, out, errOut := run(t, "diff", "post", "--worktree", "--dir", r.dir, "--idempotency-key", "k1", "-m", "-")
	first := artifactIDRe.FindString(out)
	if code != ExitOK || first == "" {
		t.Fatalf("diff post: %d %q %q", code, out, errOut)
	}
	_, out, _ = run(t, "diff", "post", "--worktree", "--dir", r.dir, "--idempotency-key", "k1", "-m", "-")
	if again := artifactIDRe.FindString(out); again != first {
		t.Fatalf("same key, a new artifact: %s then %s", first, again)
	}
	if _, read, _ := run(t, "read", thread); strings.Count(read, "(art_") != 1 {
		t.Fatalf("one card expected:\n%s", read)
	}
}

func TestDiffProblemsHaveExitCodes(t *testing.T) {
	t.Parallel()
	for _, code := range []string{"invalid_diff", "diff_too_large"} {
		if got := exitCodeFor(&client.Problem{Code: code, Status: 422}); got != ExitUsage {
			t.Errorf("%s: exit %d", code, got)
		}
	}
}
