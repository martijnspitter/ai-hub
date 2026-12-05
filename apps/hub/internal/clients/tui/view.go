package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/termsafe"
)

const composeLines = 3 // height of the composer's text input

var (
	accent        = lipgloss.Color("63")
	dim           = lipgloss.Color("241")
	styleTitle    = lipgloss.NewStyle().Bold(true)
	styleDim      = lipgloss.NewStyle().Foreground(dim)
	styleError    = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	styleSelected = lipgloss.NewStyle().Reverse(true)
	styleCurrent  = lipgloss.NewStyle().Bold(true).Foreground(accent)
	styleByline   = lipgloss.NewStyle().Bold(true)
	styleUnread   = lipgloss.NewStyle().Bold(true)
)

// View renders the header, the sidebar | the chat over the composer (or the help), and the status line.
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
	if m.help {
		rows = append(rows, box(textHelpTitle, m.helpLines(), m.width, l.paneH, true))
	} else {
		side := box(textConversations, m.sidebarLines(l.sideW-2, l.paneH-3), l.sideW, l.paneH, m.focus == focusList)
		if m.inboxView {
			side = box(fmt.Sprintf(textInbox, len(m.inbox)), m.inboxLines(l.sideW-2, l.paneH-3), l.sideW, l.paneH, m.focus == focusList)
		}
		chat := lipgloss.JoinVertical(lipgloss.Left,
			box(m.chatTitle(), m.chatWindow(l.chatW-2, l.chatH-3), l.chatW, l.chatH, m.focus == focusChat),
			m.composerBox(l.chatW),
		)
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, side, chat))
	}
	rows = append(rows, m.statusLines()...)
	return strings.Join(rows, "\n")
}

type layout struct {
	sideW, chatW, paneH, chatH int
}

const composerH = composeLines + 4 // borders, title, input and the hint line

func (m Model) layout() layout {
	paneH := max(m.height-1-len(m.statusLines()), composerH+5) // header and status
	sideW := clamp(m.width/4, 22, 40)
	return layout{sideW: sideW, chatW: max(m.width-sideW, 30), paneH: paneH, chatH: paneH - composerH}
}

func (m Model) header() string {
	who := fmt.Sprintf("%s (@%s)", sanitize(m.me.ActingAs.DisplayName), m.me.ActingAs.Handle)
	line := styleTitle.Render(textTitle) + styleDim.Render(" · "+fmt.Sprintf(textActingAs, who)+" · "+m.server)
	if n := len(m.inbox); n > 0 {
		line += styleDim.Render(" · ") + styleCurrent.Render(fmt.Sprintf(textInboxCount, n))
	}
	return ansi.Truncate(line, m.width, "…")
}

// sidebarLines lists the direct conversations, then the channels, with the number of open inbox items in each.
func (m Model) sidebarLines(width, height int) []string {
	if !m.conversationsLoaded {
		return []string{styleDim.Render(textLoading)}
	}
	unread := m.unread()
	var lines []string
	at := 0
	entries := m.entries()
	for i, e := range entries {
		switch {
		case i == 0:
			lines = append(lines, styleDim.Render(textDirectHeading))
		case !e.direct && entries[i-1].direct:
			lines = append(lines, "", styleDim.Render(textChannelsHeading))
		}
		label := e.label
		if n := unread[e.id]; n > 0 && e.id != "" {
			label = styleUnread.Render(e.label) + styleCurrent.Render(fmt.Sprintf(" (%d)", n))
		}
		if i == m.entry {
			at = len(lines)
		}
		lines = append(lines, m.selectable(" "+label, i == m.entry, m.focus == focusList, width))
	}
	if m.channelsLoaded && len(m.channels) == 0 {
		lines = append(lines, "", styleDim.Render(textChannelsHeading))
		lines = append(lines, wrap(styleDim.Render(textNoChannels), width)...)
	}
	from := max(at-height+2, 0)
	return lines[from:]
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
			m.selectable(top, i == m.item, m.focus == focusList, width),
			"  "+styleDim.Render(preview(shownBody(it.Message))),
			"")
	}
	return lines
}

// openEntry is the sidebar entry of the open conversation, if it is listed.
func (m Model) openEntry() (entry, bool) {
	for _, e := range m.entries() {
		if m.isOpen(e) || e.id != "" && e.id == m.openID {
			return e, true
		}
	}
	return entry{}, false
}

func (m Model) chatTitle() string {
	e, ok := m.openEntry()
	switch {
	case !ok:
		return textChat
	case e.topic != "":
		return e.label + " — " + sanitize(e.topic)
	case e.direct:
		return e.label + " · " + m.participantHandles() + m.agentPresence()
	default:
		return e.label
	}
}

