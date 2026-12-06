package store

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// Projector keeps spaces, members (a direct conversation's participants), threads and messages in step with the log (in the command's transaction).
type Projector struct{}

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "messaging" }

// Project implements eventstore.Projector.
func (Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	q := New(tx)
	switch e.Type {
	case domain.TypeChannelCreated:
		var ev domain.ChannelCreated
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.InsertSpace(ctx, InsertSpaceParams{ID: ev.SpaceID, Kind: "channel", Name: &ev.Name, Topic: ev.Topic, CreatedBy: ev.CreatedBy, CreatedAt: e.OccurredAt, LastSeq: e.Seq, Repo: ev.Repo})
	case domain.TypeChannelRepoSet:
		var ev domain.ChannelRepoSet
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetSpaceRepo(ctx, SetSpaceRepoParams{ID: ev.SpaceID, Repo: ev.Repo})
	case domain.TypeDirectConversationCreated:
		var ev domain.DirectConversationCreated
		if err := e.Decode(&ev); err != nil {
			return err
		}
		if err := q.InsertSpace(ctx, InsertSpaceParams{ID: ev.SpaceID, Kind: "direct", CreatedBy: ev.CreatedBy, CreatedAt: e.OccurredAt, LastSeq: e.Seq}); err != nil {
			return err
		}
		for _, id := range ev.Participants {
			if err := q.InsertMember(ctx, InsertMemberParams{SpaceID: ev.SpaceID, ActorID: id, JoinedAt: e.OccurredAt}); err != nil {
				return err
			}
		}
		return nil
	case domain.TypeSwarmChannelOpened:
		var ev domain.SwarmChannelOpened
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.InsertSpace(ctx, InsertSpaceParams{ID: ev.SpaceID, Kind: "swarm", Topic: ev.Title, CreatedBy: ev.AgentID, CreatedAt: e.OccurredAt, LastSeq: e.Seq})
	case domain.TypeSwarmChannelArchived:
		var ev domain.SwarmChannelArchived
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.ArchiveSpace(ctx, ArchiveSpaceParams{ID: ev.SpaceID, ArchivedAt: &e.OccurredAt})
	case domain.TypeParticipantAdded:
		var ev domain.ParticipantAdded
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.InsertMember(ctx, InsertMemberParams{SpaceID: ev.SpaceID, ActorID: ev.ActorID, JoinedAt: e.OccurredAt})
	case domain.TypeMemberJoined:
		var ev domain.MemberJoined
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.InsertMember(ctx, InsertMemberParams{SpaceID: ev.SpaceID, ActorID: ev.ActorID, JoinedAt: e.OccurredAt})
	case domain.TypeMemberLeft:
		var ev domain.MemberLeft
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.DeleteMember(ctx, DeleteMemberParams{SpaceID: ev.SpaceID, ActorID: ev.ActorID})
	case domain.TypeMessagePosted:
		var ev domain.MessagePosted
		if err := e.Decode(&ev); err != nil {
			return err
		}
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
		if err := q.InsertMessage(ctx, InsertMessageParams{
			ID: ev.MessageID, ThreadID: ev.ThreadID, SpaceID: ev.SpaceID, AuthorID: ev.AuthorID,
			Body: ev.Body, Mentions: mentions, Cards: cards, Via: via, CreatedAt: e.OccurredAt, Seq: e.Seq, Hop: int32(ev.Hop), Answers: answers,
		}); err != nil {
			return err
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
	case domain.TypeThreadClosed:
		var ev domain.ThreadClosed
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.CloseThread(ctx, CloseThreadParams{ID: ev.ThreadID, Reason: ev.Reason, ClosedAt: e.OccurredAt})
	case domain.TypeThreadReopened:
		var ev domain.ThreadReopened
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.ReopenThread(ctx, ReopenThreadParams{ID: ev.ThreadID, ReopenedAt: e.OccurredAt})
	case domain.TypeThreadArchived:
		var ev domain.ThreadArchived
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.ArchiveThread(ctx, ArchiveThreadParams{ID: ev.ThreadID, ArchivedAt: e.OccurredAt})
	case domain.TypeThreadUnarchived:
		var ev domain.ThreadUnarchived
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.UnarchiveThread(ctx, ev.ThreadID)
	case domain.TypeMessageEdited:
		var ev domain.MessageEdited
		if err := e.Decode(&ev); err != nil {
			return err
		}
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
	case domain.TypeMessageCardUpdated:
		var ev domain.MessageCardUpdated
		if err := e.Decode(&ev); err != nil {
			return err
		}
		cards := []byte("[]")
		if len(ev.Cards) > 0 {
			var err error
			if cards, err = json.Marshal(ev.Cards); err != nil {
				return err
			}
		}
		// Not the author's edit: the message keeps its edited time, and the thread its place.
		return q.UpdateMessageCards(ctx, UpdateMessageCardsParams{ID: ev.MessageID, Cards: cards, Version: int32(ev.Version)})
	case domain.TypeMessageDeleted:
		var ev domain.MessageDeleted
		if err := e.Decode(&ev); err != nil {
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
	case domain.TypeReactionAdded:
		var ev domain.ReactionAdded
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.AddReaction(ctx, AddReactionParams{MessageID: ev.MessageID, Emoji: ev.Emoji, ActorID: e.ActorID, Seq: e.Seq, CreatedAt: e.OccurredAt})
	case domain.TypeReactionRemoved:
		var ev domain.ReactionRemoved
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.RemoveReaction(ctx, RemoveReactionParams{MessageID: ev.MessageID, Emoji: ev.Emoji, ActorID: e.ActorID})
	}
	return nil
}

// Reset implements eventstore.Projector.
func (Projector) Reset(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `
		DELETE FROM message_reactions;
		DELETE FROM space_members;
		DELETE FROM messages;
		DELETE FROM threads;
		DELETE FROM spaces`)
	return err
}

// Projectors is everything this module projects.
func Projectors() []eventstore.Projector { return []eventstore.Projector{Projector{}} }
