package app

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/store"
	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/sweeper"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/references"
)

// Linked items (ADR-0037 decisions 2, 3, 10, 12, #423): the state of the pull requests and issues the hub's threads reference,
// kept from deliveries and fetches, shown where the references show, announced to the thread's readers, and reconciled when
// a delivery is missed. The read model is the projector's (store/projector.go); this is what reads and announces it.

// Timings of reconciliation and of "live events".
const (
	// ReconcileInterval is how often referenced items are fetched when no delivery arrived recently.
	ReconcileInterval = 5 * time.Minute
	// WebhookRecent is how recent a delivery has to be for the hub to trust that webhooks reach it: then it doesn't fetch.
	WebhookRecent = 15 * time.Minute
	// LiveWindow is how recent a delivery has to be for the API to say the connection has live events.
	LiveWindow = 24 * time.Hour
	// MaxReconciled is how many items one pass fetches at most; the next pass takes the rest.
	MaxReconciled = 100
)

// AgentBranch is the branch of the agent working in a thread: agent/<the last 8 characters of the thread id> (ADR-0037 decision 10).
func AgentBranch(threadID string) string {
	if len(threadID) < 8 {
		return ""
	}
	return "agent/" + threadID[len(threadID)-8:]
}

// branchSuffix is the thread id suffix an agent branch names, or "".
func branchSuffix(branch string) string {
	suffix, ok := strings.CutPrefix(branch, "agent/")
	if !ok || len(suffix) != 8 || strings.ContainsAny(suffix, "/%_ ") {
		return ""
	}
	return suffix
}

// TxThreads is what the policy asks messaging, through the command's transaction (messagingapp.TxThreads).
type TxThreads interface {
	ScopeOfThread(ctx context.Context, tx pgx.Tx, threadID string) (scope string, ok bool, err error)
	ThreadRepos(ctx context.Context, tx pgx.Tx, threadIDs []string) (map[string]string, error)
	ThreadsEndingWith(ctx context.Context, tx pgx.Tx, suffix string) ([]string, error)
	// WorkAgents are the agents that posted in the thread from a work-mode session; MessageAuthor says who wrote a message (#424).
	WorkAgents(ctx context.Context, tx pgx.Tx, threadID string) ([]string, error)
	MessageAuthor(ctx context.Context, tx pgx.Tx, messageID string) (authorID string, ok bool, err error)
	PostNoticeWithCards(ctx context.Context, tx pgx.Tx, threadID, messageID, body string, mentions []string, hubCards []cards.Card) (messagingapp.Placed, error)
	UpdateHubCard(ctx context.Context, tx pgx.Tx, messageID string, card cards.Card) ([]eventstore.NewEvent, error)
}

// Policy tells a thread's readers when an item it references changes (ADR-0037 decisions 2 and 3): a thread.linked_item_changed
// event with the thread's own scope, and, when the state changed, an event line in the thread: a notice of the hub with an
// external_event@1 card, never a message by a person. It runs in the transaction of the delivery after the projector, which
// says which item the delivery changed, and it wakes nobody (the notice mentions nobody). A thread that matches is told once
// per change; with several matching threads each is told, never one guessed.
type Policy struct{ threads TxThreads }

// NewPolicy creates the policy.
func NewPolicy(threads TxThreads) Policy { return Policy{threads: threads} }

var _ eventstore.Policy = Policy{}

// Name implements eventstore.Policy.
func (Policy) Name() string { return "connections.linked_items" }

