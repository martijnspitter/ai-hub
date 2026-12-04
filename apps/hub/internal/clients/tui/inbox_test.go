package tui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/desktopnotify"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func inboxBodies(items []client.InboxItem) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.Message.Body
	}
	return out
}

func TestInboxListsWhatNeedsMeJumpsToTheThreadAndMarksDone(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	bob := signIn(t, hub, "Bob", client.Credentials{})
	dev := createChannel(t, anna, "dev", "")
	mention := post(t, bob, "dev", "@anna can you review the migration?")
	direct := startDirect(t, bob, "Lunch?", "anna")

	d := newDriver(t, New(t.Context(), anna, hub, me(t, anna)))
	if got := inboxBodies(d.m.inbox); len(got) != 2 || got[0] != "Lunch?" || got[1] != mention.Body {
		t.Fatalf("inbox, newest first: %q", got)
	}
	if s := screen(d); !strings.Contains(s, "inbox 2 (i)") || !strings.Contains(s, "#dev (1)") {
		t.Fatalf("the header shows the inbox count, the sidebar unread markers:\n%s", s)
	}

	d.press("i")
	s := screen(d)
	for _, want := range []string{"Inbox (2)", "direct message · Bob", "mention · Bob", "Lunch?"} {
		if !strings.Contains(s, want) {
			t.Errorf("inbox view lacks %q:\n%s", want, s)
		}
	}
	d.press("j", "enter")
	if d.m.focus != focusChat || d.m.openID != dev.Id || d.m.selected != mention.ThreadId {
		t.Fatalf("enter jumps to the item's thread: focus %d open %q selected %q", d.m.focus, d.m.openID, d.m.selected)
	}
	if got := inboxBodies(d.m.inbox); len(got) != 1 || got[0] != "Lunch?" {
		t.Fatalf("the mention was seen, so it's done: %q", got)
	}

	// Back in the list, d marks the selected item done.
	d.press("esc", "esc")
	if d.m.focus != focusList || !d.m.inboxView {
		t.Fatalf("esc unselects the thread, then back to the inbox: focus %d", d.m.focus)
	}
	d.press("d")
	if len(d.m.inbox) != 0 || d.m.status != textMarkedDone || !strings.Contains(screen(d), "Inbox zero") {
		t.Fatalf("d marks the item done: %q status %q", inboxBodies(d.m.inbox), d.m.status)
	}

	// New items arrive through the stream as inbox changes; they stay while you're not in their conversation.
	reply(t, bob, direct.ThreadId, "@anna one more thing")
	d.send(changeMsg{Inbox: true})
	if got := inboxBodies(d.m.inbox); len(got) != 1 || got[0] != "@anna one more thing" {
		t.Fatalf("inbox refreshed: %q", got)
	}
	d.press("enter")
	if d.m.openID != direct.ChannelId || d.m.selected != direct.ThreadId || len(d.m.inbox) != 0 {
		t.Fatalf("the reply's thread opens with its replies, and is done: open %q inbox %q", d.m.openID, inboxBodies(d.m.inbox))
	}
	if !strings.Contains(screen(d), "one more thing") {
		t.Fatalf("the selected thread shows its replies:\n%s", screen(d))
	}
	d.press("esc", "esc", "i")
	if d.m.inboxView || d.m.focus != focusList {
		t.Fatalf("i leaves the inbox: inboxView %v focus %d", d.m.inboxView, d.m.focus)
	}
}

func TestStreamReportsInboxChanges(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	bob := signIn(t, hub, "Bob", client.Credentials{})
	createChannel(t, anna, "dev", "")

	ctx, cancel := context.WithCancel(t.Context())
	changes := make(chan Change, 16)
	done := make(chan error, 1)
	go func() {
		done <- NewStream(anna.(*client.ClientWithResponses)).Run(ctx, func(c Change) { changes <- c })
	}()
	t.Cleanup(func() {
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Errorf("Run returned %v, want context.Canceled", err)
		}
	})
	time.Sleep(200 * time.Millisecond) // let it connect; it starts from the head

	post(t, bob, "dev", "@anna ping")
	for {
		if c := nextChange(t, changes); c.Inbox {
			if c != (Change{Inbox: true}) {
				t.Fatalf("an inbox change only asks for the inbox: %+v", c)
			}
			return
		}
	}
}

