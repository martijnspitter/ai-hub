// Package store holds connections' read models and their projector. The secrets table is not projected: the app writes
// it, and this projector only deletes a revoked connection's rows.
package store

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/domain"
	messagingevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/events"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/references"
)

// Projector keeps connections and connection_deliveries in step with the log (in the command's transaction), and erases a
// revoked connection's secrets (ADR-0037 decision 8: revoking erases, it doesn't flag). It also keeps the read model of linked
// items: the state of every pull request and issue a delivery or a fetch told about (github_items), and which messages mention
// which item (thread_references, from messaging's events). An item is shown only where a thread references it.
type Projector struct{ router *eventstore.Router[*Queries] }

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "connections" }

// NewProjector registers one handler per event type it projects.
func NewProjector() Projector {
	r := eventstore.NewRouter(func(tx pgx.Tx) *Queries { return New(tx) })
	eventstore.On(r, domain.TypeConnectionCreated, onCreated)
	eventstore.On(r, domain.TypeConnectionRevoked, onRevoked)
	eventstore.On(r, domain.TypeEventReceived, onReceived)
	eventstore.On(r, domain.TypeThreadIssueLinked, onIssueLinked)
	eventstore.On(r, domain.TypeThreadIssueUnlinked, onIssueUnlinked)
	eventstore.On(r, messagingevents.TypeMessagePosted, onMessagePosted)
	eventstore.On(r, messagingevents.TypeMessageEdited, onMessageEdited)
	eventstore.On(r, messagingevents.TypeMessageDeleted, onMessageDeleted)
	return Projector{router: r}
}

// Project implements eventstore.Projector.
func (p Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	return p.router.Project(ctx, tx, e)
}

func onCreated(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ConnectionCreated) error {
	return q.InsertConnection(ctx, InsertConnectionParams{
		ID: ev.ConnectionID, Kind: ev.Kind, AppID: ev.AppID, InstallationID: ev.InstallationID, CreatedBy: e.ActorID, CreatedAt: e.OccurredAt,
		Workspace: ev.Workspace, Teams: orEmpty(ev.Teams),
	})
}

func onRevoked(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ConnectionRevoked) error {
	by := e.ActorID
	if err := q.RevokeConnection(ctx, RevokeConnectionParams{ID: ev.ConnectionID, RevokedBy: &by, RevokedAt: &e.OccurredAt}); err != nil {
		return err
	}
	return q.EraseSecrets(ctx, ev.ConnectionID)
}

func onReceived(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.EventReceived) error {
	if err := q.InsertDelivery(ctx, InsertDeliveryParams{DeliveryID: ev.DeliveryID, ConnectionID: ev.ConnectionID, Event: ev.Event, ReceivedAt: e.OccurredAt, Fetched: ev.Fetched}); err != nil {
		return err
	}
	if domain.IsChecksEvent(ev.Event) {
		return onChecksReceived(ctx, q, e, ev)
	}
	if ev.Repository == "" || ev.Number <= 0 {
		return nil
	}
	var provider *time.Time
	if t := ev.ProviderTime(); !t.IsZero() {
		provider = &t
	}
	if ev.Source == domain.KindLinear {
		return onLinearReceived(ctx, q, e, ev, provider)
	}
	return q.UpsertItem(ctx, UpsertItemParams{
		RepoKey: strings.ToLower(ev.Repository), Number: ev.Number, Repo: ev.Repository, Kind: domain.ItemKind(ev.Event), Title: ev.Title, State: ev.StateOf(),
		Author: ev.Author, Reviewers: orEmpty(ev.Reviewers), Url: ev.URL, HeadBranch: ev.HeadBranch, HeadSha: ev.HeadSHA, Withheld: orEmpty(ev.Withheld), Fetched: ev.Fetched,
		ProviderUpdatedAt: provider, UpdatedAt: e.OccurredAt, LastEventID: e.ID,
		IssueKeys: orEmpty(references.LinearInBranchOrTitle(ev.HeadBranch, ev.Title)), Status: ev.Status, StateType: ev.StateType,
	})
}

// CIFreshFor is how recent the end of a CI has to be for the hub to tell of it when it learns of it by a fetch it never saw
// running: older news is kept as seen, not announced (a hub that starts to fetch doesn't wake agents for CI that ended days ago).
const CIFreshFor = time.Hour

