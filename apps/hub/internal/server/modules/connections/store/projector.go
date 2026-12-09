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
	if ev.Repository == "" || ev.Number <= 0 {
		return nil
	}
	var provider *time.Time
	if t := ev.ProviderTime(); !t.IsZero() {
		provider = &t
	}
	return q.UpsertItem(ctx, UpsertItemParams{
		RepoKey: strings.ToLower(ev.Repository), Number: ev.Number, Repo: ev.Repository, Kind: domain.ItemKind(ev.Event), Title: ev.Title, State: ev.StateOf(),
		Author: ev.Author, Reviewers: orEmpty(ev.Reviewers), Url: ev.URL, HeadBranch: ev.HeadBranch, Withheld: orEmpty(ev.Withheld), Fetched: ev.Fetched,
		ProviderUpdatedAt: provider, UpdatedAt: e.OccurredAt, LastEventID: e.ID,
	})
}

func orEmpty(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

func onMessagePosted(ctx context.Context, q *Queries, _ eventstore.Recorded, ev messagingevents.MessagePosted) error {
	if ev.AuthorID == eventstore.SystemActor { // the hub's own entries (event lines) mention items too; they link nothing
		return nil
	}
	return indexReferences(ctx, q, ev.ThreadID, ev.MessageID, ev.Body, ev.Cards)
}

func onMessageEdited(ctx context.Context, q *Queries, _ eventstore.Recorded, ev messagingevents.MessageEdited) error {
	if err := q.DeleteMessageReferences(ctx, ev.MessageID); err != nil {
		return err
	}
	return indexReferences(ctx, q, ev.ThreadID, ev.MessageID, ev.Body, ev.Cards)
}

func onMessageDeleted(ctx context.Context, q *Queries, _ eventstore.Recorded, ev messagingevents.MessageDeleted) error {
	return q.DeleteMessageReferences(ctx, ev.MessageID)
}

// indexReferences records the pull requests and issues a message mentions, in its body and in its link@1 cards.
func indexReferences(ctx context.Context, q *Queries, threadID, messageID, body string, attached []cards.Card) error {
	named, bare := references.Mentions(body)
	for _, c := range attached {
		if c.Key() != "link@1" {
			continue
		}
		var l cards.LinkV1
		if json.Unmarshal(c.Data, &l) != nil || l.Kind != "pull_request" && l.Kind != "issue" {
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
	for _, n := range bare {
		if err := q.InsertThreadReference(ctx, InsertThreadReferenceParams{ThreadID: threadID, MessageID: messageID, RepoKey: "", Number: int64(n)}); err != nil {
			return err
		}
	}
	return nil
}

// Reset implements eventstore.Projector. connection_secrets stays: it isn't projected, and a replay of connection.revoked erases.
func (Projector) Reset(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `DELETE FROM connections`)
	if err != nil {
		return err
	}
	for _, table := range []string{"connection_deliveries", "github_items", "thread_references"} {
		if _, err = tx.Exec(ctx, `DELETE FROM `+table); err != nil {
			return err
		}
	}
	return nil
}

// Projectors is everything this module projects.
func Projectors() []eventstore.Projector { return []eventstore.Projector{NewProjector()} }
