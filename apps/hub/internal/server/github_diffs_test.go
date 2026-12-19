package server_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// A pull request's diff from the GitHub connection (#445, docs/design/diff-view.md §3, source B): opened on demand in a thread that
// references the pull request, stored as a `diff` artifact, a push adds a version. The GitHub of these tests is a fake (no network).

const (
	prHeadOld = "1111111111111111111111111111111111111111"
	prHeadNew = "2222222222222222222222222222222222222222"
	prBase    = "3333333333333333333333333333333333333333"
)

// ghFile is one file of GitHub's list of a pull request's files; patch nil: GitHub gave none.
func ghFile(name, status string, additions, deletions int, patch *string) map[string]any {
	f := map[string]any{
		"filename": name, "status": status, "additions": additions, "deletions": deletions, "changes": additions + deletions,
		"blob_url": "https://github.com/acme/web-app/blob/" + prHeadOld + "/" + name,
	}
	if patch != nil {
		f["patch"] = *patch
	}
	if status == "renamed" {
		f["previous_filename"] = "docs/old-name.md"
	}
	return f
}

const (
	patchModified = "@@ -1,3 +1,4 @@ func main\n line one\n-line two\n+line 2\n+line 2b\n line three"
	patchAdded    = "@@ -0,0 +1,2 @@\n+export const a = 1;\n+export const b = 2;"
)

// pullRequest is GitHub's answer for pull request 812: its head, its base and how many files it changes.
func pullRequest(title, head string, changedFiles int) string {
	b, _ := json.Marshal(map[string]any{
		"number": 812, "title": title, "state": "open", "html_url": "https://github.com/acme/web-app/pull/812", "changed_files": changedFiles,
		"user": map[string]any{"login": "anna"}, "head": map[string]any{"ref": "eng-1234-login", "sha": head},
		"base": map[string]any{"ref": "main", "sha": prBase, "repo": map[string]any{"full_name": "acme/web-app"}},
	})
	return string(b)
}

