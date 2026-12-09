package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Names (#402): a person's own display name and the name an owner gives their agent. The handle never changes.

// TypeUserProfileUpdated is the event type of UserProfileUpdated.
const TypeUserProfileUpdated = "user.profile_updated"

// MaxNameRunes is the longest display name, of a person or of an agent.
const MaxNameRunes = 80

// UserProfileUpdated records that a person changed their own display name. The projector also renames their
// personal agent when its name is derived, so the event carries nothing else.
type UserProfileUpdated struct {
	UserID      string `json:"user_id"`
	DisplayName string `json:"display_name"`
}

// EventType implements kernel.Event.
func (UserProfileUpdated) EventType() string { return TypeUserProfileUpdated }

// Errors of names.
var (
	ErrInvalidName = kernel.Invalid("invalid_name", "the name is empty, too long or has control characters",
		"Use 1 to 80 characters on a single line.")
	ErrNameTaken = kernel.Conflict("name_taken", "this name is already used by a person or another agent",
		"An agent's name can't equal (ignoring case and accents) a person's name or handle, or another agent's name or handle, "+
			"and the name you can be @-mentioned by (the name in lowercase, spaces as '-') can't equal anyone's handle or another agent's. Pick another name.")
)

// ValidName trims a display name and checks its length and characters.
func ValidName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" || utf8.RuneCountInString(name) > MaxNameRunes || hasControl(name, false) {
		return "", ErrInvalidName
	}
	return name, nil
}

// SetUserName decides a person's change of their own display name; the same name records nothing.
func SetUserName(userID, current, raw string) ([]kernel.Event, error) {
	name, err := ValidName(raw)
	if err != nil {
		return nil, err
	}
	if name == current {
		return nil, nil
	}
	return []kernel.Event{UserProfileUpdated{UserID: userID, DisplayName: name}}, nil
}

// FoldName is how names are compared: lowercase, accents removed, runs of space collapsed ("Zoë" equals "zoe").
func FoldName(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		if unicode.Is(unicode.Mn, r) {
			continue // a combining accent (decomposed input)
		}
		if f, ok := accentFold[r]; ok {
			r = f
		}
		if unicode.IsSpace(r) {
			r = ' '
		}
		b.WriteRune(r)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

var accentFold = func() map[rune]rune {
	m := map[rune]rune{'ß': 's', 'ø': 'o', 'đ': 'd', 'ł': 'l', 'ı': 'i', 'æ': 'a', 'œ': 'o'}
	for base, accented := range map[rune]string{
		'a': "àáâãäåāăąǎ", 'c': "çćĉċč", 'd': "ďð", 'e': "èéêëēĕėęě", 'g': "ĝğġģ", 'h': "ĥ", 'i': "ìíîïĩīĭįǐ", 'j': "ĵ",
		'k': "ķ", 'l': "ĺļľ", 'n': "ñńņňǹ", 'o': "òóôõöōŏőǒ", 'r': "ŕŗř", 's': "śŝşš", 't': "ţťþ", 'u': "ùúûüũūŭůűųǔ",
		'w': "ŵ", 'y': "ýÿŷ", 'z': "źżž",
	} {
		for _, r := range accented {
			m[r] = base
		}
	}
	return m
}()

// NameOf decides an agent's name change. owner is the owner's display name (the derived name is built from it); taken
// holds the FoldName of every name (and the mention name of every other agent's name) the agent's name must not equal. It returns the custom name ("" for derived) and the
// display name to show.
func nameOf(raw, owner string, taken map[string]bool) (custom, display string, err error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", AgentDisplayName(owner), nil
	}
	if name, err = ValidName(name); err != nil {
		return "", "", err
	}
	if taken[FoldName(name)] || (MentionName(name) != "" && taken[MentionName(name)]) {
		return "", "", ErrNameTaken
	}
	return name, name, nil
}

// MaxMentionNameLen is the longest mention name; a longer one is cut at a word boundary of the name's characters.
const MaxMentionNameLen = 40

// MentionName is what @-mentions an agent by its own name (#610): the name folded like FoldName (lowercase, accents
// removed), spaces becoming '-', and anything a mention can't carry (emoji, punctuation, other scripts) dropped, so
// "Zoë Bot 🤖" is "zoe-bot". It is "" when nothing is left ("🤖"): the agent then has no mention name and is
// mentioned by its handle alone. A mention is [A-Za-z0-9-] and starts with a letter or digit, so the result does too.
func MentionName(name string) string {
	var b strings.Builder
	dash := true // a leading dash is never written
	for _, r := range FoldName(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		case r == ' ' || r == '-':
			if !dash {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	out := b.String()
	if len(out) > MaxMentionNameLen {
		out = out[:MaxMentionNameLen]
	}
	return strings.TrimRight(out, "-")
}
