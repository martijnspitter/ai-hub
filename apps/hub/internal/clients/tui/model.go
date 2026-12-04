package tui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/desktopnotify"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

type focus int

const (
	focusList  focus = iota // the sidebar: conversations and channels, or the inbox
	focusChat               // the open conversation: pick the thread to reply in, scroll
	focusInput              // the composer
)

// Model is the Bubble Tea model of `hub tui`: a chat app. The sidebar lists your direct conversations (your own
// agent first) and the channels, or (press i) your inbox; the open conversation shows chat-style with the composer
// always below it. The hub is the source of truth: after a write the TUI refetches instead of predicting.
type Model struct {
	ctx    context.Context
	api    client.ClientWithResponsesInterface
	server string
	me     client.Me

	conversations       []client.DirectConversation
	conversationsLoaded bool
	channels            []client.Channel
	channelsLoaded      bool
	users               []client.User
	entry               int    // selected sidebar entry
	pendingOpen         string // a conversation just started, opened once the sidebar lists it

	// The open conversation or channel. Empty openID with openSelf is the conversation with your own agent
	// before its first message.
	openID     string
	openDirect bool
	openSelf   bool
	threads    []client.Thread // latest activity first; nil while loading
	threadsOf  string
	// threadsWanted is how many of the latest threads to load: a page, plus one per "load older". threadsLoaded is
	// what the threads on screen were loaded for; it is less than threadsWanted while older threads load.
	threadsWanted int
	threadsLoaded int
	olderThreads  bool                        // the hub has threads older than those loaded
	messages      map[string][]client.Message // thread id → its messages, root first, for threads shown expanded
	loadedAt      map[string]time.Time        // thread id → its last activity when messages[id] was fetched
	selected      string                      // the thread replies go to; empty: a new message
	scrollBack    int                         // lines scrolled up from the bottom of the chat

	// The inbox view replaces the sidebar's conversations with the caller's open inbox items.
	inboxView   bool
	inbox       []client.InboxItem
	inboxLoaded bool
	// presence is the presence of agents in direct conversations (#139), shown in the chat's title.
	presence   map[string]client.RunnerPresence
	item       int             // selected inbox item
	completing map[string]bool // inbox items marked done because they were seen
	answering  *pendingAnswer  // an answer to an ask, waiting for y to confirm it
	askHint    bool            // the status line says how to answer the selected ask
	// notifier raises desktop notifications for inbox items newer than inboxNewest (nil: off). inboxNewest is
	// the newest item's time as the hub recorded it, so the clocks of hub and terminal never mix.
	notifier    desktopnotify.Notifier
	inboxNewest time.Time

	focus focus
	help  bool

	input       textarea.Model // the composer
	sending     bool
	sentKey     string // Idempotency-Key of the last send attempt, reused to retry the same text
	sentBody    string
	suggestions []suggestion // @ autocomplete for the word being typed
	suggestion  int
	mentionAt   string // what follows the @ being completed

	starting bool           // the new-conversation prompt replaces the composer
	handles  textarea.Model // who to start a conversation with

	status        string
	hint          string
	isError       bool
	updatesFailed bool // the status line shows an Updates error

	width, height int
}

// New returns the model for one signed-in caller (me) on one hub.
func New(ctx context.Context, api client.ClientWithResponsesInterface, server string, me client.Me) Model {
	input := newTextarea(composeLines)
	// enter sends. Terminals report a newline key differently: shift+enter needs a terminal with the kitty
	// keyboard protocol, alt+enter and ctrl+j work nearly everywhere.
	input.KeyMap.InsertNewline = key.NewBinding(key.WithKeys("shift+enter", "alt+enter", "ctrl+j"))
	input.Placeholder = textComposePlaceholder
	handles := newTextarea(1)
	handles.KeyMap.InsertNewline = key.NewBinding(key.WithDisabled())
	handles.Placeholder = textHandlesPlaceholder
	return Model{
		ctx: ctx, api: api, server: server, me: me, input: input, handles: handles, threadsWanted: threadsPage,
		messages: map[string][]client.Message{}, loadedAt: map[string]time.Time{}, completing: map[string]bool{},
	}
}

