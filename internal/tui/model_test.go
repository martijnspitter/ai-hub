package tui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/martijnspitter/ai-hub/internal/client"
)

func bodies(msgs []client.Message) []string {
	out := make([]string, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, m.Body)
	}
	return out
}

func TestNavigateChannelsAndThreads(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	agent := signIn(t, hub, "Anna", client.Credentials{ActAs: "agent", Harness: "pi", Label: "#50 TUI"})
	dev := createChannel(t, anna, "dev", "Building the hub with the hub")
	createChannel(t, anna, "ops", "")
	first := post(t, anna, "dev", "First thread")
	reply(t, agent, first.ThreadId, "On it.\nPlan: three panes.")
	post(t, anna, "dev", "Second thread")
	post(t, anna, "ops", "Deploy notes")

	d := newDriver(t, New(t.Context(), anna, hub, me(t, anna)))
	if len(d.m.channels) != 2 || d.m.selectedChannelID() != dev.Id {
		t.Fatalf("channels: %+v selected %q", d.m.channels, d.m.selectedChannelID())
	}
	// Threads come latest activity first, like `hub read dev`.
	if len(d.m.threads) != 2 || d.m.threads[0].Root.Body != "Second thread" {
		t.Fatalf("threads of dev: %+v", d.m.threads)
	}

	d.press("j")
	if d.m.channels[d.m.channel].Name != "ops" || len(d.m.threads) != 1 || d.m.threads[0].Root.Body != "Deploy notes" {
		t.Fatalf("after j: channel %d threads %+v", d.m.channel, d.m.threads)
	}
	d.press("k", "j", "j") // clamps at the ends
	if d.m.channels[d.m.channel].Name != "ops" {
		t.Fatalf("selection should clamp at the last channel")
	}
	d.press("up", "enter")
	if d.m.focus != paneThreads {
		t.Fatalf("enter on a channel focuses its threads, focus %d", d.m.focus)
	}
	d.press("down", "enter")
	if d.m.focus != paneThread || d.m.open == nil || d.m.open.Id != first.ThreadId {
		t.Fatalf("enter on a thread opens it: focus %d open %+v", d.m.focus, d.m.open)
	}
	if got := bodies(d.m.messages); len(got) != 2 || got[0] != "First thread" {
		t.Fatalf("thread messages, oldest first: %q", got)
	}

	screen := ansi.Strip(d.m.render())
	for _, want := range []string{"#dev", "#ops", "acting as Anna (@anna)", "Anna's agent (@anna/agent) · pi · #50 TUI", "Plan: three panes.", "1 reply"} {
		if !strings.Contains(screen, want) {
			t.Errorf("screen lacks %q:\n%s", want, screen)
		}
	}

	d.press("tab")
	if d.m.focus != paneChannels {
		t.Fatalf("tab wraps around to the channels, focus %d", d.m.focus)
	}
	d.press("shift+tab", "esc")
	if d.m.focus != paneThreads {
		t.Fatalf("shift+tab then esc: focus %d", d.m.focus)
	}
	d.press("?")
	if !d.m.help || !strings.Contains(ansi.Strip(d.m.render()), "ctrl+s") {
		t.Fatal("? shows the help with the send key")
	}
	d.press("?")
	if d.m.help {
		t.Fatal("? closes the help")
	}
	if _, cmd := d.m.Update(keyPress("q")); cmd == nil {
		t.Fatal("q quits")
	} else if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("q quits")
	}
}

func TestPostThreadAndReplyAsAgent(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	createChannel(t, anna, "dev", "")
	agent := signIn(t, hub, "Anna", client.Credentials{ActAs: "agent", Harness: "pi", Label: "#50 TUI"})

	d := newDriver(t, New(t.Context(), agent, hub, me(t, agent)))
	d.press("r")
	if d.m.compose != composeNone || !strings.Contains(d.m.status, "Open a thread") {
		t.Fatalf("r without an open thread: compose %d status %q", d.m.compose, d.m.status)
	}

	d.press("n")
	if d.m.compose != composeThread {
		t.Fatal("n opens the new-thread box")
	}
	d.press("ctrl+s")
	if !d.m.isError && d.m.status != textEmptyMessage || d.m.sending {
		t.Fatalf("empty text is not sent: %q", d.m.status)
	}
	d.typeText("Starting on #50.\nPlan: panes.")
	d.press("ctrl+s")
	if d.m.compose != composeNone || d.m.open == nil || d.m.focus != paneThread {
		t.Fatalf("after send: compose %d open %+v status %q", d.m.compose, d.m.open, d.m.status)
	}
	if got := bodies(d.m.messages); len(got) != 1 || got[0] != "Starting on #50.\nPlan: panes." {
		t.Fatalf("new thread: %q", got)
	}
	if d.m.messages[0].Author.Handle != "anna/agent" || len(d.m.threads) != 1 {
		t.Fatalf("posted as %q, threads %d", d.m.messages[0].Author.Handle, len(d.m.threads))
	}

	d.press("r")
	if d.m.compose != composeReply {
		t.Fatal("r opens the reply box")
	}
	d.typeText("Done.")
	d.press("ctrl+s")
	if got := bodies(d.m.messages); len(got) != 2 || got[1] != "Done." || d.m.status != textReplied {
		t.Fatalf("after reply: %q status %q", got, d.m.status)
	}
	if d.m.threads[0].ReplyCount != 1 {
		t.Fatalf("thread list refreshed after the reply: %+v", d.m.threads[0])
	}

	d.press("r")
	d.typeText("never mind")
	d.press("esc")
	if d.m.compose != composeNone || len(d.m.messages) != 2 {
		t.Fatal("esc cancels without sending")
	}
}