// agentPresence says how the agents in the open direct conversation are: " · @anna/agent offline · queued".
func (m Model) agentPresence() string {
	var out strings.Builder
	for _, a := range m.openAgents() {
		if p, ok := m.presence[a.Id]; ok {
			out.WriteString(" · " + fmt.Sprintf(textAgentPresence, a.Handle, presenceTexts[p]))
		}
	}
	return out.String()
}

// participantHandles lists who is in the open direct conversation by handle.
func (m Model) participantHandles() string {
	for _, c := range m.conversations {
		if c.Id == m.openID {
			handles := make([]string, 0, len(c.Participants))
			for _, p := range c.Participants {
				handles = append(handles, "@"+p.Handle)
			}
			return strings.Join(handles, " ")
		}
	}
	return "@" + m.partner().Handle
}

// timeline is the open conversation's threads, oldest first: the chat reads top to bottom.
func (m Model) timeline() []client.Thread {
	out := slices.Clone(m.threads)
	slices.SortStableFunc(out, func(a, b client.Thread) int { return a.Root.CreatedAt.Compare(b.Root.CreatedAt) })
	return out
}

// chatWindow is the part of the chat that fits: the newest messages, or the selected thread.
func (m Model) chatWindow(width, height int) []string {
	if m.openID == "" && !m.openSelf {
		return []string{styleDim.Render(textNothingOpen)}
	}
	if m.threads == nil || m.openID != "" && m.threadsOf != m.openID {
		return []string{styleDim.Render(textLoading)}
	}
	if len(m.threads) == 0 {
		return wrap(styleDim.Render(textNoMessages), width)
	}
	all, start := m.chatLines(width)
	bottom := len(all)
	if start >= 0 && start < bottom-height {
		bottom = start + height
	}
	bottom = clamp(bottom-m.scrollBack, min(height, len(all)), len(all))
	window := all[max(bottom-height, 0):bottom]
	// Like a chat app, the newest message sits right above the composer.
	return append(make([]string, max(height-len(window), 0)), window...)
}

// maxScrollBack is how far the chat can scroll up.
func (m Model) maxScrollBack() int {
	if m.width == 0 {
		return 0
	}
	l := m.layout()
	all, _ := m.chatLines(l.chatW - 2)
	return max(len(all)-(l.chatH-3), 0)
}

// chatLines renders the timeline: each top-level message with its replies indented below it (or how many there
// are, until the thread is selected). The selected thread is marked; start is its first line, or -1. When the hub
// has older threads, the first line says how to load them.
func (m Model) chatLines(width int) (lines []string, start int) {
	start = -1
	switch {
	case m.loadingOlderThreads():
		lines = append(lines, styleDim.Render(textLoadingOlder), "")
	case m.olderThreads:
		lines = append(lines, styleDim.Render(ansi.Truncate(textOlderThreads, width, "…")), "")
	}
	for i, t := range m.timeline() {
		if i > 0 {
			lines = append(lines, "")
		}
		mark := "  "
		if t.Id == m.selected {
			start = len(lines)
			mark = styleCurrent.Render("▌ ")
		}
		for _, l := range m.threadLines(t, width-2) {
			lines = append(lines, mark+l)
		}
	}
	return lines, start
}

// threadLines renders one thread: the root message, then its replies indented.
func (m Model) threadLines(t client.Thread, width int) []string {
	msgs, loaded := m.messages[t.Id]
	if !loaded {
		msgs = []client.Message{t.Root}
	}
	lines := messageLines(msgs[0], width)
	if !loaded && t.ReplyCount > 0 {
		return append(lines, "  "+styleDim.Render("↳ "+replies(t.ReplyCount)+textSelectToShow))
	}
	bar := "  " + styleDim.Render("│ ")
	for _, r := range msgs[1:] {
		for _, l := range messageLines(r, width-4) {
			lines = append(lines, bar+l)
		}
	}
	return lines
}

// messageLines renders a message: a byline, then the body (Markdown) indented.
func messageLines(msg client.Message, width int) []string {
	posted := " · " + when(msg.CreatedAt)
	if msg.EditedAt != nil && msg.DeletedAt == nil {
		posted += " · " + fmt.Sprintf(textEdited, when(*msg.EditedAt))
	}
	lines := []string{styleByline.Render(byline(msg)) + styleDim.Render(posted)}
	if msg.DeletedAt != nil {
		return append(lines, "  "+styleDim.Render(shownBody(msg)))
	}
	for _, l := range renderMarkdown(msg.Body, width-2) {
		lines = append(lines, "  "+l)
	}
	return append(lines, cardLines(msg, width-2)...)
}

