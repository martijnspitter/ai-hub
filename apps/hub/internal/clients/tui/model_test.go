package tui

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func bodies(msgs []client.Message) []string {
	out := make([]string, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, m.Body)
	}
	return out
}

func rootBodies(threads []client.Thread) []string {
	out := make([]string, 0, len(threads))
	for _, t := range threads {
		out = append(out, t.Root.Body)
	}
	return out
}

func screen(d *driver) string {
	return ansi.Strip(d.m.render())
}

func TestConversationsFirstThenChannels(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	bob := signIn(t, hub, "Bob", client.Credentials{})
	createChannel(t, anna, "dev", "Building the hub with the hub")
	createChannel(t, anna, "ops", "")
	lunch := startDirect(t, bob, "Lunch?", "anna")

	d := newDriver(t, New(t.Context(), anna, hub, me(t, anna)))
	entries := d.m.entries()
	labels := make([]string, 0, len(entries))
	for _, e := range entries {
		labels = append(labels, e.label)
	}
	if strings.Join(labels, "|") != "Anna's agent|Bob|#dev|#ops" || !entries[0].self || entries[0].id != "" {
		t.Fatalf("own agent first (not started yet), then conversations, then channels: %q %+v", labels, entries[0])
	}
	if !d.m.openSelf || d.m.focus != focusList {
		t.Fatalf("the conversation with your own agent opens first: %+v", d.m.openSelf)
	}
	s := screen(d)
	for _, want := range []string{"Direct", "Channels", "Bob (1)", "#ops", "Message Anna's agent", textNoMessages, "acting as Anna (@anna)"} {
		if !strings.Contains(s, want) {
			t.Errorf("screen lacks %q:\n%s", want, s)
		}
	}

	d.press("j")
	if d.m.openID != lunch.ChannelId || len(d.m.threads) != 1 || d.m.threads[0].Root.Body != "Lunch?" {
		t.Fatalf("moving opens the conversation: open %q threads %q", d.m.openID, rootBodies(d.m.threads))
	}
	if len(d.m.inbox) != 1 {
		t.Fatal("only selecting a conversation doesn't mark its inbox items done")
	}
	d.press("enter")
	if d.m.focus != focusInput || len(d.m.inbox) != 0 {
		t.Fatalf("entering the conversation marks what it shows done: focus %d inbox %d", d.m.focus, len(d.m.inbox))
	}
	if s := screen(d); strings.Contains(s, "Bob (1)") || !strings.Contains(s, "Bob · @anna @bob") && !strings.Contains(s, "Bob · @bob @anna") {
		t.Errorf("unread marker gone, title names the participants:\n%s", s)
	}

	d.press("esc", "esc")
	if d.m.focus != focusList {
		t.Fatalf("esc leaves the input, then the chat: focus %d", d.m.focus)
	}
	d.press("j", "j", "j") // clamps at the last entry
	if e, _ := d.m.openEntry(); e.label != "#ops" {
		t.Fatalf("open %+v", e)
	}
	if !strings.Contains(screen(d), "#ops") {
		t.Fatal("channel title")
	}
	d.press("?")
	if !d.m.help || !strings.Contains(screen(d), "shift+enter") {
		t.Fatal("? shows the help with the newline keys")
	}
	d.press("?")
	if _, cmd := d.m.Update(keyPress("q")); cmd == nil {
		t.Fatal("q quits")
	} else if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("q quits")
	}
}

