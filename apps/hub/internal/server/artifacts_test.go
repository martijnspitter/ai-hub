package server_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Artifacts (ADR-0039, #786): immutable content a thread keeps, its metadata in the log and its bytes in the data directory.

const designHTML = `<!doctype html><html><head><style>body{font:14px system-ui}</style></head><body><h1>Inbox</h1><script>document.title='x'</script></body></html>`

func wantArtifactProblem(t *testing.T, what string, status, wantStatus int, p *client.Problem, wantCode string) {
	t.Helper()
	if status != wantStatus || p == nil || p.Code != wantCode || p.Hint == nil || *p.Hint == "" {
		t.Fatalf("%s: want %d %s with a hint, got %d %+v", what, wantStatus, wantCode, status, p)
	}
}

func postArtifact(t *testing.T, c *client.ClientWithResponses, thread, name, content string, mod ...func(*client.PostArtifactRequest)) *client.PostArtifactResponse {
	t.Helper()
	body := client.PostArtifactRequest{Kind: client.ArtifactKindDesign, Name: name, Content: content}
	for _, m := range mod {
		m(&body)
	}
	r, err := c.PostArtifactWithResponse(context.Background(), thread, &client.PostArtifactParams{IdempotencyKey: key()}, body)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func mustPostArtifact(t *testing.T, c *client.ClientWithResponses, thread, name, content string, mod ...func(*client.PostArtifactRequest)) client.Artifact {
	t.Helper()
	r := postArtifact(t, c, thread, name, content, mod...)
	if r.JSON201 == nil {
		t.Fatalf("post_artifact: %d %s", r.StatusCode(), r.Body)
	}
	return *r.JSON201
}

func artifactContent(t *testing.T, c *client.ClientWithResponses, id string, ifNoneMatch string) *client.GetArtifactContentResponse {
	t.Helper()
	params := &client.GetArtifactContentParams{}
	if ifNoneMatch != "" {
		params.IfNoneMatch = &ifNoneMatch
	}
	r, err := c.GetArtifactContentWithResponse(context.Background(), id, params)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func withdrawArtifact(t *testing.T, c *client.ClientWithResponses, id string) *client.WithdrawArtifactResponse {
	t.Helper()
	r, err := c.WithdrawArtifactWithResponse(context.Background(), id, &client.WithdrawArtifactParams{IdempotencyKey: key()})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func designCard(t *testing.T, artifacts ...client.Artifact) []client.CardInput {
	t.Helper()
	var items []string
	for _, a := range artifacts {
		items = append(items, `{"id":"`+a.Id+`","name":"`+a.Name+`"}`)
	}
	return []client.CardInput{cardInput(t, "design", 1, `{"artifacts":[`+strings.Join(items, ",")+`]}`)}
}

func blobPath(dir, content string) string {
	sum := sha256.Sum256([]byte(content))
	h := hex.EncodeToString(sum[:])
	return filepath.Join(dir, "blobs", "sha256", h[:2], h)
}

func fileExists(path string) bool { _, err := os.Stat(path); return err == nil }

// eventually waits for the reactor that erases a withdrawn artifact's content (it runs after the commit).
func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for: %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestAnAgentPostsADesignAndTheThreadReadsItBack(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)

	a := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "  B · Compact ", designHTML, func(r *client.PostArtifactRequest) { r.Rationale = ptr("Denser rows.") })
	sum := sha256.Sum256([]byte(designHTML))
	if a.Kind != client.ArtifactKindDesign || a.ThreadId != w.woke.ThreadId || a.Name != "B · Compact" || a.Rationale == nil || *a.Rationale != "Denser rows." ||
		a.MediaType != "text/html" || a.Size != len(designHTML) || a.Sha256 != hex.EncodeToString(sum[:]) || a.Withdrawn ||
		a.Author.Handle != "anna/agent" || !strings.HasPrefix(a.Id, "art_") {
		t.Fatalf("artifact: %+v", a)
	}
	if !fileExists(blobPath(w.dataDir, designHTML)) {
		t.Fatal("the content is not in the data directory at blobs/sha256/<ab>/<sha256>")
	}

	// Everyone who can read the thread can read it; the metadata carries no content.
	for name, c := range map[string]*client.ClientWithResponses{"carol": w.carol, "bob": w.bob, "anna": w.anna} {
		d, err := c.GetArtifactWithResponse(ctx, a.Id)
		if err != nil || d.JSON200 == nil || d.JSON200.Artifact.Id != a.Id || len(d.JSON200.Versions) != 1 || d.JSON200.Versions[0].Id != a.Id {
			t.Fatalf("%s get_artifact: %v %s", name, err, d.Body)
		}
		if strings.Contains(string(d.Body), "<h1>") {
			t.Fatalf("%s: get_artifact carries the content: %s", name, d.Body)
		}
	}

	// The same bytes twice are stored once, as two artifacts.
	b := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "B again", designHTML)
	if b.Id == a.Id || b.Sha256 != a.Sha256 {
		t.Fatalf("second artifact: %+v", b)
	}
}

// One test pins the exact header set of the content endpoint (ADR-0039 decision 4).
func TestTheContentEndpointServesTheDesignInASandboxWithExactlyTheseHeaders(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	a := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "B", designHTML)

	r := artifactContent(t, w.carol, a.Id, "")
	if r.StatusCode() != http.StatusOK || string(r.Body) != designHTML {
		t.Fatalf("content: %d %q", r.StatusCode(), r.Body)
	}
	h := r.HTTPResponse.Header
	want := map[string]string{
		"Content-Type":                 "text/html; charset=utf-8",
		"Content-Security-Policy":      "sandbox allow-scripts; default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src data:; font-src data:; media-src data:; form-action 'none'; base-uri 'none'; frame-ancestors 'self'",
		"Content-Disposition":          `inline; filename="` + a.Id + `.html"`,
		"X-Content-Type-Options":       "nosniff",
		"Referrer-Policy":              "no-referrer",
		"Cross-Origin-Resource-Policy": "same-origin",
		"Permissions-Policy":           "camera=(), microphone=(), geolocation=(), usb=(), payment=(), clipboard-read=()",
		"Cache-Control":                "private, no-cache",
		"ETag":                         `"` + a.Sha256 + `"`,
	}
	for name, v := range want {
		if got := h.Values(name); len(got) != 1 || got[0] != v {
			t.Errorf("%s = %q, want exactly %q", name, got, v)
		}
	}
	// Nothing else about the content is said: no CORS grant, no cookie.
	for _, name := range []string{"Access-Control-Allow-Origin", "Set-Cookie"} {
		if got := h.Values(name); len(got) != 0 {
			t.Errorf("%s = %q, want none", name, got)
		}
	}

	// A conditional request with the ETag is a 304 without a body.
	if r := artifactContent(t, w.carol, a.Id, want["ETag"]); r.StatusCode() != http.StatusNotModified || len(r.Body) != 0 || r.HTTPResponse.Header.Get("ETag") != want["ETag"] {
		t.Fatalf("If-None-Match: %d %q %v", r.StatusCode(), r.Body, r.HTTPResponse.Header)
	}
	if r := artifactContent(t, w.carol, a.Id, `"something else"`); r.StatusCode() != http.StatusOK {
		t.Fatalf("a different ETag is a full answer: %d", r.StatusCode())
	}
}