// React implements eventstore.Policy.
func (p Policy) React(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) ([]eventstore.NewEvent, error) {
	if e.Type != domain.TypeEventReceived {
		return nil, nil
	}
	var recv domain.EventReceived
	if err := e.Decode(&recv); err != nil {
		return nil, err
	}
	q := store.New(tx)
	if recv.Source == domain.KindLinear {
		return p.reactLinear(ctx, tx, q, e, recv)
	}
	if domain.IsChecksEvent(recv.Event) {
		return p.reactChecks(ctx, tx, q, e, recv)
	}
	row, err := q.ItemChangedBy(ctx, e.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	threadIDs, err := p.threadsOf(ctx, tx, q, row)
	if err != nil {
		return nil, err
	}
	item := domain.Item{
		Repository: row.Repo, Number: row.Number, Kind: row.Kind, Title: row.Title, State: row.State, Author: row.Author, URL: row.Url,
		Reviewers: row.Reviewers, Withheld: row.Withheld, Status: row.Status, StateType: row.StateType,
	}
	if item.CI, err = p.ciOfCommit(ctx, q, row); err != nil {
		return nil, err
	}
	var out []eventstore.NewEvent
	for _, threadID := range threadIDs {
		scope, ok, err := p.threads.ScopeOfThread(ctx, tx, threadID)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		changed, line := domain.Announce(threadID, row.PreviousState, item, recv.Action, recv.Fetched)
		out = append(out, eventstore.NewEvent{Subject: "thread:" + threadID, Scope: scope, Data: changed})
		if line == "" {
			continue
		}
		card, err := (cards.ExternalEventV1{
			Source: domain.KindGitHub, Kind: item.Kind, Repo: item.Repository, Number: int(item.Number), Change: changed.Change, State: item.State,
			Title: item.Title, URL: item.URL, TitleWithheld: slices.Contains(item.Withheld, "title"),
		}).Card()
		if err != nil {
			return nil, err
		}
		placed, err := p.threads.PostNoticeWithCards(ctx, tx, threadID, kernel.NewID("msg"), line, nil, []cards.Card{card})
		if err != nil {
			return nil, err
		}
		out = append(out, placed.Events...)
	}
	return out, nil
}

// threadsOf is every thread that references the item: by name (a URL, owner/repo#12 or a link card), by a bare #12 in a thread
// whose repo is the item's, and by the agent branch of the thread.
func (p Policy) threadsOf(ctx context.Context, tx pgx.Tx, q *store.Queries, row store.GithubItem) ([]string, error) {
	ids, err := q.ThreadsReferencing(ctx, store.ThreadsReferencingParams{RepoKey: row.RepoKey, Number: row.Number})
	if err != nil {
		return nil, err
	}
	bare, err := q.BareReferenceThreads(ctx, row.Number)
	if err != nil {
		return nil, err
	}
	if len(bare) > 0 {
		repos, err := p.threads.ThreadRepos(ctx, tx, bare)
		if err != nil {
			return nil, err
		}
		for _, id := range bare {
			if strings.EqualFold(references.ThreadRepo(repos[id]), row.RepoKey) {
				ids = append(ids, id)
			}
		}
	}
	if suffix := branchSuffix(row.HeadBranch); suffix != "" && row.Kind == domain.ItemPullRequest {
		byBranch, err := p.threads.ThreadsEndingWith(ctx, tx, suffix)
		if err != nil {
			return nil, err
		}
		ids = append(ids, byBranch...)
	}
	// A pull request whose branch or title holds a Linear key shows in the threads linked to that issue.
	for _, key := range row.IssueKeys {
		team, number, ok := references.SplitLinearKey(key)
		if !ok {
			continue
		}
		linked, err := q.ThreadsOfLinearKey(ctx, store.ThreadsOfLinearKeyParams{Team: team, Number: int64(number)})
		if err != nil {
			return nil, err
		}
		ids = append(ids, linked...)
	}
	slices.Sort(ids)
	return slices.Compact(ids), nil
}

// LinkedItem is a pull request or an issue a thread references, as the hub knows it.
type LinkedItem struct {
	Repository string
	Number     int64
	Kind       string
	Title      string
	State      string
	Author     string
	URL        string
	Reviewers  []string
	Withheld   []string
	Fetched    bool      // the state is from a fetch, not a delivery
	ViaBranch  bool      // linked by the thread's agent branch, not by a message
	ViaIssue   bool      // a pull request linked by the Linear issue its branch or title names
	CI         domain.CI // a pull request's CI (#424); no state while the hub knows of no check

	// Provider is the connector, "github" or "linear"; Status an issue's status and StateType its kind (Linear's workflow status
	// and state type, #425; GitHub's issue status and category, #761; empty without one). A Linear issue's Assignee and
	// Priority; LinkedBy "message" (it holds the key) or "link" (a member linked it).
	Provider  string
	Status    string
	StateType string
	Assignee  string
	Priority  string
	LinkedBy  string
}

// Key is the item's key, as references.Reference.Key.
func (i LinkedItem) Key() string {
	if i.Provider == domain.KindLinear {
		return "linear:" + domain.LinearKey(i.Repository, i.Number)
	}
	return domain.ItemKey(i.Repository, i.Number)
}

// Linked is the state of the items a thread references: keys are the keys of the references its messages make (the caller
// knows them, with the thread's repo for bare #12), plus the pull request on the thread's agent branch. Who may read the
// thread is the caller's to check: everyone who can sees these items, whatever their access on GitHub (ADR-0037 decision 3).
func (s *Service) Linked(ctx context.Context, threadID string, keys []string) ([]LinkedItem, error) {
	issues, err := s.q.LinearKeysOfThread(ctx, threadID)
	if err != nil {
		return nil, err
	}
	issueKeys := make([]string, 0, len(issues))
	for _, i := range issues {
		issueKeys = append(issueKeys, i.IssueKey)
	}
	rows, err := s.q.ItemsOfKeysOrBranch(ctx, store.ItemsOfKeysOrBranchParams{Keys: keys, Branch: AgentBranch(threadID), IssueKeys: issueKeys})
	if err != nil {
		return nil, err
	}
	cis, err := s.ciOf(ctx, rows)
	if err != nil {
		return nil, err
	}
	out := make([]LinkedItem, len(rows))
	for i, r := range rows {
		out[i] = LinkedItem{
			CI:         cis[domain.ItemKey(r.Repo, r.Number)],
			Repository: r.Repo, Number: r.Number, Kind: r.Kind, Title: r.Title, State: r.State, Author: r.Author, URL: r.Url,
			Reviewers: r.Reviewers, Withheld: r.Withheld, Fetched: r.Fetched, Provider: domain.KindGitHub, Status: r.Status, StateType: r.StateType,
		}
		if !slices.Contains(keys, out[i].Key()) {
			out[i].ViaBranch = r.HeadBranch != "" && r.HeadBranch == AgentBranch(threadID)
			out[i].ViaIssue = !out[i].ViaBranch
		}
	}
	return s.withLinear(ctx, out, issues, issueKeys)
}

// ciOf is the CI of each pull request among rows, by the item's key: what the checks of its head commit add up to.
func (s *Service) ciOf(ctx context.Context, rows []store.GithubItem) (map[string]domain.CI, error) {
	keys := make([]string, 0, len(rows))
	for _, r := range rows {
		if r.Kind == domain.ItemPullRequest && r.HeadSha != "" {
			keys = append(keys, domain.ItemKey(r.RepoKey, r.Number))
		}
	}
	return s.ciOfKeys(ctx, s.q, keys)
}

func (s *Service) ciOfKeys(ctx context.Context, q *store.Queries, keys []string) (map[string]domain.CI, error) {
	out := map[string]domain.CI{}
	if len(keys) == 0 {
		return out, nil
	}
	checks, err := q.ChecksOfItems(ctx, keys)
	if err != nil {
		return nil, err
	}
	by := map[string][]domain.Check{}
	for _, c := range checks {
		key := domain.ItemKey(c.RepoKey, c.Number)
		by[key] = append(by[key], domain.Check{Key: c.CheckKey, Kind: c.Kind, Name: c.Name, Status: c.Status, Conclusion: c.Conclusion, Runs: c.Runs, App: c.App})
	}
	for key, list := range by {
		out[key] = domain.CIOf(list)
	}
	return out, nil
}

// withLinear adds the Linear issues the thread is linked to (decision 10): those the hub knows, after the pull requests.
func (s *Service) withLinear(ctx context.Context, out []LinkedItem, issues []store.LinearKeysOfThreadRow, issueKeys []string) ([]LinkedItem, error) {
	if len(issueKeys) == 0 {
		return out, nil
	}
	items, err := s.q.LinearItemsByKeys(ctx, issueKeys)
	if err != nil {
		return nil, err
	}
	for _, it := range items {
		by := "message"
		for _, i := range issues {
			if i.IssueKey == it.IssueKey && i.Via == "link" {
				by = "link" // a member's own link wins over a message's
			}
		}
		out = append(out, LinkedItem{
			Repository: it.TeamKey, Number: it.Number, Kind: domain.ItemIssue, Title: it.Title, State: it.State, URL: it.Url, Withheld: it.Withheld,
			Fetched: it.Fetched, Provider: domain.KindLinear, Status: it.Status, StateType: it.StateType, Assignee: it.Assignee, Priority: it.Priority, LinkedBy: by,
		})
	}
	return out, nil
}

// Liveness says whether the org has a connection (GitHub or Linear), and whether deliveries arrive (one in the last LiveWindow). Without
// a connection nothing is live and nothing is said (ADR-0037 decision 15).
func (s *Service) Liveness(ctx context.Context) (connected, live bool, err error) {
	for _, kind := range []string{domain.KindGitHub, domain.KindLinear} {
		if _, err := s.q.ActiveConnectionOfKind(ctx, kind); errors.Is(err, pgx.ErrNoRows) {
			continue
		} else if err != nil {
			return false, false, err
		}
		connected = true
		at, err := s.q.LastDelivery(ctx, kind)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return false, false, err
		}
		live = live || s.clock().Sub(at) < LiveWindow
	}
	return connected, live, nil
}

