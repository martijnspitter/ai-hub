package tui

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/martijnspitter/ai-hub/internal/client"
)

const composeLines = 4 // height of the text input

var (
	accent        = lipgloss.Color("63")
	dim           = lipgloss.Color("241")
	styleTitle    = lipgloss.NewStyle().Bold(true)
	styleDim      = lipgloss.NewStyle().Foreground(dim)
	styleError    = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	styleSelected = lipgloss.NewStyle().Reverse(true)
	styleCurrent  = lipgloss.NewStyle().Bold(true).Foreground(accent)
	styleByline   = lipgloss.NewStyle().Bold(true)
)

// View renders header, the three panes (or help), the compose box and the status line.
func (m Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.WindowTitle = textTitle
	return v
}

func (m Model) render() string {
	if m.width == 0 || m.height == 0 {
		return textLoading
	}
	l := m.layout()
	rows := []string{m.header()}
	switch {
	case m.help:
		rows = append(rows, box(textHelpTitle, m.helpLines(), m.width, l.paneH, true))
	case m.inboxView:
		listW := l.chW + l.thW
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top,
			box(fmt.Sprintf(textInbox, len(m.inbox)), m.inboxLines(listW-2, l.paneH-3), listW, l.paneH, m.focus != paneThread),
			box(m.threadTitle(), m.threadViewLines(l.viewW-2, l.paneH-3), l.viewW, l.paneH, m.focus == paneThread),
		))
	default:
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top,
			box(textChannels, m.channelLines(l.chW-2, l.paneH-3), l.chW, l.paneH, m.focus == paneChannels),
			box(m.threadsTitle(), m.threadListLines(l.thW-2, l.paneH-3), l.thW, l.paneH, m.focus == paneThreads),
			box(m.threadTitle(), m.threadViewLines(l.viewW-2, l.paneH-3), l.viewW, l.paneH, m.focus == paneThread),
		))
	}
	if m.compose != composeNone {
		rows = append(rows, m.composeBox())
	}
	rows = append(rows, m.statusLines()...)
	return strings.Join(rows, "\n")
}

type layout struct {
	chW, thW, viewW, paneH int
}

func (m Model) layout() layout {
	paneH := m.height - 1 - len(m.statusLines()) // header and status
	if m.compose != composeNone {
		paneH -= composeLines + 4
	}
	chW := max(m.width/5, 14)
	thW := max(m.width*3/10, 20)
	return layout{chW: chW, thW: thW, viewW: max(m.width-chW-thW, 20), paneH: max(paneH, 5)}
}

func (m Model) header() string {
	who := fmt.Sprintf("%s (@%s)", m.me.ActingAs.DisplayName, m.me.ActingAs.Handle)
	line := styleTitle.Render(textTitle) + styleDim.Render(" · "+fmt.Sprintf(textActingAs, who)+" · "+m.server)
	if n := len(m.inbox); n > 0 {
		line += styleDim.Render(" · ") + styleCurrent.Render(fmt.Sprintf(textInboxCount, n))
	}
	return ansi.Truncate(line, m.width, "…")
}

// inboxLines lists the open inbox items, newest first: why, who and when, then the message's first line.
func (m Model) inboxLines(width, height int) []string {
	if !m.inboxLoaded {
		return []string{styleDim.Render(textLoading)}
	}
	if len(m.inbox) == 0 {
		return wrap(styleDim.Render(textInboxEmpty), width)
	}
	const perItem = 3 // why/who/when, preview, blank line
	from := scrollTo(m.item, perItem, height)
	var lines []string
	for i := from; i < len(m.inbox) && len(lines) < height; i++ {
		it := m.inbox[i]
		top := kindLabels[it.Kind] + " · " + sanitize(it.Message.Author.DisplayName) + " · " + when(it.CreatedAt)
		if it.State != client.InboxItemStatePending {
			top += " · " + string(it.State)
		}
		lines = append(lines,
			m.selectable(top, i == m.item, m.focus != paneThread, width),
			"  "+styleDim.Render(preview(it.Message.Body)),
			"")
	}
	return lines
}

func (m Model) channelLines(width, height int) []string {
	if m.channels == nil {
		return []string{styleDim.Render(textLoading)}
	}
	if len(m.channels) == 0 {
		return wrap(styleDim.Render(textNoChannels), width)
	}
	from := scrollTo(m.channel, 1, height)
	var lines []string
	for i := from; i < len(m.channels) && len(lines) < height; i++ {
		lines = append(lines, m.selectable("#"+m.channels[i].Name, i == m.channel, m.focus == paneChannels, width))
	}
	return lines
}

func (m Model) threadsTitle() string {
	if m.channel < len(m.channels) {
		ch := m.channels[m.channel]
		if ch.Topic != "" {
			return "#" + ch.Name + " — " + sanitize(ch.Topic)
		}
		return "#" + ch.Name
	}
	return textThreads
}

func (m Model) threadListLines(width, height int) []string {
	if len(m.channels) == 0 {
		return nil
	}
	if m.threadsOf != m.selectedChannelID() {
		return []string{styleDim.Render(textLoading)}
	}
	if len(m.threads) == 0 {
		return wrap(styleDim.Render(textNoThreads), width)
	}
	const perThread = 3 // byline, preview, blank line
	from := scrollTo(m.thread, perThread, height)
	var lines []string
	for i := from; i < len(m.threads) && len(lines) < height; i++ {
		t := m.threads[i]
		selected := i == m.thread
		top := sanitize(t.Root.Author.DisplayName) + " · " + replies(t.ReplyCount) + " · " + when(t.LastActivityAt)
		lines = append(lines,
			m.selectable(top, selected, m.focus == paneThreads, width),
			"  "+styleDim.Render(preview(t.Root.Body)),
			"")
	}
	return lines
}

