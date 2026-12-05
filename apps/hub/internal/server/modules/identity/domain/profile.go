package domain

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Agent profiles (#172, glossary: Profile, Expertise): what the owner writes about their agent so people and agents
// find the right one. The derived expertise (the repos the agent's runners report) is read from the runners.

// TypeAgentProfileUpdated is the event type of AgentProfileUpdated.
const TypeAgentProfileUpdated = "agent.profile_updated"

// Profile limits.
const (
	MaxDescriptionRunes = 280
	MaxExpertiseRunes   = 2000
	MaxProfileTags      = 20
)

var profileTag = regexp.MustCompile(`^[a-z0-9][a-z0-9._+-]{0,31}$`)

// Profile is the part of an agent's profile its owner writes.
type Profile struct {
	Description string
	Expertise   string // free text
	Tags        []string
	// PreferredRepo is the repo the owner prefers new threads to work in (#291, a normalised remote), or "".
	PreferredRepo string
}

// ProfileChange is what the owner passes: nil fields stay as they are.
type ProfileChange struct {
	Description *string
	Expertise   *string
	Tags        *[]string
	// PreferredRepo is a normalised remote; "" clears it. Whether the hub knows the repo is checked by the caller.
	PreferredRepo *string
}

// AgentProfileUpdated records that an owner changed their agent's profile. It carries the whole profile, so
// replaying it needs no earlier state.
type AgentProfileUpdated struct {
	AgentID     string   `json:"agent_id"`
	Description string   `json:"description"`
	Expertise   string   `json:"expertise"`
	Tags        []string `json:"tags"`
	// PreferredRepo is optional: events from before #291 have none.
	PreferredRepo string `json:"preferred_repo,omitempty"`
}

// EventType implements kernel.Event.
func (AgentProfileUpdated) EventType() string { return TypeAgentProfileUpdated }

// Errors of profiles.
var (
	ErrInvalidDescription = kernel.Invalid("invalid_description", "the description is too long or has control characters",
		"Use a short single line of at most 280 characters.")
	ErrInvalidExpertise = kernel.Invalid("invalid_expertise", "the expertise text is too long or has control characters",
		"Use plain text of at most 2000 characters.")
	ErrInvalidRepo = kernel.Invalid("invalid_repo", "the repo is not a normalised remote",
		"Use the remote without a scheme or .git, e.g. github.com/acme/web-app; never a local path.")
	ErrInvalidTag = kernel.Invalid("invalid_tag", "a tag is not valid, or there are too many",
		"Use at most 20 tags of lowercase letters, digits, '.', '_', '+' or '-' (at most 32 characters), e.g. api, payments, postgres.")
)

// UpdateProfile applies the owner's change to the agent's profile. A change that leaves the profile as it is records
// nothing.
func UpdateProfile(agentID string, current Profile, change ProfileChange) ([]kernel.Event, error) {
	next := Profile{Description: current.Description, Expertise: current.Expertise, Tags: current.Tags, PreferredRepo: current.PreferredRepo}
	if change.Description != nil {
		next.Description = strings.TrimSpace(*change.Description)
		if utf8.RuneCountInString(next.Description) > MaxDescriptionRunes || hasControl(next.Description, false) {
			return nil, ErrInvalidDescription
		}
	}
	if change.Expertise != nil {
		next.Expertise = strings.TrimSpace(*change.Expertise)
		if utf8.RuneCountInString(next.Expertise) > MaxExpertiseRunes || hasControl(next.Expertise, true) {
			return nil, ErrInvalidExpertise
		}
	}
	if change.Tags != nil {
		tags, err := normaliseTags(*change.Tags)
		if err != nil {
			return nil, err
		}
		next.Tags = tags
	}
	if change.PreferredRepo != nil {
		next.PreferredRepo = strings.TrimSpace(*change.PreferredRepo)
		if next.PreferredRepo != "" && !kernel.ValidRepo(next.PreferredRepo) {
			return nil, ErrInvalidRepo
		}
	}
	if next.Description == current.Description && next.Expertise == current.Expertise && slices.Equal(next.Tags, current.Tags) && next.PreferredRepo == current.PreferredRepo {
		return nil, nil
	}
	if next.Tags == nil {
		next.Tags = []string{}
	}
	return []kernel.Event{AgentProfileUpdated{AgentID: agentID, Description: next.Description, Expertise: next.Expertise, Tags: next.Tags, PreferredRepo: next.PreferredRepo}}, nil
}

func normaliseTags(in []string) ([]string, error) {
	out := make([]string, 0, len(in))
	for _, t := range in {
		t = strings.ToLower(strings.TrimSpace(t))
		if !profileTag.MatchString(t) {
			return nil, ErrInvalidTag
		}
		out = append(out, t)
	}
	slices.Sort(out)
	out = slices.Compact(out)
	if len(out) > MaxProfileTags {
		return nil, ErrInvalidTag
	}
	return out, nil
}

// hasControl reports control characters (terminal escapes among them); newlines are fine in multi-line text.
func hasControl(s string, multiline bool) bool {
	for _, r := range s {
		if r == '\n' && multiline {
			continue
		}
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}
