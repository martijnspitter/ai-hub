package app

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// reactLinear tells the threads linked to a Linear issue what a delivery or a fetch changed (ADR-0037 decisions 2 and 3): a change
// of the issue is announced with a thread.linked_item_changed and, when its status moved, an event line ("ENG-1234 → In
// progress"); a comment is an entry of its own, in full, which an edit updates in place. All of it is the hub's, marked with its
// source, and mentions nobody: nothing wakes. A removed comment is taken out by the command that recorded the delivery.
func (p Policy) reactLinear(ctx context.Context, tx pgx.Tx, q *store.Queries, e eventstore.Recorded, recv domain.EventReceived) ([]eventstore.NewEvent, error) {
	if recv.Event == domain.LinearComment {
		return p.reactLinearComment(ctx, tx, q, recv)
	}
	row, err := q.LinearItemChangedBy(ctx, e.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	threadIDs, err := q.ThreadsOfLinearKey(ctx, store.ThreadsOfLinearKeyParams{Team: row.TeamKey, Number: row.Number})
	if err != nil {
		return nil, err
	}
	slices.Sort(threadIDs)
	item := linearItemOf(store.LinearItem{
		TeamKey: row.TeamKey, Number: row.Number, Title: row.Title, State: row.State, Status: row.Status, StateType: row.StateType,
		Assignee: row.Assignee, Priority: row.Priority, Url: row.Url, Withheld: row.Withheld,
	})
	var out []eventstore.NewEvent
	for _, threadID := range threadIDs {
		scope, ok, err := p.threads.ScopeOfThread(ctx, tx, threadID)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		changed, line := domain.AnnounceLinear(threadID, row.PreviousStatus, item)
		out = append(out, eventstore.NewEvent{Subject: "thread:" + threadID, Scope: scope, Data: changed})
		if line == "" {
			continue
		}
		card, err := (cards.ExternalEventV1{
			Source: domain.KindLinear, Kind: domain.ItemIssue, Repo: item.Team, Number: int(item.Number), Change: changed.Change, State: item.State,
			Status: item.Status, Title: item.Title, URL: item.URL, TitleWithheld: slices.Contains(item.Withheld, "title"),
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

func (p Policy) reactLinearComment(ctx context.Context, tx pgx.Tx, q *store.Queries, recv domain.EventReceived) ([]eventstore.NewEvent, error) {
	if recv.Action == domain.LinearRemove || recv.CommentID == "" || recv.Repository == "" {
		return nil, nil
	}
	threadIDs, err := q.ThreadsOfLinearKey(ctx, store.ThreadsOfLinearKeyParams{Team: recv.Repository, Number: recv.Number})
	if err != nil {
		return nil, err
	}
	slices.Sort(threadIDs)
	have, err := q.LinearCommentMessages(ctx, recv.CommentID)
	if err != nil {
		return nil, err
	}
	card, err := (cards.ExternalEventV1{
		Source: domain.KindLinear, Kind: domain.ItemIssue, Repo: recv.Repository, Number: int(recv.Number), Change: "commented", State: domain.ItemOpen,
		Title: recv.Title, URL: recv.URL, CommentID: recv.CommentID, Author: recv.CommentAuthor, Body: recv.CommentBody,
		BodyWithheld: slices.Contains(recv.Withheld, "comment_body"), Edited: recv.Action == domain.LinearUpdate,
	}).Card()
	if err != nil {
		return nil, err
	}
	var out []eventstore.NewEvent
	for _, threadID := range threadIDs {
		if _, ok, err := p.threads.ScopeOfThread(ctx, tx, threadID); err != nil || !ok {
			if err != nil {
				return nil, err
			}
			continue
		}
		idx := slices.IndexFunc(have, func(r store.LinearCommentMessagesRow) bool { return r.ThreadID == threadID })
		switch {
		case idx >= 0 && recv.Action == domain.LinearUpdate:
			events, err := p.threads.UpdateHubCard(ctx, tx, have[idx].MessageID, card)
			if err != nil {
				return nil, err
			}
			out = append(out, events...)
		case idx >= 0:
			// The same comment again (a replay by another delivery id): the entry is there.
		default:
			placed, err := p.threads.PostNoticeWithCards(ctx, tx, threadID, kernel.NewID("msg"), domain.LinearCommentLine(domain.LinearItem{Team: recv.Repository, Number: recv.Number}.Identifier(), recv.CommentAuthor), nil, []cards.Card{card})
			if err != nil {
				return nil, err
			}
			out = append(out, placed.Events...)
		}
	}
	return out, nil
}