func newTextarea(height int) textarea.Model {
	t := textarea.New()
	t.ShowLineNumbers = false
	t.Prompt = ""
	t.SetHeight(height)
	styles := textarea.DefaultDarkStyles()
	styles.Cursor.Blink = false
	t.SetStyles(styles)
	return t
}

// Init loads the sidebar (the conversation with your own agent opens first), the inbox and the people to mention.
func (m Model) Init() tea.Cmd {
	return tea.Batch(loadConversations(m.ctx, m.api), loadChannels(m.ctx, m.api), loadInbox(m.ctx, m.api), loadUsers(m.ctx, m.api))
}

// Update handles one message. It never blocks: network calls are returned as commands.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		w := max(m.layout().chatW-4, 10)
		m.input.SetWidth(w)
		m.handles.SetWidth(w)
		return m, nil
	case conversationsLoadedMsg:
		m.conversations, m.conversationsLoaded = msg.conversations, true
		return m.sidebarLoaded()
	case channelsLoadedMsg:
		m.channels, m.channelsLoaded = msg.channels, true
		return m.sidebarLoaded()
	case usersLoadedMsg:
		m.users = msg.users
		return m, nil
	case presenceLoadedMsg:
		m.presence = maps.Clone(m.presence)
		if m.presence == nil {
			m.presence = map[string]client.RunnerPresence{}
		}
		maps.Copy(m.presence, msg.presence)
		return m, nil
	case spaceLoadedMsg:
		return m.spaceLoaded(msg)
	case inboxLoadedMsg:
		notify := m.notifyNewItems(msg.items)
		m.inboxLoadedItems(msg.items)
		return m, tea.Batch(m.completeSeen(), notify)
	case notifyFailedMsg:
		m.setError(fmt.Errorf(textNotifyFailed, msg.err))
		return m, nil
	case askAnsweredMsg:
		answer := ""
		if msg.ask.Answer != nil {
			answer = *msg.ask.Answer
		}
		m.setStatus(fmt.Sprintf(textAnswered, answer))
		return m, loadInbox(m.ctx, m.api)
	case itemDoneMsg:
		if msg.explicit {
			m.setStatus(textMarkedDone)
		}
		return m, loadInbox(m.ctx, m.api)
	case conversationStartedMsg:
		return m.conversationStarted(msg.conversation)
	case sentMsg:
		return m.sent(msg.message)
	case sendFailedMsg:
		m.sending = false
		m.setError(msg.err)
		return m, nil
	case failedMsg:
		m.setError(msg.err)
		m.threadsWanted = max(m.threadsLoaded, threadsPage) // loading older threads stops; pressing again retries
		return m, nil
	case changeMsg:
		return m.changed(Change(msg))
	case tea.KeyPressMsg:
		return m.keyPress(msg)
	case tea.PasteMsg:
		if m.focus == focusInput {
			var cmd tea.Cmd
			if m.starting {
				m.handles, cmd = m.handles.Update(msg)
			} else {
				m.input, cmd = m.input.Update(msg)
			}
			return m, cmd
		}
	}
	return m, nil
}

func (m Model) keyPress(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "ctrl+c" {
		return m, tea.Quit
	}
	if m.focus == focusInput {
		return m.inputKey(msg)
	}
	if m.answering != nil {
		return m.confirmAnswer(key)
	}
	if m.help {
		switch key {
		case "q":
			return m, tea.Quit
		case "?", "esc":
			m.help = false
		}
		return m, nil
	}
	switch key {
	case "q":
		return m, tea.Quit
	case "?":
		m.help = true
		return m, nil
	case "c":
		return m.startNewConversation()
	}
	if m.focus == focusChat {
		return m.chatKey(key)
	}
	if m.inboxView {
		return m.inboxKey(key)
	}
	return m.sidebarKey(key)
}

