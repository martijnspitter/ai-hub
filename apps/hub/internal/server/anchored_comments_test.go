package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Anchored comments and "ask my agent about this" (#444, docs/design/diff-view.md §6): a message that points at a line of a diff, the quote the
// hub derives from the stored diff, and one command to ask about a line or a message.

// retryLine is the first line of src/jobs/retry.ts in the spec's example diff (an added file: new lines 1 to 3).
const retryLine = "export async function withRetry<T>(fn: () => Promise<T>, attempts = 3): Promise<T> {"

type anchorWorld struct {
	*scopeWorld
	diff client.Artifact // posted by Anna's agent in the thread Carol started
}

func newAnchorWorld(t *testing.T) *anchorWorld {
	t.Helper()
	w := newScopeWorld(t)
	return &anchorWorld{scopeWorld: w, diff: mustPostArtifact(t, w.annasAgent, w.woke.ThreadId, "Retry with capped backoff", diffString(t, diffDocument(t)), func(r *client.PostArtifactRequest) { r.Kind = client.ArtifactKindDiff })}
}

func (w *anchorWorld) anchor(path string, line int) *client.DiffAnchor {
	side := client.DiffAnchorSideNew
	return &client.DiffAnchor{Kind: client.DiffAnchorKindDiff, DiffId: w.diff.Id, Path: path, Side: &side, Line: &line}
}

func replyAnchored(t *testing.T, c *client.ClientWithResponses, thread, body string, anchor *client.DiffAnchor) *client.ReplyToThreadResponse {
	t.Helper()
	r, err := c.ReplyToThreadWithResponse(context.Background(), thread, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: body, Anchor: anchor})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func ask(t *testing.T, c *client.ClientWithResponses, req client.AskAgentAboutRequest) *client.AskAgentAboutResponse {
	t.Helper()
	r, err := c.AskAgentAboutWithResponse(context.Background(), &client.AskAgentAboutParams{IdempotencyKey: key()}, req)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func diffSubject(w *anchorWorld, path string, line int) client.AskSubject {
	side, l := client.AskSubjectSideNew, line
	return client.AskSubject{Kind: client.AskSubjectKindDiff, DiffId: &w.diff.Id, Path: &path, Side: &side, Line: &l}
}

// quoted is the rows of a quote that are not context, as "t n text".
func quoted(q *client.DiffQuote) []string {
	var out []string
	for _, l := range q.Lines {
		if l.Context == nil || !*l.Context {
			out = append(out, string(l.T)+" "+deref(l.S))
		}
	}
	return out
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func TestAnAnchoredReplyCarriesTheQuoteTheHubDerivedFromTheStoredDiff(t *testing.T) {
	t.Parallel()
	w := newAnchorWorld(t)
	r := replyAnchored(t, w.bob, w.woke.ThreadId, "Why no delay between attempts?", w.anchor("src/jobs/retry.ts", 1))
	if r.JSON201 == nil {
		t.Fatalf("reply_to_thread: %d %s", r.StatusCode(), r.Body)
	}
	m := *r.JSON201
	if m.Anchor == nil || m.Anchor.DiffId != w.diff.Id || m.Anchor.Path != "src/jobs/retry.ts" || m.Anchor.Line == nil || *m.Anchor.Line != 1 || m.Anchor.EndLine == nil || *m.Anchor.EndLine != 1 {
		t.Fatalf("anchor (end_line filled in): %+v", m.Anchor)
	}
	if m.Quote == nil || m.Quote.Path != "src/jobs/retry.ts" || len(quoted(m.Quote)) != 1 || quoted(m.Quote)[0] != "+ "+retryLine {
		t.Fatalf("quote: %+v", m.Quote)
	}
	if len(m.Quote.Lines) != 3 {
		t.Fatalf("the line and the rows around it (the file has three): %+v", m.Quote.Lines)
	}
	// Everyone who reads the thread gets the same message back, quote included; an ordinary message has neither.
	page, err := w.carol.GetThreadWithResponse(context.Background(), w.woke.ThreadId, &client.GetThreadParams{})
	if err != nil || page.JSON200 == nil {
		t.Fatalf("get_thread: %v %s", err, page.Body)
	}
	var found bool
	for _, got := range page.JSON200.Messages {
		if got.Id == m.Id {
			found = got.Quote != nil && got.Anchor != nil && len(got.Quote.Lines) == 3
		} else if got.Anchor != nil || got.Quote != nil {
			t.Fatalf("an ordinary message carries an anchor: %+v", got)
		}
	}
	if !found {
		t.Fatal("the thread read doesn't carry the anchored message's anchor and quote")
	}
}

func TestARangeAndAHunkAreAnchoredToo(t *testing.T) {
	t.Parallel()
	w := newAnchorWorld(t)
	side, from, to := client.DiffAnchorSideNew, 1, 2
	rng := &client.DiffAnchor{Kind: client.DiffAnchorKindDiff, DiffId: w.diff.Id, Path: "src/jobs/retry.ts", Side: &side, Line: &from, EndLine: &to}
	if r := replyAnchored(t, w.bob, w.woke.ThreadId, "These two.", rng); r.JSON201 == nil || len(quoted(r.JSON201.Quote)) != 2 {
		t.Fatalf("range: %d %s", r.StatusCode(), r.Body)
	}
	hunk := "-14,5+14,7"
	byHunk := &client.DiffAnchor{Kind: client.DiffAnchorKindDiff, DiffId: w.diff.Id, Path: "src/jobs/export-job.ts", Hunk: &hunk}
	r := replyAnchored(t, w.bob, w.woke.ThreadId, "The whole hunk.", byHunk)
	if r.JSON201 == nil || r.JSON201.Anchor.Hunk == nil || *r.JSON201.Anchor.Hunk != hunk || len(quoted(r.JSON201.Quote)) < 5 {
		t.Fatalf("hunk: %d %s", r.StatusCode(), r.Body)
	}
}

func TestAnAnchorTheDiffDoesNotHoldIsRefusedWithAHintAndPostsNothing(t *testing.T) {
	t.Parallel()
	w := newAnchorWorld(t)
	unknown := w.anchor("src/jobs/retry.ts", 1)
	unknown.DiffId = "art_01jd7k6n9fexbr5q2w8y3zt4hz"
	for name, tc := range map[string]struct {
		anchor *client.DiffAnchor
		code   string
	}{
		"unknown diff": {unknown, "anchor_diff_not_found"},
		"unknown path": {w.anchor("src/nope.ts", 1), "anchor_path_not_in_diff"},
		"unknown line": {w.anchor("src/jobs/retry.ts", 99), "anchor_line_not_in_diff"},
		"a lock file":  {w.anchor("pnpm-lock.yaml", 1), "anchor_file_collapsed"},
		"line 0":       {w.anchor("src/jobs/retry.ts", 0), "invalid_anchor"},
	} {
		r := replyAnchored(t, w.bob, w.woke.ThreadId, "Comment", tc.anchor)
		wantArtifactProblem(t, name, r.StatusCode(), http.StatusUnprocessableEntity, r.ApplicationproblemJSONDefault, tc.code)
	}
	page, _ := w.carol.GetThreadWithResponse(context.Background(), w.woke.ThreadId, &client.GetThreadParams{})
	if page.JSON200 == nil || len(page.JSON200.Messages) != 1 {
		t.Fatalf("a refused anchor posted something besides the thread's root: %s", page.Body)
	}
}

func TestADiffInAThreadTheAuthorCannotReadIsAnUnknownDiff(t *testing.T) {
	t.Parallel()
	w := newAnchorWorld(t)
	// The diff lives in Carol's private conversation with Anna's agent; Bob can't read it.
	private := mustPostArtifact(t, w.annasAgent, w.carolDMRoot.ThreadId, "Private diff", diffString(t, diffDocument(t)), func(r *client.PostArtifactRequest) { r.Kind = client.ArtifactKindDiff })
	anchor := w.anchor("src/jobs/retry.ts", 1)
	anchor.DiffId = private.Id

	secret := replyAnchored(t, w.bob, w.woke.ThreadId, "Looking at the private one.", anchor)
	unknown := w.anchor("src/jobs/retry.ts", 1)
	unknown.DiffId = "art_01jd7k6n9fexbr5q2w8y3zt4hz"
	absent := replyAnchored(t, w.bob, w.woke.ThreadId, "Looking at nothing.", unknown)
	wantArtifactProblem(t, "private diff", secret.StatusCode(), 422, secret.ApplicationproblemJSONDefault, "anchor_diff_not_found")
	if a, b := secret.ApplicationproblemJSONDefault, absent.ApplicationproblemJSONDefault; deref(a.Detail) != deref(b.Detail) || *a.Hint != *b.Hint || a.Status != b.Status {
		t.Fatalf("a diff Bob can't read is answered exactly as an unknown one:\n%s\n%s", secret.Body, absent.Body)
	}
	// Whoever can read it may point at it, in a thread of their own.
	if r := replyAnchored(t, w.carol, w.woke.ThreadId, "Same line, from my own conversation.", anchor); r.JSON201 == nil || r.JSON201.Quote == nil {
		t.Fatalf("carol reads the diff: %d %s", r.StatusCode(), r.Body)
	}
}

func TestAWithdrawnDiffCanNoLongerBeAnchored(t *testing.T) {
	t.Parallel()
	w := newAnchorWorld(t)
	if r := withdrawArtifact(t, w.annasAgent, w.diff.Id); r.JSON200 == nil {
		t.Fatalf("withdraw: %d %s", r.StatusCode(), r.Body)
	}
	r := replyAnchored(t, w.bob, w.woke.ThreadId, "Late comment", w.anchor("src/jobs/retry.ts", 1))
	wantArtifactProblem(t, "withdrawn", r.StatusCode(), 422, r.ApplicationproblemJSONDefault, "anchor_diff_not_found")
}

func TestAnAnchoredMessageCanStartAThreadAndIsNotScheduled(t *testing.T) {
	t.Parallel()
	w := newAnchorWorld(t)
	root, err := w.bob.PostMessageWithResponse(context.Background(), "ops", &client.PostMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: "Question about the retry change from #dev.", Anchor: w.anchor("src/jobs/retry.ts", 2)})
	if err != nil || root.JSON201 == nil || root.JSON201.Quote == nil || root.JSON201.Anchor == nil {
		t.Fatalf("post_message with an anchor: %v %s", err, root.Body)
	}
	later := time.Now().Add(time.Hour)
	r, _ := w.bob.ReplyToThreadWithResponse(context.Background(), w.woke.ThreadId, &client.ReplyToThreadParams{IdempotencyKey: key()},
		client.ReplyToThreadRequest{Body: "Later", Anchor: w.anchor("src/jobs/retry.ts", 1), SendAt: &later})
	wantArtifactProblem(t, "scheduled", r.StatusCode(), 422, r.ApplicationproblemJSONDefault, "schedule_cannot_anchor")
}

func TestAnAnchoredReplayWithTheSameKeyPostsOnce(t *testing.T) {
	t.Parallel()
	w := newAnchorWorld(t)
	k := key()
	send := func() *client.ReplyToThreadResponse {
		r, err := w.bob.ReplyToThreadWithResponse(context.Background(), w.woke.ThreadId, &client.ReplyToThreadParams{IdempotencyKey: k},
			client.ReplyToThreadRequest{Body: "Once.", Anchor: w.anchor("src/jobs/retry.ts", 1)})
		if err != nil || r.JSON201 == nil {
			t.Fatalf("reply: %v %s", err, r.Body)
		}
		return r
	}
	if a, b := send(), send(); a.JSON201.Id != b.JSON201.Id {
		t.Fatalf("a replay posted a second message: %s %s", a.JSON201.Id, b.JSON201.Id)
	}
	// The same key with another anchor is another request.
	r, _ := w.bob.ReplyToThreadWithResponse(context.Background(), w.woke.ThreadId, &client.ReplyToThreadParams{IdempotencyKey: k},
		client.ReplyToThreadRequest{Body: "Once.", Anchor: w.anchor("src/jobs/retry.ts", 2)})
	if r.StatusCode() != http.StatusUnprocessableEntity && r.StatusCode() != http.StatusConflict {
		t.Fatalf("a key reused for another anchor: %d %s", r.StatusCode(), r.Body)
	}
}

func TestDeletingAnAnchoredMessageClearsTheQuote(t *testing.T) {
	t.Parallel()
	w := newAnchorWorld(t)
	m := *replyAnchored(t, w.bob, w.woke.ThreadId, "Oops, wrong line.", w.anchor("src/jobs/retry.ts", 1)).JSON201
	if r, err := w.bob.DeleteMessageWithResponse(context.Background(), m.Id, &client.DeleteMessageParams{IdempotencyKey: key()}); err != nil || r.StatusCode() >= 300 {
		t.Fatalf("delete_message: %v %s", err, r.Body)
	}
	page, _ := w.carol.GetThreadWithResponse(context.Background(), w.woke.ThreadId, &client.GetThreadParams{})
	for _, got := range page.JSON200.Messages {
		if got.Id == m.Id && (got.Anchor != nil || got.Quote != nil || got.Body != "") {
			t.Fatalf("a deleted message keeps what it pointed at: %+v", got)
		}
	}
}

func TestAskAgentAboutALineMentionsYourOwnAgentAndWakesItWithoutApproval(t *testing.T) {
	t.Parallel()
	w := newAnchorWorld(t)
	before := len(withoutWakeAsks(inbox(t, w.annasAgent)))
	r := ask(t, w.anna, client.AskAgentAboutRequest{Subject: diffSubject(w, "src/jobs/retry.ts", 1), Body: ptr("Why does this retry without a delay?")})
	if r.JSON201 == nil {
		t.Fatalf("ask_agent_about: %d %s", r.StatusCode(), r.Body)
	}
	m := *r.JSON201
	if m.ThreadId != w.woke.ThreadId || m.Author.Handle != "anna" || !strings.HasPrefix(m.Body, "@anna/agent Why does this retry") ||
		m.Mentions == nil || len(*m.Mentions) != 1 || (*m.Mentions)[0].Handle != "anna/agent" {
		t.Fatalf("the question: %+v", m)
	}
	if m.Anchor == nil || m.Quote == nil || quoted(m.Quote)[0] != "+ "+retryLine {
		t.Fatalf("anchor and quote: %+v %+v", m.Anchor, m.Quote)
	}
	items := withoutWakeAsks(inbox(t, w.annasAgent))
	if len(items) != before+1 || items[0].Message.Id != m.Id {
		t.Fatalf("the agent's inbox: %v", summary(items))
	}
	// An owner's message to their own agent wakes it with no approval (ADR-0029): the item is its own trigger.
	if wake := requestWake(t, w.annasAgent, items[0].Id, client.WakeModeTalk); wake.Decision != client.WakeRuleAuto || wake.Reason != client.WakeRequestReasonOwnTrigger || wake.Ask != nil {
		t.Fatalf("wake: %+v", wake)
	}
}

func TestAskAgentAboutWithNoTextUsesTheDefaultPrompt(t *testing.T) {
	t.Parallel()
	w := newAnchorWorld(t)
	r := ask(t, w.anna, client.AskAgentAboutRequest{Subject: diffSubject(w, "src/jobs/retry.ts", 2)})
	if r.JSON201 == nil || r.JSON201.Body != "@anna/agent Please explain this." {
		t.Fatalf("default prompt: %d %s", r.StatusCode(), r.Body)
	}
}

func TestAPlainCommentMentionsNobodyAndWakesNobodyBeyondThePolicy(t *testing.T) {
	t.Parallel()
	w := newAnchorWorld(t)
	before := len(inbox(t, w.annasAgent))
	r := ask(t, w.anna, client.AskAgentAboutRequest{Subject: diffSubject(w, "src/jobs/retry.ts", 1), Body: ptr("Needs a test."), To: json.RawMessage("null")})
	if r.JSON201 == nil {
		t.Fatalf("plain comment: %d %s", r.StatusCode(), r.Body)
	}
	if m := *r.JSON201; m.Body != "Needs a test." || m.Mentions != nil || m.Anchor == nil || m.Quote == nil {
		t.Fatalf("the comment: %+v", m)
	}
	if got := len(inbox(t, w.annasAgent)); got != before {
		t.Fatalf("a comment with to: null woke Anna's agent: %d items, had %d", got, before)
	}
	// No text, nobody asked: nothing to say.
	r = ask(t, w.anna, client.AskAgentAboutRequest{Subject: diffSubject(w, "src/jobs/retry.ts", 1), To: json.RawMessage("null")})
	wantArtifactProblem(t, "empty comment", r.StatusCode(), 422, r.ApplicationproblemJSONDefault, "comment_empty")
}

func TestAskAgentAboutNamesWhoToAskAndRefusesWhoDoesNotExist(t *testing.T) {
	t.Parallel()
	w := newAnchorWorld(t)
	r := ask(t, w.anna, client.AskAgentAboutRequest{Subject: diffSubject(w, "src/jobs/retry.ts", 1), Body: ptr("Bob, your view?"), To: json.RawMessage(`"@bob"`)})
	if r.JSON201 == nil || !strings.HasPrefix(r.JSON201.Body, "@bob Bob, your view?") {
		t.Fatalf("to a handle: %d %s", r.StatusCode(), r.Body)
	}
	r = ask(t, w.anna, client.AskAgentAboutRequest{Subject: diffSubject(w, "src/jobs/retry.ts", 1), To: json.RawMessage(`"nobody-here"`)})
	wantArtifactProblem(t, "unknown recipient", r.StatusCode(), 422, r.ApplicationproblemJSONDefault, "unknown_recipient")
}

func TestAskAgentAboutAMessageQuotesItAndPostsInTheThreadAskedFor(t *testing.T) {
	t.Parallel()
	w := newAnchorWorld(t)
	// Bob's message in #ops is the subject; Anna asks about it in Carol's thread in #dev.
	r := ask(t, w.anna, client.AskAgentAboutRequest{
		Subject:  client.AskSubject{Kind: client.AskSubjectKindMessage, MessageId: &w.elsewhere.Id},
		Body:     ptr("Does this change our plan? @carol"),
		ThreadId: &w.woke.ThreadId,
	})
	if r.JSON201 == nil {
		t.Fatalf("ask about a message: %d %s", r.StatusCode(), r.Body)
	}
	m := *r.JSON201
	if m.ThreadId != w.woke.ThreadId || !strings.Contains(m.Body, "> **Bob** · "+w.elsewhere.Id) || !strings.Contains(m.Body, "> Deploy window is Friday.") {
		t.Fatalf("the message is quoted in the thread asked for: %q", m.Body)
	}
	if m.Mentions == nil || len(*m.Mentions) != 2 {
		t.Fatalf("mentions the agent and the person the asker named: %+v", m.Mentions)
	}
	// A message Anna can't read is an unknown one.
	dm, err := w.bob.PostDirectMessageWithResponse(context.Background(), w.bobCarolDM, &client.PostDirectMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "Between us, again."})
	if err != nil || dm.JSON201 == nil {
		t.Fatalf("post_direct_message: %v %s", err, dm.Body)
	}
	r = ask(t, w.anna, client.AskAgentAboutRequest{Subject: client.AskSubject{Kind: client.AskSubjectKindMessage, MessageId: &dm.JSON201.Id}})
	if r.StatusCode() != http.StatusNotFound {
		t.Fatalf("a message in someone else's conversation: %d %s", r.StatusCode(), r.Body)
	}
}

func TestAskingAboutAnAnchoredMessagePassesItsAnchorOn(t *testing.T) {
	t.Parallel()
	w := newAnchorWorld(t)
	bobs := *replyAnchored(t, w.bob, w.woke.ThreadId, "Why no delay?", w.anchor("src/jobs/retry.ts", 1)).JSON201
	r := ask(t, w.anna, client.AskAgentAboutRequest{Subject: client.AskSubject{Kind: client.AskSubjectKindMessage, MessageId: &bobs.Id}})
	if r.JSON201 == nil || r.JSON201.Anchor == nil || r.JSON201.Anchor.DiffId != w.diff.Id || r.JSON201.Quote == nil || !strings.Contains(r.JSON201.Body, "> Why no delay?") {
		t.Fatalf("the question about an anchored message: %d %s", r.StatusCode(), r.Body)
	}
}

func TestAskAgentAboutIsForPeopleAndSendsTheSameWriteOnce(t *testing.T) {
	t.Parallel()
	w := newAnchorWorld(t)
	r := ask(t, w.annasAgent, client.AskAgentAboutRequest{Subject: diffSubject(w, "src/jobs/retry.ts", 1), To: json.RawMessage(`"carol"`)})
	wantArtifactProblem(t, "agent token", r.StatusCode(), http.StatusForbidden, r.ApplicationproblemJSONDefault, "person_only")

	k := key()
	send := func() *client.AskAgentAboutResponse {
		r, err := w.anna.AskAgentAboutWithResponse(context.Background(), &client.AskAgentAboutParams{IdempotencyKey: k}, client.AskAgentAboutRequest{Subject: diffSubject(w, "src/jobs/retry.ts", 1), Body: ptr("Once.")})
		if err != nil || r.JSON201 == nil {
			t.Fatalf("ask: %v %s", err, r.Body)
		}
		return r
	}
	if a, b := send(), send(); a.JSON201.Id != b.JSON201.Id {
		t.Fatalf("a replay posted twice: %s %s", a.JSON201.Id, b.JSON201.Id)
	}
	if r := ask(t, w.anna, client.AskAgentAboutRequest{Subject: client.AskSubject{Kind: "thing"}}); r.StatusCode() != http.StatusUnprocessableEntity && r.StatusCode() != http.StatusBadRequest {
		t.Fatalf("an unknown subject kind: %d %s", r.StatusCode(), r.Body)
	}
}
