package app

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/sweeper"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Send later (#309). A scheduled message is a message written now that the hub posts at a chosen time, as its author, through
// the ordinary write path: its events are scoped to the author alone (scheduledScope), and what posting it checks (access, the
// secret guard, the loop guard) is checked at scheduling and again when it is posted.

// scheduledScope is who sees a scheduled message's events: only its author, not even their personal agent or owner.
func scheduledScope(authorID string) string { return "scheduled:" + authorID }

// Deactivated tells which of these people and agents are deactivated (#97). The identity module implements it
// (identityapp.TxActors), read in the command's transaction.
type Deactivated interface {
	Deactivated(ctx context.Context, tx pgx.Tx, ids []string) (map[string]bool, error)
}

// WithDeactivated lets the timer refuse to post as someone who was deactivated since they scheduled the message.
func WithDeactivated(d Deactivated) Option { return func(s *Service) { s.deactivated = d } }

var errScheduleAuthorInactive = kernel.Forbidden("scheduled_author_inactive", "the author of this scheduled message is deactivated",
	"A deactivated person or agent posts nothing, so it was not posted.")

// ScheduledView is a scheduled message as its author sees it.
type ScheduledView struct {
	Row   store.ScheduledMessage
	Cards []cards.Card
}

// NewThread reports whether it starts a thread (its thread is its own message's), instead of replying in one.
func (v ScheduledView) NewThread() bool { return v.Row.ThreadID == v.Row.MessageID }

func scheduledView(row store.ScheduledMessage) (ScheduledView, error) {
	v := ScheduledView{Row: row}
	if err := json.Unmarshal(row.Cards, &v.Cards); err != nil {
		return ScheduledView{}, err
	}
	return v, nil
}

func toScheduled(r store.ScheduledMessage) domain.Scheduled {
	return domain.Scheduled{
		Exists: true, ID: r.ID, MessageID: r.MessageID, ThreadID: r.ThreadID, SpaceID: r.SpaceID, AuthorID: r.AuthorID, Body: r.Body,
		State: r.State, Version: int(r.Version), SendAt: r.SendAt, FailureCode: r.FailureCode,
	}
}

// scheduleOf is what a post with send_at carries besides its text.
type scheduleOf struct {
	body     string
	attached []cards.Card
	repo     string
	sendAt   time.Time
	// addressed are the handles the message is addressed to (post_direct_message, #833).
	addressed []string
}

// SchedulePost schedules post_message: a new thread in the channel ref, posted at sendAt.
func (s *Service) SchedulePost(ctx context.Context, a auth.Actor, idemKey, ref, body string, attached []cards.Card, repo string, sendAt time.Time) (ScheduledView, error) {
	return s.scheduleRoot(ctx, a, "post_message", idemKey, ref, body, attached, repo, nil, sendAt, s.decidePost)
}

// SchedulePostDirect schedules post_direct_message: a new thread in the direct conversation, posted at sendAt.
// A message addressed to a personal agent that only takes part as its owner (domain.AddressedMentions) keeps that as a
// mention in its text, since a scheduled message keeps nothing but its text.
func (s *Service) SchedulePostDirect(ctx context.Context, a auth.Actor, idemKey, conversationID, body string, attached []cards.Card, repo string, addressed []string, sendAt time.Time) (ScheduledView, error) {
	return s.scheduleRoot(ctx, a, "post_direct_message", idemKey, conversationID, body, attached, repo, addressed, sendAt, s.decidePostDirect)
}

// scheduleRoot schedules the write that starts a thread, deciding it with decide as it would be decided now.
func (s *Service) scheduleRoot(ctx context.Context, a auth.Actor, operation, idemKey, ref, body string, attached []cards.Card, repo string, addressed []string, sendAt time.Time,
	decide rootDecider,
) (ScheduledView, error) {
	in := scheduleOf{body: body, attached: attached, repo: repo, sendAt: sendAt, addressed: addressed}
	cmd := a.Command(operation, idemKey, requestHash(ref, body, attached, append(repoExtra(repo), append(addressedExtra(addressed), sendAtExtra(sendAt))...)...))
	return s.schedule(ctx, a, cmd, in, func(ctx context.Context, tx pgx.Tx, m newMessage) (eventstore.Decision[string], error) {
		return decide(ctx, tx, a.ID, m, ref, body, attached, repo, noGuard)
	})
}