// recordingNotifier records the desktop notifications the TUI raises.
type recordingNotifier struct {
	shown []desktopnotify.Notification
	err   error
}

func (r *recordingNotifier) Notify(_ context.Context, n desktopnotify.Notification) error {
	r.shown = append(r.shown, n)
	return r.err
}

func TestNewInboxItemsRaiseADesktopNotification(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	bob := signIn(t, hub, "Bob", client.Credentials{})
	createChannel(t, anna, "dev", "")
	post(t, bob, "dev", "@anna waiting before the TUI started")

	notifier := &recordingNotifier{}
	m := New(t.Context(), anna, hub, me(t, anna))
	m.notifier = notifier
	d := newDriver(t, m)
	if len(d.m.inbox) != 1 || len(notifier.shown) != 0 {
		t.Fatalf("what waited before the TUI started doesn't notify: inbox %d, shown %+v", len(d.m.inbox), notifier.shown)
	}

	startDirect(t, bob, "Lunch?\nAt noon.", "anna")
	d.send(changeMsg{Inbox: true})
	want := []desktopnotify.Notification{{Title: "Bob sent you a message", Body: "Lunch?\nAt noon."}}
	if len(notifier.shown) != 1 || notifier.shown[0] != want[0] {
		t.Fatalf("a new item notifies once: %+v", notifier.shown)
	}
	d.send(changeMsg{Inbox: true})
	if len(notifier.shown) != 1 {
		t.Fatalf("an item notifies only once: %+v", notifier.shown)
	}

	notifier.err = errors.New("notify-send: exit status 1")
	post(t, bob, "dev", "@anna and one more")
	d.send(changeMsg{Inbox: true})
	if len(notifier.shown) != 2 || !d.m.isError || !strings.Contains(d.m.status, "desktop notification failed") {
		t.Fatalf("a failed notification shows in the status line: shown %d status %q", len(notifier.shown), d.m.status)
	}
}

func TestWithoutNotifierNothingNotifies(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	bob := signIn(t, hub, "Bob", client.Credentials{})
	d := newDriver(t, New(t.Context(), anna, hub, me(t, anna)))
	startDirect(t, bob, "Lunch?", "anna")
	d.send(changeMsg{Inbox: true})
	if len(d.m.inbox) != 1 || d.m.isError {
		t.Fatalf("the item arrives without a notifier: inbox %d, status %q", len(d.m.inbox), d.m.status)
	}
}

func createAsk(t *testing.T, api client.ClientWithResponsesInterface, req client.CreateAskRequest) client.Ask {
	t.Helper()
	resp, err := api.CreateAskWithResponse(t.Context(), &client.CreateAskParams{IdempotencyKey: newIdempotencyKey()}, req)
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("create_ask: %v %s", err, resp.Body)
	}
	return *resp.JSON201
}

func askState(t *testing.T, api client.ClientWithResponsesInterface, id string) client.Ask {
	t.Helper()
	resp, err := api.GetAskWithResponse(t.Context(), id, &client.GetAskParams{})
	if err != nil || resp.JSON200 == nil {
		t.Fatalf("get_ask: %v %s", err, resp.Body)
	}
	return *resp.JSON200
}