// sidebarKey handles keys in the list of conversations and channels: moving opens what is selected.
func (m Model) sidebarKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "j", "down":
		return m.selectEntry(m.entry + 1)
	case "k", "up":
		return m.selectEntry(m.entry - 1)
	case "enter", "tab", "l", "right":
		return m.enterConversation(focusInput)
	case "shift+tab":
		return m.enterConversation(focusChat)
	case "i":
		m.inboxView, m.focus = true, focusList
		m.showAskKeys()
		return m, loadInbox(m.ctx, m.api)
	}
	return m, nil
}

// inboxKey handles keys in the inbox list.
func (m Model) inboxKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "i", "esc":
		m.inboxView = false
	case "j", "down":
		m.item = clamp(m.item+1, 0, len(m.inbox)-1)
	case "k", "up":
		m.item = clamp(m.item-1, 0, len(m.inbox)-1)
	case "enter":
		if m.item < len(m.inbox) {
			return m.jumpTo(m.inbox[m.item])
		}
	case "d":
		if m.item < len(m.inbox) {
			return m, completeItem(m.ctx, m.api, m.inbox[m.item].Id, true)
		}
	case "tab", "l", "right":
		return m.enterConversation(focusInput)
	default:
		return m.answerKey(key)
	}
	m.showAskKeys()
	return m, nil
}

// pendingAnswer is an answer to an ask that waits for confirmation: answering is owner-only (ADR-0027).
type pendingAnswer struct {
	askID, answer, asker string
}

// openAsk is an open ask the caller can answer here: the selected inbox item's, or the one whose approval card
// (#90) is in the selected thread.
type openAsk struct {
	id, kind, asker string
	options         []string
	irreversible    []string // the options that can't be undone
}

// selectedAsk is the open ask of the selected inbox item, or in the chat the newest open approval card for the
// caller in the selected thread.
func (m Model) selectedAsk() *openAsk {
	if m.inboxView && m.focus != focusChat {
		if m.item >= len(m.inbox) || m.inbox[m.item].Kind != client.InboxItemKindAsk {
			return nil
		}
		a := m.inbox[m.item].Ask
		if a == nil || a.State != client.AskStateOpen {
			return nil
		}
		return &openAsk{id: a.Id, kind: string(a.Kind), asker: a.AskedBy.DisplayName, options: a.Options}
	}
	if m.focus != focusChat || m.selected == "" {
		return nil
	}
	thread := m.messages[m.selected]
	if len(thread) == 0 {
		if i := m.threadIndex(m.selected); i >= 0 {
			thread = []client.Message{m.timeline()[i].Root}
		}
	}
	for i := len(thread) - 1; i >= 0; i-- {
		if a := approvalFor(thread[i], m.me.ActingAs.Id); a != nil {
			return a
		}
	}
	return nil
}

// approvalFor is the open ask of the approval card on msg, if it is for me.
func approvalFor(msg client.Message, me string) *openAsk {
	if msg.Cards == nil || msg.DeletedAt != nil {
		return nil
	}
	for _, c := range *msg.Cards {
		if c.Type != "approval" || c.Version != 1 {
			continue
		}
		raw, err := json.Marshal(c.Data)
		var card cards.ApprovalV1
		if err != nil || json.Unmarshal(raw, &card) != nil || card.State != "open" ||
			!slices.ContainsFunc(card.AskedFor, func(p cards.ApprovalV1Actor) bool { return p.ID == me }) {
			continue
		}
		a := &openAsk{id: card.AskID, kind: card.Kind, asker: card.AskedBy.DisplayName}
		for _, o := range card.Options {
			a.options = append(a.options, o.Answer)
			if o.Confirm {
				a.irreversible = append(a.irreversible, o.Answer)
			}
		}
		return a
	}
	return nil
}

// showAskKeys says how to answer the selected item or thread when it has an open ask, and stops saying it
// otherwise.
func (m *Model) showAskKeys() {
	a := m.selectedAsk()
	if a == nil {
		if m.askHint {
			m.setStatus("")
		}
		return
	}
	defer func() { m.askHint = true }()
	if len(a.options) == 0 {
		m.setStatus(fmt.Sprintf(textAskTextOnly, a.id))
		return
	}
	var keys []string
	for _, k := range answerKeyLabels {
		if slices.Contains(a.options, answerKeys[k[0]]) {
			keys = append(keys, k[0]+" "+k[1])
		}
	}
	if a.kind == string(client.AskKindChoice) {
		for i, o := range a.options {
			keys = append(keys, fmt.Sprintf("%d %s", i+1, sanitize(o)))
		}
	}
	m.setStatus(fmt.Sprintf(textAskKeys, strings.Join(keys, " · ")))
}