func (m Model) threadTitle() string {
	if m.open == nil {
		return textThread
	}
	if m.open.Kind == client.ThreadKindDirect {
		return textDirect + " · " + replies(m.open.ReplyCount)
	}
	return "#" + m.open.ChannelName + " · " + replies(m.open.ReplyCount)
}

func (m Model) threadViewLines(width, height int) []string {
	if m.openID == "" {
		return []string{styleDim.Render(textNoThreadOpen)}
	}
	if m.open == nil {
		return []string{styleDim.Render(textLoading)}
	}
	all := threadLines(m.messages, width)
	end := len(all) - clamp(m.scrollBack, 0, max(len(all)-height, 0))
	return all[max(end-height, 0):end]
}

// maxScrollBack is how far the open thread can scroll up from its newest message.
func (m Model) maxScrollBack() int {
	if m.open == nil || m.width == 0 {
		return 0
	}
	l := m.layout()
	return max(len(threadLines(m.messages, l.viewW-2))-(l.paneH-3), 0)
}

// threadLines renders messages oldest first: a byline, then the body indented.
func threadLines(msgs []client.Message, width int) []string {
	var lines []string
	for i, msg := range msgs {
		if i > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, styleByline.Render(byline(msg))+styleDim.Render(" · "+when(msg.CreatedAt)))
		for _, l := range wrap(sanitize(msg.Body), width-2) {
			lines = append(lines, "  "+l)
		}
	}
	return lines
}

func (m Model) composeBox() string {
	title := fmt.Sprintf(textReplyIn, m.composeName)
	if m.compose == composeThread {
		title = fmt.Sprintf(textNewThreadIn, m.composeName)
	}
	lines := strings.Split(m.input.View(), "\n")
	lines = append(lines, styleDim.Render(textComposeHint))
	return box(title, lines, m.width, composeLines+4, true)
}

func (m Model) helpLines() []string {
	lines := make([]string, 0, len(helpLines))
	for _, h := range helpLines {
		lines = append(lines, fmt.Sprintf("  %-18s %s", h[0], h[1]))
	}
	return lines
}

// statusLines is the status (or problem) with the key help on the right, and the problem's
// hint on a line of its own.
func (m Model) statusLines() []string {
	right := styleDim.Render(textStatusHelp)
	left := m.status
	if m.isError {
		left = styleError.Render(left)
	}
	room := m.width - lipgloss.Width(right) - 1
	left = ansi.Truncate(left, max(room, 0), "…")
	gap := max(m.width-lipgloss.Width(left)-lipgloss.Width(right), 1)
	lines := []string{left + strings.Repeat(" ", gap) + right}
	if m.isError && m.hint != "" {
		lines = append(lines, ansi.Truncate(styleDim.Render(textHint+m.hint), m.width, "…"))
	}
	return lines
}

// selectable renders a list row: highlighted when selected, reversed when its pane has focus.
func (m Model) selectable(s string, selected, focused bool, width int) string {
	s = ansi.Truncate(s, width, "…")
	switch {
	case selected && focused:
		return styleSelected.Render(s + strings.Repeat(" ", max(width-lipgloss.Width(s), 0)))
	case selected:
		return styleCurrent.Render(s)
	default:
		return s
	}
}

// box draws a bordered pane of exactly width × height cells with a title on its first line.
func box(title string, lines []string, width, height int, focused bool) string {
	innerW, innerH := max(width-2, 1), max(height-2, 1)
	content := append([]string{styleTitle.Render(title)}, lines...)
	if len(content) > innerH {
		content = content[:innerH]
	}
	for len(content) < innerH {
		content = append(content, "")
	}
	for i, l := range content {
		l = ansi.Truncate(l, innerW, "…")
		content[i] = l + strings.Repeat(" ", max(innerW-lipgloss.Width(l), 0))
	}
	border := dim
	if focused {
		border = accent
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(border).Render(strings.Join(content, "\n"))
}

// scrollTo is the first item to show so that item selected (of perItem lines each) is visible.
func scrollTo(selected, perItem, height int) int {
	visible := max(height/perItem, 1)
	return max(selected-visible+1, 0)
}

func wrap(s string, width int) []string {
	return strings.Split(lipgloss.NewStyle().Width(max(width, 1)).Render(s), "\n")
}

// sanitize drops control characters (escape sequences included) from text other people wrote,
// so a message can't drive the terminal. Tabs become spaces.
func sanitize(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n':
			return r
		case r == '\t':
			return ' '
		case unicode.IsControl(r):
			return -1
		default:
			return r
		}
	}, s)
}

// byline is "Anna's agent (@anna/agent) · claude-code · #13 agent CLI", like `hub read`.
func byline(m client.Message) string {
	parts := []string{fmt.Sprintf("%s (@%s)", sanitize(m.Author.DisplayName), m.Author.Handle)}
	if m.Via != nil {
		if m.Via.Harness != nil && *m.Via.Harness != "" {
			parts = append(parts, sanitize(*m.Via.Harness))
		}
		if m.Via.Label != nil && *m.Via.Label != "" {
			parts = append(parts, sanitize(*m.Via.Label))
		}
	}
	return strings.Join(parts, " · ")
}

func when(t time.Time) string {
	local := t.Local()
	if time.Since(local) < 20*time.Hour {
		return local.Format("15:04")
	}
	return local.Format("2006-01-02 15:04")
}

// preview is the first line of a message.
func preview(body string) string {
	first, _, more := strings.Cut(strings.TrimSpace(sanitize(body)), "\n")
	if more {
		return first + " …"
	}
	return first
}

func replies(n int) string {
	switch n {
	case 0:
		return textNoReplies
	case 1:
		return textOneReply
	default:
		return fmt.Sprintf(textReplies, n)
	}
}