// ScheduleReply schedules reply_to_thread: a reply in the thread of ref (any message in it), posted at sendAt. It can't answer an
// ask (domain.ErrScheduleCannotAnswerAsk): that is the person's answer now.
func (s *Service) ScheduleReply(ctx context.Context, a auth.Actor, idemKey, ref, body string, attached []cards.Card, answersAsk string, sendAt time.Time) (ScheduledView, error) {
	if answersAsk != "" {
		return ScheduledView{}, domain.ErrScheduleCannotAnswerAsk
	}
	in := scheduleOf{body: body, attached: attached, sendAt: sendAt}
	cmd := s.withSession(ctx, a, ref, a.Command("reply_to_thread", idemKey, requestHash(ref, body, attached, sendAtExtra(sendAt))))
	return s.schedule(ctx, a, cmd, in, func(ctx context.Context, tx pgx.Tx, m newMessage) (eventstore.Decision[string], error) {
		placed, err := replyAs(ctx, store.New(tx), a.ID, m.unit, ref, m.id, body, attached, nil, nil, noGuard)
		return eventstore.Decision[string]{Events: placed.Events, Result: m.id}, err
	})
}

// sendAtExtra is the part of a request's hash that names the time it is scheduled for.
func sendAtExtra(sendAt time.Time) string { return "send_at:" + sendAt.UTC().Format(time.RFC3339Nano) }

// schedule decides the post it schedules without appending it (decide: where it goes, who may write there, its content), so a
// message that couldn't be posted is refused now, and records where it goes. The secret guard sees the scheduled event.
func (s *Service) schedule(ctx context.Context, a auth.Actor, cmd eventstore.Command, in scheduleOf,
	decide func(ctx context.Context, tx pgx.Tx, m newMessage) (eventstore.Decision[string], error),
) (ScheduledView, error) {
	m := newMessage{id: kernel.NewID("msg")}
	var err error
	if m.unit, err = s.unit(ctx, a); err != nil {
		return ScheduledView{}, err
	}
	if m.addressed, err = s.addressedParties(ctx, in.addressed); err != nil {
		return ScheduledView{}, err
	}
	id := kernel.NewID("sch")
	out, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		d, err := decide(ctx, tx, m)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		placed, ok := postedIn(d.Events, m.id)
		if !ok {
			return eventstore.Decision[string]{}, domain.ErrThreadNotFound
		}
		q := store.New(tx)
		if err := q.LockScheduledAuthor(ctx, a.ID); err != nil {
			return eventstore.Decision[string]{}, err
		}
		pending, err := q.CountPendingScheduled(ctx, a.ID)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		events, err := domain.Schedule(domain.NewScheduled{
			ScheduledID: id, MessageID: m.id, ThreadID: placed.ThreadID, SpaceID: placed.SpaceID, AuthorID: a.ID,
			Body: addressedInBody(in.body, m.addressed, placed.Mentions), Cards: in.attached, Repo: in.repo, SendAt: in.sendAt,
		}, s.clock.Now(), int(pending))
		return decision(scheduledScope(a.ID), events, err, id)
	})
	if err != nil {
		return ScheduledView{}, err
	}
	return s.Scheduled(ctx, out.Result)
}

// addressedInBody is body with the handles of those addressed that the message would mention (mentioned), written into
// it, so the scheduled message mentions them when it is posted.
func addressedInBody(body string, addressed []domain.Party, mentioned []string) string {
	var handles []string
	for _, p := range addressed {
		if slices.Contains(mentioned, p.ID) {
			handles = append(handles, p.Handle)
		}
	}
	return domain.WithAddressed(body, handles)
}

// postedIn is the message.posted of message messageID among events: where it goes.
func postedIn(events []eventstore.NewEvent, messageID string) (domain.MessagePosted, bool) {
	for _, e := range events {
		if p, ok := e.Data.(domain.MessagePosted); ok && p.MessageID == messageID {
			return p, true
		}
	}
	return domain.MessagePosted{}, false
}

// Scheduled returns one scheduled message.
func (s *Service) Scheduled(ctx context.Context, id string) (ScheduledView, error) {
	row, err := s.q.ScheduledByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ScheduledView{}, domain.ErrScheduledNotFound
	}
	if err != nil {
		return ScheduledView{}, err
	}
	return scheduledView(row)
}

