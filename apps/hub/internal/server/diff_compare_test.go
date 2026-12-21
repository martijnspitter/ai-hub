package server_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// What changed in a diff since an earlier version (#849): the hub asks the source (GitHub's compare of the two heads, for a pull request) once per
// pair of versions and keeps the answer as a diff in no chain. The GitHub of these tests is a fake (no network).

// comparePath is the API path of GitHub's compare of two commits of acme/web-app.
func comparePath(from, to string) string { return "/repos/acme/web-app/compare/" + from + "..." + to }

// setCompare makes the fake GitHub answer a compare of two commits: how the head is placed against the base, and the files that changed.
func (w *connectionsWorld) setCompare(t *testing.T, from, to, status string, files ...map[string]any) {
	t.Helper()
	w.github.setItem(comparePath(from, to), jsonOf(t, map[string]any{"status": status, "ahead_by": len(files), "total_commits": 1, "files": files}))
}

func (w *connectionsWorld) compare(t *testing.T, c *client.ClientWithResponses, to, from string) *client.GetDiffComparisonResponse {
	t.Helper()
	r, err := c.GetDiffComparisonWithResponse(context.Background(), to, &client.GetDiffComparisonParams{IdempotencyKey: key()}, client.GetDiffComparisonRequest{From: from})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// pushedWorld is a diffWorld whose pull request got a push: the thread holds v1 (the old head) and v2 (the new one, added by the push).
type pushedWorld struct {
	*diffWorld
	v1, v2 client.Artifact
}

func newPushedWorld(t *testing.T) *pushedWorld {
	t.Helper()
	w := &pushedWorld{diffWorld: newDiffWorld(t)}
	w.v1 = w.openDiff(t, w.bob, w.thread, "acme/web-app#812").JSON200.Artifact
	// The push: the head moves, and the pull request now also has token.go.
	w.setPullRequest(t, "Fix the login", prHeadNew,
		ghFile("src/login.go", "modified", 2, 1, ptr(patchModified)),
		ghFile("src/session.go", "added", 2, 0, ptr(patchAdded)),
		ghFile("src/token.go", "added", 2, 0, ptr(patchAdded)),
	)
	if status, out := w.deliver(t, "pull_request", "d-push", pushDelivery(prHeadNew), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatalf("push delivery: %d %s", status, out)
	}
	eventually(t, "the push adds v2", func() bool { return len(w.versions(t, w.bob, w.v1.Id)) == 2 })
	w.v2 = w.versions(t, w.bob, w.v1.Id)[1]
	return w
}

func TestAfterAPushTheComparisonHoldsOnlyWhatThePushChanged(t *testing.T) {
	t.Parallel()
	w := newPushedWorld(t)
	// GitHub's compare of the two heads: the push added token.go and touched login.go again.
	w.setCompare(t, prHeadOld, prHeadNew, "ahead",
		ghFile("src/token.go", "added", 2, 0, ptr(patchAdded)),
		ghFile("src/login.go", "modified", 1, 0, ptr("@@ -4,3 +4,4 @@ func main\n line four\n+line 4b\n line five\n line six")),
	)
	messages := len(readThread(t, w.bob, w.thread, client.GetThreadParams{}).Messages)

	r := w.compare(t, w.bob, w.v2.Id, w.v1.Id)
	if r.JSON200 == nil {
		t.Fatalf("get_diff_comparison: %d %s", r.StatusCode(), r.Body)
	}
	a := r.JSON200.Artifact
	if a.Kind != client.ArtifactKindDiff || a.ThreadId != w.thread || a.Author.Type != "system" || a.Author.Handle != "hub" || a.Supersedes != nil ||
		a.Name != "Changes since v1 (acme/web-app#812)" || a.Compare == nil || a.Compare.From != w.v1.Id || a.Compare.To != w.v2.Id ||
		a.Revision == nil || *a.Revision != prHeadNew || len(r.JSON200.Versions) != 1 || r.JSON200.Versions[0].Id != a.Id {
		t.Fatalf("the comparison: %+v (%d versions)", a, len(r.JSON200.Versions))
	}
	// It is a diff like any other, of the push alone: the two heads, and no file the push didn't touch.
	d := diffContentOf(t, w.bob, a.Id)
	if d.Source.Kind != client.DiffSourceKindCompare || ptrValue(d.Source.Repo) != "acme/web-app" || d.Source.Pr != nil ||
		d.Base.Sha == nil || *d.Base.Sha != prHeadOld || d.Head.Sha == nil || *d.Head.Sha != prHeadNew || ptrValue(d.Head.Ref) != "eng-1234-login" ||
		d.Stats.Files != 2 || d.Stats.Additions != 3 || d.Stats.Deletions != 0 || d.Title == nil || !strings.HasSuffix(*d.Title, "changes since 1111111") {
		t.Fatalf("content: %+v", d)
	}
	token := fileOf(t, d, "src/token.go")
	login := fileOf(t, d, "src/login.go")
	if token.Status != "A" || len(token.Hunks) != 1 || len(login.Hunks) != 1 || login.Hunks[0].NewStart != 4 || len(login.Hunks[0].Lines) != 4 {
		t.Fatalf("files: %+v %+v", token, login)
	}
	for _, f := range d.Files {
		if f.Path == "src/session.go" {
			t.Fatal("the comparison lists a file the push did not change")
		}
	}

	// It is in no chain: the versions are still v1 and v2, and the comparison's own chain is itself.
	if chain := w.versions(t, w.bob, w.v1.Id); len(chain) != 2 || chain[0].Id != w.v1.Id || chain[1].Id != w.v2.Id {
		t.Fatalf("the versions changed: %+v", chain)
	}
	if chain := w.versions(t, w.bob, a.Id); len(chain) != 1 {
		t.Fatalf("the comparison's chain: %+v", chain)
	}
	// Opening the pull request's diff still returns v2, never the comparison; and the next push supersedes v2.
	if again := w.openDiff(t, w.bob, w.thread, "acme/web-app#812").JSON200; again.Artifact.Id != w.v2.Id || len(again.Versions) != 2 {
		t.Fatalf("opening the pull request's diff: %+v", again)
	}

	// Asked again, by anyone who reads the thread, in the same words or the other way round of nothing: the stored one, no fetch, no message.
	reads := w.github.compareReads.Load()
	if reads != 1 {
		t.Fatalf("the first ask read %d pages of the compare", reads)
	}
	for _, c := range []*client.ClientWithResponses{w.bob, w.anna, w.annasAgent} {
		again := w.compare(t, c, w.v2.Id, w.v1.Id)
		if again.JSON200 == nil || again.JSON200.Artifact.Id != a.Id {
			t.Fatalf("asked again: %d %s", again.StatusCode(), again.Body)
		}
	}
	if w.github.compareReads.Load() != reads {
		t.Fatalf("a pair asked twice was fetched twice: %d reads", w.github.compareReads.Load())
	}
	if n := w.count(t, `SELECT count(*) FROM events WHERE type = 'artifact.posted'`); n != 3 {
		t.Fatalf("artifact.posted events: %d (v1, v2 and the comparison)", n)
	}
	if got := len(readThread(t, w.bob, w.thread, client.GetThreadParams{}).Messages); got != messages {
		t.Fatalf("messages: %d, want %d", got, messages)
	}
	// What the hub recorded: which two versions, not the content.
	var from, to string
	if err := w.pool.QueryRow(context.Background(), `SELECT payload->>'compare_from', payload->>'compare_to' FROM events WHERE type = 'artifact.posted' AND payload->>'artifact_id' = $1`, a.Id).Scan(&from, &to); err != nil || from != w.v1.Id || to != w.v2.Id {
		t.Fatalf("event: %q %q: %v", from, to, err)
	}
	// A comparison can't be compared again, and it can't be the base of a version.
	if r := w.compare(t, w.bob, a.Id, w.v1.Id); r.StatusCode() != http.StatusUnprocessableEntity {
		t.Fatalf("a comparison as a version: %d %s", r.StatusCode(), r.Body)
	}
}

func TestComparingNeedsTwoDifferentVersionsOfOneDiffTheEarlierFirst(t *testing.T) {
	t.Parallel()
	w := newPushedWorld(t)
	other := post(t, w.bob, "dev", "Another thread, with its own diff").Id
	doc := diffDocument(t)
	elsewhere := postDiff(t, w.annasAgent, other, diffString(t, doc))
	design := postArtifact(t, w.annasAgent, w.thread, "B", "<p>b</p>")
	unrelated := postDiff(t, w.annasAgent, w.thread, diffString(t, doc))
	for name, c := range map[string]struct{ to, from string }{
		"the same version":          {w.v2.Id, w.v2.Id},
		"the later one first":       {w.v1.Id, w.v2.Id},
		"a version of another diff": {w.v2.Id, unrelated.JSON201.Id},
		"a diff of another thread":  {w.v2.Id, elsewhere.JSON201.Id},
		"a design":                  {w.v2.Id, design.JSON201.Id},
		"a design as the later one": {design.JSON201.Id, w.v1.Id},
	} {
		r := w.compare(t, w.bob, c.to, c.from)
		wantArtifactProblem(t, name, r.StatusCode(), http.StatusUnprocessableEntity, r.ApplicationproblemJSONDefault, "invalid_comparison")
	}
	// An artifact that doesn't exist, on either side.
	for name, c := range map[string]struct{ to, from string }{
		"unknown later":   {"art_01jd7k6n9fexbr5q2w8y3zt4zz", w.v1.Id},
		"unknown earlier": {w.v2.Id, "art_01jd7k6n9fexbr5q2w8y3zt4zz"},
	} {
		r := w.compare(t, w.bob, c.to, c.from)
		wantArtifactProblem(t, name, r.StatusCode(), http.StatusNotFound, r.ApplicationproblemJSONDefault, "artifact_not_found")
	}
	if w.github.compareReads.Load() != 0 {
		t.Fatal("a refused comparison asked GitHub")
	}
}

func TestAWorktreeVersionHasNoCommitSoThereIsNoComparisonAndNothingIsAsked(t *testing.T) {
	t.Parallel()
	w := newDiffWorld(t)
	doc := diffDocument(t) // a worktree: its head is the working tree
	v1 := postDiff(t, w.annasAgent, w.thread, diffString(t, doc))
	v2 := postDiff(t, w.annasAgent, w.thread, diffString(t, doc), func(r *client.PostArtifactRequest) { r.Supersedes = &v1.JSON201.Id; r.Name = "Retry, again" })
	if v1.JSON201 == nil || v2.JSON201 == nil {
		t.Fatalf("post_artifact: %d %s / %d %s", v1.StatusCode(), v1.Body, v2.StatusCode(), v2.Body)
	}
	r := w.compare(t, w.bob, v2.JSON201.Id, v1.JSON201.Id)
	wantArtifactProblem(t, "a worktree", r.StatusCode(), http.StatusConflict, r.ApplicationproblemJSONDefault, "comparison_needs_commits")
	if !strings.Contains(*r.ApplicationproblemJSONDefault.Hint, "Commit") || w.github.compareReads.Load() != 0 {
		t.Fatalf("hint %q, %d reads of a compare", *r.ApplicationproblemJSONDefault.Hint, w.github.compareReads.Load())
	}
	// A revision tells a client which versions have a commit: neither of these has.
	if v1.JSON201.Revision != nil || v2.JSON201.Revision != nil {
		t.Fatalf("a worktree has no revision: %v %v", v1.JSON201.Revision, v2.JSON201.Revision)
	}
}

func TestVersionsFromALocalRangeCantBeComparedByTheHubAndTheHintGivesTheCommand(t *testing.T) {
	t.Parallel()
	w := newDiffWorld(t)
	at := func(sha string) client.DiffContentV1 {
		d := diffDocument(t)
		d.Source = client.DiffSource{Kind: client.DiffSourceKindRange, Repo: ptr("acme/web-app")}
		d.Head = client.DiffRevision{Ref: ptr("agent/export-retry"), Sha: ptr(sha)}
		return d
	}
	v1 := postDiff(t, w.annasAgent, w.thread, diffString(t, at(prHeadOld)))
	v2 := postDiff(t, w.annasAgent, w.thread, diffString(t, at(prHeadNew)), func(r *client.PostArtifactRequest) { r.Supersedes = &v1.JSON201.Id })
	if v1.JSON201 == nil || v2.JSON201 == nil || v1.JSON201.Revision == nil || *v1.JSON201.Revision != prHeadOld {
		t.Fatalf("post_artifact: %d %s / %d %s", v1.StatusCode(), v1.Body, v2.StatusCode(), v2.Body)
	}
	r := w.compare(t, w.bob, v2.JSON201.Id, v1.JSON201.Id)
	wantArtifactProblem(t, "a local range", r.StatusCode(), http.StatusConflict, r.ApplicationproblemJSONDefault, "comparison_not_available")
	if want := "hub diff post --range 1111111..2222222"; !strings.Contains(*r.ApplicationproblemJSONDefault.Hint, want) {
		t.Fatalf("hint %q lacks %q", *r.ApplicationproblemJSONDefault.Hint, want)
	}
	if w.github.compareReads.Load() != 0 {
		t.Fatal("GitHub was asked for something it isn't the source of")
	}
}

func TestWithoutAConnectionAPullRequestsVersionsCantBeComparedAndTheHubSaysSo(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	createChannel(t, w.anna, "dev")
	thread := post(t, w.anna, "dev", "Reviewing acme/web-app#812").Id
	at := func(sha string) string {
		d := diffDocument(t)
		d.Source = client.DiffSource{Kind: client.DiffSourceKindPr, Repo: ptr("acme/web-app"), Pr: ptr(812)}
		d.Head = client.DiffRevision{Ref: ptr("eng-1234-login"), Sha: ptr(sha)}
		return diffString(t, d)
	}
	v1 := postDiff(t, w.annasAgent, thread, at(prHeadOld))
	v2 := postDiff(t, w.annasAgent, thread, at(prHeadNew), func(r *client.PostArtifactRequest) { r.Supersedes = &v1.JSON201.Id })
	r := w.compare(t, w.bob, v2.JSON201.Id, v1.JSON201.Id)
	wantArtifactProblem(t, "no connection", r.StatusCode(), http.StatusConflict, r.ApplicationproblemJSONDefault, "github_not_connected")
	if w.github.tokens.Load() != 0 {
		t.Fatal("an inert hub asked GitHub for a token")
	}
}

func TestRewrittenHistoryIsATypedErrorNeverABrokenDiff(t *testing.T) {
	t.Parallel()
	for name, set := range map[string]func(*testing.T, *pushedWorld){
		"a force-push dropped the earlier head (GitHub has no such commit)": func(t *testing.T, w *pushedWorld) {}, // the fake answers 404
		"the heads diverged": func(t *testing.T, w *pushedWorld) {
			w.setCompare(t, prHeadOld, prHeadNew, "diverged", ghFile("src/login.go", "modified", 2, 1, ptr(patchModified)))
		},
		"the later head is behind the earlier": func(t *testing.T, w *pushedWorld) {
			w.setCompare(t, prHeadOld, prHeadNew, "behind")
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newPushedWorld(t)
			set(t, w)
			r := w.compare(t, w.bob, w.v2.Id, w.v1.Id)
			wantArtifactProblem(t, name, r.StatusCode(), http.StatusConflict, r.ApplicationproblemJSONDefault, "comparison_history_rewritten")
			if n := w.count(t, `SELECT count(*) FROM artifacts WHERE compare_from IS NOT NULL`); n != 0 {
				t.Fatalf("a refused comparison was kept: %d", n)
			}
		})
	}
}