// The web app loads the iframe with its session cookie: a GET, so no Hub-CSRF header (ADR-0039 decision 4).
func TestTheContentEndpointWorksWithTheSessionCookie(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	a := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "B", designHTML)

	session, err := api(t, w.base, client.Credentials{}).CreateDevSessionWithResponse(ctx, client.DevSessionRequest{Email: "carol@acme.test"})
	if err != nil || session.JSON201 == nil {
		t.Fatalf("session: %v %s", err, session.Body)
	}
	var cookie *http.Cookie
	for _, c := range session.HTTPResponse.Cookies() {
		if c.Name == "hub_session" {
			cookie = c
		}
	}
	if cookie == nil {
		t.Fatal("no session cookie")
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, w.base+"/v1/artifacts/"+a.Id+"/content", nil)
	req.AddCookie(cookie)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Security-Policy") == "" {
		t.Fatalf("content with the cookie: %d %v", resp.StatusCode, resp.Header)
	}
}

func TestArtifactsAreAsVisibleAsTheirThread(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	secret := mustPostArtifact(t, w.anna, w.annaBobRoot.ThreadId, "Salary review mock", designHTML)

	// Bob is in that conversation; Carol and her agent-less view are not: every answer is the one for an unknown id.
	if r, _ := w.bob.GetArtifactWithResponse(ctx, secret.Id); r.JSON200 == nil {
		t.Fatalf("bob reads it: %s", r.Body)
	}
	if r := artifactContent(t, w.bob, secret.Id, ""); r.StatusCode() != http.StatusOK {
		t.Fatalf("bob reads the content: %d", r.StatusCode())
	}
	unknown, _ := w.carol.GetArtifactWithResponse(ctx, "art_01jd7k6n9fexbr5q2w8y3zt4zz")
	hidden, _ := w.carol.GetArtifactWithResponse(ctx, secret.Id)
	if hidden.StatusCode() != http.StatusNotFound || hidden.ApplicationproblemJSONDefault == nil || hidden.ApplicationproblemJSONDefault.Code != "artifact_not_found" ||
		unknown.StatusCode() != hidden.StatusCode() || unknown.ApplicationproblemJSONDefault.Code != hidden.ApplicationproblemJSONDefault.Code {
		t.Fatalf("carol: hidden %d %s, unknown %d %s", hidden.StatusCode(), hidden.Body, unknown.StatusCode(), unknown.Body)
	}
	if r := artifactContent(t, w.carol, secret.Id, ""); r.StatusCode() != http.StatusNotFound || r.ApplicationproblemJSONDefault.Code != "artifact_not_found" {
		t.Fatalf("carol's content: %d %s", r.StatusCode(), r.Body)
	}
	if r := withdrawArtifact(t, w.carol, secret.Id); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("carol withdraws: %d %s", r.StatusCode(), r.Body)
	}
	// Nor can she keep one in that thread: as for any write to a thread that doesn't exist for her.
	r := postArtifact(t, w.carol, w.annaBobRoot.ThreadId, "mine", designHTML)
	wantArtifactProblem(t, "carol posts in the DM", r.StatusCode(), http.StatusNotFound, r.ApplicationproblemJSONDefault, "thread_not_found")
}