// mayManage says whether the actor may touch the scheduled message: only its author, and a session token only in the threads it
// writes in (the same rule as writing there, ADR-0034). To anyone else it doesn't exist.
func mayManage(a auth.Actor, authorID, threadID string) bool {
	if a.ID != authorID {
		return false
	}
	return !a.Session.Filtered() || a.Session.InThreads(threadID)
}

// ownScheduledView returns a's own scheduled message, or not found.
func (s *Service) ownScheduledView(ctx context.Context, a auth.Actor, id string) (ScheduledView, error) {
	v, err := s.Scheduled(ctx, id)
	if err != nil {
		return ScheduledView{}, err
	}
	if !mayManage(a, v.Row.AuthorID, v.Row.ThreadID) {
		return ScheduledView{}, domain.ErrScheduledNotFound
	}
	return v, nil
}

// ListScheduled returns the actor's own scheduled messages that wait or failed, soonest first. A session token lists only
// those in the threads it writes in.
func (s *Service) ListScheduled(ctx context.Context, a auth.Actor, after string, limit int) ([]ScheduledView, string, error) {
	afterAt, afterID, err := parseScheduledCursor(after)
	if err != nil {
		return nil, "", err
	}
	rows, err := s.q.ListScheduled(ctx, store.ListScheduledParams{
		AuthorID: a.ID, AfterAt: afterAt, AfterID: afterID, OnlyThreadIds: a.Session.OnlyThreads(), MaxRows: int32(limit + 1),
	})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		last := rows[len(rows)-1]
		next = strconv.FormatInt(last.SendAt.UnixMicro(), 10) + "_" + last.ID
	}
	views := make([]ScheduledView, len(rows))
	for i, r := range rows {
		if views[i], err = scheduledView(r); err != nil {
			return nil, "", err
		}
	}
	return views, next, nil
}

func parseScheduledCursor(after string) (time.Time, string, error) {
	if after == "" {
		return time.Unix(0, 0).UTC(), "", nil
	}
	micros, id, ok := strings.Cut(after, "_")
	n, err := strconv.ParseInt(micros, 10, 64)
	if !ok || err != nil {
		return time.Time{}, "", errInvalidCursor
	}
	return time.UnixMicro(n).UTC(), id, nil
}

// EditScheduled changes the body and/or the time of the actor's own pending scheduled message, at the version they read.
func (s *Service) EditScheduled(ctx context.Context, a auth.Actor, idemKey, id string, ifMatch int, body *string, sendAt *time.Time) (ScheduledView, error) {
	var parts []any
	if body != nil {
		parts = append(parts, *body)
	}
	if sendAt != nil {
		parts = append(parts, sendAt.UTC().Format(time.RFC3339Nano))
	}
	cmd := a.Command("edit_scheduled_message", idemKey, eventstore.HashRequest(id, ifMatch, parts))
	_, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		row, err := s.lockOwn(ctx, tx, a, id)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		events, err := domain.EditScheduled(toScheduled(row), a.ID, ifMatch, body, sendAt, s.clock.Now())
		return decision(scheduledScope(a.ID), events, err, id)
	})
	if err != nil {
		return ScheduledView{}, err
	}
	return s.Scheduled(ctx, id)
}

// CancelScheduled cancels the actor's own scheduled message. What it said is removed from the read model and, by redaction, from
// the log (#114, #99).
func (s *Service) CancelScheduled(ctx context.Context, a auth.Actor, id string) (ScheduledView, error) {
	cmd := a.Command("cancel_scheduled_message", "", "")
	_, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		row, err := s.lockOwn(ctx, tx, a, id)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		events, err := domain.CancelScheduled(toScheduled(row), a.ID)
		d, err := decision(scheduledScope(a.ID), events, err, id)
		if err != nil {
			return d, err
		}
		for _, typ := range []string{domain.TypeMessageScheduled, domain.TypeMessageScheduleEdited} {
			d.Redactions = append(d.Redactions, eventstore.Redaction{
				Type: typ, Subject: "thread:" + row.ThreadID, Match: map[string]any{"message_id": row.MessageID}, Fields: domain.ContentFields[typ],
			})
		}
		return d, nil
	})
	if err != nil {
		return ScheduledView{}, err
	}
	return s.Scheduled(ctx, id)
}

