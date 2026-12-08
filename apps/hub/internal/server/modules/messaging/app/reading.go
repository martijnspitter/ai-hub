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
	rows, err := s.q.ThreadRepos(ctx, threadIDs)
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

// ReadThread is Thread with the catch-up reads (#285). Visibility is checked once, the same way for every read.
func (s *Service) ReadThread(ctx context.Context, a auth.Actor, ref string, rd ThreadRead) (ThreadPage, error) {
	limit := rd.Limit
	m, err := s.q.MessageByID(ctx, ref)
	if errors.Is(err, pgx.ErrNoRows) {
		return ThreadPage{}, domain.ErrThreadNotFound
	}
	if err != nil {
		return ThreadPage{}, err
	}
	sp, err := s.q.SpaceByID(ctx, m.SpaceID)
	if err != nil {
		return ThreadPage{}, err
	}
	var participants []auth.Profile
	if sp.Kind == kindSwarm {
		unit, err := s.unit(ctx, a)
		if err != nil {
			return ThreadPage{}, err
		}
		if !swarmOf(sp).VisibleTo(unit) {
			return ThreadPage{}, domain.ErrThreadNotFound
		}
	}
	if sp.Kind == kindDirect {
		v, err := s.Direct(ctx, a, sp.ID)
		if errors.Is(err, domain.ErrConversationNotFound) {
			return ThreadPage{}, domain.ErrThreadNotFound
		}
		if err != nil {
			return ThreadPage{}, err
		}
		participants = v.Participants
	}
	var around store.Message
	if rd.Around != "" {
		if around, err = s.q.MessageByID(ctx, rd.Around); errors.Is(err, pgx.ErrNoRows) || (err == nil && around.ThreadID != m.ThreadID) {
			return ThreadPage{}, errMessageNotInThread
		} else if err != nil {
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
	page := ThreadPage{}
	var rows []store.Message
	switch {
	case rd.Around != "":
		// The root, then the window: Context replies before the message, the message, Context replies after it. What lies
		// between the root and the window is `skipped`, read with the cursor after the root; the cursor of the next page
		// starts after the window.
		before, err := s.q.RepliesInThreadBefore(ctx, store.RepliesInThreadBeforeParams{ThreadID: m.ThreadID, BeforeSeq: around.Seq, MaxRows: int32(rd.Context)})
		if err != nil {
			return ThreadPage{}, err
		}
		slices.Reverse(before)
		after, err := s.q.MessagesInThread(ctx, store.MessagesInThreadParams{ThreadID: m.ThreadID, AfterSeq: around.Seq, MaxRows: int32(rd.Context + 1)})
		if err != nil {
			return ThreadPage{}, err
		}
		more := len(after) > rd.Context
		after = after[:min(len(after), rd.Context)]
		window := before
		if around.ID != m.ThreadID {
			window = append(window, around)
		}
		window = append(window, after...)
		rows = append(rows, row.Message)
		if len(window) > 0 {
			total, err := s.q.CountRepliesInThread(ctx, store.CountRepliesInThreadParams{ThreadID: m.ThreadID, AfterSeq: row.Message.Seq})
			if err != nil {
				return ThreadPage{}, err
			}
			rest, err := s.q.CountRepliesInThread(ctx, store.CountRepliesInThreadParams{ThreadID: m.ThreadID, AfterSeq: window[0].Seq - 1})
			if err != nil {
				return ThreadPage{}, err
			}
			if gap := int(total - rest); gap > 0 {
				page.Skipped = gap
				page.SkippedAfter = strconv.FormatInt(row.Message.Seq, 10)
			}
		}
		rows = append(rows, window...)
		if more {
			page.Next = strconv.FormatInt(rows[len(rows)-1].Seq, 10)
		}
	case rd.Tail > 0:
		// The last Tail replies after the start of the read; the root comes first unless a since read leaves it out.
		newest, err := s.q.RepliesInThreadTail(ctx, store.RepliesInThreadTailParams{ThreadID: m.ThreadID, AfterSeq: afterSeq, MaxRows: int32(rd.Tail)})
		if err != nil {
			return ThreadPage{}, err
		}
		total, err := s.q.CountRepliesInThread(ctx, store.CountRepliesInThreadParams{ThreadID: m.ThreadID, AfterSeq: afterSeq})
		if err != nil {
			return ThreadPage{}, err
		}
		slices.Reverse(newest)
		if !rd.SinceMe {
			rows = append(rows, row.Message)
		}
		rows = append(rows, newest...)
		if gap := int(total) - len(newest); gap > 0 {
			page.Skipped = gap
			from := afterSeq
			if !rd.SinceMe && afterSeq == 0 {
				from = row.Message.Seq // the gap starts after the root
			}
			page.SkippedAfter = strconv.FormatInt(from, 10)
		}
	default:
		rows, err = s.q.MessagesInThread(ctx, store.MessagesInThreadParams{ThreadID: m.ThreadID, AfterSeq: afterSeq, MaxRows: int32(limit + 1)})
		if err != nil {
			return ThreadPage{}, err
		}
		if rd.SinceMe { // the root is thread.root, not repeated
			rows = slices.DeleteFunc(rows, func(r store.Message) bool { return r.ID == m.ThreadID })
		}
		if len(rows) > limit {
			rows = rows[:limit]
			page.Next = strconv.FormatInt(rows[len(rows)-1].Seq, 10)
		}
	}
	views, err := s.messageViews(ctx, append([]store.Message{row.Message}, rows...))
	if err != nil {
		return ThreadPage{}, err
	}
	page.Thread = ThreadView{Thread: row.Thread, Kind: sp.Kind, ChannelName: deref(row.ChannelName), Participants: participants, Root: views[0]}
	page.Messages = views[1:]
	one := []ThreadView{page.Thread}
	if err := s.markNothingOpen(ctx, one); err != nil {
		return ThreadPage{}, err
	}
	if err := s.notifyThreads(ctx, a, one); err != nil {
		return ThreadPage{}, err
	}
	page.Thread = one[0]
	return page, nil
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