func (s *Service) clock() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

// itemRef is an item to fetch.
type itemRef struct {
	repo   string // as written; GitHub reads it case-insensitively
	number int64
	kind   string // pull_request, issue or either
}

// Reconcile fetches the state of the items threads reference (ADR-0037 decision 12): a missed webhook is fixed within minutes,
// and a hub that no webhook reaches stays right to within them. It fetches items the hub knows nothing of (every pass), and,
// when no delivery arrived recently, items that are open or draft (an ended one is told again by a delivery); a fetch that finds
// what the hub knows records nothing. It returns how many items it recorded. Without a connection it does nothing.
func (s *Service) Reconcile(ctx context.Context) (int, error) {
	n, err := s.reconcileGitHub(ctx)
	if err != nil {
		return n, err
	}
	l, err := s.reconcileLinear(ctx)
	return n + l, err
}

func (s *Service) reconcileGitHub(ctx context.Context) (int, error) {
	if _, err := s.q.ActiveConnectionOfKind(ctx, domain.KindGitHub); errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	} else if err != nil {
		return 0, err
	}
	at, err := s.q.LastDelivery(ctx, domain.KindGitHub)
	live := err == nil && s.webhookRecent > 0 && s.clock().Sub(at) < s.webhookRecent
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	// Live webhooks keep known items right; an item the hub never fetched (named before the connection, or its fetch failed)
	// gets no delivery until it changes, so it is fetched on every pass. The filter is in the query: after its limit, known
	// items would push unknown ones out for good.
	rows, err := s.q.ReferencedItemsToFetch(ctx, store.ReferencedItemsToFetchParams{OnlyUnknown: live, MaxRows: int32(s.maxReconciled)})
	if err != nil {
		return 0, err
	}
	refs := make([]itemRef, len(rows))
	for i, r := range rows {
		refs[i] = itemRef{repo: firstNonEmpty(r.Repo, r.RepoKey), number: r.Number, kind: firstNonEmpty(r.Kind, references.KindEither)}
	}
	return s.fetchItems(ctx, refs)
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// fetchItems fetches each item through the installation token and records what differs from what the hub knows, as the same
// event a delivery is (decision 16: one inbound path). A GitHub that can't be reached, or an item it doesn't show, is logged
// and left for the next pass: it never fails the caller.
func (s *Service) fetchItems(ctx context.Context, refs []itemRef) (int, error) {
	if len(refs) == 0 {
		return 0, nil
	}
	conn, err := s.q.ActiveConnectionOfKind(ctx, domain.KindGitHub)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	key, err := s.secret(ctx, conn.ID, secretPrivateKey)
	if err != nil {
		return 0, err
	}
	token, err := s.github.InstallationToken(ctx, GitHubCredentials{AppID: conn.AppID, InstallationID: conn.InstallationID, PrivateKey: key})
	if err != nil {
		s.logger.WarnContext(ctx, "fetching linked items: no installation token", "reason", err.Error())
		return 0, nil
	}
	recorded := 0
	for _, r := range refs {
		ok, err := s.fetchItem(ctx, conn.ID, token, r)
		if err != nil {
			return recorded, err
		}
		if ok {
			recorded++
		}
	}
	return recorded, nil
}