// answerKey starts answering the selected ask with the answer key pressed; y then confirms it.
func (m Model) answerKey(key string) (tea.Model, tea.Cmd) {
	a := m.selectedAsk()
	if a == nil {
		return m, nil
	}
	answer, ok := answerKeys[key]
	if a.kind == string(client.AskKindChoice) {
		n, err := strconv.Atoi(key)
		if ok = err == nil && n >= 1 && n <= len(a.options); ok {
			answer = a.options[n-1]
		}
	}
	if !ok || !slices.Contains(a.options, answer) {
		return m, nil
	}
	m.answering = &pendingAnswer{askID: a.id, answer: answer, asker: a.asker}
	confirm := textConfirmAnswer
	if slices.Contains(a.irreversible, answer) {
		confirm = textConfirmIrreversible
	}
	m.setStatus(fmt.Sprintf(confirm, answer, sanitize(a.asker)))
	return m, nil
}

// confirmAnswer sends the pending answer on y; any other key cancels it.
func (m Model) confirmAnswer(key string) (tea.Model, tea.Cmd) {
	pending := m.answering
	m.answering = nil
	if key != "y" {
		m.setStatus(textAnswerCancelled)
		return m, nil
	}
	return m, answerAsk(m.ctx, m.api, pending.askID, pending.answer)
}

// chatKey handles keys in the open conversation: j/k pick the thread to reply in, enter writes.
func (m Model) chatKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "j", "down":
		return m.selectThread(1)
	case "k", "up":
		return m.selectThread(-1)
	case "pgup", "ctrl+u":
		if m.scrollBack >= m.maxScrollBack() {
			return m.loadOlderThreads()
		}
		m.scrollBack = clamp(m.scrollBack+m.layout().chatH/2, 0, m.maxScrollBack())
	case "pgdown", "ctrl+d":
		m.scrollBack = clamp(m.scrollBack-m.layout().chatH/2, 0, m.maxScrollBack())
	case "enter", "r", "tab":
		return m.focusComposer()
	case "shift+tab", "h", "left":
		m.focus = focusList
	case "esc":
		if m.selected != "" {
			m.selected, m.scrollBack = "", 0
			return m, nil
		}
		m.focus = focusList
	case "i":
		m.inboxView, m.focus = true, focusList
		return m, loadInbox(m.ctx, m.api)
	default:
		return m.answerKey(key) // an approval card in the selected thread (#90)
	}
	return m, nil
}

// inputKey handles keys while writing: enter sends, the newline keys add a line, esc leaves the input.
func (m Model) inputKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if len(m.suggestions) > 0 {
		switch key {
		case "tab", "enter":
			m.acceptSuggestion()
			return m, nil
		case "down", "ctrl+n":
			m.suggestion = (m.suggestion + 1) % len(m.suggestions)
			return m, nil
		case "up", "ctrl+p":
			m.suggestion = (m.suggestion + len(m.suggestions) - 1) % len(m.suggestions)
			return m, nil
		case "esc":
			m.suggestions = nil
			return m, nil
		}
	}
	switch key {
	case "esc":
		return m.leaveInput()
	case "enter":
		if m.starting {
			return m.openNewConversation()
		}
		return m.send()
	case "tab":
		m.leaveInputTo(focusList)
		return m, nil
	case "shift+tab":
		m.leaveInputTo(focusChat)
		return m, nil
	}
	if m.sending {
		return m, nil
	}
	var cmd tea.Cmd
	if m.starting {
		m.handles, cmd = m.handles.Update(msg)
	} else {
		m.input, cmd = m.input.Update(msg)
	}
	m.updateSuggestions()
	return m, cmd
}