// TestChatWithOwnAgent is the acceptance of #66: open the chat with your agent, send a multi-line message, and see
// the agent's reply appear live.
func TestChatWithOwnAgent(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	agent := signInAgent(t, hub, "Anna", client.Credentials{Harness: "pi", Label: "#66 TUI chat"})

	d := newDriver(t, New(t.Context(), anna, hub, me(t, anna)))
	d.press("enter")
	if d.m.focus != focusInput {
		t.Fatalf("enter writes in the open conversation: focus %d", d.m.focus)
	}
	d.press("enter")
	if d.m.status != textEmptyMessage {
		t.Fatalf("empty text is not sent: %q", d.m.status)
	}
	d.typeText("Can you check **#66**?")
	d.press("shift+enter")
	d.typeText("Two lines,")
	d.press("alt+enter")
	d.typeText("three")
	d.press("ctrl+j")
	d.typeText("four.")
	d.press("enter")
	want := "Can you check **#66**?\nTwo lines,\nthree\nfour."
	if d.m.openID == "" || d.m.entries()[0].id != d.m.openID || len(d.m.threads) != 1 || d.m.threads[0].Root.Body != want {
		t.Fatalf("the first message starts the conversation: open %q threads %q status %q", d.m.openID, rootBodies(d.m.threads), d.m.status)
	}
	if d.m.input.Value() != "" || d.m.focus != focusInput || d.m.isError {
		t.Fatalf("after sending the composer is empty and stays focused: %q %d %q", d.m.input.Value(), d.m.focus, d.m.status)
	}
	thread := d.m.threads[0].Id

	// The agent is pinged without being mentioned: a DM reaches every participant but its author.
	inbox, err := agent.ListInboxWithResponse(t.Context(), &client.ListInboxParams{})
	if err != nil || inbox.JSON200 == nil || len(inbox.JSON200.Data) != 1 || inbox.JSON200.Data[0].Kind != client.InboxItemKindDM {
		t.Fatalf("the agent's inbox has the DM: %v %s", err, inbox.Body)
	}

	reply(t, agent, thread, "On it: `make check` is **green**.\n- one\n- two")
	d.send(changeMsg{ChannelID: d.m.openID, ThreadID: thread})
	if got := bodies(d.m.messages[thread]); len(got) != 2 {
		t.Fatalf("the reply arrives live, inline under the message: %q", got)
	}
	s := screen(d)
	for _, want := range []string{"Anna's agent (@anna/agent) · pi · #66 TUI chat", "On it: make check is green.", "• one", "Can you check #66?"} {
		if !strings.Contains(s, want) {
			t.Errorf("chat lacks %q:\n%s", want, s)
		}
	}

	// Reply in the thread: leave the input, select the thread, write.
	d.press("esc", "k")
	if d.m.selected != thread {
		t.Fatalf("k selects the newest thread: %q", d.m.selected)
	}
	d.press("enter")
	d.typeText("Thanks!")
	d.press("enter")
	if got := bodies(d.m.messages[thread]); len(got) != 3 || got[2] != "Thanks!" || len(d.m.threads) != 1 {
		t.Fatalf("replied in the thread: %q", got)
	}
	if !strings.Contains(screen(d), "Reply in thread: Can you check") {
		t.Fatalf("the composer says where it replies:\n%s", screen(d))
	}

	// esc unselects the thread: the next message starts a new one.
	d.press("esc", "esc")
	if d.m.selected != "" || d.m.focus != focusChat {
		t.Fatalf("esc in the chat unselects: %q focus %d", d.m.selected, d.m.focus)
	}
	d.press("enter")
	d.typeText("Next topic")
	d.press("enter")
	if got := rootBodies(d.m.timeline()); len(got) != 2 || got[1] != "Next topic" {
		t.Fatalf("a new top-level message, newest last: %q", got)
	}
}