// lockOwn locks the actor's own scheduled message for a change, before the append lock; anyone else's is not found.
func (s *Service) lockOwn(ctx context.Context, tx pgx.Tx, a auth.Actor, id string) (store.ScheduledMessage, error) {
	row, err := store.New(tx).LockScheduled(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.ScheduledMessage{}, domain.ErrScheduledNotFound
	}
	if err != nil {
		return store.ScheduledMessage{}, err
	}
	if !mayManage(a, row.AuthorID, row.ThreadID) {
		return store.ScheduledMessage{}, domain.ErrScheduledNotFound
	}
	return row, nil
}

// SendScheduledNow posts the actor's own pending scheduled message right away, through the same write path as when its time
// comes. A refused post leaves it pending, and the refusal is the answer.
func (s *Service) SendScheduledNow(ctx context.Context, a auth.Actor, idemKey, id string) (MessageView, error) {
	if _, err := s.ownScheduledView(ctx, a, id); err != nil {
		return MessageView{}, err
	}
	messageID, err := s.postScheduled(ctx, id, true, idemKey)
	if err != nil {
		return MessageView{}, err
	}
	return s.Message(ctx, messageID)
}

// scheduledActor is the author of a scheduled message as the write path sees them when the hub posts it: the person, or the
// agent, with the kind of credential they wrote it with. Never anyone else (ADR-0027).
func scheduledActor(authorID string) auth.Actor {
	if kernel.HasPrefix(authorID, "agt") {
		return auth.Actor{Kind: auth.KindAgent, ID: authorID, Credential: auth.CredentialAgent}
	}
	return auth.Actor{Kind: auth.KindUser, ID: authorID, UserID: authorID, Credential: auth.CredentialPerson}
}

// postScheduled posts a scheduled message when it is due, in one transaction that locks it first: of two hubs, or a timer and
// a send now, one posts it and the other finds it sent. It returns the id of the message it posted, "" when it posted none (not
// pending, not due, or too late: then it records the failure). A refusal of the post (access lost, the secret or loop guard):
// the timer records it as the failure (failScheduled); send now (force) returns it and changes nothing.
func (s *Service) postScheduled(ctx context.Context, id string, force bool, idemKey string) (string, error) {
	row, err := s.q.ScheduledByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrScheduledNotFound
	}
	if err != nil {
		return "", err
	}
	a := scheduledActor(row.AuthorID)
	var via eventstore.Via
	_ = json.Unmarshal(row.Via, &via)
	cmd := eventstore.Command{ActorID: a.ID, Via: via, Operation: "send_scheduled_message"}
	if force {
		cmd.Operation, cmd.IdempotencyKey, cmd.RequestHash = "send_scheduled_message_now", idemKey, eventstore.HashRequest(id)
	}
	m := newMessage{id: row.MessageID}
	if m.unit, err = s.unit(ctx, a); err != nil {
		return "", err
	}
	out, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		return s.decideScheduledSend(ctx, tx, a, m, id, force)
	})
	var ke *kernel.Error
	if err != nil && !force && errors.As(err, &ke) {
		return "", s.failScheduled(ctx, a, id, ke)
	}
	return out.Result, err
}

// decideScheduledSend is the decision of postScheduled, on the locked row.
func (s *Service) decideScheduledSend(ctx context.Context, tx pgx.Tx, a auth.Actor, m newMessage, id string, force bool) (eventstore.Decision[string], error) {
	row, err := store.New(tx).LockScheduled(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return eventstore.Decision[string]{}, domain.ErrScheduledNotFound
	}
	if err != nil {
		return eventstore.Decision[string]{}, err
	}
	sc, now := toScheduled(row), s.clock.Now()
	if force && sc.State != domain.ScheduledPending {
		return eventstore.Decision[string]{}, domain.ErrScheduledClosed
	}
	switch domain.DueAction(sc, now, force) {
	case domain.ActionNone:
		return eventstore.Decision[string]{}, nil
	case domain.ActionExpire:
		return decision(scheduledScope(sc.AuthorID), domain.Expire(sc), nil, "")
	}
	if err := s.checkActive(ctx, tx, sc.AuthorID); err != nil {
		return eventstore.Decision[string]{}, err
	}
	var attached []cards.Card
	if err := json.Unmarshal(row.Cards, &attached); err != nil {
		return eventstore.Decision[string]{}, err
	}
	d, err := s.decideWrite(ctx, tx, a, &m, row.Body, func(ctx context.Context, tx pgx.Tx, m newMessage) (eventstore.Decision[string], error) {
		guard := s.guardFor(ctx, tx, a, m, "")
		if row.ThreadID != row.MessageID {
			return s.decideReply(ctx, tx, a, m, row.ThreadID, row.Body, attached, "", guard)
		}
		sp, err := store.New(tx).SpaceByID(ctx, row.SpaceID)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		if sp.Kind == kindDirect {
			return s.decidePostDirect(ctx, tx, a.ID, m, row.SpaceID, row.Body, attached, row.Repo, guard)
		}
		return s.decidePost(ctx, tx, a.ID, m, row.SpaceID, row.Body, attached, row.Repo, guard)
	})
	if err != nil {
		return eventstore.Decision[string]{}, err
	}
	if d.Events, err = withScheduled(d.Events, sc, now); err != nil {
		return eventstore.Decision[string]{}, err
	}
	return d, nil
}

