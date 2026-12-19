package store

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// Projector keeps spaces, members (a direct conversation's participants), threads and messages in step with the log (in the command's transaction).
type Projector struct{ router *eventstore.Router[*Queries] }

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "messaging" }

// NewProjector registers one handler per event type it projects.
func NewProjector() Projector {
	r := eventstore.NewRouter(func(tx pgx.Tx) *Queries { return New(tx) })
	eventstore.On(r, domain.TypeChannelCreated, onChannelCreated)
	eventstore.On(r, domain.TypeChannelRepoSet, onChannelRepoSet)
	eventstore.On(r, domain.TypeDirectConversationCreated, onDirectConversationCreated)
	eventstore.On(r, domain.TypeSwarmChannelOpened, onSwarmChannelOpened)
	eventstore.On(r, domain.TypeSwarmChannelArchived, onSwarmChannelArchived)
	eventstore.On(r, domain.TypeParticipantAdded, onParticipantAdded)
	eventstore.On(r, domain.TypeMemberJoined, onMemberJoined)
	eventstore.On(r, domain.TypeMemberLeft, onMemberLeft)
	eventstore.On(r, domain.TypeMessagePosted, onMessagePosted)
	eventstore.On(r, domain.TypeThreadClosed, onThreadClosed)
	eventstore.On(r, domain.TypeThreadReopened, onThreadReopened)
	eventstore.On(r, domain.TypeThreadArchived, onThreadArchived)
	eventstore.On(r, domain.TypeThreadUnarchived, onThreadUnarchived)
	eventstore.On(r, domain.TypeMessageEdited, onMessageEdited)
	eventstore.On(r, domain.TypeMessageCardUpdated, onMessageCardUpdated)
	eventstore.On(r, domain.TypeMessageDeleted, onMessageDeleted)
	eventstore.On(r, domain.TypeReactionAdded, onReactionAdded)
	eventstore.On(r, domain.TypeReactionRemoved, onReactionRemoved)
	eventstore.On(r, domain.TypeMessageScheduled, onMessageScheduled)
	eventstore.On(r, domain.TypeMessageScheduleEdited, onMessageScheduleEdited)
	eventstore.On(r, domain.TypeMessageScheduleCancelled, onMessageScheduleCancelled)
	eventstore.On(r, domain.TypeMessageScheduleFailed, onMessageScheduleFailed)
	eventstore.On(r, domain.TypeSpaceStarSet, onSpaceStarSet)
	return Projector{router: r}
}

// Project implements eventstore.Projector.
func (p Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	return p.router.Project(ctx, tx, e)
}

func onChannelCreated(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ChannelCreated) error {
	return q.InsertSpace(ctx, InsertSpaceParams{ID: ev.SpaceID, Kind: "channel", Name: &ev.Name, Topic: ev.Topic, CreatedBy: ev.CreatedBy, CreatedAt: e.OccurredAt, LastSeq: e.Seq, Repo: ev.Repo})
}

func onChannelRepoSet(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ChannelRepoSet) error {
	return q.SetSpaceRepo(ctx, SetSpaceRepoParams{ID: ev.SpaceID, Repo: ev.Repo})
}

func onDirectConversationCreated(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.DirectConversationCreated) error {
	if err := q.InsertSpace(ctx, InsertSpaceParams{ID: ev.SpaceID, Kind: "direct", CreatedBy: ev.CreatedBy, CreatedAt: e.OccurredAt, LastSeq: e.Seq}); err != nil {
		return err
	}
	for _, id := range ev.Participants {
		if err := q.InsertMember(ctx, InsertMemberParams{SpaceID: ev.SpaceID, ActorID: id, JoinedAt: e.OccurredAt}); err != nil {
			return err
		}
	}
	return nil
}

func onSwarmChannelOpened(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.SwarmChannelOpened) error {
	return q.InsertSpace(ctx, InsertSpaceParams{ID: ev.SpaceID, Kind: "swarm", Topic: ev.Title, CreatedBy: ev.AgentID, CreatedAt: e.OccurredAt, LastSeq: e.Seq})
}

func onSwarmChannelArchived(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.SwarmChannelArchived) error {
	return q.ArchiveSpace(ctx, ArchiveSpaceParams{ID: ev.SpaceID, ArchivedAt: &e.OccurredAt})
}