func (s *Service) fetchItem(ctx context.Context, connectionID string, token InstallationToken, r itemRef) (bool, error) {
	event, body, found, err := s.github.Item(ctx, token, r.repo, r.number, r.kind)
	if err != nil {
		s.logger.WarnContext(ctx, "fetching a linked item failed", "repo", r.repo, "number", r.number, "reason", err.Error())
		return false, nil
	}
	if !found {
		return false, nil
	}
	key := "pull_request"
	if event == domain.GitHubIssues {
		key = "issue"
	}
	payload, err := json.Marshal(map[string]any{"action": "reconciled", key: json.RawMessage(body), "repository": map[string]string{"full_name": r.repo}})
	if err != nil {
		return false, err
	}
	received, err := domain.ParseGitHub(event, payload, holdsSecret)
	if err != nil {
		s.logger.WarnContext(ctx, "a fetched item is not what GitHub's API describes", "repo", r.repo, "number", r.number)
		return false, nil
	}
	known, err := s.q.ItemByKey(ctx, store.ItemByKeyParams{RepoKey: strings.ToLower(r.repo), Number: r.number})
	if err == nil && sameItem(known, received) {
		return false, s.fetchChecks(ctx, connectionID, token, r.repo, known)
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return false, err
	}
	received.Fetched = true
	received.DeliveryID = "fetch:" + kernel.NewID("dlv")
	if err := s.record(ctx, connectionID, "reconcile_github_item", received); err != nil {
		return false, err
	}
	recorded, err := s.q.ItemByKey(ctx, store.ItemByKeyParams{RepoKey: strings.ToLower(r.repo), Number: r.number})
	if err != nil {
		return true, err
	}
	return true, s.fetchChecks(ctx, connectionID, token, r.repo, recorded)
}

