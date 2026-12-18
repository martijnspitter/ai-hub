package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// A diff is an artifact of kind `diff` (ADR-0036, #443): the same operations as a design, content the hub parses and checks.

// diffDocument is the spec's own example of a diff's content (DiffContentV1), the one clients are told to expect.
func diffDocument(t *testing.T) client.DiffContentV1 {
	t.Helper()
	doc, err := apispec.Document()
	if err != nil {
		t.Fatal(err)
	}
	value := doc["components"].(map[string]any)["examples"].(map[string]any)["DiffContentV1"].(map[string]any)["value"]
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var d client.DiffContentV1
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatal(err)
	}
	return d
}

func diffString(t *testing.T, d client.DiffContentV1) string {
	t.Helper()
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func postDiff(t *testing.T, c *client.ClientWithResponses, thread, content string, mod ...func(*client.PostArtifactRequest)) *client.PostArtifactResponse {
	t.Helper()
	return postArtifact(t, c, thread, "Retry with capped backoff", content, append([]func(*client.PostArtifactRequest){func(r *client.PostArtifactRequest) { r.Kind = client.ArtifactKindDiff }}, mod...)...)
}

func TestAnAgentPostsADiffAndTheThreadReadsItBackAsJSON(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	want := diffDocument(t)
	sent := diffString(t, want)

	r := postDiff(t, w.annasAgent, w.woke.ThreadId, sent, func(r *client.PostArtifactRequest) { r.Rationale = ptr("The worktree of agent/export-retry.") })
	if r.JSON201 == nil {
		t.Fatalf("post_artifact: %d %s", r.StatusCode(), r.Body)
	}
	a := *r.JSON201
	if a.Kind != client.ArtifactKindDiff || a.MediaType != "application/vnd.ai-hub.diff+json" || a.ThreadId != w.woke.ThreadId || a.Withdrawn || a.Size <= 0 {
		t.Fatalf("artifact: %+v", a)
	}

	for name, c := range map[string]*client.ClientWithResponses{"carol": w.carol, "bob": w.bob} {
		content := artifactContent(t, c, a.Id, "")
		if content.StatusCode() != http.StatusOK || content.ApplicationvndAiHubDiffJSON200 == nil {
			t.Fatalf("%s content: %d %s", name, content.StatusCode(), content.Body)
		}
		if int64(len(content.Body)) != int64(a.Size) {
			t.Fatalf("the bytes served are the bytes stored: %d, size %d", len(content.Body), a.Size)
		}
		got, _ := json.Marshal(content.ApplicationvndAiHubDiffJSON200)
		if string(got) != sent {
			t.Fatalf("%s: the diff differs from what was posted:\n%s\n%s", name, got, sent)
		}
	}
	// The blob is in the data directory under its hash, and get_artifact (metadata) carries no hunks.
	if !fileExists(blobPath(w.dataDir, string(artifactContent(t, w.carol, a.Id, "").Body))) {
		t.Fatal("the diff is not in the data directory")
	}
	if d, _ := w.carol.GetArtifactWithResponse(context.Background(), a.Id); d.JSON200 == nil || strings.Contains(string(d.Body), "withRetry") {
		t.Fatalf("get_artifact carries the content: %s", d.Body)
	}
}

// One test pins the headers of a diff's content (ADR-0036: data, not HTML: no sandbox for scripts, nosniff stays).
func TestTheContentEndpointServesADiffAsJSONWithExactlyTheseHeaders(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	a := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "Retry", diffString(t, diffDocument(t)), func(r *client.PostArtifactRequest) { r.Kind = client.ArtifactKindDiff })

	r := artifactContent(t, w.carol, a.Id, "")
	h := r.HTTPResponse.Header
	want := map[string]string{
		"Content-Type":                 "application/vnd.ai-hub.diff+json",
		"Content-Security-Policy":      "default-src 'none'; sandbox",
		"Content-Disposition":          `inline; filename="` + a.Id + `.json"`,
		"X-Content-Type-Options":       "nosniff",
		"Referrer-Policy":              "no-referrer",
		"Cross-Origin-Resource-Policy": "same-origin",
		"Cache-Control":                "private, no-cache",
		"ETag":                         `"` + a.Sha256 + `"`,
	}
	for name, v := range want {
		if got := h.Values(name); len(got) != 1 || got[0] != v {
			t.Errorf("%s = %q, want exactly %q", name, got, v)
		}
	}
	if got := h.Values("Access-Control-Allow-Origin"); len(got) != 0 {
		t.Errorf("Access-Control-Allow-Origin = %q, want none", got)
	}
	if r := artifactContent(t, w.carol, a.Id, want["ETag"]); r.StatusCode() != http.StatusNotModified || len(r.Body) != 0 {
		t.Fatalf("If-None-Match: %d %q", r.StatusCode(), r.Body)
	}
	// A design is as it was: HTML in a sandbox.
	d := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "B", designHTML)
	if got := artifactContent(t, w.carol, d.Id, "").HTTPResponse.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("a design's Content-Type: %q", got)
	}
}