func onParticipantAdded(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ParticipantAdded) error {
	return q.InsertMember(ctx, InsertMemberParams{SpaceID: ev.SpaceID, ActorID: ev.ActorID, JoinedAt: e.OccurredAt})
}

func onMemberJoined(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.MemberJoined) error {
	return q.InsertMember(ctx, InsertMemberParams{SpaceID: ev.SpaceID, ActorID: ev.ActorID, JoinedAt: e.OccurredAt})
}

func onMemberLeft(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.MemberLeft) error {
	return q.DeleteMember(ctx, DeleteMemberParams{SpaceID: ev.SpaceID, ActorID: ev.ActorID})
}

// anchorJSON is the anchor and the quote of a posted message as the read model keeps them: nil for a message with none.
func anchorJSON(ev domain.MessagePosted) (anchor, quote []byte, err error) {
	if ev.Anchor == nil {
		return nil, nil, nil
	}
	if anchor, err = json.Marshal(ev.Anchor); err != nil || ev.Quote == nil {
		return anchor, nil, err
	}
	quote, err = json.Marshal(ev.Quote)
	return anchor, quote, err
}

func onMessagePosted(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.MessagePosted) error {
	via, err := json.Marshal(e.Via)
	if err != nil {
		return err
	}
	mentions := ev.Mentions
	if mentions == nil {
		mentions = []string{}
	}
	cards := []byte("[]")
	if len(ev.Cards) > 0 {
		if cards, err = json.Marshal(ev.Cards); err != nil {
			return err
		}
	}
	var answers []byte
	if ev.Answers != nil {
		ref := *ev.Answers
		ref.Question = ev.AnswersQuestion
		if answers, err = json.Marshal(ref); err != nil {
			return err
		}
	}
	anchor, quote, err := anchorJSON(ev)
	if err != nil {
		return err
	}
	if err := q.InsertMessage(ctx, InsertMessageParams{
		ID: ev.MessageID, ThreadID: ev.ThreadID, SpaceID: ev.SpaceID, AuthorID: ev.AuthorID,
		Body: ev.Body, Mentions: mentions, Cards: cards, Via: via, CreatedAt: e.OccurredAt, Seq: e.Seq, Hop: int32(ev.Hop), Answers: answers,
		ScheduledID: optional(ev.ScheduledID), ScheduledFor: ev.ScheduledFor, Anchor: anchor, Quote: quote,
	}); err != nil {
		return err
	}
	if ev.ScheduledID != "" {
		if err := q.MarkScheduledSent(ctx, MarkScheduledSentParams{ID: ev.ScheduledID, UpdatedAt: e.OccurredAt}); err != nil {
			return err
		}
	}
	if ev.ThreadID == ev.MessageID {
		err = q.InsertThread(ctx, InsertThreadParams{ID: ev.ThreadID, SpaceID: ev.SpaceID, LastActivityAt: e.OccurredAt, LastSeq: e.Seq, Repo: ev.Repo})
	} else {
		err = q.BumpThread(ctx, BumpThreadParams{ID: ev.ThreadID, LastActivityAt: e.OccurredAt, LastSeq: e.Seq})
	}
	if err != nil {
		return err
	}
	return q.TouchSpace(ctx, TouchSpaceParams{ID: ev.SpaceID, LastActivityAt: &e.OccurredAt, LastSeq: e.Seq})
}

func onThreadClosed(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ThreadClosed) error {
	return q.CloseThread(ctx, CloseThreadParams{ID: ev.ThreadID, Reason: ev.Reason, ClosedAt: e.OccurredAt})
}

func onThreadReopened(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ThreadReopened) error {
	return q.ReopenThread(ctx, ReopenThreadParams{ID: ev.ThreadID, ReopenedAt: e.OccurredAt})
}

func onThreadArchived(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ThreadArchived) error {
	return q.ArchiveThread(ctx, ArchiveThreadParams{ID: ev.ThreadID, ArchivedAt: e.OccurredAt})
}

func onThreadUnarchived(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ThreadUnarchived) error {
	return q.UnarchiveThread(ctx, ev.ThreadID)
}

func onMessageEdited(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.MessageEdited) error {
	mentions := ev.Mentions
	if mentions == nil {
		mentions = []string{}
	}
	cards := []byte("[]")
	if len(ev.Cards) > 0 {
		var err error
		if cards, err = json.Marshal(ev.Cards); err != nil {
			return err
		}
	}
	// An edit changes the message in place: the thread keeps its place and activity.
	return q.EditMessage(ctx, EditMessageParams{
		ID: ev.MessageID, Body: ev.Body, Mentions: mentions, Cards: cards, Version: int32(ev.Version), EditedAt: e.OccurredAt,
	})
}