// selectEntry selects a sidebar entry and opens it (without marking its inbox items done: that needs entering it).
func (m Model) selectEntry(i int) (tea.Model, tea.Cmd) {
	entries := m.entries()
	i = clamp(i, 0, len(entries)-1)
	if i == m.entry && m.isOpen(entries[i]) {
		return m, nil
	}
	m.entry = i
	return m.open(entries[i], "")
}

// enterConversation moves the focus into the selected conversation.
func (m Model) enterConversation(to focus) (tea.Model, tea.Cmd) {
	if m.openID == "" && !m.openSelf {
		return m, nil
	}
	if to == focusInput {
		return m.focusComposer()
	}
	m.focus = to
	return m, m.completeSeen()
}

func (m Model) focusComposer() (tea.Model, tea.Cmd) {
	m.focus = focusInput
	return m, tea.Batch(m.input.Focus(), m.completeSeen())
}

func (m Model) leaveInput() (tea.Model, tea.Cmd) {
	if m.starting {
		m.starting = false
		m.handles.Blur()
		m.handles.Reset()
		m.suggestions = nil
		m.focus = focusList
		m.setStatus("")
		return m, nil
	}
	m.leaveInputTo(focusChat)
	return m, nil
}

func (m *Model) leaveInputTo(f focus) {
	if m.starting {
		return
	}
	m.input.Blur()
	m.suggestions = nil
	m.focus = f
}

func (m Model) isOpen(e entry) bool {
	return e.id == m.openID && e.self == m.openSelf && (e.id != "" || e.self)
}

// open shows a conversation or channel; selected picks a thread in it (e.g. from the inbox).
func (m Model) open(e entry, selected string) (tea.Model, tea.Cmd) {
	if !m.isOpen(e) || e.id == "" {
		m.openID, m.openDirect, m.openSelf = e.id, e.direct, e.self
		m.threads, m.threadsOf = nil, ""
		m.threadsWanted, m.threadsLoaded, m.olderThreads = threadsPage, 0, false
		m.messages, m.loadedAt = map[string][]client.Message{}, map[string]time.Time{}
		m.selected = ""
	}
	m.scrollBack = 0
	if selected != "" {
		m.selected = selected
	}
	if e.id == "" {
		m.threads, m.threadsOf = []client.Thread{}, ""
		return m, m.loadOpenPresence()
	}
	return m, tea.Batch(m.reloadSpace(m.selected), m.loadOpenPresence())
}

// openAgents are the agents in the open direct conversation, other than the caller.
func (m Model) openAgents() []client.Actor {
	if !m.openDirect {
		return nil
	}
	if m.openSelf {
		if p := m.partner(); p.Type == client.ActorTypeAgent {
			return []client.Actor{p}
		}
		return nil
	}
	var agents []client.Actor
	for _, c := range m.conversations {
		if c.Id != m.openID {
			continue
		}
		for _, p := range c.Participants {
			if p.Type == client.ActorTypeAgent && p.Id != m.me.ActingAs.Id {
				agents = append(agents, p)
			}
		}
	}
	return agents
}

// loadOpenPresence refetches the presence of the agents in the open direct conversation.
func (m Model) loadOpenPresence() tea.Cmd {
	agents := m.openAgents()
	ids := make([]string, len(agents))
	for i, a := range agents {
		ids[i] = a.Id
	}
	return loadPresence(m.ctx, m.api, ids)
}

// reloadSpace refetches the open conversation; threads whose activity is unchanged aren't fetched again.
func (m Model) reloadSpace(extra ...string) tea.Cmd {
	if m.openID == "" {
		return nil
	}
	want := make([]string, 0, len(m.messages)+len(extra))
	for id := range m.messages {
		want = append(want, id)
	}
	for _, id := range extra {
		if id != "" {
			want = append(want, id)
		}
	}
	return loadSpace(m.ctx, m.api, m.openID, m.openDirect, m.threadsWanted, maps.Clone(m.loadedAt), want)
}

// loadOlderThreads loads the next page of older threads of the open conversation, if the hub has any and none
// are loading yet. They show above the oldest thread; what is on screen stays in place.
func (m Model) loadOlderThreads() (tea.Model, tea.Cmd) {
	if !m.olderThreads || m.threadsLoaded < m.threadsWanted {
		return m, nil
	}
	m.threadsWanted += threadsPage
	return m, m.reloadSpace()
}