// withScheduled marks the message the events post as the posting of the scheduled message sc.
func withScheduled(events []eventstore.NewEvent, sc domain.Scheduled, now time.Time) ([]eventstore.NewEvent, error) {
	raw := make([]kernel.Event, len(events))
	for i, e := range events {
		raw[i] = e.Data
	}
	raw, err := domain.WithScheduled(raw, sc.MessageID, sc.ID, sc.SendAt, now)
	if err != nil {
		return nil, err
	}
	out := slices.Clone(events)
	for i := range out {
		out[i].Data = raw[i]
	}
	return out, nil
}

// checkActive refuses to post as someone who is deactivated.
func (s *Service) checkActive(ctx context.Context, tx pgx.Tx, actorID string) error {
	if s.deactivated == nil {
		return nil
	}
	off, err := s.deactivated.Deactivated(ctx, tx, []string{actorID})
	if err != nil {
		return err
	}
	if off[actorID] {
		return errScheduleAuthorInactive
	}
	return nil
}

// failScheduled records that the pending scheduled message id could not be posted because the write was refused with ke, so it
// isn't tried again: the author sees it as failed, with the reason. A message that was posted, cancelled or failed meanwhile stays so.
func (s *Service) failScheduled(ctx context.Context, a auth.Actor, id string, ke *kernel.Error) error {
	cmd := eventstore.Command{ActorID: eventstore.SystemActor, Operation: "fail_scheduled_message"}
	_, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		row, err := store.New(tx).LockScheduled(ctx, id)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		sc := toScheduled(row)
		if sc.State != domain.ScheduledPending {
			return eventstore.Decision[string]{}, nil
		}
		return decision(scheduledScope(a.ID), domain.FailedBy(sc, ke), nil, id)
	})
	return err
}

// scheduledBatch is how many scheduled messages one run of the timer posts at most; the next run takes the rest.
const scheduledBatch = 100

// SendDueScheduled posts the scheduled messages whose time has come, and tells the authors of those it can't (the post is
// refused, or it is more than 24 hours late), and returns how many it posted. Each is decided again on its locked row.
func (s *Service) SendDueScheduled(ctx context.Context, logger *slog.Logger) (int, error) {
	ids, err := s.q.DueScheduled(ctx, store.DueScheduledParams{Now: s.clock.Now(), MaxRows: scheduledBatch})
	if err != nil {
		return 0, err
	}
	n := 0
	for _, id := range ids {
		posted, err := s.postScheduled(ctx, id, false, "")
		switch {
		case err != nil && ctx.Err() != nil:
			return n, ctx.Err()
		case err != nil:
			// It stays pending and the next run tries again; the others still go out.
			logger.ErrorContext(ctx, "posting a scheduled message failed", "scheduled_id", id, "error", err)
		case posted != "":
			n++
		}
	}
	return n, nil
}

// RunScheduledTimer posts due scheduled messages now and every interval until ctx is cancelled.
func (s *Service) RunScheduledTimer(ctx context.Context, interval time.Duration, logger *slog.Logger) {
	sweeper.Every(ctx, interval, func(ctx context.Context) {
		if n, err := s.SendDueScheduled(ctx, logger); err != nil && ctx.Err() == nil {
			logger.ErrorContext(ctx, "posting scheduled messages failed", "error", err)
		} else if n > 0 {
			logger.InfoContext(ctx, "posted scheduled messages", "count", n)
		}
	})
}