func TestARefusedArtifactIsRefusedWithAHint(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	thread := w.woke.ThreadId

	for name, tc := range map[string]struct {
		mod    func(*client.PostArtifactRequest)
		status int
		code   string
	}{
		"empty content":   {func(r *client.PostArtifactRequest) { r.Content = "" }, 422, "invalid_artifact"},
		"no name":         {func(r *client.PostArtifactRequest) { r.Name = " " }, 422, "invalid_artifact"},
		"long name":       {func(r *client.PostArtifactRequest) { r.Name = strings.Repeat("n", 81) }, 422, "invalid_artifact"},
		"long rationale":  {func(r *client.PostArtifactRequest) { r.Rationale = ptr(strings.Repeat("r", 281)) }, 422, "invalid_artifact"},
		"unknown kind":    {func(r *client.PostArtifactRequest) { r.Kind = "diff" }, 422, "invalid_artifact"},
		"over 1 MiB":      {func(r *client.PostArtifactRequest) { r.Content = strings.Repeat("a", 1<<20+1) }, 422, "artifact_too_large"},
		"unknown parent":  {func(r *client.PostArtifactRequest) { r.Supersedes = ptr("art_01jd7k6n9fexbr5q2w8y3zt4zz") }, 422, "invalid_supersedes"},
		"not a parent id": {func(r *client.PostArtifactRequest) { r.Supersedes = ptr("msg_1") }, 422, "invalid_supersedes"},
	} {
		t.Run(name, func(t *testing.T) {
			r := postArtifact(t, w.annasAgent, thread, "B", designHTML, tc.mod)
			wantArtifactProblem(t, name, r.StatusCode(), tc.status, r.ApplicationproblemJSONDefault, tc.code)
		})
	}
	// 1 MiB exactly is fine.
	if r := postArtifact(t, w.annasAgent, thread, "B", strings.Repeat("a", 1<<20)); r.JSON201 == nil {
		t.Fatalf("1 MiB: %d %s", r.StatusCode(), r.Body)
	}
	// A request far over what the content can be is refused before it fills memory.
	if r := postArtifact(t, w.annasAgent, thread, "B", strings.Repeat("a", 9<<20)); r.StatusCode() != http.StatusRequestEntityTooLarge {
		t.Fatalf("9 MiB: %d", r.StatusCode())
	}
}