func TestNewConversationWithAutocomplete(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	signIn(t, hub, "Bob", client.Credentials{})

	d := newDriver(t, New(t.Context(), anna, hub, me(t, anna)))
	d.press("c")
	if !d.m.starting || d.m.focus != focusInput {
		t.Fatal("c asks who to talk to")
	}
	d.press("enter")
	if d.m.status != textNoHandles {
		t.Fatalf("nobody named: %q", d.m.status)
	}
	d.typeText("@nobody")
	d.press("enter")
	if !d.m.isError || !strings.Contains(d.m.status, "actor_not_found") || d.m.hint == "" || !d.m.starting {
		t.Fatalf("unknown handle: %q hint %q", d.m.status, d.m.hint)
	}
	for range "@nobody" {
		d.press("backspace")
	}

	d.typeText("@bo")
	if len(d.m.suggestions) != 2 || d.m.suggestions[0].handle != "bob" || d.m.suggestions[1].handle != "bob/agent" {
		t.Fatalf("suggestions for @bo: %+v", d.m.suggestions)
	}
	if !strings.Contains(screen(d), "@bob/agent") {
		t.Fatalf("suggestions show under the input:\n%s", screen(d))
	}
	d.press("down", "tab")
	d.typeText("bo") // handles may leave out the @
	d.press("tab")
	if d.m.handles.Value() != "@bob/agent bob " {
		t.Fatalf("completed handles: %q", d.m.handles.Value())
	}
	d.press("enter")
	if d.m.starting || d.m.focus != focusInput || !d.m.openDirect || d.m.openID == "" {
		t.Fatalf("the new conversation opens with the composer focused: starting %v focus %d open %q status %q", d.m.starting, d.m.focus, d.m.openID, d.m.status)
	}
	if e, _ := d.m.openEntry(); e.label != "Bob, Bob's agent" && e.label != "Bob's agent, Bob" {
		t.Fatalf("listed by its participants: %+v", e)
	}

	// @ autocomplete in the composer; esc closes the suggestions first.
	d.typeText("hi @an")
	if len(d.m.suggestions) == 0 || d.m.suggestions[0].handle != "anna" {
		t.Fatalf("suggestions for @an: %+v", d.m.suggestions)
	}
	d.press("esc")
	if d.m.suggestions != nil || d.m.focus != focusInput {
		t.Fatal("esc closes the suggestions and keeps writing")
	}
	d.press("backspace", "backspace", "backspace")
	d.typeText("@bob/a")
	d.press("enter") // completes
	d.typeText("see this")
	d.press("enter") // sends
	if got := rootBodies(d.m.threads); len(got) != 1 || got[0] != "hi @bob/agent see this" {
		t.Fatalf("sent with the completed mention: %q (status %q)", got, d.m.status)
	}

	// Starting a conversation that exists continues it.
	d.press("esc", "c")
	d.typeText("bob/agent bob")
	open := d.m.openID
	d.press("esc", "enter") // esc closes the suggestions for bob, enter opens
	if d.m.openID != open || len(d.m.conversations) != 1 {
		t.Fatalf("same participants, same conversation: %q vs %q", d.m.openID, open)
	}
}