// cardLines renders a message's cards below its body: their text version from the hub (aligned columns, so long
// lines wrap instead of reflowing; a table's lines are cut instead), each behind a bar.
func cardLines(msg client.Message, width int) []string {
	if msg.Cards == nil {
		return nil
	}
	bar := "  " + styleCurrent.Render("▎") + " "
	var lines []string
	for _, c := range *msg.Cards {
		for _, l := range strings.Split(sanitize(c.Text), "\n") {
			if c.Type == "table" {
				// A table's rows stay rows: the columns that don't fit are cut, not wrapped (#89).
				lines = append(lines, bar+ansi.Truncate(l, max(width-2, 10), "…"))
				continue
			}
			for _, w := range strings.Split(ansi.Hardwrap(l, max(width-2, 10), true), "\n") {
				lines = append(lines, bar+w)
			}
		}
	}
	return lines
}

// composerBox is the always-visible composer, or the new-conversation prompt.
func (m Model) composerBox(width int) string {
	var title string
	var lines []string
	switch {
	case m.starting:
		title = textNewConversation
		lines = strings.Split(m.handles.View(), "\n")
	case m.selected != "":
		root := ""
		for _, t := range m.threads {
			if t.Id == m.selected {
				root = preview(shownBody(t.Root))
			}
		}
		title = textReplyTo + root
		lines = strings.Split(m.input.View(), "\n")
	default:
		e, _ := m.openEntry()
		title = fmt.Sprintf(textMessageTo, e.label)
		lines = strings.Split(m.input.View(), "\n")
	}
	for len(lines) < composeLines {
		lines = append(lines, "")
	}
	return box(title, append(lines, m.composerHint(width-2)), width, composerH, m.focus == focusInput)
}

// composerHint is the @ suggestions while there are some, else the keys.
func (m Model) composerHint(width int) string {
	if len(m.suggestions) > 0 {
		parts := make([]string, 0, len(m.suggestions))
		for i, s := range m.suggestions {
			if i == m.suggestion {
				parts = append(parts, styleSelected.Render("@"+s.handle)+styleDim.Render(" "+sanitize(s.who)))
			} else {
				parts = append(parts, "@"+s.handle)
			}
		}
		return ansi.Truncate(strings.Join(parts, "  "), width, "…")
	}
	switch {
	case m.focus != focusInput:
		return styleDim.Render(textComposeIdle)
	case m.starting:
		return styleDim.Render(textHandlesHint)
	default:
		return styleDim.Render(textComposeHint)
	}
}

func (m Model) helpLines() []string {
	lines := make([]string, 0, len(helpLines))
	for _, h := range helpLines {
		if h[1] == "" {
			lines = append(lines, styleTitle.Render(h[0])) // a section
			continue
		}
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

// sanitize shows control characters (escape sequences included) and bidi controls in text other people wrote
// visibly (termsafe), so a message can't drive the terminal or display differently from how it reads. Tabs
// become spaces.
func sanitize(s string) string {
	return strings.ReplaceAll(termsafe.Sanitize(s), "\t", " ")
}

// byline is "Anna's agent (@anna/agent) · claude-code · acme/web-app · #13 agent CLI", like `hub read`.
func byline(m client.Message) string {
	parts := []string{fmt.Sprintf("%s (@%s)", sanitize(m.Author.DisplayName), m.Author.Handle)}
	if m.Via != nil {
		if m.Via.Harness != nil && *m.Via.Harness != "" {
			parts = append(parts, sanitize(*m.Via.Harness))
		}
		if m.Via.Mode != nil && *m.Via.Mode != "" {
			parts = append(parts, sanitize(string(*m.Via.Mode))+" mode") // the hub's own record of the session (#184)
		}
		if m.Via.SessionId != nil && *m.Via.SessionId != "" {
			parts = append(parts, sanitize(client.ShortID(*m.Via.SessionId))) // the hub's record, from the token (#276)
		}
		if m.Via.Repo != nil && *m.Via.Repo != "" {
			parts = append(parts, sanitize(client.ShortRepo(*m.Via.Repo)))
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
// shownBody is a message's body, or for a deleted message its tombstone (#99).
func shownBody(m client.Message) string {
	if m.DeletedAt == nil {
		return m.Body
	}
	by := "?"
	if m.DeletedBy != nil {
		by = m.DeletedBy.DisplayName
	}
	return fmt.Sprintf(textMessageDeleted, sanitize(by), when(*m.DeletedAt))
}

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
