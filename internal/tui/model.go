package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"

	"github.com/martijnspitter/ai-hub/internal/client"
)

type pane int

const (
	paneChannels pane = iota
	paneThreads
	paneThread
	paneCount
)

type composeKind int

const (
	composeNone composeKind = iota
	composeThread
	composeReply
)

// Model is the Bubble Tea model of `hub tui`: channels | threads | the open thread.
// The hub is the source of truth: after a write the TUI refetches instead of predicting.
type Model struct {
	ctx    context.Context
	api    client.ClientWithResponsesInterface
	server string
	me     client.Me

	channels []client.Channel
	channel  int // selected channel

	threads   []client.Thread
	threadsOf string // id of the channel the threads belong to
	thread    int    // selected thread

	openID     string // id of the open thread (set before it has loaded)
	open       *client.Thread
	messages   []client.Message
	scrollBack int // lines scrolled up from the newest message; 0 follows new messages

	focus pane
	help  bool

	compose     composeKind
	composeTo   string // channel id or thread id
	composeName string // channel name or thread id, for the compose title
	input       textarea.Model
	sending     bool
	sentKey     string // Idempotency-Key of the last send attempt, reused to retry the same text
	sentBody    string

	status        string
	hint          string
	isError       bool
	updatesFailed bool // the status line shows an Updates error

	width, height int
}

// New returns the model for one signed-in caller (me) on one hub.
func New(ctx context.Context, api client.ClientWithResponsesInterface, server string, me client.Me) Model {
	input := textarea.New()
	input.ShowLineNumbers = false
	input.Prompt = ""
	input.SetHeight(composeLines)
	styles := textarea.DefaultDarkStyles()
	styles.Cursor.Blink = false
	input.SetStyles(styles)
	return Model{ctx: ctx, api: api, server: server, me: me, input: input}
}

// Init loads the channel list; the first channel's threads follow.
func (m Model) Init() tea.Cmd {
	return loadChannels(m.ctx, m.api)
}

// Update handles one message. It never blocks: network calls are returned as commands.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.input.SetWidth(max(m.width-4, 10))
		return m, nil
	case channelsLoadedMsg:
		return m.channelsLoaded(msg.channels)
	case threadsLoadedMsg:
		if msg.channelID == m.selectedChannelID() {
			m.threadsLoaded(msg.channelID, msg.threads)
		}
		return m, nil
	case threadLoadedMsg:
		if msg.thread.Id == m.openID {
			m.open, m.messages = &msg.thread, msg.messages
			m.scrollBack = min(m.scrollBack, m.maxScrollBack())
		}
		return m, nil
	case sentMsg:
		return m.sent(msg)
	case sendFailedMsg:
		m.sending = false
		m.setError(msg.err)
		return m, nil
	case failedMsg:
		m.setError(msg.err)
		return m, nil
	case changeMsg:
		return m.changed(Change(msg))
	case tea.KeyPressMsg:
		if m.compose != composeNone {
			return m.composeKey(msg)
		}
		return m.browseKey(msg)
	case tea.PasteMsg:
		if m.compose != composeNone {
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd
		}
	}
	return m, nil
}

func (m Model) browseKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if m.help {
		switch key {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "?", "esc":
			m.help = false
		}
		return m, nil
	}
	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "?":
		m.help = true
	case "tab":
		m.focus = (m.focus + 1) % paneCount
	case "shift+tab":
		m.focus = (m.focus + paneCount - 1) % paneCount
	case "esc":
		if m.focus > paneChannels {
			m.focus--
		}
	case "j", "down":
		return m.move(1)
	case "k", "up":
		return m.move(-1)
	case "enter":
		return m.enter()
	case "n":
		return m.startThread()
	case "r":
		return m.startReply()
	}
	return m, nil
}

// move moves the selection in the focused pane, or scrolls the open thread.
func (m Model) move(delta int) (tea.Model, tea.Cmd) {
	switch m.focus {
	case paneChannels:
		next := clamp(m.channel+delta, 0, len(m.channels)-1)
		if next == m.channel || len(m.channels) == 0 {
			return m, nil
		}
		m.channel = next
		m.threads, m.threadsOf, m.thread = nil, "", 0
		return m, loadThreads(m.ctx, m.api, m.selectedChannelID())
	case paneThreads:
		m.thread = clamp(m.thread+delta, 0, len(m.threads)-1)
	case paneThread:
		// Newest messages are at the bottom: down scrolls towards them.
		m.scrollBack = clamp(m.scrollBack-delta, 0, m.maxScrollBack())
	}
	return m, nil
}

func (m Model) enter() (tea.Model, tea.Cmd) {
	switch m.focus {
	case paneChannels:
		if len(m.channels) > 0 {
			m.focus = paneThreads
		}
	case paneThreads:
		if len(m.threads) == 0 {
			return m, nil
		}
		return m.openThread(m.threads[m.thread].Id)
	}
	return m, nil
}