func TestTheSecretGuardReadsTheWholeDesignAndNamesALineNeverTheValue(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	token := "ghp_" + strings.Repeat("aB3dE5gH7j", 3) + "aB3dE5"
	html := "<html>\n<body>\n<p>" + token + "</p>\n</body></html>"

	r := postArtifact(t, w.annasAgent, w.woke.ThreadId, "B", html)
	p := r.ApplicationproblemJSONDefault
	if r.StatusCode() != http.StatusUnprocessableEntity || p == nil || p.Code != "secret_detected" || p.Errors == nil || len(*p.Errors) == 0 ||
		!strings.Contains((*p.Errors)[0].Detail, "line 3") || strings.Contains(string(r.Body), token) {
		t.Fatalf("secret in the HTML: %d %s", r.StatusCode(), r.Body)
	}
	if fileExists(blobPath(w.dataDir, html)) {
		t.Fatal("a design with a secret was written to the data directory")
	}
	// The name and the rationale too.
	if r := postArtifact(t, w.annasAgent, w.woke.ThreadId, token, designHTML); r.StatusCode() != http.StatusUnprocessableEntity || r.ApplicationproblemJSONDefault.Code != "secret_detected" {
		t.Fatalf("secret in the name: %d %s", r.StatusCode(), r.Body)
	}
	if r := postArtifact(t, w.annasAgent, w.woke.ThreadId, "B", designHTML, func(b *client.PostArtifactRequest) { b.Rationale = ptr("use " + token) }); r.StatusCode() != http.StatusUnprocessableEntity {
		t.Fatalf("secret in the rationale: %d %s", r.StatusCode(), r.Body)
	}
	// An inline picture is not a secret, however random its bytes look.
	picture := `<img src="data:image/png;base64,iVBORw0KGgo` + strings.Repeat("Zq8Xv2Lm9Tb4Nc7Rw1Ks6Hd3Jf5Gp0Yx", 40) + `">`
	if r := postArtifact(t, w.annasAgent, w.woke.ThreadId, "With a picture", "<html>"+picture+"</html>"); r.JSON201 == nil {
		t.Fatalf("a design with an inline image: %d %s", r.StatusCode(), r.Body)
	}
}

func TestVersionsFormAChainThatGetArtifactLists(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	v1 := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "B", "<p>1</p>")
	v2 := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "B, smaller header", "<p>2</p>", func(r *client.PostArtifactRequest) { r.Supersedes = &v1.Id })
	v3 := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "B, even smaller", "<p>3</p>", func(r *client.PostArtifactRequest) { r.Supersedes = &v2.Id })
	other := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "A", "<p>other</p>")

	if v2.Supersedes == nil || *v2.Supersedes != v1.Id {
		t.Fatalf("v2: %+v", v2)
	}
	for _, from := range []client.Artifact{v1, v2, v3} {
		d, _ := w.carol.GetArtifactWithResponse(ctx, from.Id)
		if d.JSON200 == nil || d.JSON200.Artifact.Id != from.Id {
			t.Fatalf("get %s: %s", from.Name, d.Body)
		}
		var ids []string
		for _, v := range d.JSON200.Versions {
			ids = append(ids, v.Id)
		}
		if strings.Join(ids, ",") != v1.Id+","+v2.Id+","+v3.Id {
			t.Fatalf("versions seen from %s: %v (other %s)", from.Name, ids, other.Id)
		}
	}
	// A parent in another thread is not a version of this.
	r := postArtifact(t, w.annasAgent, w.elsewhere.ThreadId, "C", "<p>c</p>", func(b *client.PostArtifactRequest) { b.Supersedes = &v1.Id })
	wantArtifactProblem(t, "supersede across threads", r.StatusCode(), 422, r.ApplicationproblemJSONDefault, "invalid_supersedes")
	// Nor is a withdrawn one something to build on.
	if r := withdrawArtifact(t, w.annasAgent, other.Id); r.JSON200 == nil {
		t.Fatalf("withdraw: %s", r.Body)
	}
	r = postArtifact(t, w.annasAgent, w.woke.ThreadId, "A2", "<p>a2</p>", func(b *client.PostArtifactRequest) { b.Supersedes = &other.Id })
	wantArtifactProblem(t, "supersede a withdrawn one", r.StatusCode(), 422, r.ApplicationproblemJSONDefault, "supersedes_withdrawn")
}

