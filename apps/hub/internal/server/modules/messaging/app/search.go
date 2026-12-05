package app

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Search (#288): full-text search over threads, scoped like reading (ADR-0034 Amendment 1). The rule is one
// predicate in the query itself (store.SearchThreads), fed here from the same facts SessionMayRead and visibleTo use:
// the searcher's unit, and for a `thread` token the trigger's too. Nothing is filtered after the query, so the page
// size, the match counts and the snippets can't carry anything an invisible thread said.

const (
	// SearchDefaultLimit and SearchMaxLimit are how many threads a search returns: agents pay per token.
	SearchDefaultLimit = 10
	SearchMaxLimit     = 50

	// SearchCandidates is how many of the latest matching messages a search ranks. It keeps a search fast whatever the
	// words: a word in half of all messages is ranked over its most recent ones. Narrow queries match far fewer.
	SearchCandidates = 2000

	searchTitleWidth = 120
	searchMaxCodes   = 3 // codes and ids in one query, each through the trigram index; more are searched as words
)

var errInvalidSearchLimit = kernel.Invalid("search_limit_invalid", "limit must be between 1 and 50", "Search returns at most 50 threads a page: refine the query, or page with next_cursor.")

// SearchHit is a thread that matches: its best matching message is the snippet.
type SearchHit struct {
	ThreadID       string
	SpaceID        string
	SpaceKind      string // channel, direct or swarm
	SpaceName      string // channels only
	Title          string // the root's first line
	State          string // open (threads don't close yet: #287)
	LastActivityAt time.Time
	ReplyCount     int
	MatchCount     int    // messages in the thread that match
	MessageID      string // the best matching message
	Snippet        string // around the match, matches marked (domain.Snippet)
}

// SearchPage is a page of threads, best first.
type SearchPage struct {
	Hits []SearchHit
	Next string
}

// Search finds the threads the actor may read that match q (domain.ParseSearch syntax). after is the cursor of the
// previous page.
func (s *Service) Search(ctx context.Context, a auth.Actor, q, after string, limit int) (SearchPage, error) {
	if limit == 0 {
		limit = SearchDefaultLimit
	}
	if limit < 1 || limit > SearchMaxLimit {
		return SearchPage{}, errInvalidSearchLimit
	}
	parsed, err := domain.ParseSearch(q)
	if err != nil {
		return SearchPage{}, err
	}
	if parsed.Is == "closed" || parsed.Is == "archived" {
		return SearchPage{}, nil // no thread is closed or archived yet (#287)
	}
	codes := likePatterns(parsed.Codes)
	for len(codes) < searchMaxCodes {
		codes = append(codes, "%")
	}
	params := store.SearchThreadsParams{
		Code1: "%", Code2: "%", Code3: "%", InSpace: parsed.In, HasCard: parsed.HasCard,
		AfterAt: parsed.After, BeforeAt: parsed.Before, MaxRows: int32(limit + 1), Candidates: SearchCandidates,
		OwnThreads: []string{}, UnitA: []string{}, UnitB: []string{}, MoreUnits: []string{}, AuthorIds: []string{},
	}
	params.Code1, params.Code2, params.Code3 = codes[0], codes[1], codes[2]
	params.Tsq = parsed.Text
	if len(parsed.Codes) > searchMaxCodes { // the rest are searched as words
		params.Tsq = strings.TrimSpace(params.Tsq + " " + strings.Join(parsed.Codes[searchMaxCodes:], " "))
	}
	if err := s.searchScope(ctx, a, &params); err != nil {
		return SearchPage{}, err
	}
	if len(parsed.From) > 0 {
		params.HasAuthors = true
		found, err := s.directory.ProfilesByHandle(ctx, parsed.From)
		if err != nil {
			return SearchPage{}, err
		}
		for _, p := range found {
			params.AuthorIds = append(params.AuthorIds, p.ID)
		}
	}
	if after != "" {
		score, seq, ok := strings.Cut(after, ":")
		f, ferr := strconv.ParseFloat(score, 32)
		n, nerr := strconv.ParseInt(seq, 10, 64)
		if !ok || ferr != nil || nerr != nil {
			return SearchPage{}, errInvalidCursor
		}
		params.HasCursor, params.CursorScore, params.CursorSeq = true, float32(f), n
	}
	rows, err := s.q.SearchThreads(ctx, params)
	if err != nil {
		return SearchPage{}, err
	}
	page := SearchPage{}
	if len(rows) > limit {
		rows = rows[:limit]
		last := rows[len(rows)-1]
		page.Next = strconv.FormatFloat(float64(last.Score), 'g', -1, 32) + ":" + strconv.FormatInt(last.LastSeq, 10)
	}
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.BestID
	}
	best := map[string]string{}
	if len(ids) > 0 {
		msgs, err := s.q.MessagesByIDs(ctx, ids)
		if err != nil {
			return SearchPage{}, err
		}
		for _, m := range msgs {
			best[m.ID] = m.Body
		}
	}
	page.Hits = make([]SearchHit, len(rows))
	for i, r := range rows {
		page.Hits[i] = SearchHit{
			ThreadID: r.ThreadID, SpaceID: r.SpaceID, SpaceKind: r.SpaceKind, SpaceName: deref(r.SpaceName),
			Title: titleOf(r.RootBody), State: "open", LastActivityAt: r.LastActivityAt, ReplyCount: int(r.ReplyCount),
			MatchCount: int(r.Matches), MessageID: r.BestID, Snippet: domain.Snippet(best[r.BestID], parsed.Terms),
		}
	}
	return page, nil
}

// searchScope fills in who may read what: the visibility inputs of store.SearchThreads.
//   - a person, or an agent with an ordinary or `agent` token: the actor's unit, twice
//   - a `thread` token: the agent's unit and every trigger's, and the session's own threads
//   - a `brief` token: its own threads only
func (s *Service) searchScope(ctx context.Context, a auth.Actor, p *store.SearchThreadsParams) error {
	unit, err := s.unit(ctx, a)
	if err != nil {
		return err
	}
	p.UnitA, p.UnitB, p.Broad = unit, unit, true
	if !a.Session.Filtered() {
		return nil
	}
	// the session's own threads, and the threads its owner let it read (a live `read_thread` grant): search widens exactly as reading does
	p.OwnThreads = append(slices.Clone(a.Session.OnlyThreads()), a.Session.ReadGrants...)
	p.Broad = a.Session.Scope == auth.ScopeThread && len(a.Session.TriggerIDs) > 0
	if !p.Broad {
		return nil
	}
	for i, id := range a.Session.TriggerIDs { // every trigger of the turn's items must see what is searched
		trigger, err := s.directory.Unit(ctx, id)
		if err != nil {
			return err
		}
		if i == 0 {
			p.UnitB = trigger
		} else {
			p.MoreUnits = append(p.MoreUnits, strings.Join(trigger, ","))
		}
	}
	return nil
}

// likePatterns turns codes into ILIKE patterns that match them as written, anywhere in a body.
func likePatterns(codes []string) []string {
	out := make([]string, len(codes))
	esc := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	for i, c := range codes {
		out[i] = "%" + esc.Replace(c) + "%"
	}
	return out
}

// titleOf is the first line of a root message, cut to a title.
func titleOf(body string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(body), "\n")
	line = strings.TrimSpace(line)
	if utf8.RuneCountInString(line) > searchTitleWidth {
		line = string([]rune(line)[:searchTitleWidth-1]) + "…"
	}
	return line
}