func jsonOf(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// setPullRequest makes the fake GitHub answer for pull request 812 with these files.
func (w *connectionsWorld) setPullRequest(t *testing.T, title, head string, files ...map[string]any) {
	t.Helper()
	w.github.setItem("/repos/acme/web-app/pulls/812", pullRequest(title, head, len(files)))
	w.github.setItem("/repos/acme/web-app/pulls/812/files", jsonOf(t, files))
}

// pushDelivery is a `pull_request` `synchronize` delivery of pull request 812: GitHub tells the hub of a push, with the new head.
func pushDelivery(head string) []byte {
	return jsonBytes(map[string]any{
		"action": "synchronize", "number": 812,
		"pull_request": map[string]any{
			"number": 812, "title": "Fix the login", "state": "open", "updated_at": "2026-12-10T10:05:00Z",
			"html_url": "https://github.com/acme/web-app/pull/812", "user": map[string]any{"login": "anna"},
			"head": map[string]any{"ref": "eng-1234-login", "sha": head}, "base": map[string]any{"ref": "main"},
		},
		"repository": map[string]any{"full_name": "acme/web-app"}, "sender": map[string]any{"login": "bob"},
	})
}

func jsonBytes(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func (w *connectionsWorld) openDiff(t *testing.T, c *client.ClientWithResponses, thread, link string) *client.GetPullRequestDiffResponse {
	t.Helper()
	r, err := c.GetPullRequestDiffWithResponse(context.Background(), thread, &client.GetPullRequestDiffParams{IdempotencyKey: key()}, client.GetPullRequestDiffRequest{Link: link})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// diffWorld is a connected hub with a channel and a thread that references pull request 812.
type diffWorld struct {
	*connectionsWorld
	thread string
}

func newDiffWorld(t *testing.T) *diffWorld {
	t.Helper()
	w := &diffWorld{connectionsWorld: newConnectionsWorld(t, true)}
	w.connect(t)
	createChannel(t, w.anna, "dev")
	w.setPullRequest(t, "Fix the login", prHeadOld,
		ghFile("src/login.go", "modified", 2, 1, ptr(patchModified)),
		ghFile("src/session.go", "added", 2, 0, ptr(patchAdded)),
	)
	w.thread = post(t, w.anna, "dev", "Reviewing acme/web-app#812 today").Id
	return w
}

func diffContentOf(t *testing.T, c *client.ClientWithResponses, id string) client.DiffContentV1 {
	t.Helper()
	r := artifactContent(t, c, id, "")
	if r.ApplicationvndAiHubDiffJSON200 == nil {
		t.Fatalf("content of %s: %d %s", id, r.StatusCode(), r.Body)
	}
	return *r.ApplicationvndAiHubDiffJSON200
}

func fileOf(t *testing.T, d client.DiffContentV1, path string) client.DiffFile {
	t.Helper()
	for _, f := range d.Files {
		if f.Path == path {
			return f
		}
	}
	t.Fatalf("the diff has no file %s: %+v", path, d.Files)
	return client.DiffFile{}
}

func (w *diffWorld) versions(t *testing.T, c *client.ClientWithResponses, id string) []client.Artifact {
	t.Helper()
	r, err := c.GetArtifactWithResponse(context.Background(), id)
	if err != nil || r.JSON200 == nil {
		t.Fatalf("get_artifact: %v %d %s", err, r.StatusCode(), r.Body)
	}
	return r.JSON200.Versions
}

// reactorsCaughtUp waits until the reactors have handled every event recorded so far.
func (w *connectionsWorld) reactorsCaughtUp(t *testing.T, name string) {
	t.Helper()
	var last int64
	if err := w.pool.QueryRow(context.Background(), `SELECT COALESCE(max(seq), 0) FROM events`).Scan(&last); err != nil {
		t.Fatal(err)
	}
	eventually(t, "reactor "+name+" handled the events", func() bool {
		var seq int64
		err := w.pool.QueryRow(context.Background(), `SELECT seq FROM reactor_checkpoints WHERE name = $1`, name).Scan(&seq)
		return err == nil && seq >= last
	})
}

func TestOpeningAPullRequestsDiffFetchesItOnceAndKeepsItInTheThread(t *testing.T) {
	t.Parallel()
	w := newDiffWorld(t)
	before := len(readThread(t, w.bob, w.thread, client.GetThreadParams{}).Messages)

	first := w.openDiff(t, w.bob, w.thread, "https://github.com/acme/web-app/pull/812")
	if first.JSON200 == nil {
		t.Fatalf("get_pull_request_diff: %d %s", first.StatusCode(), first.Body)
	}
	a := first.JSON200.Artifact
	if a.Kind != client.ArtifactKindDiff || a.ThreadId != w.thread || a.Author.Type != "system" || a.Author.Handle != "hub" ||
		a.Name != "Fix the login (acme/web-app#812)" || len(first.JSON200.Versions) != 1 || w.github.fileReads.Load() != 1 {
		t.Fatalf("the first open: %+v, %d versions, %d reads of the files", a, len(first.JSON200.Versions), w.github.fileReads.Load())
	}
	d := diffContentOf(t, w.bob, a.Id)
	if d.Source.Kind != client.DiffSourceKindPr || ptrValue(d.Source.Repo) != "acme/web-app" || ptrValue(d.Source.Pr) != 812 ||
		d.Head.Sha == nil || *d.Head.Sha != prHeadOld || d.Base.Sha == nil || *d.Base.Sha != prBase || ptrValue(d.Head.Ref) != "eng-1234-login" || d.Stats.Files != 2 ||
		d.Stats.Additions != 4 || d.Stats.Deletions != 1 || d.Title == nil || *d.Title != "Fix the login" {
		t.Fatalf("content: %+v", d)
	}
	login := fileOf(t, d, "src/login.go")
	if login.Status != "M" || len(login.Hunks) != 1 || len(login.Hunks[0].Lines) != 5 || login.Hunks[0].Lines[2].T != "+" || login.Hunks[0].Lines[2].S != "line 2" ||
		ptrValue(login.Hunks[0].Header) != "func main" {
		t.Fatalf("a modified file: %+v", login)
	}

	// The second open, by someone else and in other words, returns the stored one and fetches nothing.
	second := w.openDiff(t, w.anna, w.thread, "acme/web-app#812")
	if second.JSON200 == nil || second.JSON200.Artifact.Id != a.Id || w.github.fileReads.Load() != 1 {
		t.Fatalf("the second open: %d %s, %d reads of the files", second.StatusCode(), second.Body, w.github.fileReads.Load())
	}
	// No message was posted, and nothing else but the artifact: the card is the web's to ask for.
	if got := len(readThread(t, w.bob, w.thread, client.GetThreadParams{}).Messages); got != before {
		t.Fatalf("messages: %d, want %d", got, before)
	}
	if n := w.count(t, `SELECT count(*) FROM events WHERE type = 'artifact.posted'`); n != 1 {
		t.Fatalf("artifact.posted events: %d", n)
	}
	// What the hub records: the source and the head, not the content.
	var source, revision string
	if err := w.pool.QueryRow(context.Background(), `SELECT payload->>'source', payload->>'revision' FROM events WHERE type = 'artifact.posted'`).Scan(&source, &revision); err != nil ||
		source != "pr:acme/web-app#812" || revision != prHeadOld {
		t.Fatalf("source %q revision %q: %v", source, revision, err)
	}
}

func TestAPushAddsAVersionInEveryThreadThatHoldsTheDiff(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newDiffWorld(t)
	other := post(t, w.bob, "dev", "Also looking at https://github.com/acme/web-app/pull/812").Id
	bare := post(t, w.bob, "dev", "A thread that never opens the diff of acme/web-app#812").Id
	a := w.openDiff(t, w.bob, w.thread, "acme/web-app#812").JSON200.Artifact
	b := w.openDiff(t, w.anna, other, "acme/web-app#812").JSON200.Artifact
	if a.Id == b.Id || a.ThreadId == b.ThreadId {
		t.Fatalf("each thread keeps its own: %s %s", a.Id, b.Id)
	}

	// GitHub tells the hub of a push: the files changed and the head moved.
	w.setPullRequest(t, "Fix the login", prHeadNew,
		ghFile("src/login.go", "modified", 2, 1, ptr(patchModified)),
		ghFile("src/session.go", "added", 2, 0, ptr(patchAdded)),
		ghFile("src/token.go", "added", 2, 0, ptr(patchAdded)),
	)
	if status, out := w.deliver(t, "pull_request", "d-push", pushDelivery(prHeadNew), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatalf("push delivery: %d %s", status, out)
	}
	eventually(t, "a push adds a version to both threads", func() bool {
		return len(w.versions(t, w.bob, a.Id)) == 2 && len(w.versions(t, w.bob, b.Id)) == 2
	})
	for _, first := range []client.Artifact{a, b} {
		chain := w.versions(t, w.bob, first.Id)
		v2 := chain[1]
		if v2.Supersedes == nil || *v2.Supersedes != first.Id || v2.ThreadId != first.ThreadId || v2.Author.Type != "system" || v2.Kind != client.ArtifactKindDiff {
			t.Fatalf("version 2 of %s: %+v", first.Id, v2)
		}
		d := diffContentOf(t, w.bob, v2.Id)
		if *d.Head.Sha != prHeadNew || d.Stats.Files != 3 {
			t.Fatalf("version 2 has the new head and files: %+v", d.Head)
		}
		// The stored diff of the thread is now the newest one: opening it again returns it, and the old one is still there.
		reopened := w.openDiff(t, w.bob, first.ThreadId, "acme/web-app#812").JSON200
		if reopened.Artifact.Id != v2.Id || len(reopened.Versions) != 2 {
			t.Fatalf("reopened: %+v", reopened)
		}
		if diffContentOf(t, w.bob, first.Id).Stats.Files != 2 {
			t.Fatal("version 1 changed: a diff is immutable")
		}
	}
	// The thread that never opened one gets nothing, and no message was posted anywhere.
	if n := w.count(t, `SELECT count(*) FROM artifacts WHERE thread_id = $1`, bare); n != 0 {
		t.Fatalf("a thread without a diff got %d", n)
	}
	reads := w.github.fileReads.Load()

	// The same push again (a redelivery with a new id, or the hub's own reconciliation) adds nothing: the head is the one stored.
	if status, out := w.deliver(t, "pull_request", "d-push-again", pushDelivery(prHeadNew), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatalf("second push delivery: %d %s", status, out)
	}
	w.reactorsCaughtUp(t, "artifacts.pull_request_versions")
	if n := w.count(t, `SELECT count(*) FROM artifacts`); n != 4 || w.github.fileReads.Load() != reads {
		t.Fatalf("a push to the head already stored added something: %d artifacts, %d reads of the files (was %d)", n, w.github.fileReads.Load(), reads)
	}
	// Only a pull request someone opened gets versions: a push to one no thread holds fetches nothing.
	if status, _ := w.deliver(t, "pull_request", "d-other", jsonBytes(map[string]any{
		"action": "synchronize", "number": 7,
		"pull_request": map[string]any{"number": 7, "title": "x", "state": "open", "updated_at": "2026-12-10T10:06:00Z", "head": map[string]any{"ref": "b", "sha": prHeadNew}, "base": map[string]any{"ref": "main"}},
		"repository":   map[string]any{"full_name": "acme/web-app"}, "sender": map[string]any{"login": "bob"},
	}), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatalf("push to another pull request: %d", status)
	}
	w.reactorsCaughtUp(t, "artifacts.pull_request_versions")
	if w.github.fileReads.Load() != reads {
		t.Fatal("a push to a pull request no thread holds fetched its files")
	}
	_ = ctx
}

func TestAFileWithASecretIsWithheldAndTheRestOfTheDiffStays(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newDiffWorld(t)
	token := "ghp_" + strings.Repeat("aB3dE5gH7j", 3) + "aB3dE5"
	leaky := "@@ -0,0 +1,2 @@\n+# local settings\n+token = \"" + token + "\""
	w.setPullRequest(t, "Fix the login", prHeadOld,
		ghFile("src/login.go", "modified", 2, 1, ptr(patchModified)),
		ghFile("config/local.toml", "added", 2, 0, &leaky),
		ghFile("src/session.go", "added", 2, 0, ptr(patchAdded)),
	)
	r := w.openDiff(t, w.bob, w.thread, "acme/web-app#812")
	if r.JSON200 == nil {
		t.Fatalf("a secret in one file refused the whole diff: %d %s", r.StatusCode(), r.Body)
	}
	raw := artifactContent(t, w.bob, r.JSON200.Artifact.Id, "").Body
	if strings.Contains(string(raw), token) || strings.Contains(string(raw), "aB3dE5gH7j") {
		t.Fatal("the secret is in the stored diff")
	}
	d := diffContentOf(t, w.bob, r.JSON200.Artifact.Id)
	leak := fileOf(t, d, "config/local.toml")
	if leak.Collapsed == nil || leak.Collapsed.Reason != client.DiffCollapsedReasonWithheld || len(leak.Hunks) != 0 || leak.Additions != 2 || leak.Status != "A" ||
		leak.Collapsed.Url != nil || d.Stats.Files != 3 || d.Stats.Collapsed != 1 || d.Stats.Additions != 6 {
		t.Fatalf("the withheld file: %+v, stats %+v", leak, d.Stats)
	}
	if f := fileOf(t, d, "src/login.go"); f.Collapsed != nil || len(f.Hunks) != 1 {
		t.Fatalf("the other files are whole: %+v", f)
	}

	// The admin hears of it: the path and the rule, never the value, and nobody else gets it on the stream.
	audit, err := w.anna.ListAuditLogWithResponse(ctx, &client.ListAuditLogParams{Type: ptr("artifact.diff_withheld")})
	if err != nil || audit.JSON200 == nil || len(audit.JSON200.Data) != 1 {
		t.Fatalf("audit log: %v %s", err, audit.Body)
	}
	payload := jsonOf(t, audit.JSON200.Data[0].Payload)
	if !strings.Contains(payload, `"path":"config/local.toml"`) || !strings.Contains(payload, `"rule"`) || strings.Contains(payload, "aB3dE5") ||
		!strings.Contains(payload, `"source":"pr:acme/web-app#812"`) {
		t.Fatalf("withheld event: %s", payload)
	}
	if n := w.count(t, `SELECT count(*) FROM events WHERE type = 'artifact.diff_withheld' AND scope = 'internal'`); n != 1 {
		t.Fatalf("the event is internal: %d", n)
	}
	if bob, _ := w.bob.ListAuditLogWithResponse(ctx, &client.ListAuditLogParams{}); bob.StatusCode() != http.StatusForbidden {
		t.Fatalf("a member reads the audit log: %d", bob.StatusCode())
	}
}

func TestGitHubsLimitsArriveCollapsedWithALinkToGitHub(t *testing.T) {
	t.Parallel()
	w := newDiffWorld(t)
	var huge strings.Builder
	huge.WriteString("@@ -0,0 +1,2001 @@\n")
	for i := 0; i < 2001; i++ {
		huge.WriteString("+row\n")
	}
	hugePatch := strings.TrimSuffix(huge.String(), "\n")
	long := "@@ -0,0 +1 @@\n+" + strings.Repeat("x", 2001)
	cut := "@@ -1,50 +1,50 @@\n-a\n+b" // GitHub cut the patch: the header counts more rows than it has
	w.setPullRequest(t, "Big change", prHeadOld,
		ghFile("src/login.go", "modified", 2, 1, ptr(patchModified)),
		ghFile("data/export.csv", "modified", 90000, 10, nil), // GitHub gave no patch: too large
		ghFile("src/huge.go", "added", 2001, 0, &hugePatch),
		ghFile("web/app.min.js", "added", 1, 0, &long),
		ghFile("src/cut.go", "modified", 50, 50, &cut),
		ghFile("pnpm-lock.yaml", "modified", 400, 300, ptr(patchModified)),
		ghFile("src/api.gen.ts", "modified", 20, 10, ptr(patchModified)),
		ghFile("assets/logo.png", "modified", 0, 0, nil),
		ghFile("docs/new-name.md", "renamed", 0, 0, nil),
	)
	r := w.openDiff(t, w.bob, w.thread, "acme/web-app#812")
	if r.JSON200 == nil {
		t.Fatalf("get_pull_request_diff: %d %s", r.StatusCode(), r.Body)
	}
	d := diffContentOf(t, w.bob, r.JSON200.Artifact.Id)
	want := map[string]client.DiffCollapsedReason{
		"data/export.csv": "large", "src/huge.go": "large", "web/app.min.js": "generated", "src/cut.go": "large",
		"pnpm-lock.yaml": "lock", "src/api.gen.ts": "generated", "assets/logo.png": "binary",
	}
	for path, reason := range want {
		f := fileOf(t, d, path)
		if f.Collapsed == nil || f.Collapsed.Reason != reason || len(f.Hunks) != 0 {
			t.Errorf("%s: %+v, want collapsed as %s", path, f.Collapsed, reason)
		}
	}
	for _, path := range []string{"data/export.csv", "src/huge.go", "src/cut.go"} {
		c := fileOf(t, d, path).Collapsed
		if c == nil || c.Url == nil || !strings.HasPrefix(*c.Url, "https://github.com/acme/web-app/") || c.Lines == nil || *c.Lines == 0 {
			t.Errorf("%s has a link to GitHub and the rows left out: %+v", path, c)
		}
	}
	if c := fileOf(t, d, "data/export.csv").Collapsed; c.Lines == nil || *c.Lines != 90010 {
		t.Errorf("the rows left out are GitHub's count: %+v", c)
	}
	if f := fileOf(t, d, "docs/new-name.md"); f.Collapsed != nil || len(f.Hunks) != 0 {
		t.Errorf("a rename with no change shows as itself: %+v", f)
	}
	if f := fileOf(t, d, "src/login.go"); f.Collapsed != nil || len(f.Hunks) != 1 {
		t.Errorf("the rest is whole: %+v", f)
	}
}

func TestAPullRequestOfMoreThanFiveHundredFilesListsTheFirstAndLinksToTheRest(t *testing.T) {
	t.Parallel()
	w := newDiffWorld(t)
	var files []map[string]any
	for i := 0; i < 520; i++ {
		files = append(files, ghFile(fmt.Sprintf("gen/file-%03d.txt", i), "added", 1, 0, ptr("@@ -0,0 +1 @@\n+x")))
	}
	w.setPullRequest(t, "Move everything", prHeadOld, files...)
	r := w.openDiff(t, w.bob, w.thread, "acme/web-app#812")
	if r.JSON200 == nil {
		t.Fatalf("get_pull_request_diff: %d %s", r.StatusCode(), r.Body)
	}
	d := diffContentOf(t, w.bob, r.JSON200.Artifact.Id)
	if len(d.Files) != 500 || d.Stats.Files != 500 || d.Omitted == nil || d.Omitted.Files != 20 || d.Omitted.Url != "https://github.com/acme/web-app/pull/812/files" {
		t.Fatalf("%d files, omitted %+v", len(d.Files), d.Omitted)
	}
	if got := w.github.fileReads.Load(); got != 10 {
		t.Fatalf("pages of 50 files read: %d", got)
	}
}

func TestWithoutAConnectionOpeningADiffIsATypedErrorAndTheRestWorks(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	createChannel(t, w.anna, "dev")
	thread := post(t, w.anna, "dev", "Reviewing acme/web-app#812").Id
	r := w.openDiff(t, w.bob, thread, "acme/web-app#812")
	wantArtifactProblem(t, "no connection", r.StatusCode(), http.StatusConflict, r.ApplicationproblemJSONDefault, "github_not_connected")
	if !strings.Contains(*r.ApplicationproblemJSONDefault.Hint, "connects GitHub") {
		t.Fatalf("hint: %s", *r.ApplicationproblemJSONDefault.Hint)
	}
	if w.github.tokens.Load() != 0 {
		t.Fatal("an inert hub asked GitHub for a token")
	}
	// A diff posted by an agent from a checkout is still a diff of the pull request, and opening it returns that one.
	doc := diffDocument(t)
	doc.Source = client.DiffSource{Kind: client.DiffSourceKindPr, Repo: ptr("acme/web-app"), Pr: ptr(812)}
	doc.Head = client.DiffRevision{Ref: ptr("eng-1234-login"), Sha: ptr(prHeadOld)}
	posted := postDiff(t, w.annasAgent, thread, diffString(t, doc))
	if posted.JSON201 == nil {
		t.Fatalf("post_artifact: %d %s", posted.StatusCode(), posted.Body)
	}
	if again := w.openDiff(t, w.bob, thread, "acme/web-app#812"); again.JSON200 == nil || again.JSON200.Artifact.Id != posted.JSON201.Id {
		t.Fatalf("the stored diff is returned without a connection: %d %s", again.StatusCode(), again.Body)
	}
}

func TestOnlyAPullRequestTheThreadReferencesCanBeOpened(t *testing.T) {
	t.Parallel()
	w := newDiffWorld(t)
	for name, c := range map[string]struct{ link, code string }{
		"another pull request": {"acme/web-app#99", "pull_request_not_in_thread"},
		"another repo":         {"https://github.com/acme/other/pull/812", "pull_request_not_in_thread"},
		"an issue":             {"https://github.com/acme/web-app/issues/812", "invalid_pull_request_link"},
		"a commit":             {"https://github.com/acme/web-app/commit/" + prHeadOld, "invalid_pull_request_link"},
		"words":                {"the login fix", "invalid_pull_request_link"},
	} {
		r := w.openDiff(t, w.bob, w.thread, c.link)
		wantArtifactProblem(t, name, r.StatusCode(), http.StatusUnprocessableEntity, r.ApplicationproblemJSONDefault, c.code)
	}
	if w.github.fileReads.Load() != 0 || w.count(t, `SELECT count(*) FROM artifacts`) != 0 {
		t.Fatal("a refused link fetched or kept something")
	}
	// A pull request GitHub shows nothing of to the App.
	thread := post(t, w.anna, "dev", "And acme/web-app#99").Id
	r := w.openDiff(t, w.bob, thread, "acme/web-app#99")
	wantArtifactProblem(t, "unknown on GitHub", r.StatusCode(), http.StatusNotFound, r.ApplicationproblemJSONDefault, "github_item_not_found")
	// A thread that does not exist is answered as unknown (the visibility walk checks the threads a member can not see).
	if r := w.openDiff(t, w.bob, "msg_01jd7k6n9fexbr5q2w8y3zt4zz", "acme/web-app#812"); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("unknown thread: %d %s", r.StatusCode(), r.Body)
	}
}

func TestAGitHubThatCantBeAnsweredIsABadGatewayAndNothingIsKept(t *testing.T) {
	t.Parallel()
	w := newDiffWorld(t)
	w.github.setItem("/repos/acme/web-app/pulls/812/files", `{"message":"not a list"}`)
	r := w.openDiff(t, w.bob, w.thread, "acme/web-app#812")
	wantArtifactProblem(t, "unreadable answer", r.StatusCode(), http.StatusBadGateway, r.ApplicationproblemJSONDefault, "github_unavailable")
	if w.count(t, `SELECT count(*) FROM artifacts`) != 0 {
		t.Fatal("something was kept")
	}
}