func TestAThreadKeeps200Artifacts(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	thread := w.woke.ThreadId
	for i := 0; i < 200; i++ { // as a person: an agent token is rate limited to 60 writes a minute
		if r := postArtifact(t, w.anna, thread, "n", "<p>"+strings.Repeat("x", i)+"</p>"); r.JSON201 == nil {
			t.Fatalf("artifact %d: %d %s", i, r.StatusCode(), r.Body)
		}
	}
	r := postArtifact(t, w.anna, thread, "one more", "<p>one more</p>")
	wantArtifactProblem(t, "201st artifact", r.StatusCode(), 422, r.ApplicationproblemJSONDefault, "artifact_thread_full")
	// Another thread has its own room.
	if r := postArtifact(t, w.annasAgent, w.elsewhere.ThreadId, "n", "<p>elsewhere</p>"); r.JSON201 == nil {
		t.Fatalf("another thread: %d %s", r.StatusCode(), r.Body)
	}
}

func TestPostingAnArtifactIsIdempotent(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	k := key()
	body := client.PostArtifactRequest{Kind: client.ArtifactKindDesign, Name: "B", Content: designHTML}
	first, _ := w.annasAgent.PostArtifactWithResponse(context.Background(), w.woke.ThreadId, &client.PostArtifactParams{IdempotencyKey: k}, body)
	again, _ := w.annasAgent.PostArtifactWithResponse(context.Background(), w.woke.ThreadId, &client.PostArtifactParams{IdempotencyKey: k}, body)
	if first.JSON201 == nil || again.JSON201 == nil || first.JSON201.Id != again.JSON201.Id {
		t.Fatalf("a retry made another artifact: %s / %s", first.Body, again.Body)
	}
	body.Name = "C"
	reused, _ := w.annasAgent.PostArtifactWithResponse(context.Background(), w.woke.ThreadId, &client.PostArtifactParams{IdempotencyKey: k}, body)
	if reused.StatusCode() != http.StatusConflict && reused.StatusCode() != http.StatusUnprocessableEntity {
		t.Fatalf("the same key with another request: %d %s", reused.StatusCode(), reused.Body)
	}
}

func TestADesignCardNamesOnlyArtifactsOfItsOwnThread(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	a := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "A", "<p>a</p>")
	b := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "B", "<p>b</p>")
	foreign := mustPostArtifact(t, w.annasAgent, w.elsewhere.ThreadId, "Elsewhere", "<p>e</p>")

	reply := func(c *client.ClientWithResponses, thread string, cards []client.CardInput) *client.ReplyToThreadResponse {
		t.Helper()
		r, err := c.ReplyToThreadWithResponse(ctx, thread, &client.ReplyToThreadParams{IdempotencyKey: key()},
			client.ReplyToThreadRequest{Body: "Two options:", Cards: &cards})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	ok := reply(w.annasAgent, w.woke.ThreadId, designCard(t, a, b))
	if ok.JSON201 == nil || ok.JSON201.Cards == nil || len(*ok.JSON201.Cards) != 1 {
		t.Fatalf("a design card: %d %s", ok.StatusCode(), ok.Body)
	}
	card := (*ok.JSON201.Cards)[0]
	if card.Type != "design" || card.Version != 1 || !strings.Contains(card.Text, "Design 1/2: A ("+a.Id+")") || !strings.Contains(card.Text, "Design 2/2: B ("+b.Id+")") {
		t.Fatalf("the card: %+v", card)
	}

	for name, tc := range map[string]struct {
		thread string
		cards  []client.CardInput
		code   string
	}{
		"another thread's artifact": {w.woke.ThreadId, designCard(t, foreign), "card_artifact_not_in_thread"},
		"an artifact that isn't":    {w.woke.ThreadId, []client.CardInput{cardInput(t, "design", 1, `{"artifacts":[{"id":"art_01jd7k6n9fexbr5q2w8y3zt4zz","name":"x"}]}`)}, "card_artifact_not_in_thread"},
		"four designs":              {w.woke.ThreadId, designCard(t, a, b, a, b), "invalid_card"},
		"the same design twice":     {w.woke.ThreadId, designCard(t, a, a), "invalid_card"},
		"a thread the card was not": {w.elsewhere.ThreadId, designCard(t, a), "card_artifact_not_in_thread"},
	} {
		t.Run(name, func(t *testing.T) {
			r := reply(w.annasAgent, tc.thread, tc.cards)
			wantArtifactProblem(t, name, r.StatusCode(), 422, r.ApplicationproblemJSONDefault, tc.code)
		})
	}

	// A message that starts a thread can't carry one: no artifact is in a thread that doesn't exist yet.
	root, err := w.annasAgent.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: "Designs", Cards: ptr(designCard(t, a))})
	if err != nil {
		t.Fatal(err)
	}
	wantArtifactProblem(t, "a root with a design card", root.StatusCode(), 422, root.ApplicationproblemJSONDefault, "card_artifact_not_in_thread")

	// A withdrawn artifact can't be named any more, and the card that does stay says what it said.
	if r := withdrawArtifact(t, w.annasAgent, b.Id); r.JSON200 == nil {
		t.Fatalf("withdraw: %s", r.Body)
	}
	r := reply(w.annasAgent, w.woke.ThreadId, designCard(t, b))
	wantArtifactProblem(t, "a withdrawn design", r.StatusCode(), 422, r.ApplicationproblemJSONDefault, "card_artifact_withdrawn")
	if m, _ := w.carol.GetMessageWithResponse(ctx, ok.JSON201.Id); m.JSON200 == nil || m.JSON200.Cards == nil || len(*m.JSON200.Cards) != 1 {
		t.Fatalf("the card of the earlier message stays: %s", m.Body)
	}

	// Editing a message's body leaves its card alone, even once a design in it was withdrawn.
	edit, err := w.annasAgent.EditMessageWithResponse(ctx, ok.JSON201.Id, &client.EditMessageParams{IfMatch: "1", IdempotencyKey: key()}, client.EditMessageRequest{Body: ptr("Two options, B has gone:")})
	if err != nil || edit.JSON200 == nil {
		t.Fatalf("edit the body: %v %s", err, edit.Body)
	}
	// Editing the cards re-checks them.
	badCards := designCard(t, foreign)
	edit, _ = w.annasAgent.EditMessageWithResponse(ctx, ok.JSON201.Id, &client.EditMessageParams{IfMatch: "2", IdempotencyKey: key()}, client.EditMessageRequest{Cards: &badCards})
	wantArtifactProblem(t, "edit to another thread's design", edit.StatusCode(), 422, edit.ApplicationproblemJSONDefault, "card_artifact_not_in_thread")
}