// loadingOlderThreads reports whether older threads were asked for and haven't arrived yet.
func (m Model) loadingOlderThreads() bool {
	return m.threadsLoaded > 0 && m.threadsLoaded < m.threadsWanted
}

func (m Model) spaceLoaded(msg spaceLoadedMsg) (tea.Model, tea.Cmd) {
	if msg.spaceID != m.openID || msg.wanted != m.threadsWanted {
		return m, nil // another conversation is open by now, or older threads were asked for since
	}
	m.threads, m.threadsOf = msg.threads, msg.spaceID
	m.threadsLoaded, m.olderThreads = msg.wanted, msg.older
	for id, lt := range msg.loaded {
		m.messages[id], m.loadedAt[id] = lt.messages, lt.thread.LastActivityAt
	}
	if m.selected != "" && m.threadIndex(m.selected) < 0 {
		m.selected = ""
	}
	m.scrollBack = min(m.scrollBack, m.maxScrollBack())
	return m, m.completeSeen()
}

// selectThread moves the reply target through the chat, oldest at the top: past the newest thread it's a new
// message again. A thread whose replies aren't shown yet is loaded.
func (m Model) selectThread(delta int) (tea.Model, tea.Cmd) {
	order := m.timeline()
	if len(order) == 0 {
		return m, nil
	}
	i := m.threadIndex(m.selected)
	switch {
	case i < 0 && delta < 0:
		i = len(order) - 1
	case i < 0:
		return m, nil
	case i+delta < 0:
		return m.loadOlderThreads() // past the oldest thread
	default:
		i += delta
	}
	m.scrollBack = 0
	if i >= len(order) {
		m.selected = ""
		m.showAskKeys()
		return m, nil
	}
	m.selected = order[max(i, 0)].Id
	m.showAskKeys() // the selected thread may hold an approval card for you (#90)
	if _, ok := m.messages[m.selected]; !ok && order[max(i, 0)].ReplyCount > 0 {
		return m, m.reloadSpace(m.selected)
	}
	return m, nil
}

// threadIndex is the position of a thread in the timeline, or -1.
func (m Model) threadIndex(id string) int {
	for i, t := range m.timeline() {
		if t.Id == id {
			return i
		}
	}
	return -1
}

// jumpTo opens an inbox item's conversation with its thread selected.
func (m Model) jumpTo(it client.InboxItem) (tea.Model, tea.Cmd) {
	// Every channel is listed, so a space the sidebar doesn't know yet is a direct conversation.
	e := entry{id: it.ChannelId, direct: true}
	for i, cand := range m.entries() {
		if cand.id == it.ChannelId {
			e, m.entry = cand, i
		}
	}
	next, cmd := m.open(e, it.ThreadId)
	nm := next.(Model)
	nm.focus = focusChat
	return nm, cmd
}

func (m Model) startNewConversation() (tea.Model, tea.Cmd) {
	m.starting, m.focus = true, focusInput
	m.input.Blur()
	m.handles.Reset()
	m.suggestions = nil
	m.setStatus("")
	return m, m.handles.Focus()
}

// openNewConversation starts the conversation with the handles typed (`@anna bob/agent`, commas are fine).
func (m Model) openNewConversation() (tea.Model, tea.Cmd) {
	if m.sending {
		return m, nil
	}
	var handles []string
	for _, f := range strings.FieldsFunc(m.handles.Value(), func(r rune) bool { return r == ',' || r == ' ' || r == '\n' }) {
		if h := strings.TrimPrefix(f, "@"); h != "" {
			handles = append(handles, h)
		}
	}
	if len(handles) == 0 {
		m.setStatus(textNoHandles)
		return m, nil
	}
	m.sending = true
	m.setStatus(textStarting)
	return m, startConversation(m.ctx, m.api, handles)
}

