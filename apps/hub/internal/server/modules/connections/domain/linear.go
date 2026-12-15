package domain

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Linear (ADR-0037, #425): the hub's read-only connection to the org's Linear workspace. Pure rules: what a delivery says,
// what a thread's link to an issue is, what an event line tells.

// Linear event types the hub records, as Linear names them in `type` of a delivery and in `Linear-Event`; every other type
// is acknowledged and ignored.
const (
	LinearIssue   = "Issue"
	LinearComment = "Comment"
)

// LinearRecorded reports whether the hub records deliveries of this Linear event type.
func LinearRecorded(event string) bool { return event == LinearIssue || event == LinearComment }

// Actions of a Linear delivery.
const (
	LinearCreate = "create"
	LinearUpdate = "update"
	LinearRemove = "remove"
)

// States of a Linear issue the hub shows next to its status (the workflow state's name, "In progress"): open until it is
// completed or canceled.
const (
	LinearOpen   = ItemOpen
	LinearClosed = ItemClosed
)

// LinearItemState is the generic state of an issue from its workflow state's type (triage, backlog, unstarted, started,
// completed, canceled): the status name is the team's own wording and is shown beside it.
func LinearItemState(stateType string) string {
	if stateType == "completed" || stateType == "canceled" {
		return LinearClosed
	}
	return LinearOpen
}

// LinearPriority is the name of a Linear priority (0-4).
func LinearPriority(p int) string {
	switch p {
	case 1:
		return "Urgent"
	case 2:
		return "High"
	case 3:
		return "Medium"
	case 4:
		return "Low"
	default:
		return "No priority"
	}
}

// Limits of a Linear comment's text in an event: a card holds 10,000 bytes (cards.MaxDataBytes), and the line has the
// rest of its fields besides.
const maxCommentRunes = 4000

// LinearTolerance is how far a delivery's own timestamp may be from the hub's clock: Linear's advice is one minute. A
// delivery outside it is a replay of an old one (or a clock that is wrong), refused.
const LinearTolerance = time.Minute

type lnUser struct {
	Name string `json:"name"`
}

type lnPayload struct {
	Action           string          `json:"action"`
	Type             string          `json:"type"`
	URL              string          `json:"url"`
	WebhookTimestamp int64           `json:"webhookTimestamp"`
	Data             json.RawMessage `json:"data"`
}

type lnIssue struct {
	ID            string `json:"id"`
	Identifier    string `json:"identifier"`
	Number        int64  `json:"number"`
	Title         string `json:"title"`
	URL           string `json:"url"`
	UpdatedAt     string `json:"updatedAt"`
	Priority      int    `json:"priority"`
	PriorityLabel string `json:"priorityLabel"`
	State         struct {
		Name string `json:"name"`
		Type string `json:"type"`
	} `json:"state"`
	Team struct {
		Key string `json:"key"`
	} `json:"team"`
	Assignee *lnUser `json:"assignee"`
}

type lnComment struct {
	ID        string  `json:"id"`
	Body      string  `json:"body"`
	UpdatedAt string  `json:"updatedAt"`
	IssueID   string  `json:"issueId"`
	User      *lnUser `json:"user"`
	Issue     *struct {
		ID         string `json:"id"`
		Identifier string `json:"identifier"`
		Title      string `json:"title"`
	} `json:"issue"`
}

// ErrInvalidLinearPayload is a delivery whose body isn't what its type says (after its signature was verified).
var ErrInvalidLinearPayload = kernel.Invalid("invalid_webhook_payload", "the delivery's body is not a Linear issue or comment event",
	"Check that the Linear webhook sends Issues and Comments as JSON.")

// LinearTimestamp is the time a verified delivery says it was sent (its webhookTimestamp, milliseconds since the epoch).
func LinearTimestamp(body []byte) (time.Time, bool) {
	var p lnPayload
	if json.Unmarshal(body, &p) != nil || p.WebhookTimestamp <= 0 {
		return time.Time{}, false
	}
	return time.UnixMilli(p.WebhookTimestamp), true
}

// LinearFresh says a delivery sent at `sent` is recent enough at `now`.
func LinearFresh(sent, now time.Time) bool {
	d := now.Sub(sent)
	return d < LinearTolerance && d > -LinearTolerance
}

// ParseLinear trims a verified Linear delivery of a recorded type (LinearRecorded) to an EventReceived, as ParseGitHub does:
// texts through containsSecret (a hit is left empty and named in Withheld), control characters out, lengths capped. A comment
// names its issue by id: the caller fills in the team and number it knows that id by.
func ParseLinear(body []byte, containsSecret func(string) bool) (EventReceived, error) {
	var p lnPayload
	if err := json.Unmarshal(body, &p); err != nil || p.Action == "" || len(p.Data) == 0 {
		return EventReceived{}, ErrInvalidLinearPayload
	}
	w := &withholder{contains: containsSecret, withheld: []string{}}
	e := EventReceived{Source: KindLinear, Event: p.Type, Action: w.text("action", p.Action, maxRefRunes), Labels: []string{}}
	switch p.Type {
	case LinearIssue:
		var i lnIssue
		if json.Unmarshal(p.Data, &i) != nil {
			return EventReceived{}, ErrInvalidLinearPayload
		}
		team, number := i.Team.Key, i.Number
		if t, n, ok := splitIdentifier(i.Identifier); ok && (team == "" || number == 0) {
			team, number = t, n
		}
		if team == "" || number <= 0 || i.ID == "" {
			return EventReceived{}, ErrInvalidLinearPayload
		}
		e.Repository, e.Number, e.IssueID = strings.ToUpper(w.text("repository", team, maxRefRunes)), number, w.text("issue_id", i.ID, maxRefRunes)
		e.Title, e.URL = w.text("title", i.Title, maxTitleRunes), w.text("url", firstOf(i.URL, p.URL), maxURLRunes)
		e.Status, e.StateType = w.text("status", i.State.Name, maxRefRunes), w.text("state_type", i.State.Type, maxRefRunes)
		e.State = LinearItemState(i.State.Type)
		if i.Assignee != nil {
			e.Assignee = w.text("assignee", i.Assignee.Name, maxRefRunes)
		}
		e.Priority = LinearPriority(i.Priority)
		e.UpdatedAt = w.text("updated_at", i.UpdatedAt, maxRefRunes)
	case LinearComment:
		var c lnComment
		if json.Unmarshal(p.Data, &c) != nil || c.ID == "" {
			return EventReceived{}, ErrInvalidLinearPayload
		}
		issueID := c.IssueID
		if c.Issue != nil {
			issueID = firstOf(issueID, c.Issue.ID)
			if t, n, ok := splitIdentifier(c.Issue.Identifier); ok {
				e.Repository, e.Number = t, n
			}
			e.Title = w.text("title", c.Issue.Title, maxTitleRunes)
		}
		if issueID == "" {
			return EventReceived{}, ErrInvalidLinearPayload
		}
		e.IssueID, e.CommentID = w.text("issue_id", issueID, maxRefRunes), w.text("comment_id", c.ID, maxRefRunes)
		if c.User != nil {
			e.CommentAuthor = w.text("comment_author", c.User.Name, maxRefRunes)
		}
		e.CommentBody = w.comment("comment_body", c.Body)
		e.URL = w.text("url", p.URL, maxURLRunes)
		e.UpdatedAt = w.text("updated_at", c.UpdatedAt, maxRefRunes)
	default:
		return EventReceived{}, ErrInvalidLinearPayload
	}
	e.Withheld = w.withheld
	return e, nil
}

// splitIdentifier splits an issue's identifier, ENG-1234, into its team key and number.
func splitIdentifier(identifier string) (team string, number int64, ok bool) {
	team, n, found := strings.Cut(identifier, "-")
	number, err := strconv.ParseInt(n, 10, 64)
	return team, number, found && team != "" && err == nil && number > 0
}

func firstOf(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// comment is a comment's text: kept in full (line breaks too), up to maxCommentRunes, else cut with an ellipsis; a secret
// withholds all of it.
func (w *withholder) comment(field, s string) string {
	if w.contains != nil && w.contains(s) {
		w.withheld = append(w.withheld, field)
		return ""
	}
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if r < ' ' || r == 0x7f {
			return -1
		}
		return r
	}, s)
	if r := []rune(s); len(r) > maxCommentRunes {
		s = string(r[:maxCommentRunes-1]) + "…"
	}
	return strings.TrimSpace(s)
}