func TestAsksAreAnsweredFromTheInboxWithKeys(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	annasAgent := signInAgent(t, hub, "Anna", client.Credentials{})
	bob := signIn(t, hub, "Bob", client.Credentials{})
	choice := createAsk(t, bob, client.CreateAskRequest{
		Kind: client.CreateAskKindChoice, Question: "Postgres or SQLite?", For: []string{"anna"}, Options: &[]string{"Postgres", "SQLite"},
	})
	approve := createAsk(t, annasAgent, client.CreateAskRequest{Kind: client.CreateAskKindApprove, Question: "May I merge #12?", For: []string{"anna"}})

	d := newDriver(t, New(t.Context(), anna, hub, me(t, anna)))
	d.press("i")
	if s := screen(d); !strings.Contains(s, "ask · Anna's agent") || !strings.Contains(s, "May I merge #12?") ||
		!strings.Contains(d.m.status, "a approve · x deny") {
		t.Fatalf("the inbox shows the ask and how to answer it (status %q):\n%s", d.m.status, s)
	}

	// An answer waits for y; anything else cancels it.
	d.press("x")
	if d.m.answering == nil || !strings.Contains(d.m.status, `Answer "deny" to Anna's agent's ask?`) {
		t.Fatalf("x asks to confirm: %q", d.m.status)
	}
	d.press("n")
	if d.m.answering != nil || d.m.status != textAnswerCancelled || askState(t, anna, approve.Id).State != client.AskStateOpen {
		t.Fatalf("n cancels: %q", d.m.status)
	}
	d.press("a", "y")
	if got := askState(t, anna, approve.Id); got.State != client.AskStateAnswered || *got.Answer != "approve" || d.m.status != `Answered "approve"` {
		t.Fatalf("a, y approves: %+v %q", got, d.m.status)
	}
	if got := inboxBodies(d.m.inbox); len(got) != 1 || got[0] != "Postgres or SQLite?" {
		t.Fatalf("the answered ask leaves the inbox: %q", got)
	}

	// A choice by its number.
	d.press("k")
	if !strings.Contains(d.m.status, "1 Postgres · 2 SQLite") {
		t.Fatalf("a choice ask shows its options: %q", d.m.status)
	}
	d.press("a") // not an option of a choice ask
	if d.m.answering != nil {
		t.Fatal("a doesn't answer a choice ask")
	}
	d.press("2", "y")
	if got := askState(t, anna, choice.Id); *got.Answer != "SQLite" || len(d.m.inbox) != 0 {
		t.Fatalf("2, y picks SQLite: %+v, inbox %q", got, inboxBodies(d.m.inbox))
	}
}

// An approval card (#90) shows in the chat with its text version, and the person asked answers it with keys on the
// selected thread; an answer that can't be undone says so before y.
func TestAnApprovalCardIsAnsweredInTheChat(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	annasAgent := signInAgent(t, hub, "Anna", client.Credentials{})
	dev := createChannel(t, anna, "dev", "")
	root := post(t, anna, "dev", "Release day")
	ask := createAsk(t, annasAgent, client.CreateAskRequest{
		Kind: client.CreateAskKindApprove, Question: "May I deploy?", For: []string{"anna"}, ThreadId: &root.ThreadId,
		Consequence: ptrTo("Deploys v2 to production."), Irreversible: ptrTo(true),
	})

	d := newDriver(t, New(t.Context(), anna, hub, me(t, anna)))
	d.press("j", "enter")
	d.send(changeMsg{ChannelID: dev.Id, ThreadID: root.ThreadId})
	if s := screen(d); !strings.Contains(s, "Approval · open") || !strings.Contains(s, "hub ask answer "+ask.Id) {
		t.Fatalf("the chat shows the card:\n%s", s)
	}
	d.press("esc", "k")
	if d.m.selected != root.ThreadId || !strings.Contains(d.m.status, "a approve · x deny") {
		t.Fatalf("selecting the thread shows the answer keys: %q %q", d.m.selected, d.m.status)
	}
	d.press("a")
	if d.m.answering == nil || !strings.Contains(d.m.status, "can't be undone") {
		t.Fatalf("a asks to confirm, saying it can't be undone: %q", d.m.status)
	}
	d.press("y")
	if got := askState(t, anna, ask.Id); got.State != client.AskStateAnswered || *got.Answer != "approve" {
		t.Fatalf("a, y approves: %+v %q", got, d.m.status)
	}
	d.send(changeMsg{ChannelID: dev.Id, ThreadID: root.ThreadId})
	if s := screen(d); !strings.Contains(s, "Approval · answered") {
		t.Fatalf("the card shows the answer:\n%s", s)
	}
	d.press("a")
	if d.m.answering != nil {
		t.Fatal("an answered card takes no keys")
	}
}

func ptrTo[T any](v T) *T { return &v }