func (m Model) conversationStarted(c client.DirectConversation) (tea.Model, tea.Cmd) {
	m.sending, m.starting = false, false
	m.handles.Blur()
	m.handles.Reset()
	m.pendingOpen = c.Id
	m.setStatus("")
	return m, loadConversations(m.ctx, m.api)
}

// sidebarLoaded keeps the selection on the open entry while conversations reorder by activity, opens the first
// entry (your own agent) once the sidebar is there, and opens a conversation that was just started.
func (m Model) sidebarLoaded() (tea.Model, tea.Cmd) {
	if !m.conversationsLoaded {
		return m, nil
	}
	entries := m.entries()
	for i, e := range entries {
		if m.pendingOpen != "" && e.id == m.pendingOpen {
			m.pendingOpen, m.entry, m.inboxView = "", i, false
			next, cmd := m.open(e, "")
			nm := next.(Model)
			nm.focus = focusInput
			return nm, tea.Batch(cmd, nm.input.Focus())
		}
	}
	m.entry = clamp(m.entry, 0, len(entries)-1)
	for i, e := range entries {
		if m.openSelf && e.self || !m.openSelf && m.openID != "" && e.id == m.openID {
			m.entry = i
		}
	}
	switch e := entries[m.entry]; {
	case m.openID == "" && !m.openSelf:
		return m.open(e, "")
	case m.openSelf && m.openID == "" && e.id != "":
		m.openID = e.id // the conversation with your own agent was started elsewhere
		return m, m.reloadSpace()
	}
	return m, nil
}

// send posts the text: a reply in the selected thread, or a new message. Retrying the same text reuses the
// Idempotency-Key, so a send that reached the hub but whose answer got lost is not posted twice.
func (m Model) send() (tea.Model, tea.Cmd) {
	if m.sending {
		return m, nil
	}
	body := m.input.Value()
	if strings.TrimSpace(body) == "" {
		m.setStatus(textEmptyMessage)
		return m, nil
	}
	if m.openID == "" && !m.openSelf {
		m.setStatus(textSelectConversation)
		return m, nil
	}
	if m.sentKey == "" || body != m.sentBody {
		m.sentKey, m.sentBody = newIdempotencyKey(), body
	}
	m.sending = true
	m.setStatus(textSending)
	switch {
	case m.selected != "":
		return m, postReply(m.ctx, m.api, m.selected, m.sentKey, body)
	case m.openID == "":
		return m, postToNewConversation(m.ctx, m.api, []string{m.partner().Handle}, m.sentKey, body)
	case m.openDirect:
		return m, postDirect(m.ctx, m.api, m.openID, m.sentKey, body)
	default:
		return m, postThread(m.ctx, m.api, m.openID, m.sentKey, body)
	}
}

// sent clears the composer (it stays focused, like a chat app) and refetches the conversation.
func (m Model) sent(msg client.Message) (tea.Model, tea.Cmd) {
	m.sending = false
	m.sentKey, m.sentBody = "", ""
	m.input.Reset()
	m.suggestions = nil
	m.setStatus("")
	cmds := []tea.Cmd{}
	if m.openID == "" && m.openSelf {
		m.openID = msg.ChannelId // the conversation with your own agent exists now
		cmds = append(cmds, loadConversations(m.ctx, m.api))
	}
	if msg.ChannelId != m.openID {
		return m, tea.Batch(cmds...)
	}
	m.scrollBack = 0
	return m, tea.Batch(append(cmds, m.reloadSpace(msg.ThreadId))...)
}

// changed refetches what is on screen and touched by the change.
func (m Model) changed(c Change) (tea.Model, tea.Cmd) {
	if c.Err != nil {
		m.setError(fmt.Errorf(textUpdatesPaused, c.Err))
		m.updatesFailed = true
		return m, nil
	}
	if m.updatesFailed {
		m.updatesFailed = false
		m.setStatus("")
	}
	if c.Inbox {
		return m, loadInbox(m.ctx, m.api)
	}
	if c.Presence {
		return m, m.loadOpenPresence()
	}
	cmds := []tea.Cmd{loadConversations(m.ctx, m.api), loadChannels(m.ctx, m.api)}
	if c.ChannelID == "" {
		cmds = append(cmds, loadInbox(m.ctx, m.api)) // after an outage: inbox events may have been missed too
	}
	if m.openID != "" && (c.ChannelID == "" || c.ChannelID == m.openID) {
		if _, loaded := m.loadedAt[c.ThreadID]; loaded {
			// The thread changed even if its activity didn't (a deleted message, #99): fetch it again.
			m.loadedAt = maps.Clone(m.loadedAt)
			delete(m.loadedAt, c.ThreadID)
		}
		cmds = append(cmds, m.reloadSpace(c.ThreadID))
	}
	return m, tea.Batch(cmds...)
}

