package app

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/references"
)

// The Linear connector (ADR-0037, #425), on the same path as GitHub's: a verified delivery or a fetch becomes one
// connection.event_received, which projects into the read model of linked items and is announced to the threads that are
// linked to the issue. The connection is an API key and a webhook's signing secret, both sealed like the GitHub App's.
//
// An API key rather than OAuth: the org's one connection is made by an admin, who can create a key limited to read access in a
// minute and needs no public callback URL or token refresh; OAuth would add both for a connection nobody but the hub uses
// (ADR-0037 decisions 1 and 14: read scopes only). A key is tied to the admin who made it: it is best created by a service
// account (deploy/README.md).

// Names of a Linear connection's secrets.
const (
	secretAPIKey = "api_key"
	// secretWebhookSecret is the webhook's signing secret, as for GitHub.
)

// Limits on what an admin submits.
const maxAPIKeyLen = 512

// Errors of the Linear connector.
var (
	ErrNoLinearRoute = kernel.NotFound("not_found", "No operation for POST /v1/webhooks/linear.", "See GET /v1/openapi.json for the available operations.")
	ErrBadLinearSig  = kernel.Unauthenticated("invalid_signature", "the signature of this delivery does not match",
		"The Linear webhook's signing secret must be the one the hub holds: set it again (hub admin connections revoke, then create) and in the webhook's settings.")
	ErrStaleDelivery = kernel.Unauthenticated("stale_delivery", "this delivery is too old or too new",
		"Linear stamps every delivery with its time; the hub refuses one more than a minute from its own clock (a replay, or a hub clock that is wrong).")
	ErrMissingLinearDelivery = kernel.Invalid("missing_delivery_id", "the delivery has no Linear-Delivery header",
		"Linear sends Linear-Delivery, Linear-Event and Linear-Signature with every delivery.")
	ErrLinearUnverified = kernel.Invalid("connection_unverified", "Linear did not accept this API key",
		"Check the key (Linear → Settings → Account → Security & access) and that the hub reaches api.linear.app.")
	ErrInvalidAPIKey = kernel.Invalid("invalid_api_key", "the API key is empty or too long", "Pass the key Linear showed you once, nothing else.")
)

// LinearSetup is what an admin submits to connect the org to Linear.
type LinearSetup struct {
	APIKey        []byte
	WebhookSecret []byte
}

// CreateLinear sets up the org's Linear connection: admin only. The key is checked against Linear, which says the workspace
// and the teams it reads; both secrets are sealed with the master key and stored apart from the events.
func (s *Service) CreateLinear(ctx context.Context, a auth.Actor, idemKey string, in LinearSetup) (store.Connection, error) {
	if err := s.admins.RequireAdmin(ctx, a); err != nil {
		return store.Connection{}, err
	}
	if !s.keys.Enabled() {
		return store.Connection{}, ErrNoMasterKey
	}
	key := strings.TrimSpace(string(in.APIKey))
	switch n := len(in.WebhookSecret); {
	case key == "" || len(key) > maxAPIKeyLen || strings.ContainsAny(key, " \t\r\n"):
		return store.Connection{}, ErrInvalidAPIKey
	case n < minWebhookSecretLen || n > maxWebhookSecretLen:
		return store.Connection{}, ErrInvalidWebhookSecret
	}
	if s.kindActive(ctx, domain.KindLinear) {
		return store.Connection{}, domain.ErrConnectionExists
	}
	ws, err := s.linear.Workspace(ctx, key)
	if err != nil {
		s.logger.WarnContext(ctx, "connection credentials refused", "kind", domain.KindLinear, "reason", err.Error())
		return store.Connection{}, ErrLinearUnverified
	}
	if _, err := domain.CreateLinear("con_check", ws.URLKey, ws.Teams, false); err != nil {
		return store.Connection{}, domain.ErrInvalidLinear
	}
	id := kernel.NewID("con")
	if err := s.storeSecrets(ctx, id, map[string][]byte{secretAPIKey: []byte(key), secretWebhookSecret: in.WebhookSecret}); err != nil {
		return store.Connection{}, err
	}
	// The fingerprint holds the workspace only: a hash of a secret would let a stolen log guess it.
	out, err := eventstore.Execute(ctx, s.events, a.Command("create_connection", idemKey, eventstore.HashRequest(domain.KindLinear, ws.URLKey, ws.Teams)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			if err := eventstore.LockAppends(ctx, tx); err != nil {
				return eventstore.Decision[string]{}, err
			}
			active, err := kindActive(ctx, store.New(tx), domain.KindLinear)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.CreateLinear(id, ws.URLKey, ws.Teams, active)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			return eventstore.Decision[string]{Events: newEvents(id, events), Result: id}, nil
		})
	if err != nil || out.Result != id {
		s.eraseOrLog(ctx, id)
	}
	if err != nil {
		return store.Connection{}, err
	}
	return s.q.ConnectionByID(ctx, out.Result)
}

