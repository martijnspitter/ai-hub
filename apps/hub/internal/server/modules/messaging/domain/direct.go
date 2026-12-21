package domain

import (
	"slices"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Party is someone named in a direct conversation: an actor, and for a personal agent the person it acts for
// (OwnerID, "" for everyone else). Handle is the normalized handle it was named by, when it was named.
type Party struct {
	ID      string
	OwnerID string
	Handle  string
}

// ResolveDirect is the participant set of the direct conversation that creator starts with the actors named by
// handles: sorted and deduplicated, so the same people always make the same set. resolved maps normalized handles
// to parties; naming an unknown handle is an error.
//
// An agent counts as its owner (ADR-0008, #833): Anna's agent talking to Bob is the conversation {Anna, Bob}, and
// Bob talking to Anna's agent is too. The agent is not a participant of it. It takes part as part of Anna's unit
// (ADR-0007), and it is woken only when mentioned (AddressedMentions). The exception is a conversation with only
// its owner: Anna and her agent are two actors of the same person, so {Anna, Anna's agent} stays its own conversation.
func ResolveDirect(creator Party, handles []string, resolved map[string]Party) ([]string, error) {
	if len(handles) == 0 {
		return nil, kernel.Invalid("no_participants", "name at least one person or agent to talk to",
			"Pass handles such as bob or bob/agent.")
	}
	if len(handles) > MaxParticipants {
		return nil, kernel.Invalid("too_many_participants", "a direct conversation can name at most 20 people and agents",
			"Use a channel for larger groups (POST /v1/channels).")
	}
	parties := []Party{creator}
	for _, raw := range handles {
		h := NormalizeHandle(raw)
		p, ok := resolved[h]
		if !ok {
			return nil, kernel.NotFound("actor_not_found", "nobody has the handle @"+h,
				"People are @<handle> and their agents @<handle>/agent; list people with GET /v1/users.")
		}
		parties = append(parties, p)
	}
	return DirectParticipants(parties), nil
}

// DirectParticipants is the participant set of a direct conversation between parties, by the rule of ResolveDirect:
// each agent counts as its owner, except in a conversation with only its owner. It is sorted and deduplicated.
// ResolveDirect names the parties by handle; the hub's own messages for an ask (#833) know them by id.
func DirectParticipants(parties []Party) []string {
	var literal, counted []string
	for _, p := range parties {
		literal = addOnce(literal, p.ID)
		if p.OwnerID != "" {
			counted = addOnce(counted, p.OwnerID)
		} else {
			counted = addOnce(counted, p.ID)
		}
	}
	set := counted
	if len(counted) == 1 {
		set = literal
	}
	slices.Sort(set)
	return set
}

func addOnce(set []string, id string) []string {
	if slices.Contains(set, id) {
		return set
	}
	return append(set, id)
}

// AddressedMentions is who the hub mentions for a message that is addressed to addressed in a conversation of
// participants: the personal agents among them that took part only as their owner (#833). Their owner is a
// participant and they are not, so the message would not reach them (an agent is not woken by a message to its owner,
// ADR-0008), and a mention wakes it as a direct message does. It leaves out the author, anyone who is a participant
// (a direct message reaches them already) and everyone else: only the agents of the conversation's people are reached.
func AddressedMentions(participants []string, authorID string, addressed []Party) []Party {
	var out []Party
	for _, p := range addressed {
		if p.OwnerID != "" && p.ID != authorID && slices.Contains(participants, p.OwnerID) && !slices.Contains(participants, p.ID) {
			if !slices.ContainsFunc(out, func(q Party) bool { return q.ID == p.ID }) {
				out = append(out, p)
			}
		}
	}
	return out
}

// WithAddressed is body with the handles of addressed that it doesn't mention yet added as a last line, for a message
// that is posted later and can't carry them: a scheduled message keeps its text only (#833).
func WithAddressed(body string, addressed []string) string {
	mentioned := MentionedHandles(body)
	var add []string
	for _, raw := range addressed {
		h := NormalizeHandle(raw)
		if !slices.Contains(mentioned, h) && !slices.Contains(add, h) {
			add = append(add, h)
		}
	}
	if len(add) == 0 {
		return body
	}
	line := ""
	for _, h := range add {
		line += " @" + h
	}
	return body + "\n\n" + line[1:]
}
