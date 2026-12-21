package server_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// A commit's diff from the GitHub connection (#850, docs/design/diff-view.md §3, source B): a commit URL in a message is a reference of the
// thread, its diff is opened on demand and stored once. The GitHub of these tests is a fake (no network).

const (
	commitFull   = "4e1c9d2a7b8f0123456789abcdef0123456789ab"
	commitShort  = "4e1c9d2"
	commitParent = "9f8e7d6c5b4a39281706f5e4d3c2b1a098765432"
	commitURL    = "https://github.com/acme/web-app/commit/" + commitShort
)

// commitAnswer is GitHub's answer for the commit with these files (one page: the fake pages them as GitHub does).
func commitAnswer(t *testing.T, message string, parents []string, files []map[string]any) string {
	t.Helper()
	ps := make([]map[string]string, len(parents))
	for i, p := range parents {
		ps[i] = map[string]string{"sha": p}
	}
	return jsonOf(t, map[string]any{
		"sha": commitFull, "html_url": "https://github.com/acme/web-app/commit/" + commitFull,
		"commit": map[string]any{"message": message}, "parents": ps, "files": files,
	})
}

// setCommit makes the fake GitHub answer for the commit, by its full sha and by the short one.
func (w *connectionsWorld) setCommit(t *testing.T, message string, files ...map[string]any) {
	t.Helper()
	answer := commitAnswer(t, message, []string{commitParent}, files)
	w.github.setItem("/repos/acme/web-app/commits/"+commitFull, answer)
	w.github.setItem("/repos/acme/web-app/commits/"+commitShort, answer)
}