func (m Model) openThread(id string) (tea.Model, tea.Cmd) {
	if id != m.openID {
		m.openID, m.open, m.messages = id, nil, nil
	}
	m.scrollBack = 0
	m.focus = paneThread
	return m, loadThread(m.ctx, m.api, id)
}

func (m Model) startThread() (tea.Model, tea.Cmd) {
	if len(m.channels) == 0 {
		m.setStatus(textSelectChannel)
		return m, nil
	}
	ch := m.channels[m.channel]
	return m.startCompose(composeThread, ch.Id, ch.Name)
}

func (m Model) startReply() (tea.Model, tea.Cmd) {
	if m.openID == "" {
		m.setStatus(textOpenThreadFirst)
		return m, nil
	}
	return m.startCompose(composeReply, m.openID, m.openID)
}

func (m Model) startCompose(kind composeKind, to, name string) (tea.Model, tea.Cmd) {
	m.compose, m.composeTo, m.composeName = kind, to, name
	m.sentKey, m.sentBody = "", ""
	m.input.Reset()
	m.setStatus("")
	return m, m.input.Focus()
}

func (m Model) composeKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.compose = composeNone
		m.sending = false
		m.input.Blur()
		m.setStatus("")
		return m, nil
	case "ctrl+s":
		return m.send()
	}
	if m.sending {
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// send posts the text. Retrying the same text reuses the Idempotency-Key, so a send that reached
// the hub but whose answer got lost is not posted twice.
func (m Model) send() (tea.Model, tea.Cmd) {
	if m.sending {
		return m, nil
	}
	body := m.input.Value()
	if strings.TrimSpace(body) == "" {
		m.setStatus(textEmptyMessage)
		return m, nil
	}
	if m.sentKey == "" || body != m.sentBody {
		m.sentKey, m.sentBody = newIdempotencyKey(), body
	}
	m.sending = true
	m.setStatus(textSending)
	if m.compose == composeThread {
		return m, postThread(m.ctx, m.api, m.composeTo, m.sentKey, body)
	}
	return m, postReply(m.ctx, m.api, m.composeTo, m.sentKey, body)
}

func (m Model) sent(msg sentMsg) (tea.Model, tea.Cmd) {
	name := m.composeName
	m.compose, m.sending = composeNone, false
	m.input.Reset()
	m.input.Blur()
	if msg.newThread {
		m.setStatus(fmt.Sprintf(textPosted, name))
	} else {
		m.setStatus(textReplied)
	}
	var cmds []tea.Cmd
	if msg.message.ChannelId == m.selectedChannelID() {
		cmds = append(cmds, loadThreads(m.ctx, m.api, msg.message.ChannelId))
	}
	next, cmd := m.openThread(msg.message.ThreadId)
	return next, tea.Batch(append(cmds, cmd)...)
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
	cmds := []tea.Cmd{loadChannels(m.ctx, m.api)}
	if ch := m.selectedChannelID(); ch != "" && (c.ChannelID == "" || c.ChannelID == ch) {
		cmds = append(cmds, loadThreads(m.ctx, m.api, ch))
	}
	if m.openID != "" && m.threadTouched(c) {
		cmds = append(cmds, loadThread(m.ctx, m.api, m.openID))
	}
	return m, tea.Batch(cmds...)
}

func (m Model) threadTouched(c Change) bool {
	switch {
	case c.ChannelID == "" || c.ThreadID == m.openID:
		return true
	case c.ThreadID != "":
		return false
	default:
		return m.open == nil || m.open.ChannelId == c.ChannelID
	}
}

// channelsLoaded keeps the selection on the same channel, and loads threads when it moved.
func (m Model) channelsLoaded(channels []client.Channel) (tea.Model, tea.Cmd) {
	selected := m.selectedChannelID()
	m.channels, m.channel = channels, 0
	for i, c := range channels {
		if c.Id == selected {
			m.channel = i
		}
	}
	if id := m.selectedChannelID(); id != "" && id != selected {
		m.threads, m.threadsOf, m.thread = nil, "", 0
		return m, loadThreads(m.ctx, m.api, id)
	}
	return m, nil
}

// threadsLoaded keeps the selection on the same thread while threads reorder by activity.
func (m *Model) threadsLoaded(channelID string, threads []client.Thread) {
	selected := ""
	if m.threadsOf == channelID && m.thread < len(m.threads) {
		selected = m.threads[m.thread].Id
	}
	m.threads, m.threadsOf, m.thread = threads, channelID, 0
	for i, t := range threads {
		if t.Id == selected {
			m.thread = i
		}
	}
}

func (m Model) selectedChannelID() string {
	if m.channel < len(m.channels) {
		return m.channels[m.channel].Id
	}
	return ""
}

func (m *Model) setStatus(s string) {
	m.status, m.hint, m.isError = s, "", false
}

func (m *Model) setError(err error) {
	m.status, m.hint, m.isError = err.Error(), "", true
	var p *problem
	if errors.As(err, &p) {
		m.hint = p.hint
	}
}

func clamp(v, lo, hi int) int {
	return max(lo, min(v, hi))
}