// fetchChecks fetches the checks of an open pull request's head commit and records them as the one inbound path, as a
// check_suite or check_run delivery would (ADR-0037 decision 4, #424): only when they differ from what the hub knows, so polling
// doesn't grow the log. A GitHub that can't be asked, or a commit it doesn't show, is logged and left for the next pass.
func (s *Service) fetchChecks(ctx context.Context, connectionID string, token InstallationToken, repo string, pr store.GithubItem) error {
	if pr.Kind != domain.ItemPullRequest || pr.HeadSha == "" || (pr.State != domain.ItemOpen && pr.State != domain.ItemDraft) {
		return nil
	}
	suites, runs, found, err := s.github.Checks(ctx, token, repo, pr.HeadSha)
	if err != nil {
		s.logger.WarnContext(ctx, "fetching the checks of a pull request failed", "repo", repo, "number", pr.Number, "reason", err.Error())
		return nil
	}
	if !found {
		return nil
	}
	received, err := domain.ParseGitHubChecks(repo, pr.Number, pr.HeadSha, suites, runs, holdsSecret)
	if err != nil {
		s.logger.WarnContext(ctx, "fetched checks are not what GitHub's API describes", "repo", repo, "number", pr.Number)
		return nil
	}
	have, err := s.q.ChecksOfCommit(ctx, store.ChecksOfCommitParams{RepoKey: pr.RepoKey, HeadSha: pr.HeadSha})
	if err != nil {
		return err
	}
	if domain.SameChecks(store.Checks(have), received.Checks) {
		return nil
	}
	received.Fetched = true
	received.DeliveryID = "fetch:" + kernel.NewID("dlv")
	return s.record(ctx, connectionID, "reconcile_github_checks", received)
}