func TestProblemsShowInTheStatusLine(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	createChannel(t, anna, "dev", "")

	d := newDriver(t, New(t.Context(), anna, hub, me(t, anna)))
	d.press("j", "enter")
	secret := strings.Join([]string{"gh", "p_", strings.Repeat("Zq8Xv2Lm9T", 4)[:36]}, "")
	d.typeText("token " + secret)
	d.press("enter")
	key := d.m.sentKey
	if !d.m.isError || !strings.Contains(d.m.status, "secret_detected") || d.m.hint == "" {
		t.Fatalf("secret: status %q hint %q", d.m.status, d.m.hint)
	}
	if d.m.input.Value() != "token "+secret || d.m.sending {
		t.Fatal("a rejected send keeps the text to fix it")
	}
	if strings.Contains(d.m.status+d.m.hint, secret) {
		t.Fatal("the secret must not be echoed in the status line")
	}
	if s := screen(d); !strings.Contains(s, "secret_detected") || !strings.Contains(s, "hint: ") {
		t.Fatalf("status line:\n%s", s)
	}
	d.press("enter")
	if d.m.sentKey != key {
		t.Fatal("retrying the same text reuses the Idempotency-Key")
	}

	// A thread that doesn't exist.
	d.run(loadSpace(t.Context(), anna, d.m.openID, false, threadsPage, nil, []string{"msg_01h455vb4pex5vsknk084sn02q"}))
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
	d.press("j", "enter")
	if d.m.openID != dev.Id || len(d.m.threads) != 1 {
		t.Fatalf("#dev should be open: %q", rootBodies(d.m.threads))
	}

	reply(t, bob, root.ThreadId, "Hi Anna")
	post(t, bob, "dev", "Another topic")
	createChannel(t, bob, "ops", "")
	startDirect(t, bob, "psst", "anna")
	d.send(changeMsg{ChannelID: dev.Id})
	if got := bodies(d.m.messages[root.ThreadId]); len(got) != 2 || got[1] != "Hi Anna" {
		t.Fatalf("replies of recent threads show inline: %q", got)
	}
	if got := rootBodies(d.m.timeline()); len(got) != 2 || got[0] != "Hello" || got[1] != "Another topic" {
		t.Fatalf("chat refreshed, oldest first: %q", got)
	}
	if len(d.m.channels) != 2 || len(d.m.conversations) != 1 {
		t.Fatalf("sidebar refreshed: %d channels %d conversations", len(d.m.channels), len(d.m.conversations))
	}
	if e, _ := d.m.openEntry(); e.id != dev.Id || d.m.entries()[d.m.entry].id != dev.Id {
		t.Fatalf("the selection stays on #dev while the sidebar changes: %+v", e)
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

func TestSanitizeShowsEscapeSequencesAndBidiControls(t *testing.T) {
	if got := sanitize("a\x1b[2Jb\tc\nd\x07 \u202enimda"); got != "a<U+001B>[2Jb c\nd<U+0007> <U+202E>nimda" {
		t.Fatalf("got %q", got)
	}
}

// The chat shows the latest page of threads; pgup at the top, or k on the oldest thread, loads older ones (#108).
func TestOlderThreadsLoadPageByPage(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	dev := createChannel(t, anna, "dev", "")
	createChannel(t, anna, "ops", "")
	total := threadsPage + 5
	for i := 1; i <= total; i++ {
		post(t, anna, "dev", fmt.Sprintf("Thread %d", i))
	}
	chatText := func(d *driver) string {
		lines, _ := d.m.chatLines(80)
		return ansi.Strip(strings.Join(lines, "\n"))
	}

	d := newDriver(t, New(t.Context(), anna, hub, me(t, anna)))
	d.press("j", "shift+tab")
	if d.m.openID != dev.Id || d.m.focus != focusChat {
		t.Fatalf("#dev should be open with the chat focused: %q focus %d", d.m.openID, d.m.focus)
	}
	if got := rootBodies(d.m.timeline()); len(got) != threadsPage || got[0] != "Thread 6" || !d.m.olderThreads {
		t.Fatalf("the latest page first, and the hub has older threads: %d threads from %q, older %v", len(got), got[0], d.m.olderThreads)
	}
	if !strings.HasPrefix(chatText(d), textOlderThreads) {
		t.Fatalf("the top of the chat says how to load older threads:\n%s", chatText(d))
	}

	// pgup scrolls; at the top it loads the older threads, which go above what is on screen.
	for range 100 {
		if len(d.m.threads) > threadsPage {
			break
		}
		d.press("pgup")
	}
	if got := rootBodies(d.m.timeline()); len(got) != total || got[0] != "Thread 1" || d.m.olderThreads {
		t.Fatalf("pgup at the top loads the rest: %d threads from %q, older %v", len(got), got[0], d.m.olderThreads)
	}
	if strings.Contains(chatText(d), textOlderThreads) {
		t.Fatalf("no older threads left, no hint:\n%s", chatText(d))
	}
	d.send(changeMsg{ChannelID: dev.Id})
	if len(d.m.threads) != total {
		t.Fatalf("a live change keeps the older threads: %d", len(d.m.threads))
	}

	// Another conversation and back: the latest page again. k past the oldest thread loads the older ones too.
	d.press("h", "j", "k", "shift+tab")
	if d.m.openID != dev.Id || len(d.m.threads) != threadsPage {
		t.Fatalf("reopened #dev with the latest page: %q %d", d.m.openID, len(d.m.threads))
	}
	for range threadsPage {
		d.press("k")
	}
	if d.m.selected != d.m.timeline()[0].Id || len(d.m.threads) != threadsPage {
		t.Fatalf("k walks up to the oldest thread loaded: %q, %d threads", d.m.selected, len(d.m.threads))
	}
	oldest := d.m.selected
	d.press("k")
	if got := rootBodies(d.m.timeline()); len(got) != total || d.m.selected != oldest {
		t.Fatalf("k on the oldest thread loads older ones and keeps the selection: %d threads, selected %q", len(got), d.m.selected)
	}
	d.press("k")
	if d.m.timeline()[d.m.threadIndex(oldest)-1].Id != d.m.selected {
		t.Fatalf("k then moves into the older threads: %q", d.m.selected)
	}
}

func TestADeletedMessageShowsAsATombstone(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	bob := signIn(t, hub, "Bob", client.Credentials{})
	dev := createChannel(t, anna, "dev", "")
	root := post(t, anna, "dev", "Hello")
	oops := reply(t, bob, root.ThreadId, "posted by mistake")

	d := newDriver(t, New(t.Context(), anna, hub, me(t, anna)))
	d.press("j", "enter")
	if got := bodies(d.m.messages[root.ThreadId]); len(got) != 2 || got[1] != "posted by mistake" {
		t.Fatalf("before the deletion: %q", got)
	}
	r, err := bob.DeleteMessageWithResponse(t.Context(), oops.Id, &client.DeleteMessageParams{IdempotencyKey: "del-1"})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("delete_message: %v %s", err, r.Body)
	}
	// What the stream sends for message.deleted: the thread's activity didn't move, but it is fetched again.
	d.send(changeMsg{ChannelID: dev.Id, ThreadID: root.ThreadId})
	msgs := d.m.messages[root.ThreadId]
	if len(msgs) != 2 || msgs[1].DeletedAt == nil {
		t.Fatalf("after the deletion: %q", bodies(msgs))
	}
	if s := screen(d); strings.Contains(s, "posted by mistake") || !strings.Contains(s, "message deleted by Bob") {
		t.Fatalf("the chat should show the tombstone:\n%s", s)
	}
}

// An edited message changes in place, marked edited (#87).
func TestAnEditedMessageChangesInPlace(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	bob := signIn(t, hub, "Bob", client.Credentials{})
	dev := createChannel(t, anna, "dev", "")
	root := post(t, anna, "dev", "Hello")
	status := reply(t, bob, root.ThreadId, "Working on the build")

	d := newDriver(t, New(t.Context(), anna, hub, me(t, anna)))
	d.press("j", "enter")
	if s := screen(d); !strings.Contains(s, "Working on the build") || strings.Contains(s, "edited") {
		t.Fatalf("before the edit:\n%s", s)
	}
	done := "The build is green"
	r, err := bob.EditMessageWithResponse(t.Context(), status.Id, &client.EditMessageParams{IfMatch: `"1"`, IdempotencyKey: "edit-1"},
		client.EditMessageRequest{Body: &done})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("edit_message: %v %s", err, r.Body)
	}
	// What the stream sends for message.edited: the thread's activity didn't move, but it is fetched again.
	d.send(changeMsg{ChannelID: dev.Id, ThreadID: root.ThreadId})
	if got := bodies(d.m.messages[root.ThreadId]); len(got) != 2 || got[1] != done {
		t.Fatalf("after the edit: %q", got)
	}
	if s := screen(d); strings.Contains(s, "Working on the build") || !strings.Contains(s, "edited") {
		t.Fatalf("the chat should show the edited message in place:\n%s", s)
	}
}