func TestAGitHubThatCantBeAskedForACompareIsABadGatewayAndNothingIsKept(t *testing.T) {
	t.Parallel()
	w := newPushedWorld(t)
	w.github.setItem(comparePath(prHeadOld, prHeadNew), `["not an object"]`)
	r := w.compare(t, w.bob, w.v2.Id, w.v1.Id)
	wantArtifactProblem(t, "unreadable answer", r.StatusCode(), http.StatusBadGateway, r.ApplicationproblemJSONDefault, "github_unavailable")
	if n := w.count(t, `SELECT count(*) FROM artifacts WHERE compare_from IS NOT NULL`); n != 0 {
		t.Fatalf("something was kept: %d", n)
	}
	// And once GitHub answers, the same ask works.
	w.setCompare(t, prHeadOld, prHeadNew, "ahead", ghFile("src/token.go", "added", 2, 0, ptr(patchAdded)))
	if r := w.compare(t, w.bob, w.v2.Id, w.v1.Id); r.JSON200 == nil {
		t.Fatalf("the retry: %d %s", r.StatusCode(), r.Body)
	}
}

func TestOnlyAPullRequestTheThreadReferencesCanBeComparedAndAThreadYouCantSeeIsUnknown(t *testing.T) {
	t.Parallel()
	w := newPushedWorld(t)
	w.setCompare(t, prHeadOld, prHeadNew, "ahead", ghFile("src/token.go", "added", 2, 0, ptr(patchAdded)))

	// A diff someone posted that names a pull request the thread doesn't mention: the content is theirs to write, so it is no reason to read it.
	thread := post(t, w.anna, "dev", "A thread that talks of something else").Id
	at := func(sha string) string {
		d := diffDocument(t)
		d.Source = client.DiffSource{Kind: client.DiffSourceKindPr, Repo: ptr("acme/web-app"), Pr: ptr(812)}
		d.Head = client.DiffRevision{Ref: ptr("eng-1234-login"), Sha: ptr(sha)}
		return diffString(t, d)
	}
	v1 := postDiff(t, w.annasAgent, thread, at(prHeadOld))
	v2 := postDiff(t, w.annasAgent, thread, at(prHeadNew), func(r *client.PostArtifactRequest) { r.Supersedes = &v1.JSON201.Id })
	r := w.compare(t, w.bob, v2.JSON201.Id, v1.JSON201.Id)
	wantArtifactProblem(t, "not referenced", r.StatusCode(), http.StatusUnprocessableEntity, r.ApplicationproblemJSONDefault, "pull_request_not_in_thread")
	if w.github.compareReads.Load() != 0 {
		t.Fatal("the App read a pull request the thread doesn't reference")
	}

	// A direct conversation's diffs are the conversation's: Carol gets what she gets for an artifact that doesn't exist.
	carol, _ := signIn(t, w.base, "carol@acme.test", "Carol", false)
	conv, _ := w.annasAgent.CreateDirectConversationWithResponse(context.Background(), &client.CreateDirectConversationParams{IdempotencyKey: key()},
		client.CreateDirectConversationRequest{Participants: []string{"bob"}})
	root, _ := w.annasAgent.PostDirectMessageWithResponse(context.Background(), conv.JSON201.Id, &client.PostDirectMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "Between us"})
	p1 := postDiff(t, w.annasAgent, root.JSON201.Id, at(prHeadOld))
	p2 := postDiff(t, w.annasAgent, root.JSON201.Id, at(prHeadNew), func(r *client.PostArtifactRequest) { r.Supersedes = &p1.JSON201.Id })
	real := w.compare(t, carol, p2.JSON201.Id, p1.JSON201.Id)
	unknown := w.compare(t, carol, "art_01jd7k6n9fexbr5q2w8y3zt4zz", "art_01jd7k6n9fexbr5q2w8y3zt4zy")
	wantArtifactProblem(t, "a thread Carol can't see", real.StatusCode(), http.StatusNotFound, real.ApplicationproblemJSONDefault, "artifact_not_found")
	if real.ApplicationproblemJSONDefault.Code != unknown.ApplicationproblemJSONDefault.Code || real.StatusCode() != unknown.StatusCode() {
		t.Fatalf("Carol can tell a diff of a conversation from one that doesn't exist: %d %s / %d %s", real.StatusCode(), real.Body, unknown.StatusCode(), unknown.Body)
	}
	// Nor can she take a version she can read as the earlier side of one she can't.
	mixed := w.compare(t, carol, p2.JSON201.Id, w.v1.Id)
	wantArtifactProblem(t, "mixed", mixed.StatusCode(), http.StatusNotFound, mixed.ApplicationproblemJSONDefault, "artifact_not_found")
	if n := w.count(t, `SELECT count(*) FROM artifacts WHERE compare_from IS NOT NULL`); n != 0 {
		t.Fatalf("something was kept: %d", n)
	}
}