// LinearDelivery is one webhook call as Linear sent it.
type LinearDelivery struct {
	ID        string // Linear-Delivery
	Event     string // Linear-Event: Issue, Comment, …
	Signature string // Linear-Signature: the hex HMAC-SHA256 of the raw body
	Body      []byte // the raw body, exactly as received
}

// ReceiveLinear verifies a delivery and records it once (ADR-0037 decision 11), as ReceiveGitHub does: the signature over the
// raw body in constant time, the delivery's own timestamp within a minute of the hub's clock, each delivery id once, event types
// the hub doesn't record acknowledged and ignored, every external text through the secret guard. Issues of teams the connection
// doesn't cover are ignored, and so are comments on issues no thread is linked to: nothing is kept that nobody shows. Without a
// connection it answers ErrNoLinearRoute and does nothing else.
func (s *Service) ReceiveLinear(ctx context.Context, d LinearDelivery) error {
	conn, err := s.q.ActiveConnectionOfKind(ctx, domain.KindLinear)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNoLinearRoute
	}
	if err != nil {
		return err
	}
	secret, err := s.secret(ctx, conn.ID, secretWebhookSecret)
	if err != nil {
		return err
	}
	if !validLinearSignature(secret, d.Body, d.Signature) {
		s.noteRejection(ctx, conn.ID, ErrBadLinearSig)
		return ErrBadLinearSig
	}
	sent, ok := domain.LinearTimestamp(d.Body)
	if !ok || !domain.LinearFresh(sent, s.clock()) {
		s.noteRejection(ctx, conn.ID, ErrStaleDelivery)
		return ErrStaleDelivery
	}
	s.noteDelivery(ctx, conn.ID)
	if !domain.LinearRecorded(d.Event) {
		return nil
	}
	if d.ID == "" || len(d.ID) > 200 {
		return ErrMissingLinearDelivery
	}
	received, err := domain.ParseLinear(d.Body, holdsSecret)
	if err != nil {
		return err
	}
	received.DeliveryID = d.ID
	if received.Event != d.Event || received.Event == domain.LinearIssue && received.Action == domain.LinearRemove {
		return nil
	}
	if received.Event == domain.LinearComment {
		if ok, err := s.resolveComment(ctx, conn, &received); err != nil || !ok {
			return err
		}
	} else if !slices.Contains(conn.Teams, received.Repository) {
		return nil
	}
	return s.recordLinear(ctx, conn.ID, "receive_linear_webhook", received)
}