// onChecksReceived keeps the checks of a commit (a check_suite or check_run delivery adds one, a fetch lists them all) and, when
// they add up to a finished CI that wasn't announced for this commit and verdict (or was, with fewer checks: #742), takes the
// announcement for this event: the
// policy that tells the threads and wakes the agent reads it (CIFinishedBy), so a repeated delivery or fetch finds it taken.
func onChecksReceived(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.EventReceived) error {
	key := strings.ToLower(ev.Repository)
	if ev.HeadSHA == "" || key == "" {
		return nil
	}
	if ev.Event == domain.GitHubChecks {
		if err := q.DeleteChecksOfCommit(ctx, DeleteChecksOfCommitParams{RepoKey: key, HeadSha: ev.HeadSHA}); err != nil {
			return err
		}
	}
	for _, c := range ev.Checks {
		if err := q.UpsertCheck(ctx, UpsertCheckParams{
			RepoKey: key, HeadSha: ev.HeadSHA, CheckKey: c.Key, Kind: c.Kind, Name: c.Name, Status: c.Status, Conclusion: c.Conclusion, UpdatedAt: e.OccurredAt, Runs: c.Runs, App: c.App,
		}); err != nil {
			return err
		}
	}
	rows, err := q.ChecksOfCommit(ctx, ChecksOfCommitParams{RepoKey: key, HeadSha: ev.HeadSHA})
	if err != nil {
		return err
	}
	ci := domain.CIOf(Checks(rows))
	if !ci.Finished() {
		return nil
	}
	announce := e.ID
	if ev.Fetched && staleCI(ev, e.OccurredAt) {
		announce = ""
	}
	_, err = q.InsertCIFinished(ctx, InsertCIFinishedParams{RepoKey: key, HeadSha: ev.HeadSHA, Outcome: ci.State, EventID: announce, Done: int64(ci.Done), Total: int64(ci.Total), Failed: int64(ci.Failed)})
	return err
}

// Checks are the stored checks of a commit as the domain adds them up.
func Checks(rows []GithubCheck) []domain.Check {
	out := make([]domain.Check, len(rows))
	for i, r := range rows {
		out[i] = domain.Check{Key: r.CheckKey, Kind: r.Kind, Name: r.Name, Status: r.Status, Conclusion: r.Conclusion, Runs: r.Runs, App: r.App}
	}
	return out
}

// staleCI says a fetch found a CI that ended long before: no check of it ended within CIFreshFor of now.
func staleCI(ev domain.EventReceived, now time.Time) bool {
	var newest time.Time
	for _, c := range ev.Checks {
		if t, err := time.Parse(time.RFC3339, c.CompletedAt); err == nil && t.After(newest) {
			newest = t
		}
	}
	return !newest.IsZero() && now.Sub(newest) > CIFreshFor
}

// onLinearReceived keeps the state of a Linear issue; a comment's entry is kept by the projection of its own message.
func onLinearReceived(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.EventReceived, provider *time.Time) error {
	if ev.Event != domain.LinearIssue || ev.Action == domain.LinearRemove {
		return nil
	}
	return q.UpsertLinearItem(ctx, UpsertLinearItemParams{
		IssueKey: domain.LinearKey(ev.Repository, ev.Number), TeamKey: ev.Repository, Number: ev.Number, IssueID: ev.IssueID, Title: ev.Title,
		State: ev.State, Status: ev.Status, StateType: ev.StateType, Assignee: ev.Assignee, Priority: ev.Priority, Url: ev.URL,
		Withheld: orEmpty(ev.Withheld), Fetched: ev.Fetched, ProviderUpdatedAt: provider, UpdatedAt: e.OccurredAt, LastEventID: e.ID,
	})
}

func onIssueLinked(ctx context.Context, q *Queries, _ eventstore.Recorded, ev domain.ThreadIssueLinked) error {
	return putLink(ctx, q, ev.ThreadID, ev.Issue, true)
}

func onIssueUnlinked(ctx context.Context, q *Queries, _ eventstore.Recorded, ev domain.ThreadIssueUnlinked) error {
	return putLink(ctx, q, ev.ThreadID, ev.Issue, false)
}

func putLink(ctx context.Context, q *Queries, threadID, issue string, linked bool) error {
	team, number, ok := references.SplitLinearKey(issue)
	if !ok {
		return nil
	}
	return q.PutThreadIssueLink(ctx, PutThreadIssueLinkParams{ThreadID: threadID, IssueKey: domain.LinearKey(team, int64(number)), Linked: linked})
}