func TestProblemsShowInTheStatusLine(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	createChannel(t, anna, "dev", "")

	d := newDriver(t, New(t.Context(), anna, hub, me(t, anna)))
	secret := strings.Join([]string{"gh", "p_", strings.Repeat("Zq8Xv2Lm9T", 4)[:36]}, "")
	d.press("n")
	d.typeText("token " + secret)
	d.press("ctrl+s")
	key := d.m.sentKey
	if !d.m.isError || !strings.Contains(d.m.status, "secret_detected") || d.m.hint == "" {
		t.Fatalf("secret: status %q hint %q", d.m.status, d.m.hint)
	}
	if d.m.compose != composeThread || d.m.input.Value() != "token "+secret || d.m.sending {
		t.Fatal("a rejected send keeps the text to fix it")
	}
	if strings.Contains(d.m.status+d.m.hint, secret) {
		t.Fatal("the secret must not be echoed in the status line")
	}
	if screen := ansi.Strip(d.m.render()); !strings.Contains(screen, "secret_detected") || !strings.Contains(screen, "hint: ") {
		t.Fatalf("status line:\n%s", screen)
	}
	d.press("ctrl+s")
	if d.m.sentKey != key {
		t.Fatal("retrying the same text reuses the Idempotency-Key")
	}
	d.press("esc")

	// A thread that doesn't exist.
	next, cmd := d.m.openThread("msg_01h455vb4pex5vsknk084sn02q")
	d.m = next.(Model)
	d.run(cmd)
	if !d.m.isError || !strings.Contains(d.m.status, "not_found") && !strings.Contains(d.m.status, "404") {
		t.Fatalf("missing thread: %q", d.m.status)
	}

	// A hub that isn't there.
	gone, err := client.NewClientWithResponses("http://127.0.0.1:9/v1")
	if err != nil {
		t.Fatal(err)
	}
	d = newDriver(t, New(t.Context(), gone, "http://127.0.0.1:9", client.Me{}))
	if !d.m.isError || !strings.Contains(d.m.status, "cannot reach hub") {
		t.Fatalf("unreachable: %q", d.m.status)
	}
}

func TestChangesRefetchWhatIsOnScreen(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	bob := signIn(t, hub, "Bob", client.Credentials{})
	dev := createChannel(t, anna, "dev", "")
	root := post(t, anna, "dev", "Hello")

	d := newDriver(t, New(t.Context(), anna, hub, me(t, anna)))
	d.press("tab", "enter")
	if d.m.open == nil {
		t.Fatal("thread should be open")
	}

	reply(t, bob, root.ThreadId, "Hi Anna")
	post(t, bob, "dev", "Another topic")
	createChannel(t, bob, "ops", "")
	d.send(changeMsg{ChannelID: dev.Id})
	if got := bodies(d.m.messages); len(got) != 2 || got[1] != "Hi Anna" {
		t.Fatalf("open thread refreshed: %q", got)
	}
	if len(d.m.threads) != 2 || d.m.threads[d.m.thread].Id != root.ThreadId {
		t.Fatalf("thread list refreshed, selection kept on the same thread: %+v sel %d", d.m.threads, d.m.thread)
	}
	if len(d.m.channels) != 2 {
		t.Fatalf("channel list refreshed: %+v", d.m.channels)
	}

	d.send(changeMsg{Err: errors.New("connection refused")})
	if !d.m.isError || !strings.Contains(d.m.status, "updates paused") {
		t.Fatalf("updates error: %q", d.m.status)
	}
	d.send(changeMsg{})
	if d.m.status != "" {
		t.Fatalf("recovered updates clear the error: %q", d.m.status)
	}
}

func TestThreadTouched(t *testing.T) {
	m := Model{openID: "msg_a", open: &client.Thread{Id: "msg_a", ChannelId: "spc_1"}}
	cases := []struct {
		c    Change
		want bool
	}{
		{Change{}, true},
		{Change{ChannelID: "spc_1"}, true},
		{Change{ChannelID: "spc_2"}, false},
		{Change{ChannelID: "spc_1", ThreadID: "msg_a"}, true},
		{Change{ChannelID: "spc_1", ThreadID: "msg_b"}, false},
	}
	for _, tc := range cases {
		if got := m.threadTouched(tc.c); got != tc.want {
			t.Errorf("%+v: got %v", tc.c, got)
		}
	}
}

func TestSanitizeDropsEscapeSequences(t *testing.T) {
	if got := sanitize("a\x1b[2Jb\tc\nd\x07"); got != "a[2Jb c\nd" {
		t.Fatalf("got %q", got)
	}
}