// resolveComment gives a comment the team and number of its issue (a comment names it by id) when some thread is linked to that
// issue; it fetches an issue the hub doesn't know yet. ok is false for a comment to ignore.
func (s *Service) resolveComment(ctx context.Context, conn store.Connection, r *domain.EventReceived) (bool, error) {
	if r.Repository == "" {
		item, err := s.q.LinearItemByIssueID(ctx, r.IssueID)
		if errors.Is(err, pgx.ErrNoRows) {
			if _, err := s.fetchLinear(ctx, conn, r.IssueID); err != nil {
				return false, err
			}
			item, err = s.q.LinearItemByIssueID(ctx, r.IssueID)
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		r.Repository, r.Number, r.Title = item.TeamKey, item.Number, firstNonEmpty(item.Title, r.Title)
	}
	if !slices.Contains(conn.Teams, strings.ToUpper(r.Repository)) {
		return false, nil
	}
	threads, err := s.q.ThreadsOfLinearKey(ctx, store.ThreadsOfLinearKeyParams{Team: r.Repository, Number: r.Number})
	if err != nil {
		return false, err
	}
	return len(threads) > 0, nil
}

// recordLinear records a received Linear event once. A removed comment takes the hub's entries for it out of the threads in the
// same command, with the redactions that blank what they said in the log (as deleting a message does).
func (s *Service) recordLinear(ctx context.Context, connectionID, operation string, received domain.EventReceived) error {
	var extra extraEvents
	if received.Event == domain.LinearComment && received.Action == domain.LinearRemove && s.notices != nil {
		extra = func(ctx context.Context, tx pgx.Tx) ([]eventstore.NewEvent, []eventstore.Redaction, error) {
			rows, err := store.New(tx).LinearCommentMessages(ctx, received.CommentID)
			if err != nil {
				return nil, nil, err
			}
			var events []eventstore.NewEvent
			// The deliveries of the comment hold its text too (and the fetches never do): blank it as well.
			// (Not the delivery that removes it: a redaction is recorded by a later event.)
			var redactions []eventstore.Redaction
			for _, action := range []string{domain.LinearCreate, domain.LinearUpdate} {
				redactions = append(redactions, eventstore.Redaction{
					Type: domain.TypeEventReceived, Subject: "connection:" + connectionID, Fields: []string{"comment_body"},
					Match: map[string]any{"comment_id": received.CommentID, "action": action},
				})
			}
			for _, r := range rows {
				ev, red, err := s.notices.DeleteNotice(ctx, tx, r.MessageID)
				if err != nil {
					return nil, nil, err
				}
				events, redactions = append(events, ev...), append(redactions, red...)
			}
			return events, redactions, nil
		}
	}
	return s.recordWith(ctx, connectionID, operation, received, extra)
}

// validLinearSignature checks Linear's hex HMAC-SHA256 of the raw body in constant time.
func validLinearSignature(secret, body []byte, header string) bool {
	got, err := hex.DecodeString(strings.TrimSpace(header))
	if err != nil || len(got) == 0 {
		return false
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	return hmac.Equal(got, mac.Sum(nil))
}

// fetchLinear fetches an issue (by key or id) with the connection's API key and records what differs from what the hub knows, as
// the same event a delivery is. It fails only when the database does: Linear that can't be reached, or an issue it doesn't show, is
// logged and left for the next pass. recorded says it recorded something.
func (s *Service) fetchLinear(ctx context.Context, conn store.Connection, id string) (recorded bool, err error) {
	apiKey, err := s.secret(ctx, conn.ID, secretAPIKey)
	if err != nil {
		return false, err
	}
	return s.fetchLinearWith(ctx, conn, string(apiKey), id)
}

func (s *Service) fetchLinearWith(ctx context.Context, conn store.Connection, apiKey, id string) (bool, error) {
	issue, found, err := s.linear.Issue(ctx, apiKey, id)
	if err != nil {
		s.logger.WarnContext(ctx, "fetching a Linear issue failed", "issue", id, "reason", err.Error())
		return false, nil
	}
	if !found {
		return false, nil
	}
	payload, err := json.Marshal(map[string]any{"action": "reconciled", "type": domain.LinearIssue, "data": json.RawMessage(issue)})
	if err != nil {
		return false, err
	}
	received, err := domain.ParseLinear(payload, holdsSecret)
	if err != nil || !slices.Contains(conn.Teams, received.Repository) {
		return false, nil // not what Linear's API describes, or a team the connection doesn't cover
	}
	known, err := s.q.LinearItemByKey(ctx, domain.LinearKey(received.Repository, received.Number))
	if err == nil && sameLinearItem(known, received) {
		return false, nil
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return false, err
	}
	received.Fetched = true
	received.DeliveryID = "fetch:" + kernel.NewID("dlv")
	if err := s.recordLinear(ctx, conn.ID, "reconcile_linear_issue", received); err != nil {
		return false, err
	}
	return true, nil
}

// sameLinearItem says the hub already shows what a fetch found.
func sameLinearItem(k store.LinearItem, e domain.EventReceived) bool {
	return k.State == e.State && k.Status == e.Status && k.Title == e.Title && k.Assignee == e.Assignee && k.Priority == e.Priority &&
		k.Url == e.URL && slices.Equal(k.Withheld, orEmpty(e.Withheld))
}

// reconcileLinear fetches the issues threads are linked to when no delivery arrived recently, as Reconcile does for GitHub.
func (s *Service) reconcileLinear(ctx context.Context) (int, error) {
	conn, err := s.q.ActiveConnectionOfKind(ctx, domain.KindLinear)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	at, err := s.q.LastDelivery(ctx, domain.KindLinear)
	if err == nil && s.webhookRecent > 0 && s.clock().Sub(at) < s.webhookRecent {
		return 0, nil
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	rows, err := s.q.LinearItemsToFetch(ctx, MaxReconciled)
	if err != nil {
		return 0, err
	}
	refs := make([]references.LinearRef, len(rows))
	for i, r := range rows {
		refs[i] = references.LinearRef{Team: r.TeamKey, Number: int(r.Number)}
	}
	return s.fetchLinearRefs(ctx, conn, refs)
}

func (s *Service) fetchLinearRefs(ctx context.Context, conn store.Connection, refs []references.LinearRef) (int, error) {
	if len(refs) == 0 {
		return 0, nil
	}
	apiKey, err := s.secret(ctx, conn.ID, secretAPIKey)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, r := range refs {
		ok, err := s.fetchLinearWith(ctx, conn, string(apiKey), r.Identifier())
		if err != nil {
			return n, err
		}
		if ok {
			n++
		}
	}
	return n, nil
}

// IssueLink is the answer to linking or unlinking a thread and an issue.
type IssueLink struct {
	ThreadID string
	Issue    string // ENG-1234
	Linked   bool
}

// Place says which thread a reference names and the scope of its events, for an actor who may read it (a thread they can't is
// not found): messaging's, wired by the server.
type Place func(ctx context.Context, a auth.Actor, ref string) (threadID, scope string, err error)

// LinkThreadIssue links a thread to a Linear issue by hand (ADR-0037 decision 10): a member of the thread, with the issue's key or
// URL. It needs the org's Linear connection and a team it covers; an issue the hub doesn't know yet is fetched, and one Linear
// doesn't show is refused. A link by hand also stays when the message that held the key goes. Linking what is linked changes nothing.
func (s *Service) LinkThreadIssue(ctx context.Context, a auth.Actor, idemKey, threadRef, issue string) (IssueLink, error) {
	return s.changeLink(ctx, a, idemKey, threadRef, issue, true)
}

// UnlinkThreadIssue removes a thread's link to an issue, the one a member made or the one the hub made from a message (which then
// doesn't come back). Unlinking what isn't linked changes nothing.
func (s *Service) UnlinkThreadIssue(ctx context.Context, a auth.Actor, idemKey, threadRef, issue string) (IssueLink, error) {
	return s.changeLink(ctx, a, idemKey, threadRef, issue, false)
}

func (s *Service) changeLink(ctx context.Context, a auth.Actor, idemKey, threadRef, issue string, link bool) (IssueLink, error) {
	if s.place == nil {
		return IssueLink{}, domain.ErrNoLinearConnection
	}
	threadID, scope, err := s.place(ctx, a, threadRef)
	if err != nil {
		return IssueLink{}, err
	}
	conn, err := s.q.ActiveConnectionOfKind(ctx, domain.KindLinear)
	if errors.Is(err, pgx.ErrNoRows) {
		return IssueLink{}, domain.ErrNoLinearConnection
	}
	if err != nil {
		return IssueLink{}, err
	}
	refs := references.Linear(strings.TrimSpace(issue))
	if len(refs) != 1 {
		return IssueLink{}, domain.ErrInvalidIssueKey
	}
	ref := refs[0]
	if !slices.Contains(conn.Teams, ref.Team) {
		return IssueLink{}, domain.ErrTeamNotCovered
	}
	var item store.LinearItem
	if link {
		if item, err = s.knownIssue(ctx, conn, ref); err != nil {
			return IssueLink{}, err
		}
	}
	op, hash := "unlink_thread_issue", eventstore.HashRequest(threadID, ref.Key())
	if link {
		op = "link_thread_issue"
	}
	_, err = eventstore.Execute(ctx, s.events, a.Command(op, idemKey, hash),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			return decideLink(ctx, tx, threadID, scope, ref, item, link)
		})
	if err != nil {
		return IssueLink{}, err
	}
	return IssueLink{ThreadID: threadID, Issue: ref.Identifier(), Linked: link}, nil
}

// knownIssue is the hub's state of the issue, fetched when it has none; Linear not showing it is ErrIssueNotFound.
func (s *Service) knownIssue(ctx context.Context, conn store.Connection, ref references.LinearRef) (store.LinearItem, error) {
	item, err := s.q.LinearItemByKey(ctx, ref.Key())
	if err == nil {
		return item, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return store.LinearItem{}, err
	}
	if _, err := s.fetchLinear(ctx, conn, ref.Identifier()); err != nil {
		return store.LinearItem{}, err
	}
	item, err = s.q.LinearItemByKey(ctx, ref.Key())
	if errors.Is(err, pgx.ErrNoRows) {
		return store.LinearItem{}, domain.ErrIssueNotFound
	}
	return item, err
}

func linearItemOf(i store.LinearItem) domain.LinearItem {
	return domain.LinearItem{
		Team: i.TeamKey, Number: i.Number, Title: i.Title, State: i.State, Status: i.Status, StateType: i.StateType, Assignee: i.Assignee,
		Priority: i.Priority, URL: i.Url, Withheld: i.Withheld,
	}
}

// decideLink is the command that links or unlinks: it reads what a member's hand and the messages did before, under the append lock.
func decideLink(ctx context.Context, tx pgx.Tx, threadID, scope string, ref references.LinearRef, item store.LinearItem, link bool) (eventstore.Decision[string], error) {
	q := store.New(tx)
	if err := eventstore.LockAppends(ctx, tx); err != nil {
		return eventstore.Decision[string]{}, err
	}
	state, err := q.ThreadIssueLinkOf(ctx, store.ThreadIssueLinkOfParams{ThreadID: threadID, IssueKey: ref.Key()})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return eventstore.Decision[string]{}, err
	}
	byHand, unlinked := err == nil && state, err == nil && !state
	var events []kernel.Event
	if link {
		events = domain.LinkIssue(threadID, ref.Identifier(), byHand)
	} else {
		mentioned, err := q.ThreadMentionsLinear(ctx, store.ThreadMentionsLinearParams{ThreadID: threadID, Team: ref.Team, Number: int64(ref.Number)})
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		events = domain.UnlinkIssue(threadID, ref.Identifier(), byHand || mentioned && !unlinked)
	}
	out := make([]eventstore.NewEvent, 0, 2)
	for _, e := range events {
		out = append(out, eventstore.NewEvent{Subject: "thread:" + threadID, Scope: scope, Data: e})
	}
	if len(out) > 0 && link {
		// The thread's readers see it at once: the same announcement a change of the issue makes, with no event line.
		changed, _ := domain.AnnounceLinear(threadID, item.Status, linearItemOf(item))
		out = append(out, eventstore.NewEvent{Subject: "thread:" + threadID, Scope: scope, Data: changed})
	}
	return eventstore.Decision[string]{Events: out, Result: threadID}, nil
}