func orEmpty(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

func onMessagePosted(ctx context.Context, q *Queries, _ eventstore.Recorded, ev messagingevents.MessagePosted) error {
	if ev.AuthorID == eventstore.SystemActor { // the hub's own entries (event lines) mention items too; they link nothing
		return indexComment(ctx, q, ev)
	}
	return indexReferences(ctx, q, ev.ThreadID, ev.MessageID, ev.Body, ev.Cards)
}

// indexComment remembers which entry of the thread is a Linear comment, so that an edit updates it and a deletion removes it.
func indexComment(ctx context.Context, q *Queries, ev messagingevents.MessagePosted) error {
	for _, c := range ev.Cards {
		if c.Key() != "external_event@1" {
			continue
		}
		var card cards.ExternalEventV1
		if json.Unmarshal(c.Data, &card) != nil || card.Source != domain.KindLinear || card.CommentID == "" {
			continue
		}
		if err := q.InsertLinearComment(ctx, InsertLinearCommentParams{CommentID: card.CommentID, ThreadID: ev.ThreadID, MessageID: ev.MessageID}); err != nil {
			return err
		}
	}
	return nil
}

func onMessageEdited(ctx context.Context, q *Queries, _ eventstore.Recorded, ev messagingevents.MessageEdited) error {
	if err := forgetMessageReferences(ctx, q, ev.MessageID); err != nil {
		return err
	}
	return indexReferences(ctx, q, ev.ThreadID, ev.MessageID, ev.Body, ev.Cards)
}

func onMessageDeleted(ctx context.Context, q *Queries, _ eventstore.Recorded, ev messagingevents.MessageDeleted) error {
	if err := q.DeleteLinearCommentsOfMessage(ctx, ev.MessageID); err != nil {
		return err
	}
	return forgetMessageReferences(ctx, q, ev.MessageID)
}

// forgetMessageReferences forgets what a message named: its pull requests and issues, and its commits.
func forgetMessageReferences(ctx context.Context, q *Queries, messageID string) error {
	if err := q.DeleteMessageCommitReferences(ctx, messageID); err != nil {
		return err
	}
	return q.DeleteMessageReferences(ctx, messageID)
}

// indexReferences records the pull requests and issues a message mentions, in its body and in its link@1 cards.
func indexReferences(ctx context.Context, q *Queries, threadID, messageID, body string, attached []cards.Card) error {
	named, bare := references.Mentions(body)
	linear := references.Linear(body)
	for _, c := range attached {
		if c.Key() != "link@1" {
			continue
		}
		var l cards.LinkV1
		if json.Unmarshal(c.Data, &l) != nil {
			continue
		}
		linear = append(linear, references.Linear(l.URL)...)
		if l.Kind != "pull_request" && l.Kind != "issue" {
			continue
		}
		if r, ok := references.OfURL(l.URL); ok {
			named = append(named, r)
		} else if l.Repo != "" && l.Number > 0 {
			named = append(named, references.Reference{Repo: l.Repo, Number: l.Number, Key: strings.ToLower(l.Repo) + "#" + strconv.Itoa(l.Number)})
		}
	}
	for _, r := range named {
		if err := q.InsertThreadReference(ctx, InsertThreadReferenceParams{ThreadID: threadID, MessageID: messageID, RepoKey: strings.ToLower(r.Repo), Number: int64(r.Number)}); err != nil {
			return err
		}
	}
	// A Linear key counts for a team the connection covers, whenever that is asked: an index of every key keeps a link that a
	// connection set up later still finds, and shows nothing without one.
	for _, r := range linear {
		if err := q.InsertThreadReference(ctx, InsertThreadReferenceParams{ThreadID: threadID, MessageID: messageID, RepoKey: r.RepoKey(), Number: int64(r.Number)}); err != nil {
			return err
		}
	}
	for _, n := range bare {
		if err := q.InsertThreadReference(ctx, InsertThreadReferenceParams{ThreadID: threadID, MessageID: messageID, RepoKey: "", Number: int64(n)}); err != nil {
			return err
		}
	}
	// A commit named by its URL (#850): kept apart, a commit has no number and nothing to fetch when a message names it.
	for _, c := range references.Commits(body) {
		if err := q.InsertThreadCommitReference(ctx, InsertThreadCommitReferenceParams{ThreadID: threadID, MessageID: messageID, RepoKey: strings.ToLower(c.Repo), Sha: c.SHA}); err != nil {
			return err
		}
	}
	return nil
}

// Reset implements eventstore.Projector. connection_secrets stays: it isn't projected, and a replay of connection.revoked erases.
// connection_health stays too: the webhook handlers write it, not the log (#651), so a rebuild can't reproduce it.
func (Projector) Reset(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `DELETE FROM connections`)
	if err != nil {
		return err
	}
	for _, table := range []string{"connection_deliveries", "github_items", "github_checks", "github_ci_finished", "thread_references", "thread_commit_references", "linear_items", "linear_comments", "thread_issue_links"} {
		if _, err = tx.Exec(ctx, `DELETE FROM `+table); err != nil {
			return err
		}
	}
	return nil
}

// Projectors is everything this module projects.
func Projectors() []eventstore.Projector { return []eventstore.Projector{NewProjector()} }
