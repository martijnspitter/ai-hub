package domain

import (
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Repos of channels and threads (#291, ADR-0013): a repo is a normalised remote (github.com/acme/web-app), never a
// local path. A thread's repo is set on its first message and never changes; a channel's repo is optional at creation
// and any member may change it. Which repo a new thread works in is decided by a cascade (thread, channel, the
// agent's preferred repo): see the sessions' routing, not here.

// TypeChannelRepoSet is the event type of ChannelRepoSet.
const TypeChannelRepoSet = "channel.repo_set"

// ChannelRepoSet records that a member set or cleared (Repo "") the repo of a channel.
type ChannelRepoSet struct {
	SpaceID string `json:"space_id"`
	Repo    string `json:"repo,omitempty"`
	SetBy   string `json:"set_by"`
}

// EventType implements kernel.Event.
func (ChannelRepoSet) EventType() string { return TypeChannelRepoSet }

// Errors of repos.
var (
	ErrInvalidRepo = kernel.Invalid("invalid_repo", "the repo is not a normalised remote",
		"Use the remote without a scheme or .git, e.g. github.com/acme/web-app; never a local path.")
	ErrUnknownRepo = kernel.Invalid("unknown_repo", "this repo is not on the org's list",
		"Pick one from `hub repos`; an admin adds one with `hub admin repos add <remote>` (repos that runners report are only suggestions until then).")
	ErrNotChannelMember = kernel.Forbidden("not_channel_member", "only members of a channel can change its repo",
		"Join the channel first (hub join).")
)

// CheckRepo trims a repo and checks that it is a normalised remote; "" means none. Whether the hub knows it is the
// caller's to check (it needs the repos read model).
func CheckRepo(repo string) (string, error) {
	repo = strings.TrimSpace(repo)
	if repo != "" && !kernel.ValidRepo(repo) {
		return "", ErrInvalidRepo
	}
	return repo, nil
}

// SetChannelRepo sets (or with "" clears) the channel's repo. Only a member may; setting what it is records nothing.
func SetChannelRepo(c Channel, actorID, repo string) ([]kernel.Event, error) {
	if !c.Exists {
		return nil, ErrChannelNotFound
	}
	if !c.ActorMember {
		return nil, ErrNotChannelMember
	}
	repo, err := CheckRepo(repo)
	if err != nil {
		return nil, err
	}
	if repo == c.Repo {
		return nil, nil
	}
	return []kernel.Event{ChannelRepoSet{SpaceID: c.ID, Repo: repo, SetBy: actorID}}, nil
}

// StartedIn gives the thread that messageID's MessagePosted starts its repo (a normalised remote, "" for none). A
// message that isn't posted among events, or that doesn't start a thread, is an error of the caller's: the repo of a
// thread can't be set later.
func StartedIn(events []kernel.Event, messageID, repo string) ([]kernel.Event, error) {
	repo, err := CheckRepo(repo)
	if err != nil || repo == "" {
		return events, err
	}
	out := make([]kernel.Event, len(events))
	copy(out, events)
	for i, e := range out {
		if p, ok := e.(MessagePosted); ok && p.MessageID == messageID && p.ThreadID == messageID {
			p.Repo = repo
			out[i] = p
		}
	}
	return out, nil
}