// sameItem says the hub already shows what a fetch found.
func sameItem(k store.GithubItem, e domain.EventReceived) bool {
	return k.HeadSha == e.HeadSHA && k.State == e.StateOf() && k.Title == e.Title && k.Author == e.Author && k.Url == e.URL &&
		k.Status == e.Status && k.StateType == e.StateType && slices.Equal(k.Reviewers, orEmpty(e.Reviewers)) && slices.Equal(k.Withheld, orEmpty(e.Withheld))
}

func orEmpty(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

// Threads is what the reactor asks messaging.
type Threads interface {
	ThreadRepos(ctx context.Context, threadIDs []string) (map[string]string, error)
}

// Fetcher is the reactor that fetches an item when a reference to it first appears (ADR-0037 decision 12): a message that
// mentions a pull request or an issue the hub knows nothing of gets its state at once, without waiting for a delivery.
type Fetcher struct{ s *Service }

var _ eventstore.Reactor = Fetcher{}

// Fetcher returns the reactor.
func (s *Service) Fetcher() Fetcher { return Fetcher{s: s} }

// Name implements eventstore.Reactor.
func (Fetcher) Name() string { return "connections.fetch_linked_items" }

// Handle implements eventstore.Reactor. It fails only when the database does: GitHub's failures are left to Reconcile.
func (f Fetcher) Handle(ctx context.Context, e eventstore.Recorded) error {
	if e.Type != "message.posted" && e.Type != "message.edited" {
		return nil
	}
	var m struct {
		MessageID string `json:"message_id"`
		AuthorID  string `json:"author_id"`
	}
	if err := e.Decode(&m); err != nil {
		return err
	}
	if m.AuthorID == eventstore.SystemActor {
		return nil
	}
	s := f.s
	unknown, err := s.q.UnknownItemsOfMessage(ctx, m.MessageID)
	if err != nil {
		return err
	}
	var refs []itemRef
	for _, u := range unknown {
		refs = append(refs, itemRef{repo: u.RepoKey, number: u.Number, kind: references.KindEither})
	}
	bare, err := s.q.BareReferencesOfMessage(ctx, m.MessageID)
	if err != nil {
		return err
	}
	if len(bare) > 0 && s.threads != nil {
		ids := make([]string, len(bare))
		for i, b := range bare {
			ids[i] = b.ThreadID
		}
		repos, err := s.threads.ThreadRepos(ctx, ids)
		if err != nil {
			return err
		}
		for _, b := range bare {
			repo := references.ThreadRepo(repos[b.ThreadID])
			if repo == "" {
				continue
			}
			if _, err := s.q.ItemByKey(ctx, store.ItemByKeyParams{RepoKey: strings.ToLower(repo), Number: b.Number}); errors.Is(err, pgx.ErrNoRows) {
				refs = append(refs, itemRef{repo: repo, number: b.Number, kind: references.KindEither})
			} else if err != nil {
				return err
			}
		}
	}
	if _, err = s.fetchItems(ctx, refs); err != nil {
		return err
	}
	return s.fetchUnknownLinear(ctx, m.MessageID)
}

// fetchUnknownLinear fetches the Linear issues a message holds the key of that the hub knows nothing of, when the org has a Linear
// connection that covers their team (the key of a team it doesn't cover is plain text).
func (s *Service) fetchUnknownLinear(ctx context.Context, messageID string) error {
	conn, err := s.q.ActiveConnectionOfKind(ctx, domain.KindLinear)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	unknown, err := s.q.UnknownLinearOfMessage(ctx, messageID)
	if err != nil {
		return err
	}
	var refs []references.LinearRef
	for _, u := range unknown {
		if slices.Contains(conn.Teams, u.TeamKey) {
			refs = append(refs, references.LinearRef{Team: u.TeamKey, Number: int(u.Number)})
		}
	}
	_, err = s.fetchLinearRefs(ctx, conn, refs)
	return err
}

// RunReconcile runs Reconcile every interval until ctx is cancelled.
func (s *Service) RunReconcile(ctx context.Context, interval time.Duration, logger *slog.Logger) {
	sweeper.Every(ctx, interval, func(ctx context.Context) {
		if _, err := s.Reconcile(ctx); err != nil && ctx.Err() == nil {
			logger.ErrorContext(ctx, "reconciling linked items failed", "error", err)
		}
	})
}