func TestADiffThatIsNotValidIsRefusedWithTheFieldAndAHintAndNothingIsStored(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	pool := openPool(t, w.databaseURL)
	count := func() (n int) {
		t.Helper()
		if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM events WHERE type = 'artifact.posted'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := count()

	for name, tc := range map[string]struct {
		content, code, field string
	}{
		"not JSON":       {"<html>", "invalid_diff", "/"},
		"an unknown key": {strings.Replace(diffString(t, diffDocument(t)), `"version":1`, `"version":1,"id":"dif_1"`, 1), "invalid_diff", "/"},
		"stats off":      {strings.Replace(diffString(t, diffDocument(t)), `"additions":458`, `"additions":459`, 1), "invalid_diff", "/stats/additions"},
		"a design":       {designHTML, "invalid_diff", "/"},
	} {
		t.Run(name, func(t *testing.T) {
			r := postDiff(t, w.annasAgent, w.woke.ThreadId, tc.content)
			wantArtifactProblem(t, name, r.StatusCode(), http.StatusUnprocessableEntity, r.ApplicationproblemJSONDefault, tc.code)
			if errs := r.ApplicationproblemJSONDefault.Errors; errs == nil || len(*errs) == 0 || (*errs)[0].Field != tc.field {
				t.Fatalf("the problem names the field %s: %s", tc.field, r.Body)
			}
			if fileExists(blobPath(w.dataDir, tc.content)) {
				t.Fatal("a refused diff was written to the data directory")
			}
		})
	}

	// Over a limit: refused with its own code and a hint, nothing truncated.
	d := diffDocument(t)
	d.Files = nil
	for i := 0; i < 501; i++ {
		d.Files = append(d.Files, client.DiffFile{
			Path: "f" + strings.Repeat("x", i%7) + string(rune('a'+i%26)) + string(rune('a'+i/26%26)) + string(rune('a'+i/676)) + ".bin", Status: client.DiffFileStatusM,
			Collapsed: &client.DiffCollapsed{Reason: client.DiffCollapsedReasonBinary}, Hunks: []client.DiffHunk{},
		})
	}
	d.Stats = client.DiffStats{Files: 501, Collapsed: 501}
	r := postDiff(t, w.annasAgent, w.woke.ThreadId, diffString(t, d))
	wantArtifactProblem(t, "501 files", r.StatusCode(), http.StatusUnprocessableEntity, r.ApplicationproblemJSONDefault, "diff_too_large")
	if !strings.Contains(*r.ApplicationproblemJSONDefault.Hint, "--exclude") {
		t.Fatalf("the hint names what to do: %s", r.Body)
	}
	big := postDiff(t, w.annasAgent, w.woke.ThreadId, strings.Repeat(" ", 2<<20+1))
	wantArtifactProblem(t, "over 2 MiB", big.StatusCode(), http.StatusUnprocessableEntity, big.ApplicationproblemJSONDefault, "diff_too_large")

	if after := count(); after != before {
		t.Fatalf("refused diffs left %d artifact.posted events", after-before)
	}
}

func TestTheSecretGuardReadsEveryLineOfADiffAndNamesTheFileAndLineButNeverTheValue(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	pool := openPool(t, w.databaseURL)
	token := "ghp_" + strings.Repeat("aB3dE5gH7j", 3) + "aB3dE5"
	events := func() (n int) {
		t.Helper()
		if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM events WHERE type = 'artifact.posted'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// The row the token goes into, in the spec's example: 0 is the first context row, 4 the removed row, 5 and 6 the added ones.
	for name, tc := range map[string]struct {
		row    int
		detail string
	}{
		"a context row": {0, "src/jobs/export-job.ts, line 14 (new side)"},
		"a removed row": {4, "src/jobs/export-job.ts, line 17 (old side)"},
		"an added row":  {6, "src/jobs/export-job.ts, line 19 (new side)"},
	} {
		t.Run(name, func(t *testing.T) {
			d := diffDocument(t)
			d.Files[0].Hunks[0].Lines[tc.row].S = "const key = '" + token + "';"
			content := diffString(t, d)
			before := events()
			r := postDiff(t, w.annasAgent, w.woke.ThreadId, content)
			p := r.ApplicationproblemJSONDefault
			if r.StatusCode() != http.StatusUnprocessableEntity || p == nil || p.Code != "secret_detected" || p.Errors == nil || len(*p.Errors) == 0 ||
				!strings.Contains((*p.Errors)[0].Detail, tc.detail) || strings.Contains(string(r.Body), token) || p.Hint == nil {
				t.Fatalf("%d %s", r.StatusCode(), r.Body)
			}
			if events() != before || fileExists(blobPath(w.dataDir, content)) {
				t.Fatal("a refused diff left an event or a file behind")
			}
		})
	}

	t.Run("a path, the title and the name", func(t *testing.T) {
		d := diffDocument(t)
		d.Files[1].Path = "keys/" + token + ".txt"
		if r := postDiff(t, w.annasAgent, w.woke.ThreadId, diffString(t, d)); r.StatusCode() != http.StatusUnprocessableEntity || r.ApplicationproblemJSONDefault.Code != "secret_detected" ||
			strings.Contains(string(r.Body), token) {
			t.Fatalf("a path: %d %s", r.StatusCode(), r.Body)
		}
		d = diffDocument(t)
		d.Title = ptr("rotate " + token)
		if r := postDiff(t, w.annasAgent, w.woke.ThreadId, diffString(t, d)); r.StatusCode() != http.StatusUnprocessableEntity || r.ApplicationproblemJSONDefault.Code != "secret_detected" {
			t.Fatalf("the title: %d %s", r.StatusCode(), r.Body)
		}
		r := postArtifact(t, w.annasAgent, w.woke.ThreadId, token, diffString(t, diffDocument(t)), func(b *client.PostArtifactRequest) { b.Kind = client.ArtifactKindDiff })
		if r.StatusCode() != http.StatusUnprocessableEntity || r.ApplicationproblemJSONDefault.Code != "secret_detected" {
			t.Fatalf("the name: %d %s", r.StatusCode(), r.Body)
		}
	})

	t.Run("a collapsed file's content is not in the diff, so it is not read", func(t *testing.T) {
		if r := postDiff(t, w.annasAgent, w.woke.ThreadId, diffString(t, diffDocument(t))); r.JSON201 == nil {
			t.Fatalf("the example posts: %d %s", r.StatusCode(), r.Body)
		}
	})
}

func TestADiffHasVersionsAndWithdrawsLikeADesign(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	v1 := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "v1", diffString(t, diffDocument(t)), func(r *client.PostArtifactRequest) { r.Kind = client.ArtifactKindDiff })
	d2 := diffDocument(t)
	d2.Title = ptr("Retry with capped backoff, v2")
	v2 := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "v2", diffString(t, d2), func(r *client.PostArtifactRequest) { r.Kind = client.ArtifactKindDiff; r.Supersedes = &v1.Id })
	if v2.Supersedes == nil || *v2.Supersedes != v1.Id {
		t.Fatalf("v2: %+v", v2)
	}
	if d, _ := w.carol.GetArtifactWithResponse(ctx, v1.Id); d.JSON200 == nil || len(d.JSON200.Versions) != 2 || d.JSON200.Versions[1].Id != v2.Id {
		t.Fatalf("the chain: %s", d.Body)
	}
	// A diff can't be the new version of a design.
	design := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "B", designHTML)
	r := postDiff(t, w.annasAgent, w.woke.ThreadId, diffString(t, diffDocument(t)), func(b *client.PostArtifactRequest) { b.Supersedes = &design.Id })
	wantArtifactProblem(t, "a diff superseding a design", r.StatusCode(), 422, r.ApplicationproblemJSONDefault, "invalid_supersedes")

	if r := withdrawArtifact(t, w.annasAgent, v2.Id); r.JSON200 == nil || !r.JSON200.Withdrawn {
		t.Fatalf("withdraw: %d %s", r.StatusCode(), r.Body)
	}
	c := artifactContent(t, w.carol, v2.Id, "")
	wantArtifactProblem(t, "the content of a withdrawn diff", c.StatusCode(), http.StatusGone, c.ApplicationproblemJSONDefault, "artifact_withdrawn")
}

