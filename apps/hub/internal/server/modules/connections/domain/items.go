package domain

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// TypeLinkedItemChanged is the event that tells a thread's readers a pull request or an issue it references changed.
const TypeLinkedItemChanged = "thread.linked_item_changed"

// Kinds of linked item, as the Overview's references name them.
const (
	ItemPullRequest = "pull_request"
	ItemIssue       = "issue"
)

// States of a linked item. A pull request is open, draft, merged or closed; an issue is open or closed.
const (
	ItemOpen   = "open"
	ItemDraft  = "draft"
	ItemMerged = "merged"
	ItemClosed = "closed"
)

// ItemKind is the kind of item a GitHub event type is about.
func ItemKind(event string) string {
	if event == GitHubPullRequest {
		return ItemPullRequest
	}
	return ItemIssue
}

// ItemState is the state a delivery says an item is in.
func ItemState(state string, merged, draft bool) string {
	switch {
	case merged:
		return ItemMerged
	case state == "closed":
		return ItemClosed
	case draft:
		return ItemDraft
	default:
		return ItemOpen
	}
}

// ItemKey is the key of an item whatever way its repository was written: `acme/Web-App#12` and `acme/web-app#12` are one.
func ItemKey(repo string, number int64) string {
	return fmt.Sprintf("%s#%d", strings.ToLower(repo), number)
}

// StateOf is the state of the item a received event describes.
func (e EventReceived) StateOf() string { return ItemState(e.State, e.Merged, e.Draft) }

// ProviderTime is when the provider says the item last changed, or the zero time.
func (e EventReceived) ProviderTime() time.Time {
	t, err := time.Parse(time.RFC3339, e.UpdatedAt)
	if err != nil {
		return time.Time{}
	}
	return t
}

// LinkedItemChanged tells the readers of a thread that an item it references changed: its state, title, reviewers or
// withheld fields. It is announced with the thread's own scope, so exactly those who can read the thread are told
// (ADR-0037 decision 3), and it is the web's cue to update the thread's references. Change is what happened to the state
// ("opened", "merged", …), empty when the state is the same.
type LinkedItemChanged struct {
	ThreadID      string   `json:"thread_id"`
	Source        string   `json:"source"` // the connector kind: "github" or "linear"
	Repository    string   `json:"repository"`
	Number        int64    `json:"number"`
	Kind          string   `json:"kind"`
	Title         string   `json:"title"`
	State         string   `json:"state"`
	PreviousState string   `json:"previous_state"`
	Change        string   `json:"change"`
	URL           string   `json:"url"`
	Author        string   `json:"author"`
	Reviewers     []string `json:"reviewers"`
	Withheld      []string `json:"withheld"`
	// An issue's status, by name ("In progress") and by type (Linear's state type, GitHub's category: #425, #761); empty
	// without one. A Linear issue's assignee and priority (#425); empty for GitHub.
	Status    string `json:"status,omitempty"`
	StateType string `json:"state_type,omitempty"`
	Assignee  string `json:"assignee,omitempty"`
	Priority  string `json:"priority,omitempty"`
	// A pull request's CI (#424): running, passed or failed, with the checks that ended, all of them and those that failed; empty
	// while the hub knows of no check.
	CIState  string `json:"ci_state,omitempty"`
	CIDone   int    `json:"ci_done,omitempty"`
	CITotal  int    `json:"ci_total,omitempty"`
	CIFailed int    `json:"ci_failed,omitempty"`
}

// EventType implements kernel.Event.
func (LinkedItemChanged) EventType() string { return TypeLinkedItemChanged }

// Item is a pull request or an issue as the hub last learned it.
type Item struct {
	Repository string
	Number     int64
	Kind       string
	Title      string
	State      string
	Author     string
	URL        string
	Reviewers  []string
	Withheld   []string
	CI         CI
	// An issue's status (#761): GitHub's name and category; empty without one.
	Status    string
	StateType string
}

// Change says what happened to an item's state between two deliveries, in the words of the event line ("merged"), or ""
// when nothing is worth a line. previous is "" for an item the hub hears of for the first time: that is news only when it
// was just opened or already ended (a late webhook), never when the hub merely fetched it (action "reconciled" or any
// fetch: first knowledge is not a change).
func Change(previous, state, action string, fetched bool) string {
	if previous == state {
		return ""
	}
	if previous == "" {
		switch {
		case fetched:
			return ""
		case state == ItemMerged || state == ItemClosed:
			return state
		case action == "opened":
			return "opened"
		}
		return ""
	}
	switch {
	case state == ItemMerged || state == ItemClosed:
		return state
	case state == ItemDraft:
		return "converted to draft"
	case previous == ItemDraft:
		return "ready for review"
	default:
		return "reopened"
	}
}

var oneLineRE = regexp.MustCompile(`\s+`)

// Line is the text of an event line: "GitHub · pull request acme/web-app#812 merged: Fix the login". The title is the
// outside's own text, passed through the secret guard before it got here; a withheld one is named instead.
func Line(i Item, change string) string {
	what := "issue"
	if i.Kind == ItemPullRequest {
		what = "pull request"
	}
	line := fmt.Sprintf("%s · %s %s#%d %s", cards.SourceName(KindGitHub), what, i.Repository, i.Number, change)
	title := oneLineRE.ReplaceAllString(strings.TrimSpace(i.Title), " ")
	switch {
	case title != "":
		line += ": " + title
	case contains(i.Withheld, "title"):
		line += ": withheld: secret detected"
	}
	return line
}

func contains(l []string, s string) bool {
	for _, v := range l {
		if v == s {
			return true
		}
	}
	return false
}

// Announce decides what a thread is told about a changed item: the LinkedItemChanged event, always; the event line is the
// caller's to post when it returns a non-empty text (it is the same change, once per thread).
func Announce(threadID string, prev string, next Item, action string, fetched bool) (LinkedItemChanged, string) {
	change := Change(prev, next.State, action, fetched)
	ev := LinkedItemChanged{
		ThreadID: threadID, Source: KindGitHub, Repository: next.Repository, Number: next.Number, Kind: next.Kind, Title: next.Title,
		State: next.State, PreviousState: prev, Change: change, URL: next.URL, Author: next.Author,
		Reviewers: nonNil(next.Reviewers), Withheld: nonNil(next.Withheld), Status: next.Status, StateType: next.StateType,
		CIState: next.CI.State, CIDone: next.CI.Done, CITotal: next.CI.Total, CIFailed: next.CI.Failed,
	}
	if change == "" {
		return ev, ""
	}
	return ev, Line(next, change)
}

func nonNil(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

var _ kernel.Event = LinkedItemChanged{}
