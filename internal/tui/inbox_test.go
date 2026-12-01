package tui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/martijnspitter/ai-hub/internal/client"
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
	createChannel(t, anna, "dev", "")
	mention := post(t, bob, "dev", "@anna can you review the migration?")
	dm, err := bob.CreateDirectConversationWithResponse(t.Context(), &client.CreateDirectConversationParams{IdempotencyKey: newIdempotencyKey()},
		client.CreateDirectConversationRequest{Participants: []string{"anna"}})
	if err != nil || dm.JSON201 == nil {
		t.Fatalf("dm: %v", err)
	}
	direct, err := bob.PostDirectMessageWithResponse(t.Context(), dm.JSON201.Id, &client.PostDirectMessageParams{IdempotencyKey: newIdempotencyKey()},
		client.PostMessageRequest{Body: "Lunch?"})
	if err != nil || direct.JSON201 == nil {
		t.Fatalf("direct message: %v", err)
	}

	d := newDriver(t, New(t.Context(), anna, hub, me(t, anna)))
	if got := inboxBodies(d.m.inbox); len(got) != 2 || got[0] != "Lunch?" || got[1] != mention.Body {
		t.Fatalf("inbox, newest first: %q", got)
	}
	if screen := ansi.Strip(d.m.render()); !strings.Contains(screen, "inbox 2 (i)") {
		t.Fatalf("the header shows the inbox count:\n%s", screen)
	}

	d.press("i")
	screen := ansi.Strip(d.m.render())
	for _, want := range []string{"Inbox (2)", "direct message · Bob", "mention · Bob", "Lunch?"} {
		if !strings.Contains(screen, want) {
			t.Errorf("inbox view lacks %q:\n%s", want, screen)
		}
	}
	d.press("j", "enter")
	if d.m.focus != paneThread || d.m.open == nil || d.m.open.Id != mention.ThreadId {
		t.Fatalf("enter jumps to the item's thread: focus %d open %+v", d.m.focus, d.m.open)
	}
	d.press("d")
	if got := inboxBodies(d.m.inbox); len(got) != 1 || got[0] != "Lunch?" || d.m.status != textMarkedDone {
		t.Fatalf("d marks the item done and it leaves the inbox: %q status %q", got, d.m.status)
	}

	// The direct message opens too; its thread pane says it's a direct conversation.
	d.press("esc", "enter")
	if d.m.open == nil || d.m.open.Id != direct.JSON201.ThreadId || !strings.Contains(ansi.Strip(d.m.render()), textDirect) {
		t.Fatalf("direct thread: %+v", d.m.open)
	}

	// New items arrive through the stream as inbox changes.
	post(t, bob, "dev", "@anna one more thing")
	d.send(changeMsg{Inbox: true})
	if got := inboxBodies(d.m.inbox); len(got) != 2 || got[0] != "@anna one more thing" || d.m.inbox[d.m.item].Message.Body != "Lunch?" {
		t.Fatalf("inbox refreshed, selection kept: %q selected %d", got, d.m.item)
	}

	d.press("esc", "esc")
	if d.m.inboxView || d.m.focus != paneChannels {
		t.Fatalf("esc leaves the inbox: inboxView %v focus %d", d.m.inboxView, d.m.focus)
	}
	d.press("i", "d", "d")
	if len(d.m.inbox) != 0 || !strings.Contains(ansi.Strip(d.m.render()), "Inbox zero") {
		t.Fatalf("everything done: %q", inboxBodies(d.m.inbox))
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