func TestWithdrawingErasesTheContentAndKeepsTheMetadata(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	a := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "A", "<p>only a</p>")
	same1 := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "same 1", "<p>shared</p>")
	same2 := mustPostArtifact(t, w.annasAgent, w.elsewhere.ThreadId, "same 2", "<p>shared</p>")

	// Someone else who can see it can't withdraw it: 403 with a hint, and it stays.
	r := withdrawArtifact(t, w.bob, a.Id)
	wantArtifactProblem(t, "bob withdraws", r.StatusCode(), http.StatusForbidden, r.ApplicationproblemJSONDefault, "not_artifact_author")
	if artifactContent(t, w.bob, a.Id, "").StatusCode() != http.StatusOK {
		t.Fatal("a refused withdrawal changed something")
	}

	// Its author's owner can (the author is Anna's agent), and so can an admin (Anna is the first person: the admin).
	if r := withdrawArtifact(t, w.annasAgent, a.Id); r.JSON200 == nil || !r.JSON200.Withdrawn || r.JSON200.WithdrawnAt == nil {
		t.Fatalf("withdraw: %d %s", r.StatusCode(), r.Body)
	}
	// Withdrawing again changes nothing and answers the same.
	if r := withdrawArtifact(t, w.annasAgent, a.Id); r.JSON200 == nil || !r.JSON200.Withdrawn {
		t.Fatalf("withdraw twice: %d %s", r.StatusCode(), r.Body)
	}
	eventually(t, "the content of a withdrawn artifact is erased", func() bool { return !fileExists(blobPath(w.dataDir, "<p>only a</p>")) })
	c := artifactContent(t, w.carol, a.Id, "")
	wantArtifactProblem(t, "content of a withdrawn artifact", c.StatusCode(), http.StatusGone, c.ApplicationproblemJSONDefault, "artifact_withdrawn")
	if d, _ := w.carol.GetArtifactWithResponse(ctx, a.Id); d.JSON200 == nil || !d.JSON200.Artifact.Withdrawn || d.JSON200.Artifact.Name != "A" {
		t.Fatalf("the metadata stays: %s", d.Body)
	}

	// The same bytes under another live artifact stay until the last of them is withdrawn.
	if r := withdrawArtifact(t, w.anna, same1.Id); r.JSON200 == nil { // the owner of the agent that wrote it
		t.Fatalf("owner withdraws: %d %s", r.StatusCode(), r.Body)
	}
	time.Sleep(300 * time.Millisecond) // the reactor has had its turn
	shared := blobPath(w.dataDir, "<p>shared</p>")
	if !fileExists(shared) || artifactContent(t, w.carol, same2.Id, "").StatusCode() != http.StatusOK {
		t.Fatal("the content was erased while another artifact still has it")
	}
	if r := withdrawArtifact(t, w.carol, same2.Id); r.StatusCode() != http.StatusForbidden {
		t.Fatalf("carol is neither author nor admin: %d", r.StatusCode())
	}
	if r := withdrawArtifact(t, w.annasAgent, same2.Id); r.JSON200 == nil {
		t.Fatalf("withdraw the last: %s", r.Body)
	}
	eventually(t, "the last artifact with the content is withdrawn", func() bool { return !fileExists(shared) })
}

