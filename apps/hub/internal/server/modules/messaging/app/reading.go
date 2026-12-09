package app

import (
	"context"
	"errors"
	"math"
	"slices"
	"strconv"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

func (s *Service) notifyThreads(ctx context.Context, a auth.Actor, views []ThreadView) error {
	repos := make([]string, len(views))
	for i, v := range views {
		repos[i] = v.Thread.Repo
	}
	gone, err := s.removedOrgRepos(ctx, repos)
	if err != nil {
		return err
	}
	for i := range views {
		views[i].RepoRemoved = gone[views[i].Thread.Repo]
	}
	ids := make([]string, len(views))
	for i, v := range views {
		ids[i] = v.Thread.ID
	}
	modes, err := s.notifyModes(ctx, a, ids)
	if err != nil || modes == nil {
		return err
	}
	for i := range views {
		views[i].Notify = modes[views[i].Thread.ID]
	}
	return nil
}

// ThreadRepos gives, for each of the threads, the repo the thread or else its channel has (#291), a normalised remote;
// a thread with neither is left out. It reads no more than the repos: who may see the threads is the caller's to check
// (the sessions routing asks for the threads in the agent's own inbox).
func (s *Service) ThreadRepos(ctx context.Context, threadIDs []string) (map[string]string, error) {
	return threadRepos(ctx, s.q, threadIDs)
}

func threadRepos(ctx context.Context, q *store.Queries, threadIDs []string) (map[string]string, error) {
	rows, err := q.ThreadRepos(ctx, threadIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(rows))
	for _, r := range rows {
		switch {
		case r.ThreadRepo != "":
			out[r.ThreadID] = r.ThreadRepo
		case r.ChannelRepo != "":
			out[r.ThreadID] = r.ChannelRepo
		}
	}
	return out, nil
}

// ListThreads returns a channel's threads, most recent activity first. The cursor is an activity seq. Archived threads
// are left out (#287); with archived, only they are listed.
func (s *Service) ListThreads(ctx context.Context, a auth.Actor, ref, after string, limit int, archived bool) ([]ThreadView, string, error) {
	sp, err := resolveChannel(ctx, s.q, ref)
	if err != nil {
		return nil, "", err
	}
	return s.threads(ctx, a, sp, nil, after, limit, archived)
}

// ListDirectThreads returns a direct conversation's threads, like ListThreads, if the actor can see it.
func (s *Service) ListDirectThreads(ctx context.Context, a auth.Actor, id, after string, limit int, archived bool) ([]ThreadView, string, error) {
	v, err := s.Direct(ctx, a, id)
	if err != nil {
		return nil, "", err
	}
	return s.threads(ctx, a, v.Space, v.Participants, after, limit, archived)
}

func (s *Service) threads(ctx context.Context, a auth.Actor, sp store.Space, participants []auth.Profile, after string, limit int, archived bool) ([]ThreadView, string, error) {
	before := int64(math.MaxInt64)
	if after != "" {
		var err error
		if before, err = strconv.ParseInt(after, 10, 64); err != nil {
			return nil, "", errInvalidCursor
		}
	}
	rows, err := s.q.ListThreads(ctx, store.ListThreadsParams{SpaceID: sp.ID, BeforeSeq: before, Archived: archived, MaxRows: int32(limit + 1)})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = strconv.FormatInt(rows[len(rows)-1].Thread.LastSeq, 10)
	}
	return s.threadViews(ctx, a, sp, participants, rows, next)
}

