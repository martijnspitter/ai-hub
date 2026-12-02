package tui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/internal/client"
	"github.com/martijnspitter/ai-hub/internal/desktopnotify"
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