func (w *connectionsWorld) openCommit(t *testing.T, c *client.ClientWithResponses, thread, link string) *client.GetCommitDiffResponse {
	t.Helper()
	r, err := c.GetCommitDiffWithResponse(context.Background(), thread, &client.GetCommitDiffParams{IdempotencyKey: key()}, client.GetCommitDiffRequest{Link: link})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// commitWorld is a connected hub with a channel and a thread whose first message links a commit.
type commitWorld struct {
	*connectionsWorld
	thread string
}

func newCommitWorld(t *testing.T) *commitWorld {
	t.Helper()
	w := &commitWorld{connectionsWorld: newConnectionsWorld(t, true)}
	w.connect(t)
	createChannel(t, w.anna, "dev")
	w.setCommit(t, "Retry with capped backoff\n\nThe body is not the title.",
		ghFile("src/retry.go", "modified", 2, 1, ptr(patchModified)),
		ghFile("src/backoff.go", "added", 2, 0, ptr(patchAdded)),
	)
	w.thread = post(t, w.anna, "dev", "Fixed in "+commitURL+", have a look").Id
	return w
}

func overviewReference(t *testing.T, c *client.ClientWithResponses, thread, label string) client.ThreadReference {
	t.Helper()
	o := threadOverview(t, c, thread)
	if o.JSON200 == nil {
		t.Fatalf("get_thread_overview: %d %s", o.StatusCode(), o.Body)
	}
	for _, r := range o.JSON200.References {
		if r.Label == label {
			return r
		}
	}
	t.Fatalf("no reference %s: %+v", label, o.JSON200.References)
	return client.ThreadReference{}
}

func TestACommitLinkIsAReferenceOfTheThreadAndNothingIsFetchedWhenItIsPosted(t *testing.T) {
	t.Parallel()
	w := newCommitWorld(t)
	r := overviewReference(t, w.bob, w.thread, "acme/web-app@4e1c9d2")
	if r.Kind != client.ThreadReferenceKindCommit || r.Number != 0 || r.State != "unknown" || r.Url != commitURL || r.Repo != "acme/web-app" || ptrValue(r.Sha) != commitShort ||
		r.Title != nil || r.DiffArtifactId != nil || r.Source != nil || r.LinkedBy == nil || *r.LinkedBy != client.ThreadReferenceLinkedByMessage {
		t.Fatalf("the reference: %+v", r)
	}
	// A pull request's commit page names the commit too, and is not a pull request; a link inside code is no reference.
	tokens := w.github.tokens.Load() // the connection's own check
	other := post(t, w.anna, "dev", "see https://github.com/acme/web-app/pull/812/commits/"+commitFull+" and `https://github.com/acme/web-app/commit/bbbbbbb`").Id
	w.reactorsCaughtUp(t, "connections.fetch_linked_items")
	if w.github.reads.Load() != 0 || w.github.tokens.Load() != tokens {
		t.Fatalf("posting a commit link asked GitHub: %d reads, %d tokens (was %d)", w.github.reads.Load(), w.github.tokens.Load(), tokens)
	}
	o := threadOverview(t, w.bob, other)
	if o.JSON200 == nil || len(o.JSON200.References) != 1 || o.JSON200.References[0].Label != "acme/web-app@4e1c9d2" || ptrValue(o.JSON200.References[0].Sha) != commitFull {
		t.Fatalf("the references of a commit's page of a pull request: %s", o.Body)
	}
}

func TestOpeningACommitsDiffFetchesItOnceAndKeepsItInTheThread(t *testing.T) {
	t.Parallel()
	w := newCommitWorld(t)
	before := len(readThread(t, w.bob, w.thread, client.GetThreadParams{}).Messages)

	first := w.openCommit(t, w.bob, w.thread, commitURL)
	if first.JSON200 == nil {
		t.Fatalf("get_commit_diff: %d %s", first.StatusCode(), first.Body)
	}
	a := first.JSON200.Artifact
	if a.Kind != client.ArtifactKindDiff || a.ThreadId != w.thread || a.Author.Type != "system" || a.Author.Handle != "hub" || a.Name != "Retry with capped backoff" ||
		len(first.JSON200.Versions) != 1 || w.github.commitReads.Load() != 1 {
		t.Fatalf("the first open: %+v, %d versions, %d reads of the commit", a, len(first.JSON200.Versions), w.github.commitReads.Load())
	}
	d := diffContentOf(t, w.bob, a.Id)
	if d.Source.Kind != client.DiffSourceKindCommit || ptrValue(d.Source.Repo) != "acme/web-app" || d.Source.Pr != nil || d.Head.Sha == nil || *d.Head.Sha != commitFull ||
		ptrValue(d.Head.Ref) != commitShort || d.Base.Sha == nil || *d.Base.Sha != commitParent || d.Stats.Files != 2 || d.Stats.Additions != 4 || d.Stats.Deletions != 1 ||
		d.Title == nil || *d.Title != "Retry with capped backoff" || d.Omitted != nil {
		t.Fatalf("content: %+v", d)
	}
	if f := fileOf(t, d, "src/retry.go"); f.Status != "M" || len(f.Hunks) != 1 || len(f.Hunks[0].Lines) != 5 {
		t.Fatalf("a modified file: %+v", f)
	}

	// The second open, by someone else and in other words (the full sha, the label's form), returns the stored one and fetches nothing.
	for _, link := range []string{"https://github.com/acme/web-app/commit/" + commitFull, "acme/web-app@" + strings.ToUpper(commitShort), "https://github.com/acme/web-app/pull/9/commits/" + commitShort} {
		again := w.openCommit(t, w.anna, w.thread, link)
		if again.JSON200 == nil || again.JSON200.Artifact.Id != a.Id || w.github.commitReads.Load() != 1 {
			t.Fatalf("opening again with %q: %d %s, %d reads of the commit", link, again.StatusCode(), again.Body, w.github.commitReads.Load())
		}
	}
	// No message was posted; the hub kept the artifact and what it is a diff of.
	if got := len(readThread(t, w.bob, w.thread, client.GetThreadParams{}).Messages); got != before {
		t.Fatalf("messages: %d, want %d", got, before)
	}
	var source, revision string
	if err := w.pool.QueryRow(context.Background(), `SELECT payload->>'source', payload->>'revision' FROM events WHERE type = 'artifact.posted'`).Scan(&source, &revision); err != nil ||
		source != "commit:acme/web-app@"+commitFull || revision != commitFull || w.count(t, `SELECT count(*) FROM events WHERE type = 'artifact.posted'`) != 1 {
		t.Fatalf("source %q revision %q: %v", source, revision, err)
	}

	// The Overview now has the commit's first line, its full sha and the diff.
	r := overviewReference(t, w.bob, w.thread, "acme/web-app@4e1c9d2")
	if ptrValue(r.Title) != "Retry with capped backoff" || ptrValue(r.Sha) != commitFull || ptrValue(r.DiffArtifactId) != a.Id || r.State != "unknown" {
		t.Fatalf("the opened commit: %+v", r)
	}
	// Another thread that names the same commit has no diff yet: it is opened there on its own, and a diff of a commit is never a new version.
	other := post(t, w.bob, "dev", "Also "+commitURL).Id
	if r := overviewReference(t, w.anna, other, "acme/web-app@4e1c9d2"); r.DiffArtifactId != nil || r.Title != nil {
		t.Fatalf("a thread that never opened it: %+v", r)
	}
	b := w.openCommit(t, w.anna, other, commitURL)
	if b.JSON200 == nil || b.JSON200.Artifact.Id == a.Id || b.JSON200.Artifact.ThreadId != other || len(b.JSON200.Versions) != 1 || w.github.commitReads.Load() != 2 {
		t.Fatalf("the other thread: %d %s, %d reads", b.StatusCode(), b.Body, w.github.commitReads.Load())
	}
}

func TestAPushToAPullRequestAddsNoVersionToACommitsDiff(t *testing.T) {
	t.Parallel()
	w := newCommitWorld(t)
	a := w.openCommit(t, w.bob, w.thread, commitURL).JSON200.Artifact
	w.setPullRequest(t, "Fix the login", prHeadNew, ghFile("src/login.go", "modified", 2, 1, ptr(patchModified)))
	if status, out := w.deliver(t, "pull_request", "d-push", pushDelivery(prHeadNew), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatalf("push delivery: %d %s", status, out)
	}
	w.reactorsCaughtUp(t, "artifacts.pull_request_versions")
	got, err := w.bob.GetArtifactWithResponse(context.Background(), a.Id)
	if err != nil || got.JSON200 == nil || len(got.JSON200.Versions) != 1 || w.count(t, `SELECT count(*) FROM artifacts`) != 1 {
		t.Fatalf("versions: %v %s", err, got.Body)
	}
}

func TestAFileWithASecretInACommitIsWithheldAndTheRestOfTheDiffStays(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newCommitWorld(t)
	token := "ghp_" + strings.Repeat("aB3dE5gH7j", 3) + "aB3dE5"
	leaky := "@@ -0,0 +1,2 @@\n+# local settings\n+token = \"" + token + "\""
	w.setCommit(t, "Rotate "+token+" in staging",
		ghFile("src/retry.go", "modified", 2, 1, ptr(patchModified)),
		ghFile("config/local.toml", "added", 2, 0, &leaky),
	)
	r := w.openCommit(t, w.bob, w.thread, commitURL)
	if r.JSON200 == nil {
		t.Fatalf("a secret refused the whole diff: %d %s", r.StatusCode(), r.Body)
	}
	raw := artifactContent(t, w.bob, r.JSON200.Artifact.Id, "").Body
	if strings.Contains(string(raw), "aB3dE5") || strings.Contains(r.JSON200.Artifact.Name, "aB3dE5") {
		t.Fatal("the secret is in the stored diff or its name")
	}
	d := diffContentOf(t, w.bob, r.JSON200.Artifact.Id)
	leak := fileOf(t, d, "config/local.toml")
	if leak.Collapsed == nil || leak.Collapsed.Reason != client.DiffCollapsedReasonWithheld || len(leak.Hunks) != 0 || leak.Additions != 2 || leak.Collapsed.Url != nil || d.Title != nil {
		t.Fatalf("the withheld file: %+v, title %v", leak, d.Title)
	}
	if f := fileOf(t, d, "src/retry.go"); f.Collapsed != nil || len(f.Hunks) != 1 {
		t.Fatalf("the other file is whole: %+v", f)
	}
	// A first line that held a secret is no title: the name is where the commit is, and the Overview shows no title.
	if r.JSON200.Artifact.Name != "acme/web-app@4e1c9d2" {
		t.Fatalf("name: %q", r.JSON200.Artifact.Name)
	}
	if ref := overviewReference(t, w.bob, w.thread, "acme/web-app@4e1c9d2"); ref.Title != nil || ptrValue(ref.DiffArtifactId) != r.JSON200.Artifact.Id {
		t.Fatalf("the reference: %+v", ref)
	}
	// The admin hears of it: the path and the rule, never the value.
	audit, err := w.anna.ListAuditLogWithResponse(ctx, &client.ListAuditLogParams{Type: ptr("artifact.diff_withheld")})
	if err != nil || audit.JSON200 == nil || len(audit.JSON200.Data) != 1 {
		t.Fatalf("audit log: %v %s", err, audit.Body)
	}
	payload := jsonOf(t, audit.JSON200.Data[0].Payload)
	if !strings.Contains(payload, `"path":"config/local.toml"`) || strings.Contains(payload, "aB3dE5") || !strings.Contains(payload, `"source":"commit:acme/web-app@`+commitFull+`"`) {
		t.Fatalf("withheld event: %s", payload)
	}
}

func TestACommitsLargeFilesArriveCollapsedWithALinkToGitHub(t *testing.T) {
	t.Parallel()
	w := newCommitWorld(t)
	var huge strings.Builder
	huge.WriteString("@@ -0,0 +1,2001 @@\n")
	for i := 0; i < 2001; i++ {
		huge.WriteString("+row\n")
	}
	hugePatch := strings.TrimSuffix(huge.String(), "\n")
	w.setCommit(t, "Big change",
		ghFile("src/retry.go", "modified", 2, 1, ptr(patchModified)),
		ghFile("data/export.csv", "modified", 90000, 10, nil), // GitHub gave no patch: too large
		ghFile("src/huge.go", "added", 2001, 0, &hugePatch),
		ghFile("pnpm-lock.yaml", "modified", 400, 300, ptr(patchModified)),
		ghFile("assets/logo.png", "modified", 0, 0, nil),
	)
	r := w.openCommit(t, w.bob, w.thread, commitURL)
	if r.JSON200 == nil {
		t.Fatalf("get_commit_diff: %d %s", r.StatusCode(), r.Body)
	}
	d := diffContentOf(t, w.bob, r.JSON200.Artifact.Id)
	for path, reason := range map[string]client.DiffCollapsedReason{"data/export.csv": "large", "src/huge.go": "large", "pnpm-lock.yaml": "lock", "assets/logo.png": "binary"} {
		if f := fileOf(t, d, path); f.Collapsed == nil || f.Collapsed.Reason != reason || len(f.Hunks) != 0 {
			t.Errorf("%s: %+v, want collapsed as %s", path, f.Collapsed, reason)
		}
	}
	for _, path := range []string{"data/export.csv", "src/huge.go"} {
		if c := fileOf(t, d, path).Collapsed; c == nil || c.Url == nil || !strings.HasPrefix(*c.Url, "https://github.com/acme/web-app/") || c.Lines == nil || *c.Lines == 0 {
			t.Errorf("%s has a link to GitHub and the rows left out: %+v", path, c)
		}
	}
	if f := fileOf(t, d, "src/retry.go"); f.Collapsed != nil || len(f.Hunks) != 1 {
		t.Errorf("the rest is whole: %+v", f)
	}
}

func TestACommitOfMoreThanFiveHundredFilesListsTheFirstAndLinksToTheCommit(t *testing.T) {
	t.Parallel()
	w := newCommitWorld(t)
	var files []map[string]any
	for i := 0; i < 520; i++ {
		files = append(files, ghFile(fmt.Sprintf("vendor/file-%03d.txt", i), "added", 1, 0, ptr("@@ -0,0 +1 @@\n+x")))
	}
	w.setCommit(t, "Vendor everything", files...)
	r := w.openCommit(t, w.bob, w.thread, commitURL)
	if r.JSON200 == nil {
		t.Fatalf("get_commit_diff: %d %s", r.StatusCode(), r.Body)
	}
	d := diffContentOf(t, w.bob, r.JSON200.Artifact.Id)
	if len(d.Files) != 500 || d.Stats.Files != 500 || d.Omitted == nil || d.Omitted.Files != 20 || d.Omitted.Url != "https://github.com/acme/web-app/commit/"+commitFull {
		t.Fatalf("%d files, omitted %+v", len(d.Files), d.Omitted)
	}
	if got := w.github.commitReads.Load(); got != 6 {
		t.Fatalf("pages of 100 files read: %d", got)
	}
}

func TestARootCommitIsComparedWithTheEmptyTree(t *testing.T) {
	t.Parallel()
	w := newCommitWorld(t)
	answer := commitAnswer(t, "Initial commit", nil, []map[string]any{ghFile("README.md", "added", 2, 0, ptr(patchAdded))})
	w.github.setItem("/repos/acme/web-app/commits/"+commitShort, answer)
	r := w.openCommit(t, w.bob, w.thread, commitURL)
	if r.JSON200 == nil {
		t.Fatalf("get_commit_diff: %d %s", r.StatusCode(), r.Body)
	}
	if d := diffContentOf(t, w.bob, r.JSON200.Artifact.Id); d.Base.Sha == nil || *d.Base.Sha != "4b825dc642cb6eb9a060e54bf8d69288fbee4904" {
		t.Fatalf("base: %+v", d.Base)
	}
}

func TestWithoutAConnectionOpeningACommitsDiffIsATypedErrorAndAStoredOneIsStillReturned(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newConnectionsWorld(t, true)
	createChannel(t, w.anna, "dev")
	thread := post(t, w.anna, "dev", "Fixed in "+commitURL).Id
	r := w.openCommit(t, w.bob, thread, commitURL)
	wantArtifactProblem(t, "no connection", r.StatusCode(), http.StatusConflict, r.ApplicationproblemJSONDefault, "github_not_connected")
	if !strings.Contains(*r.ApplicationproblemJSONDefault.Hint, "connects GitHub") || !strings.Contains(*r.ApplicationproblemJSONDefault.Hint, "hub diff post --commit") {
		t.Fatalf("hint: %s", *r.ApplicationproblemJSONDefault.Hint)
	}
	if w.github.tokens.Load() != 0 {
		t.Fatal("an inert hub asked GitHub for a token")
	}
	// The connection is set up, the diff is opened, then the connection is revoked: the stored diff is still returned.
	c := w.connect(t)
	w.setCommit(t, "Retry with capped backoff", ghFile("src/retry.go", "modified", 2, 1, ptr(patchModified)))
	a := w.openCommit(t, w.bob, thread, commitURL)
	if a.JSON200 == nil {
		t.Fatalf("get_commit_diff: %d %s", a.StatusCode(), a.Body)
	}
	if rev, _ := w.anna.RevokeConnectionWithResponse(ctx, c.Id, &client.RevokeConnectionParams{IdempotencyKey: key()}); rev.JSON200 == nil {
		t.Fatalf("revoke: %s", rev.Body)
	}
	if again := w.openCommit(t, w.bob, thread, commitURL); again.JSON200 == nil || again.JSON200.Artifact.Id != a.JSON200.Artifact.Id {
		t.Fatalf("the stored diff is returned without a connection: %d %s", again.StatusCode(), again.Body)
	}
}

func TestOnlyACommitTheThreadReferencesCanBeOpened(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newCommitWorld(t)
	for name, c := range map[string]struct{ link, code string }{
		"another commit":         {"https://github.com/acme/web-app/commit/bbbbbbb", "commit_not_in_thread"},
		"the same sha elsewhere": {"https://github.com/acme/other/commit/" + commitShort, "commit_not_in_thread"},
		"a sha too short":        {"https://github.com/acme/web-app/commit/4e1c9d", "invalid_commit_link"},
		"a pull request":         {"https://github.com/acme/web-app/pull/812", "invalid_commit_link"},
		"words":                  {"the retry fix", "invalid_commit_link"},
		"a bare sha":             {commitShort, "invalid_commit_link"}, // the thread has no repo to give it
	} {
		r := w.openCommit(t, w.bob, w.thread, c.link)
		wantArtifactProblem(t, name, r.StatusCode(), http.StatusUnprocessableEntity, r.ApplicationproblemJSONDefault, c.code)
	}
	if w.github.commitReads.Load() != 0 || w.count(t, `SELECT count(*) FROM artifacts`) != 0 {
		t.Fatal("a refused link fetched or kept something")
	}
	// A commit GitHub shows nothing of to the App: the thread names it, GitHub doesn't know it.
	thread := post(t, w.anna, "dev", "And https://github.com/acme/web-app/commit/bbbbbbb").Id
	r := w.openCommit(t, w.bob, thread, "https://github.com/acme/web-app/commit/bbbbbbb")
	wantArtifactProblem(t, "unknown on GitHub", r.StatusCode(), http.StatusNotFound, r.ApplicationproblemJSONDefault, "github_item_not_found")

	// The index follows the message: a message that no longer names the commit stops referencing it.
	if e := editMessage(w.anna, w.thread, "1", client.EditMessageRequest{Body: ptr("Fixed, never mind where")}); e.JSON200 == nil {
		t.Fatalf("edit: %s", e.Body)
	}
	r = w.openCommit(t, w.bob, w.thread, commitURL)
	wantArtifactProblem(t, "an edited message", r.StatusCode(), http.StatusUnprocessableEntity, r.ApplicationproblemJSONDefault, "commit_not_in_thread")
	if d, _ := w.anna.DeleteMessageWithResponse(ctx, thread, &client.DeleteMessageParams{IdempotencyKey: key()}); d.StatusCode() >= 300 {
		t.Fatalf("delete: %d %s", d.StatusCode(), d.Body)
	}
	r = w.openCommit(t, w.bob, thread, "https://github.com/acme/web-app/commit/bbbbbbb")
	wantArtifactProblem(t, "a deleted message", r.StatusCode(), http.StatusUnprocessableEntity, r.ApplicationproblemJSONDefault, "commit_not_in_thread")
}

func TestABareShaTakesTheRepoOfTheThread(t *testing.T) {
	t.Parallel()
	w := newCommitWorld(t)
	addOrgRepos(t, w.anna, repoWebApp)
	if r, _ := w.anna.CreateChannelWithResponse(context.Background(), &client.CreateChannelParams{IdempotencyKey: key()}, client.CreateChannelRequest{Name: "web", Repo: ptr(repoWebApp)}); r.JSON201 == nil {
		t.Fatalf("create_channel: %s", r.Body)
	}
	thread := post(t, w.anna, "web", "Look at "+commitURL).Id
	r := w.openCommit(t, w.bob, thread, commitShort)
	if r.JSON200 == nil || r.JSON200.Artifact.Name != "Retry with capped backoff" {
		t.Fatalf("a bare sha: %d %s", r.StatusCode(), r.Body)
	}
}

func TestAGitHubThatCantBeAnsweredForACommitIsABadGatewayAndNothingIsKept(t *testing.T) {
	t.Parallel()
	w := newCommitWorld(t)
	w.github.setItem("/repos/acme/web-app/commits/"+commitShort, `{"message":"not a commit"}`)
	r := w.openCommit(t, w.bob, w.thread, commitURL)
	wantArtifactProblem(t, "unreadable answer", r.StatusCode(), http.StatusBadGateway, r.ApplicationproblemJSONDefault, "github_unavailable")
	// GitHub answers for another commit than the one asked for.
	w.github.setItem("/repos/acme/web-app/commits/"+commitShort, strings.Replace(commitAnswer(t, "x", []string{commitParent}, nil), commitFull, "ffffffffffffffffffffffffffffffffffffffff", 1))
	r = w.openCommit(t, w.bob, w.thread, commitURL)
	wantArtifactProblem(t, "another commit", r.StatusCode(), http.StatusBadGateway, r.ApplicationproblemJSONDefault, "github_unavailable")
	if w.count(t, `SELECT count(*) FROM artifacts`) != 0 {
		t.Fatal("something was kept")
	}
}

func TestACommitInAThreadYouCantSeeIsAsUnknownAsAnyOther(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newCommitWorld(t)
	carol, _ := signIn(t, w.base, "carol@acme.test", "Carol", false)
	dm, _ := w.anna.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: key()}, client.CreateDirectConversationRequest{Participants: []string{"bob"}})
	if dm.JSON201 == nil {
		t.Fatalf("create_direct_conversation: %s", dm.Body)
	}
	msg, _ := w.anna.PostDirectMessageWithResponse(ctx, dm.JSON201.Id, &client.PostDirectMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "Between us: " + commitURL})
	if msg.JSON201 == nil {
		t.Fatalf("post_direct_message: %s", msg.Body)
	}
	unknown := w.openCommit(t, carol, "msg_01jd7k6n9fexbr5q2w8y3zt4zz", commitURL)
	hidden := w.openCommit(t, carol, msg.JSON201.Id, commitURL)
	wantArtifactProblem(t, "unknown thread", unknown.StatusCode(), http.StatusNotFound, unknown.ApplicationproblemJSONDefault, "thread_not_found")
	wantArtifactProblem(t, "a conversation of others", hidden.StatusCode(), http.StatusNotFound, hidden.ApplicationproblemJSONDefault, "thread_not_found")
	if w.github.commitReads.Load() != 0 {
		t.Fatal("an unreadable thread fetched from GitHub")
	}
	// Whoever reads the thread may open its diff, whatever their access on GitHub (ADR-0037 decision 3), and Carol can't read the stored diff either.
	if ok := w.openCommit(t, w.bob, msg.JSON201.Id, commitURL); ok.JSON200 == nil {
		t.Fatalf("bob opens it: %d %s", ok.StatusCode(), ok.Body)
	} else if r := artifactContent(t, carol, ok.JSON200.Artifact.Id, ""); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("carol reads the content: %d", r.StatusCode())
	}
}