// ListMyThreads returns a channel's threads in which the actor's unit (the person and their personal agent) posted or
// was mentioned, newest activity of the unit first (#553). Another person's activity never selects a thread. The
// cursor is the unit's activity seq. Archived threads are left out.
func (s *Service) ListMyThreads(ctx context.Context, a auth.Actor, ref, after string, limit int) ([]ThreadView, string, error) {
	sp, err := resolveChannel(ctx, s.q, ref)
	if err != nil {
		return nil, "", err
	}
	before := int64(math.MaxInt64)
	if after != "" {
		if before, err = strconv.ParseInt(after, 10, 64); err != nil {
			return nil, "", errInvalidCursor
		}
	}
	unit, err := s.unit(ctx, a)
	if err != nil {
		return nil, "", err
	}
	mine, err := s.q.ListThreadsOfUnit(ctx, store.ListThreadsOfUnitParams{SpaceID: sp.ID, Unit: unit, BeforeSeq: before, MaxRows: int32(limit + 1)})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(mine) > limit {
		mine = mine[:limit]
		next = strconv.FormatInt(mine[len(mine)-1].UnitSeq, 10)
	}
	rows := make([]store.ListThreadsRow, len(mine))
	for i, r := range mine {
		rows[i] = store.ListThreadsRow{Thread: r.Thread, Message: r.Message, ChannelName: r.ChannelName}
	}
	return s.threadViews(ctx, a, sp, nil, rows, next)
}

func (s *Service) threadViews(ctx context.Context, a auth.Actor, sp store.Space, participants []auth.Profile, rows []store.ListThreadsRow, next string) ([]ThreadView, string, error) {
	msgs := make([]store.Message, len(rows))
	for i, r := range rows {
		msgs[i] = r.Message
	}
	roots, err := s.messageViews(ctx, msgs)
	if err != nil {
		return nil, "", err
	}
	out := make([]ThreadView, len(rows))
	for i, r := range rows {
		out[i] = ThreadView{Thread: r.Thread, Kind: sp.Kind, ChannelName: deref(r.ChannelName), Participants: participants, Root: roots[i]}
	}
	if err := s.markNothingOpen(ctx, out); err != nil {
		return nil, "", err
	}
	if err := s.notifyThreads(ctx, a, out); err != nil {
		return nil, "", err
	}
	return out, next, nil
}

// ThreadRead is how a thread is read. Zero Tail and false SinceMe is the plain page: Limit messages after After.
type ThreadRead struct {
	After   string
	Limit   int
	Tail    int    // the root and the last Tail replies (#285)
	SinceMe bool   // only replies after the actor's own last reply or acknowledgement (#285)
	Around  string // a message of the thread: the root and a window of Context messages around it (#288); the other options are ignored
	Context int
}

// ThreadPage is a read thread: its messages, the cursor of the next page, and for a tail or since read how many
// replies were left out and the cursor that reads them.
type ThreadPage struct {
	Thread       ThreadView
	Messages     []MessageView
	Next         string
	Skipped      int
	SkippedAfter string
}

// Thread returns the thread ref (any message in it) belongs to, and its messages after the cursor (a seq).
// Threads in direct conversations the actor can't see don't exist for them.
func (s *Service) Thread(ctx context.Context, a auth.Actor, ref, after string, limit int) (ThreadView, []MessageView, string, error) {
	p, err := s.ReadThread(ctx, a, ref, ThreadRead{After: after, Limit: limit})
	return p.Thread, p.Messages, p.Next, err
}