// LinearItem is a Linear issue as the hub last learned it.
type LinearItem struct {
	Team      string
	Number    int64
	Title     string
	State     string // open or closed
	Status    string // the workflow state's name
	StateType string
	Assignee  string
	Priority  string
	URL       string
	Withheld  []string
}

// Identifier is the issue's key as Linear writes it: ENG-1234.
func (i LinearItem) Identifier() string { return fmt.Sprintf("%s-%d", i.Team, i.Number) }

// LinearKey is the key of an issue, lower case: eng-1234.
func LinearKey(team string, number int64) string {
	return fmt.Sprintf("%s-%d", strings.ToLower(team), number)
}

// LinearChange says what happened to an issue's status between two deliveries, in the words of the event line: the new
// status, or "" when nothing is worth a line. previous is "" for an issue the hub hears of for the first time: first
// knowledge is never a change (a fetch, or an issue created before anyone linked it).
func LinearChange(previous, status string) string {
	if previous == "" || previous == status {
		return ""
	}
	return status
}

// LinearLine is the text of an event line for a status change: "Linear · issue ENG-1234 → In progress: Fix the login".
func LinearLine(i LinearItem, change string) string {
	line := fmt.Sprintf("%s · issue %s → %s", cards.SourceName(KindLinear), i.Identifier(), change)
	title := oneLineRE.ReplaceAllString(strings.TrimSpace(i.Title), " ")
	switch {
	case title != "":
		line += ": " + title
	case contains(i.Withheld, "title"):
		line += ": withheld: secret detected"
	}
	return line
}

