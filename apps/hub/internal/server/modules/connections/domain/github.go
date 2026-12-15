package domain

import (
	"encoding/json"
	"slices"
	"strings"
	"unicode/utf8"
)

// GitHub event types the hub records; every other type is acknowledged and ignored.
const (
	GitHubPullRequest = "pull_request"
	GitHubIssues      = "issues"
)

// Limits of what a delivery may put into an event, so an outside system can't fill the log.
const (
	maxTitleRunes = 500
	maxRefRunes   = 255
	maxURLRunes   = 500
	maxLabels     = 30
	maxLabelRunes = 100
)

// Recorded reports whether the hub records deliveries of this GitHub event type.
func Recorded(event string) bool {
	return event == GitHubPullRequest || event == GitHubIssues || event == GitHubCheckSuite || event == GitHubCheckRun
}

type ghUser struct {
	Login string `json:"login"`
}

type ghItem struct {
	Number    int64    `json:"number"`
	Title     string   `json:"title"`
	State     string   `json:"state"`
	Merged    bool     `json:"merged"`
	Draft     bool     `json:"draft"`
	Reviewers []ghUser `json:"requested_reviewers"`
	HTMLURL   string   `json:"html_url"`
	UpdatedAt string   `json:"updated_at"`
	User      ghUser   `json:"user"`
	Status    *struct {
		Name     string `json:"name"`
		Category string `json:"category"`
	} `json:"status"` // an issue's status (#761); null in a repo without statuses
	Head struct {
		Ref string `json:"ref"`
		SHA string `json:"sha"`
	} `json:"head"`
	Base struct {
		Ref string `json:"ref"`
	} `json:"base"`
}

type ghPayload struct {
	Action     string  `json:"action"`
	Number     int64   `json:"number"`
	PullReq    *ghItem `json:"pull_request"`
	Issue      *ghItem `json:"issue"`
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
	Sender ghUser `json:"sender"`
}

// ParseGitHub trims a verified GitHub delivery of a recorded event type (Recorded) to an EventReceived.
// containsSecret decides whether a text holds a secret: such a text is left empty and its field is named in Withheld
// (ADR-0037 decision 11); the value is never kept. The caller sets the connection and the delivery id.
func ParseGitHub(event string, body []byte, containsSecret func(string) bool) (EventReceived, error) {
	var p ghPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return EventReceived{}, ErrInvalidPayload
	}
	if event == GitHubCheckSuite || event == GitHubCheckRun {
		return ParseGitHubCheck(event, body, containsSecret)
	}
	item := p.Issue
	if event == GitHubPullRequest {
		item = p.PullReq
	}
	if item == nil || p.Action == "" {
		return EventReceived{}, ErrInvalidPayload
	}
	labels, err := labelNames(body)
	if err != nil {
		return EventReceived{}, err
	}
	w := &withholder{contains: containsSecret, withheld: []string{}}
	e := EventReceived{
		Source: KindGitHub, Event: event, Action: w.text("action", p.Action, maxRefRunes),
		Repository: w.text("repository", p.Repository.FullName, maxRefRunes),
		Number:     item.Number, Title: w.text("title", item.Title, maxTitleRunes),
		State: w.text("state", item.State, maxRefRunes), Merged: item.Merged, Draft: item.Draft,
		URL:        w.text("url", item.HTMLURL, maxURLRunes),
		HeadBranch: w.text("head_branch", item.Head.Ref, maxRefRunes), BaseBranch: w.text("base_branch", item.Base.Ref, maxRefRunes),
		Author: w.text("author", item.User.Login, maxRefRunes), Sender: w.text("sender", p.Sender.Login, maxRefRunes),
		UpdatedAt: w.text("updated_at", item.UpdatedAt, maxRefRunes), Labels: []string{},
	}
	// GitHub's issue status (#761): its name to show and its category (backlog, planned, started, completed, not_planned,
	// duplicate, …) to decide by, never the name, which a repo can rename. Without one the item is open or closed, as before.
	if event == GitHubIssues && item.Status != nil {
		e.Status = w.text("status", item.Status.Name, maxRefRunes)
		e.StateType = w.text("state_type", item.Status.Category, maxRefRunes)
	}
	if ValidSHA(item.Head.SHA) {
		e.HeadSHA = strings.ToLower(item.Head.SHA)
	}
	if e.Number == 0 {
		e.Number = p.Number
	}
	for i, r := range item.Reviewers {
		if i == maxLabels {
			break
		}
		if login := w.text("reviewers", r.Login, maxRefRunes); login != "" {
			e.Reviewers = append(e.Reviewers, login)
		}
	}
	for i, l := range labels {
		if i == maxLabels {
			break
		}
		if name := w.text("labels", l, maxLabelRunes); name != "" {
			e.Labels = append(e.Labels, name)
		}
	}
	e.Withheld = w.withheld
	return e, nil
}

// labelNames reads the label names of the delivery's item (a label's "name"; the item types above only need logins).
func labelNames(body []byte) ([]string, error) {
	var p struct {
		PullReq *struct {
			Labels []struct {
				Name string `json:"name"`
			} `json:"labels"`
		} `json:"pull_request"`
		Issue *struct {
			Labels []struct {
				Name string `json:"name"`
			} `json:"labels"`
		} `json:"issue"`
	}
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, ErrInvalidPayload
	}
	var out []string
	if p.PullReq != nil {
		for _, l := range p.PullReq.Labels {
			out = append(out, l.Name)
		}
	}
	if p.Issue != nil {
		for _, l := range p.Issue.Labels {
			out = append(out, l.Name)
		}
	}
	return out, nil
}

// withholder cleans outside texts: control characters out, length capped, secrets withheld.
type withholder struct {
	contains func(string) bool
	withheld []string
}

func (w *withholder) text(field, s string, maxRunes int) string {
	if w.contains != nil && w.contains(s) {
		if !slices.Contains(w.withheld, field) {
			w.withheld = append(w.withheld, field)
		}
		return ""
	}
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return ' '
		}
		if r < ' ' || r == 0x7f {
			return -1
		}
		return r
	}, s)
	if utf8.RuneCountInString(s) > maxRunes {
		s = string([]rune(s)[:maxRunes])
	}
	return strings.TrimSpace(s)
}