// ReadThread is Thread with the catch-up reads (#285). Visibility is checked once, the same way for every read; then
// exactly one read mode picks the messages: around a message, the tail, or the plain page.
func (s *Service) ReadThread(ctx context.Context, a auth.Actor, ref string, rd ThreadRead) (ThreadPage, error) {
	m, sp, participants, err := s.visibleThread(ctx, a, ref)
	if err != nil {
		return ThreadPage{}, err
	}
	var around store.Message
	if rd.Around != "" {
		if around, err = s.messageInThread(ctx, m.ThreadID, rd.Around); err != nil {
			return ThreadPage{}, err
		}
		rd.After, rd.Tail, rd.SinceMe = "", 0, false
	}
	var afterSeq int64
	if rd.After != "" {
		if afterSeq, err = strconv.ParseInt(rd.After, 10, 64); err != nil {
			return ThreadPage{}, errInvalidCursor
		}
	}
	row, err := s.q.ThreadView(ctx, m.ThreadID)
	if err != nil {
		return ThreadPage{}, err
	}
	if rd.SinceMe { // the actor is the token's actor: an agent for an agent token (#285)
		seen, err := s.seenSeq(ctx, a.ID, m.ThreadID)
		if err != nil {
			return ThreadPage{}, err
		}
		afterSeq = max(afterSeq, seen)
	}
	var w threadWindow
	switch {
	case rd.Around != "":
		w, err = s.readAround(ctx, row.Message, around, rd.Context)
	case rd.Tail > 0:
		w, err = s.readTail(ctx, row.Message, afterSeq, rd.Tail, rd.SinceMe)
	default:
		w, err = s.readPage(ctx, m.ThreadID, afterSeq, rd.Limit, rd.SinceMe)
	}
	if err != nil {
		return ThreadPage{}, err
	}
	views, err := s.messageViews(ctx, append([]store.Message{row.Message}, w.rows...))
	if err != nil {
		return ThreadPage{}, err
	}
	thread := []ThreadView{{Thread: row.Thread, Kind: sp.Kind, ChannelName: deref(row.ChannelName), Participants: participants, Root: views[0]}}
	if err := s.markNothingOpen(ctx, thread); err != nil {
		return ThreadPage{}, err
	}
	if err := s.notifyThreads(ctx, a, thread); err != nil {
		return ThreadPage{}, err
	}
	return ThreadPage{Thread: thread[0], Messages: views[1:], Next: w.next, Skipped: w.skipped, SkippedAfter: w.skippedAfter}, nil
}

// visibleThread is the one visibility check of every thread read (ADR-0007): the message ref, the space it is in and,
// for a direct conversation, its participants. A thread the actor can't see doesn't exist for them.
func (s *Service) visibleThread(ctx context.Context, a auth.Actor, ref string) (store.Message, store.Space, []auth.Profile, error) {
	m, err := s.q.MessageByID(ctx, ref)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Message{}, store.Space{}, nil, domain.ErrThreadNotFound
	}
	if err != nil {
		return store.Message{}, store.Space{}, nil, err
	}
	sp, err := s.q.SpaceByID(ctx, m.SpaceID)
	if err != nil {
		return store.Message{}, store.Space{}, nil, err
	}
	var participants []auth.Profile
	if sp.Kind == kindSwarm {
		unit, err := s.unit(ctx, a)
		if err != nil {
			return store.Message{}, store.Space{}, nil, err
		}
		if !swarmOf(sp).VisibleTo(unit) {
			return store.Message{}, store.Space{}, nil, domain.ErrThreadNotFound
		}
	}
	if sp.Kind == kindDirect {
		v, err := s.Direct(ctx, a, sp.ID)
		if errors.Is(err, domain.ErrConversationNotFound) {
			return store.Message{}, store.Space{}, nil, domain.ErrThreadNotFound
		}
		if err != nil {
			return store.Message{}, store.Space{}, nil, err
		}
		participants = v.Participants
	}
	return m, sp, participants, nil
}

// messageInThread finds the message id, which must be in the thread.
func (s *Service) messageInThread(ctx context.Context, threadID, id string) (store.Message, error) {
	m, err := s.q.MessageByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && m.ThreadID != threadID) {
		return store.Message{}, errMessageNotInThread
	}
	return m, err
}

// threadWindow is what one read mode picked: the messages of the page (the around and tail reads list the root first,
// as they always did), the cursor of the next page, and how many replies the read left out, with the cursor that reads
// them.
type threadWindow struct {
	rows         []store.Message
	next         string
	skipped      int
	skippedAfter string
}