func TestAnAdminMayWithdrawSomeoneElsesArtifact(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	byBob := mustPostArtifact(t, w.bob, w.woke.ThreadId, "Bob's", "<p>bob</p>")
	if byBob.Author.Handle != "bob" {
		t.Fatalf("author: %+v", byBob.Author)
	}
	if r := withdrawArtifact(t, w.carol, byBob.Id); r.StatusCode() != http.StatusForbidden {
		t.Fatalf("carol: %d", r.StatusCode())
	}
	if r := withdrawArtifact(t, w.annasAgent, byBob.Id); r.StatusCode() != http.StatusForbidden {
		t.Fatalf("an admin's agent is not an admin: %d", r.StatusCode())
	}
	if r := withdrawArtifact(t, w.anna, byBob.Id); r.JSON200 == nil {
		t.Fatalf("the admin (Anna): %d %s", r.StatusCode(), r.Body)
	}
}

func TestMissingContentAnswers410AndTheHubCarriesOn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	a := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "A", "<p>lost</p>")
	if err := os.Remove(blobPath(w.dataDir, "<p>lost</p>")); err != nil {
		t.Fatal(err)
	}
	c := artifactContent(t, w.carol, a.Id, "")
	wantArtifactProblem(t, "restored without the data directory", c.StatusCode(), http.StatusGone, c.ApplicationproblemJSONDefault, "artifact_content_missing")
	if !strings.Contains(*c.ApplicationproblemJSONDefault.Hint, "data directory") {
		t.Fatalf("the hint should say to restore the data directory: %s", *c.ApplicationproblemJSONDefault.Hint)
	}
	if d, _ := w.carol.GetArtifactWithResponse(ctx, a.Id); d.JSON200 == nil {
		t.Fatalf("the metadata still answers: %s", d.Body)
	}
	if got := post(t, w.carol, "dev", "the rest of the hub works"); got.Id == "" {
		t.Fatal("post")
	}
}

func TestSessionTokensPostInTheirOwnThreadAndReadWhatTheyMayRead(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	brief := w.sessionToken(t, "brief", w.woke.ThreadId, "")
	own := mustPostArtifact(t, brief, w.woke.ThreadId, "From a brief session", "<p>brief</p>")
	if r := artifactContent(t, brief, own.Id, ""); r.StatusCode() != http.StatusOK {
		t.Fatalf("a brief session reads its own thread's artifact: %d %s", r.StatusCode(), r.Body)
	}
	if d, _ := brief.GetArtifactWithResponse(ctx, own.Id); d.JSON200 == nil {
		t.Fatalf("get_artifact: %s", d.Body)
	}

	// Not in another thread, and nothing of another thread's is readable.
	r := postArtifact(t, brief, w.elsewhere.ThreadId, "x", "<p>x</p>")
	wantScopeProblem(t, "post in another thread", r.StatusCode(), r.ApplicationproblemJSONDefault)
	foreign := mustPostArtifact(t, w.annasAgent, w.elsewhere.ThreadId, "Elsewhere", "<p>e</p>")
	if d, _ := brief.GetArtifactWithResponse(ctx, foreign.Id); d.StatusCode() != http.StatusNotFound {
		t.Fatalf("a brief session reads another thread's artifact: %d %s", d.StatusCode(), d.Body)
	}
	if c := artifactContent(t, brief, foreign.Id, ""); c.StatusCode() != http.StatusNotFound {
		t.Fatalf("its content: %d", c.StatusCode())
	}
	// Withdrawing is the owner's turn: a brief session can't.
	wd := withdrawArtifact(t, brief, own.Id)
	wantScopeProblem(t, "withdraw from a brief session", wd.StatusCode(), wd.ApplicationproblemJSONDefault)
	agentTurn := w.sessionToken(t, "agent", w.woke.ThreadId, w.annaMe.User.Id)
	if r := withdrawArtifact(t, agentTurn, own.Id); r.JSON200 == nil {
		t.Fatalf("an agent-scope session withdraws: %d %s", r.StatusCode(), r.Body)
	}
}