func TestAFileWithASecretInAComparisonIsWithheldAndTheRestStays(t *testing.T) {
	t.Parallel()
	w := newPushedWorld(t)
	token := "ghp_" + strings.Repeat("aB3dE5gH7j", 3) + "aB3dE5"
	leak := "@@ -0,0 +1,2 @@\n+# local settings\n+token = \"" + token + "\""
	w.setCompare(t, prHeadOld, prHeadNew, "ahead", ghFile("config/creds.txt", "added", 2, 0, ptr(leak)), ghFile("src/token.go", "added", 2, 0, ptr(patchAdded)))
	r := w.compare(t, w.bob, w.v2.Id, w.v1.Id)
	if r.JSON200 == nil {
		t.Fatalf("get_diff_comparison: %d %s", r.StatusCode(), r.Body)
	}
	d := diffContentOf(t, w.bob, r.JSON200.Artifact.Id)
	creds := fileOf(t, d, "config/creds.txt")
	if creds.Collapsed == nil || creds.Collapsed.Reason != client.DiffCollapsedReasonWithheld || len(creds.Hunks) != 0 || len(fileOf(t, d, "src/token.go").Hunks) != 1 {
		t.Fatalf("a withheld file: %+v", creds)
	}
	if strings.Contains(string(artifactContent(t, w.bob, r.JSON200.Artifact.Id, "").Body), "aB3dE5") {
		t.Fatal("the secret is in the stored content")
	}
	var source string
	if err := w.pool.QueryRow(context.Background(), `SELECT payload->>'source' FROM events WHERE type = 'artifact.diff_withheld' AND payload->>'artifact_id' = $1`, r.JSON200.Artifact.Id).Scan(&source); err != nil || source != "pr:acme/web-app#812" {
		t.Fatalf("the admin's event: %q %v", source, err)
	}
}

func TestAnAnchorCanNotPointIntoAComparison(t *testing.T) {
	t.Parallel()
	w := newPushedWorld(t)
	w.setCompare(t, prHeadOld, prHeadNew, "ahead", ghFile("src/token.go", "added", 2, 0, ptr(patchAdded)))
	cmp := w.compare(t, w.bob, w.v2.Id, w.v1.Id).JSON200.Artifact
	side, line := client.DiffAnchorSideNew, 1
	anchor := &client.DiffAnchor{Kind: client.DiffAnchorKindDiff, DiffId: cmp.Id, Path: "src/token.go", Side: &side, Line: &line}
	r, err := w.bob.ReplyToThreadWithResponse(context.Background(), w.thread, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "Why this?", Anchor: anchor})
	if err != nil {
		t.Fatal(err)
	}
	wantArtifactProblem(t, "an anchor on a comparison", r.StatusCode(), http.StatusUnprocessableEntity, r.ApplicationproblemJSONDefault, "anchor_diff_not_found")
}