func TestADiffCardNamesOnlyADiffOfItsOwnThread(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	asDiff := func(r *client.PostArtifactRequest) { r.Kind = client.ArtifactKindDiff }
	diff := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "Retry", diffString(t, diffDocument(t)), asDiff)
	foreign := mustPostArtifact(t, w.annasAgent, w.elsewhere.ThreadId, "Elsewhere", diffString(t, diffDocument(t)), asDiff)
	design := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "B", designHTML)

	cardFor := func(id string) []client.CardInput {
		return []client.CardInput{cardInput(t, "diff", 1, `{"artifact_id":"`+id+`","title":"Retry with capped backoff","source":{"kind":"worktree","repo":"acme/web-app"},`+
			`"base":{"ref":"main","sha":"4e1c9d2"},"head":{"ref":"agent/export-retry","dirty":true},"stats":{"files":6,"additions":458,"deletions":401,"collapsed":3},`+
			`"files":[{"path":"src/jobs/export-job.ts","status":"M","additions":3,"deletions":1}]}`)}
	}
	reply := func(thread string, cards []client.CardInput) *client.ReplyToThreadResponse {
		t.Helper()
		r, err := w.annasAgent.ReplyToThreadWithResponse(ctx, thread, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "The diff:", Cards: &cards})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	ok := reply(w.woke.ThreadId, cardFor(diff.Id))
	if ok.JSON201 == nil || ok.JSON201.Cards == nil || len(*ok.JSON201.Cards) != 1 {
		t.Fatalf("a diff card: %d %s", ok.StatusCode(), ok.Body)
	}
	card := (*ok.JSON201.Cards)[0]
	wantText := "Diff: Retry with capped backoff (" + diff.Id + ")\n  worktree acme/web-app: main@4e1c9d2 .. agent/export-retry (uncommitted changes)\n" +
		"  6 files, +458 -401, 3 collapsed\n  M src/jobs/export-job.ts +3 -1\n  … and 5 more files"
	if card.Type != "diff" || card.Version != 1 || card.Text != wantText {
		t.Fatalf("the card: %+v\nwant text:\n%s", card, wantText)
	}
	// Carol reads the same card.
	if m, _ := w.carol.GetMessageWithResponse(ctx, ok.JSON201.Id); m.JSON200 == nil || m.JSON200.Cards == nil || (*m.JSON200.Cards)[0].Text != wantText {
		t.Fatalf("carol reads the card: %s", m.Body)
	}

	for name, tc := range map[string]struct {
		thread string
		cards  []client.CardInput
		code   string
	}{
		"another thread's diff":  {w.woke.ThreadId, cardFor(foreign.Id), "card_artifact_not_in_thread"},
		"a diff that isn't":      {w.woke.ThreadId, cardFor("art_01jd7k6n9fexbr5q2w8y3zt4zz"), "card_artifact_not_in_thread"},
		"a design as a diff":     {w.woke.ThreadId, cardFor(design.Id), "card_artifact_wrong_kind"},
		"a diff in another room": {w.elsewhere.ThreadId, cardFor(diff.Id), "card_artifact_not_in_thread"},
	} {
		t.Run(name, func(t *testing.T) {
			r := reply(tc.thread, tc.cards)
			wantArtifactProblem(t, name, r.StatusCode(), 422, r.ApplicationproblemJSONDefault, tc.code)
		})
	}
	// And a design card can't name a diff.
	wrong, err := w.annasAgent.ReplyToThreadWithResponse(ctx, w.woke.ThreadId, &client.ReplyToThreadParams{IdempotencyKey: key()},
		client.ReplyToThreadRequest{Body: "Designs:", Cards: ptr(designCard(t, diff))})
	if err != nil {
		t.Fatal(err)
	}
	wantArtifactProblem(t, "a diff as a design", wrong.StatusCode(), 422, wrong.ApplicationproblemJSONDefault, "card_artifact_wrong_kind")

	// A withdrawn diff can't be named any more.
	if r := withdrawArtifact(t, w.annasAgent, diff.Id); r.JSON200 == nil {
		t.Fatalf("withdraw: %s", r.Body)
	}
	r := reply(w.woke.ThreadId, cardFor(diff.Id))
	wantArtifactProblem(t, "a withdrawn diff", r.StatusCode(), 422, r.ApplicationproblemJSONDefault, "card_artifact_withdrawn")
}
