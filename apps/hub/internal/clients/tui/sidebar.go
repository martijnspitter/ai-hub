package tui

import (
	"slices"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// entry is a conversation or channel in the sidebar.
type entry struct {
	id     string // space id (spc_…); empty for the conversation with your own agent before it exists
	direct bool
	self   bool // the conversation within your own unit (you and your agent), pinned on top
	label  string
	topic  string // channels only
}

// entries are the sidebar: the conversation with your own agent first, then your other direct conversations
// (latest activity first, as the hub lists them), then the channels.
func (m Model) entries() []entry {
	self := entry{direct: true, self: true, label: sanitize(m.partner().DisplayName)}
	var direct []entry
	for _, c := range m.conversations {
		if m.isSelf(c) {
			self.id = c.Id
			continue
		}
		direct = append(direct, entry{id: c.Id, direct: true, label: m.conversationLabel(c)})
	}
	out := append([]entry{self}, direct...)
	for _, c := range m.channels {
		out = append(out, entry{id: c.Id, label: "#" + c.Name, topic: c.Topic})
	}
	return out
}

// partner is the other half of the caller's unit: their agent, or the person when acting as the agent.
func (m Model) partner() client.Actor {
	if m.me.ActingAs.Id == m.me.Agent.Id {
		return client.Actor{Id: m.me.User.Id, Handle: m.me.User.Handle, DisplayName: m.me.User.DisplayName, Type: client.ActorTypeUser}
	}
	return client.Actor{Id: m.me.Agent.Id, Handle: m.me.Agent.Handle, DisplayName: m.me.Agent.DisplayName, Type: client.ActorTypeAgent}
}

// isSelf reports whether c is the conversation between the caller and their own agent, and nobody else.
func (m Model) isSelf(c client.DirectConversation) bool {
	ids := make([]string, 0, len(c.Participants))
	for _, p := range c.Participants {
		ids = append(ids, p.Id)
	}
	slices.Sort(ids)
	unit := []string{m.me.User.Id, m.me.Agent.Id}
	slices.Sort(unit)
	return slices.Equal(ids, unit)
}

// conversationLabel names a conversation by the participants other than the caller's unit.
func (m Model) conversationLabel(c client.DirectConversation) string {
	var names []string
	for _, p := range c.Participants {
		if p.Id != m.me.User.Id && p.Id != m.me.Agent.Id {
			names = append(names, sanitize(p.DisplayName))
		}
	}
	return strings.Join(names, ", ")
}

// unread counts the open inbox items per space.
func (m Model) unread() map[string]int {
	out := map[string]int{}
	for _, it := range m.inbox {
		out[it.ChannelId]++
	}
	return out
}