// LinearCommentLine is the heading of a comment's event entry; the comment itself is in its card.
func LinearCommentLine(identifier, author string) string {
	if author == "" {
		return fmt.Sprintf("%s · comment on %s", cards.SourceName(KindLinear), identifier)
	}
	return fmt.Sprintf("%s · %s commented on %s", cards.SourceName(KindLinear), author, identifier)
}

// AnnounceLinear is Announce for an issue: the LinkedItemChanged event, always, and the event line when the status changed.
func AnnounceLinear(threadID, previousStatus string, next LinearItem) (LinkedItemChanged, string) {
	change := LinearChange(previousStatus, next.Status)
	ev := LinkedItemChanged{
		ThreadID: threadID, Source: KindLinear, Repository: next.Team, Number: next.Number, Kind: ItemIssue, Title: next.Title,
		State: next.State, PreviousState: previousStatus, Change: change, URL: next.URL, Reviewers: []string{}, Withheld: nonNil(next.Withheld),
		Status: next.Status, StateType: next.StateType, Assignee: next.Assignee, Priority: next.Priority,
	}
	if change == "" {
		return ev, ""
	}
	return ev, LinearLine(next, change)
}

// Thread links to issues (decision 10): the hub links a thread to an issue by itself when a message holds its key (a read
// model of the messages' references does that: no event) and a member links or unlinks one by hand. Linking by hand always
// wins over the automatic link; unlinking one the hub made suppresses it, so the link "can be corrected by hand".
const (
	TypeThreadIssueLinked   = "thread.issue_linked"
	TypeThreadIssueUnlinked = "thread.issue_unlinked"
)

// ThreadIssueLinked records that a member linked a thread to a Linear issue by hand. The event's actor is who did.
type ThreadIssueLinked struct {
	ThreadID string `json:"thread_id"`
	Issue    string `json:"issue"` // ENG-1234
}

// EventType implements kernel.Event.
func (ThreadIssueLinked) EventType() string { return TypeThreadIssueLinked }

// ThreadIssueUnlinked records that a member removed the link of a thread to a Linear issue, by hand or the one the hub made
// from a message. The event's actor is who did.
type ThreadIssueUnlinked struct {
	ThreadID string `json:"thread_id"`
	Issue    string `json:"issue"`
}

// EventType implements kernel.Event.
func (ThreadIssueUnlinked) EventType() string { return TypeThreadIssueUnlinked }

// Errors of linking.
var (
	ErrInvalidIssueKey = kernel.Invalid("invalid_issue_key", "that is not a Linear issue key",
		"Name the issue by its key, like ENG-1234, or by its Linear URL.")
	ErrNoLinearConnection = kernel.NotFound("no_linear_connection", "this hub has no connection to Linear",
		"An admin connects the org with hub admin connections create linear (deploy/README.md). Until then a key stays plain text.")
	ErrTeamNotCovered = kernel.Invalid("linear_team_not_covered", "the org's Linear connection doesn't cover that team",
		"The connection reads the teams it was set up with (hub admin connections get <id> lists them); an admin can set it up again.")
	ErrIssueNotFound = kernel.NotFound("issue_not_found", "Linear shows no such issue",
		"Check the key; the connection's API key must be able to read the issue's team.")
)

// LinkIssue links a thread to an issue (its identifier, ENG-1234) by hand; explicit says a member linked it already. A link the
// hub made from a message becomes the member's own (so it stays when the message goes), which is an event; linking again records nothing.
func LinkIssue(threadID, issue string, explicit bool) []kernel.Event {
	if explicit {
		return nil
	}
	return []kernel.Event{ThreadIssueLinked{ThreadID: threadID, Issue: issue}}
}

// UnlinkIssue removes a thread's link to an issue; linked says the thread is linked to it, by hand or by a message.
func UnlinkIssue(threadID, issue string, linked bool) []kernel.Event {
	if !linked {
		return nil
	}
	return []kernel.Event{ThreadIssueUnlinked{ThreadID: threadID, Issue: issue}}
}