// readAround is the around read (#288): the root, then Context replies before the message, the message, Context
// replies after it. What lies between the root and the window is `skipped`, read with the cursor after the root; the
// cursor of the next page starts after the window.
func (s *Service) readAround(ctx context.Context, root, around store.Message, window int) (threadWindow, error) {
	threadID := root.ThreadID
	var w threadWindow
	before, err := s.q.RepliesInThreadBefore(ctx, store.RepliesInThreadBeforeParams{ThreadID: threadID, BeforeSeq: around.Seq, MaxRows: int32(window)})
	if err != nil {
		return threadWindow{}, err
	}
	slices.Reverse(before)
	after, err := s.q.MessagesInThread(ctx, store.MessagesInThreadParams{ThreadID: threadID, AfterSeq: around.Seq, MaxRows: int32(window + 1)})
	if err != nil {
		return threadWindow{}, err
	}
	more := len(after) > window
	after = after[:min(len(after), window)]
	win := before
	if around.ID != threadID {
		win = append(win, around)
	}
	win = append(win, after...)
	w.rows = append(w.rows, root)
	if len(win) > 0 {
		total, err := s.q.CountRepliesInThread(ctx, store.CountRepliesInThreadParams{ThreadID: threadID, AfterSeq: root.Seq})
		if err != nil {
			return threadWindow{}, err
		}
		rest, err := s.q.CountRepliesInThread(ctx, store.CountRepliesInThreadParams{ThreadID: threadID, AfterSeq: win[0].Seq - 1})
		if err != nil {
			return threadWindow{}, err
		}
		if gap := int(total - rest); gap > 0 {
			w.skipped = gap
			w.skippedAfter = strconv.FormatInt(root.Seq, 10)
		}
	}
	w.rows = append(w.rows, win...)
	if more {
		w.next = strconv.FormatInt(w.rows[len(w.rows)-1].Seq, 10)
	}
	return w, nil
}

// readTail is the tail read (#285): the last tail replies after afterSeq; the root comes first unless a since read
// leaves it out.
func (s *Service) readTail(ctx context.Context, root store.Message, afterSeq int64, tail int, sinceMe bool) (threadWindow, error) {
	threadID := root.ThreadID
	var w threadWindow
	newest, err := s.q.RepliesInThreadTail(ctx, store.RepliesInThreadTailParams{ThreadID: threadID, AfterSeq: afterSeq, MaxRows: int32(tail)})
	if err != nil {
		return threadWindow{}, err
	}
	total, err := s.q.CountRepliesInThread(ctx, store.CountRepliesInThreadParams{ThreadID: threadID, AfterSeq: afterSeq})
	if err != nil {
		return threadWindow{}, err
	}
	slices.Reverse(newest)
	if !sinceMe {
		w.rows = append(w.rows, root)
	}
	w.rows = append(w.rows, newest...)
	if gap := int(total) - len(newest); gap > 0 {
		w.skipped = gap
		from := afterSeq
		if !sinceMe && afterSeq == 0 {
			from = root.Seq // the gap starts after the root
		}
		w.skippedAfter = strconv.FormatInt(from, 10)
	}
	return w, nil
}

// readPage is the plain page: limit messages after afterSeq.
func (s *Service) readPage(ctx context.Context, threadID string, afterSeq int64, limit int, sinceMe bool) (threadWindow, error) {
	rows, err := s.q.MessagesInThread(ctx, store.MessagesInThreadParams{ThreadID: threadID, AfterSeq: afterSeq, MaxRows: int32(limit + 1)})
	if err != nil {
		return threadWindow{}, err
	}
	if sinceMe { // the root is thread.root, not repeated
		rows = slices.DeleteFunc(rows, func(r store.Message) bool { return r.ID == threadID })
	}
	w := threadWindow{rows: rows}
	if len(rows) > limit {
		w.rows = rows[:limit]
		w.next = strconv.FormatInt(w.rows[len(w.rows)-1].Seq, 10)
	}
	return w, nil
}

// seenSeq is how far the actor has taken in a thread: the later of their own last reply and the last message they
// acknowledged or completed an inbox item for (#285).
func (s *Service) seenSeq(ctx context.Context, actorID, threadID string) (int64, error) {
	own, err := s.q.LastReplySeqOf(ctx, store.LastReplySeqOfParams{ThreadID: threadID, AuthorID: actorID})
	if err != nil || s.seenOf == nil {
		return own, err
	}
	acked, err := s.seenOf().SeenSeq(ctx, actorID, threadID)
	return max(own, acked), err
}