// A message's cards show below its body as their text version: aligned key-value lines (#86).
// A table card keeps one line per row in a narrow chat: the columns that don't fit are cut (#89).
func TestTableCardsCutColumnsThatDontFit(t *testing.T) {
	text := "Slowest tests\n  Test         Time   Runs\n  -----------  -----  ----\n  TestRebuild  4.2s   3"
	msg := client.Message{Cards: &[]client.Card{{Type: "table", Version: 1, Text: text}}}
	lines := cardLines(msg, 20)
	if len(lines) != 4 {
		t.Fatalf("want one line per row, got %d: %q", len(lines), lines)
	}
	for _, l := range lines {
		if w := ansi.StringWidth(l); w > 4+18 {
			t.Errorf("line wider than the chat (%d): %q", w, l)
		}
	}
	if plain := ansi.Strip(lines[1]); !strings.HasPrefix(plain, "  ▎   Test") || !strings.HasSuffix(plain, "…") {
		t.Errorf("the header row should be cut: %q", plain)
	}
}

func TestCardsShowAsAlignedLines(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	createChannel(t, anna, "dev", "")
	card := client.CardInput{Type: "facts", Version: 1}
	if err := card.Data.UnmarshalJSON([]byte(`{"title":"Pull request","rows":[{"label":"PR","value":"#42 agent CLI"},{"label":"Checks","value":"all green"}]}`)); err != nil {
		t.Fatal(err)
	}
	cards := []client.CardInput{card}
	resp, err := anna.PostMessageWithResponse(t.Context(), "dev", &client.PostMessageParams{IdempotencyKey: newIdempotencyKey()},
		client.PostMessageRequest{Body: "PR is up for #13", Cards: &cards})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("post with a card: %v %s", err, resp.Body)
	}

	d := newDriver(t, New(t.Context(), anna, hub, me(t, anna)))
	d.press("j", "shift+tab")
	s := screen(d)
	for _, want := range []string{"PR is up for #13", "▎ Pull request", "▎   PR      #42 agent CLI", "▎   Checks  all green"} {
		if !strings.Contains(s, want) {
			t.Errorf("chat lacks %q:\n%s", want, s)
		}
	}
}