// completeSeen marks done the open inbox items whose message shows in the conversation you are in.
func (m Model) completeSeen() tea.Cmd {
	if m.focus == focusList || m.openID == "" || m.threadsOf != m.openID {
		return nil
	}
	shown := map[string]bool{}
	for _, t := range m.threads {
		shown[t.Root.Id] = true
		for _, msg := range m.messages[t.Id] {
			shown[msg.Id] = true
		}
	}
	var cmds []tea.Cmd
	for _, it := range m.inbox {
		// Seeing an ask doesn't answer it: its item closes when it is answered.
		if it.ChannelId == m.openID && shown[it.MessageId] && !m.completing[it.Id] && it.Kind != client.InboxItemKindAsk {
			m.completing[it.Id] = true
			cmds = append(cmds, completeItem(m.ctx, m.api, it.Id, false))
		}
	}
	return tea.Batch(cmds...)
}

func (m *Model) updateSuggestions() {
	input := m.input
	if m.starting {
		input = m.handles
	}
	word := wordBeforeCursor(input)
	prefix, ok := strings.CutPrefix(word, "@")
	if m.starting {
		ok = word != "" // handles may leave out the @
	}
	if !ok {
		m.suggestions = nil
		return
	}
	if prefix != m.mentionAt || m.suggestions == nil {
		m.suggestion = 0
	}
	m.mentionAt, m.suggestions = prefix, suggest(m.users, prefix)
	m.suggestion = clamp(m.suggestion, 0, max(len(m.suggestions)-1, 0))
}

func (m *Model) acceptSuggestion() {
	s := m.suggestions[m.suggestion]
	if m.starting {
		completeMention(&m.handles, m.mentionAt, s.handle)
	} else {
		completeMention(&m.input, m.mentionAt, s.handle)
	}
	m.suggestions = nil
}

// notifyNewItems raises a desktop notification for each item that arrived since the inbox was last loaded. The
// first load only sets the mark: what was waiting before the TUI started doesn't notify.
func (m *Model) notifyNewItems(items []client.InboxItem) tea.Cmd {
	first := !m.inboxLoaded
	var cmds []tea.Cmd
	newest := m.inboxNewest
	for _, it := range items {
		if !it.CreatedAt.After(m.inboxNewest) {
			continue
		}
		newest = maxTime(newest, it.CreatedAt)
		if !first && m.notifier != nil {
			cmds = append(cmds, notify(m.ctx, m.notifier, desktopnotify.ForInboxItem(it)))
		}
	}
	m.inboxNewest = newest
	return tea.Batch(cmds...)
}

func maxTime(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

// inboxLoadedItems keeps the selection on the same item while items come and go.
func (m *Model) inboxLoadedItems(items []client.InboxItem) {
	selected := ""
	if m.item < len(m.inbox) {
		selected = m.inbox[m.item].Id
	}
	m.inbox, m.inboxLoaded = items, true
	m.item = clamp(m.item, 0, max(len(items)-1, 0))
	for i, it := range items {
		if it.Id == selected {
			m.item = i
		}
	}
}

func (m *Model) setStatus(s string) {
	m.status, m.hint, m.isError, m.askHint = s, "", false, false
}

func (m *Model) setError(err error) {
	m.status, m.hint, m.isError, m.askHint = err.Error(), "", true, false
	var p *problem
	if errors.As(err, &p) {
		m.hint = p.hint
	}
}

func clamp(v, lo, hi int) int {
	return max(lo, min(v, hi))
}