func onMessageCardUpdated(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.MessageCardUpdated) error {
	cards := []byte("[]")
	if len(ev.Cards) > 0 {
		var err error
		if cards, err = json.Marshal(ev.Cards); err != nil {
			return err
		}
	}
	// Not the author's edit: the message keeps its edited time, and the thread its place.
	return q.UpdateMessageCards(ctx, UpdateMessageCardsParams{ID: ev.MessageID, Cards: cards, Version: int32(ev.Version)})
}

func onMessageScheduled(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.MessageScheduled) error {
	via, err := json.Marshal(e.Via)
	if err != nil {
		return err
	}
	cards := []byte("[]")
	if len(ev.Cards) > 0 {
		if cards, err = json.Marshal(ev.Cards); err != nil {
			return err
		}
	}
	return q.InsertScheduled(ctx, InsertScheduledParams{
		ID: ev.ScheduledID, MessageID: ev.MessageID, AuthorID: ev.AuthorID, ThreadID: ev.ThreadID, SpaceID: ev.SpaceID,
		Body: ev.Body, Cards: cards, Repo: ev.Repo, Via: via, SendAt: ev.SendAt, CreatedAt: e.OccurredAt, Seq: e.Seq,
	})
}

func onMessageScheduleEdited(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.MessageScheduleEdited) error {
	return q.EditScheduled(ctx, EditScheduledParams{ID: ev.ScheduledID, Body: ev.Body, SendAt: ev.SendAt, Version: int32(ev.Version), UpdatedAt: e.OccurredAt})
}

func onMessageScheduleCancelled(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.MessageScheduleCancelled) error {
	return q.CancelScheduled(ctx, CancelScheduledParams{ID: ev.ScheduledID, UpdatedAt: e.OccurredAt})
}

func onMessageScheduleFailed(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.MessageScheduleFailed) error {
	return q.FailScheduled(ctx, FailScheduledParams{ID: ev.ScheduledID, Code: ev.Code, Message: ev.Message, UpdatedAt: e.OccurredAt})
}

// optional is a pointer to s, or nil when it is empty.
func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func onMessageDeleted(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.MessageDeleted) error {
	// A message that was scheduled loses the copy of what it said.
	if err := q.BlankSentScheduled(ctx, ev.MessageID); err != nil {
		return err
	}
	if err := q.DropReactions(ctx, ev.MessageID); err != nil {
		return err
	}
	// The answers to a deleted question stay, without the copy of what it asked (#341).
	if err := q.ClearAnswersQuestion(ctx, ev.MessageID); err != nil {
		return err
	}
	return q.DeleteMessage(ctx, DeleteMessageParams{ID: ev.MessageID, DeletedAt: e.OccurredAt, DeletedBy: e.ActorID})
}

func onReactionAdded(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ReactionAdded) error {
	return q.AddReaction(ctx, AddReactionParams{MessageID: ev.MessageID, Emoji: ev.Emoji, ActorID: e.ActorID, Seq: e.Seq, CreatedAt: e.OccurredAt})
}

func onReactionRemoved(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.ReactionRemoved) error {
	return q.RemoveReaction(ctx, RemoveReactionParams{MessageID: ev.MessageID, Emoji: ev.Emoji, ActorID: e.ActorID})
}

func onSpaceStarSet(ctx context.Context, q *Queries, e eventstore.Recorded, ev domain.SpaceStarSet) error {
	if !ev.Starred {
		return q.UnstarSpace(ctx, UnstarSpaceParams{ActorID: e.ActorID, SpaceID: ev.SpaceID})
	}
	return q.StarSpace(ctx, StarSpaceParams{ActorID: e.ActorID, SpaceID: ev.SpaceID, UpdatedAt: e.OccurredAt})
}

// Reset implements eventstore.Projector.
func (Projector) Reset(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `
		DELETE FROM scheduled_messages;
		DELETE FROM space_stars;
		DELETE FROM message_reactions;
		DELETE FROM space_members;
		DELETE FROM messages;
		DELETE FROM threads;
		DELETE FROM spaces`)
	return err
}

// Projectors is everything this module projects.
func Projectors() []eventstore.Projector { return []eventstore.Projector{NewProjector()} }