// Rebuilding the read models replays the log into the artifacts table and never touches the data directory (ADR-0039).
func TestRebuildKeepsArtifactsAndTheDataDirectory(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	a := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "A", "<p>a</p>")
	b := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "B", "<p>b</p>", func(r *client.PostArtifactRequest) { r.Supersedes = &a.Id })
	if r := withdrawArtifact(t, w.annasAgent, a.Id); r.JSON200 == nil {
		t.Fatal(r.Body)
	}
	eventually(t, "a's content is erased", func() bool { return !fileExists(blobPath(w.dataDir, "<p>a</p>")) })

	pool := openPool(t, w.databaseURL)
	before := readModels(t, pool)
	if before["artifacts"] == "[]" {
		t.Fatal("no artifacts in the read model")
	}
	if r := rebuild(t, w.anna, "all"); r.StatusCode() != http.StatusOK {
		t.Fatalf("rebuild: %d %s", r.StatusCode(), r.Body)
	}
	if after := readModels(t, pool); after["artifacts"] != before["artifacts"] {
		t.Fatalf("a rebuild changed the artifacts:\n%s\n%s", before["artifacts"], after["artifacts"])
	}
	if !fileExists(blobPath(w.dataDir, "<p>b</p>")) || artifactContent(t, w.carol, b.Id, "").StatusCode() != http.StatusOK {
		t.Fatal("a rebuild touched the data directory")
	}
	_ = ctx
}

func TestTheSweepDeletesOldOrphansAndOnlyThose(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	kept := mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "kept", "<p>kept</p>")
	// What a post that failed after writing its blob leaves: a file no artifact names.
	orphanOld, orphanNew := blobPath(w.dataDir, "<p>orphan old</p>"), blobPath(w.dataDir, "<p>orphan new</p>")
	for _, p := range []string{orphanOld, orphanNew} {
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	// The files must be named by their hash, as the store writes them.
	if err := os.WriteFile(orphanOld, []byte("<p>orphan old</p>"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(orphanNew, []byte("<p>orphan new</p>"), 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(orphanOld, old, old); err != nil {
		t.Fatal(err)
	}
	keptPath := blobPath(w.dataDir, "<p>kept</p>")
	if err := os.Chtimes(keptPath, old, old); err != nil { // old, but named by a live artifact
		t.Fatal(err)
	}

	s, _ := servers.Load(w.base)
	n, err := s.(*server.Server).SweepBlobs(context.Background())
	if err != nil || n != 1 {
		t.Fatalf("sweep = %d, %v; want one orphan deleted", n, err)
	}
	if fileExists(orphanOld) || !fileExists(orphanNew) || !fileExists(keptPath) {
		t.Fatalf("old orphan present=%v (want false), new orphan present=%v (want true), kept present=%v (want true)", fileExists(orphanOld), fileExists(orphanNew), fileExists(keptPath))
	}
	if artifactContent(t, w.carol, kept.Id, "").StatusCode() != http.StatusOK {
		t.Fatal("the sweep deleted a named blob")
	}
}

func TestTheHubNeedsItsDataDirectory(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)

	// It refuses to start without one that exists and is writable, and names the setting.
	for name, dir := range map[string]string{"missing": filepath.Join(t.TempDir(), "nope"), "unset": ""} {
		cfg := config.Defaults()
		cfg.Dev = true
		cfg.Database.URL = databaseURL
		cfg.DataDir = dir
		if _, err := server.New(ctx, cfg, nil); err == nil || !strings.Contains(err.Error(), "HUB_DATA_DIR") {
			t.Fatalf("%s data directory: New = %v, want an error that names HUB_DATA_DIR", name, err)
		}
	}

	// And /readyz fails while it is gone.
	dir := t.TempDir()
	base, _ := startServerWith(t, true, databaseURL, func(c *config.Config) { c.DataDir = dir })
	get := func() int {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/readyz", nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		return resp.StatusCode
	}
	if got := get(); got != http.StatusOK {
		t.Fatalf("/readyz = %d", got)
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if got := get(); got != http.StatusServiceUnavailable {
		t.Fatalf("/readyz without the data directory = %d, want 503", got)
	}
}
