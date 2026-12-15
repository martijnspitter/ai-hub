package app

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"

	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// resultCardKey is the card a command's answer is (ADR-0038 amendment 2).
const resultCardKey = "command_result@1"

// Threads is what a command asks messaging, through the command's transaction (messagingapp.TxThreads): the agent's reply with the
// hub's card, the card replaced in place with the body, and the card read and updated when the run ends (#752); the root of the
// thread a run from a channel starts (#769).
type Threads interface {
	ReplyAs(ctx context.Context, tx pgx.Tx, actorID string, unit []string, ref, messageID, body string, mentions []string, hubCards []cards.Card,
		answers *messagingapp.AnswerRef) (messagingapp.Placed, error)
	ReplaceHubContent(ctx context.Context, tx pgx.Tx, messageID, editorID string, ifMatch int, body string, card cards.Card) ([]eventstore.NewEvent, error)
	HubCard(ctx context.Context, tx pgx.Tx, messageID, key string) (cards.Card, bool, error)
	UpdateHubCard(ctx context.Context, tx pgx.Tx, messageID string, card cards.Card) ([]eventstore.NewEvent, error)
	// PostRootAs starts a thread by the actor in a channel, with post_message's rules (#769), in repo (checked) or the channel's.
	PostRootAs(ctx context.Context, tx pgx.Tx, actorID string, unit []string, ref, messageID, body, repo string, mentions []string) (messagingapp.Placed, error)
}

// PostedResult is a result as posted: the message that carries it, and whether it replaced the one before.
type PostedResult struct {
	MessageID string `json:"message_id"`
	Replaced  bool   `json:"replaced"`
}

// PostResult posts the answer of an invocation (raw: PostCommandResultRequest as sent) as its agent's message in its thread, with
// the command_result@1 card, or replaces it in place (ifMatch: the message's version) while the invocation runs. Only the
// invocation's own agent may: anyone else's caller gets not found, as for an id that doesn't exist; a session token must be of a
// session in the invocation's thread (the run's). The answer is checked as sent (cards) and against the output the invocation
// recorded (domain.PostResult); the secret guard sees every string of the card in the message's event.
func (s *Service) PostResult(ctx context.Context, a auth.Actor, idemKey, invocationID string, ifMatch *int, raw []byte) (PostedResult, error) {
	if a.Kind != auth.KindAgent || s.threads == nil {
		return PostedResult{}, domain.ErrInvocationNotFound
	}
	answer, err := cards.ParseCommandResultAnswer(raw)
	if err != nil {
		return PostedResult{}, err
	}
	// Read before the transaction (they take connections of their own): the invocation's frame, and the agent's unit for a
	// direct conversation. The invocation is locked and checked again inside.
	row, err := s.q.InvocationByID(ctx, invocationID)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && row.AgentID != a.ID {
		return PostedResult{}, domain.ErrInvocationNotFound
	}
	if err != nil {
		return PostedResult{}, err
	}
	frame, err := s.frameOf(ctx, row)
	if err != nil {
		return PostedResult{}, err
	}
	unit, err := s.directory.Unit(ctx, a.ID)
	if err != nil {
		return PostedResult{}, err
	}
	version := 0
	if ifMatch != nil {
		version = *ifMatch
	}
	newID := kernel.NewID("msg")
	out, err := eventstore.Execute(ctx, s.events, a.Command("post_command_result", idemKey, eventstore.HashRequest(invocationID, ifMatch, json.RawMessage(raw))),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[PostedResult], error) {
			locked, err := store.New(tx).LockInvocation(ctx, store.LockInvocationParams{ID: invocationID, AgentID: a.ID})
			if errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[PostedResult]{}, domain.ErrInvocationNotFound
			}
			if err != nil {
				return eventstore.Decision[PostedResult]{}, err
			}
			if a.Session != nil && locked.ThreadID != nil && a.Session.ThreadID != *locked.ThreadID {
				return eventstore.Decision[PostedResult]{}, domain.ErrSessionOfAnotherThread
			}
			inv, err := domainInvocation(locked)
			if err != nil {
				return eventstore.Decision[PostedResult]{}, err
			}
			res, err := domain.PostResult(inv, domain.ResultPost{Answer: answer, Frame: frame, Replace: ifMatch != nil, MessageID: newID})
			if err != nil {
				return eventstore.Decision[PostedResult]{}, err
			}
			var message []eventstore.NewEvent
			if res.Replaced {
				message, err = s.threads.ReplaceHubContent(ctx, tx, res.MessageID, a.ID, version, answer.Headline, res.Card)
			} else {
				var placed messagingapp.Placed
				placed, err = s.threads.ReplyAs(ctx, tx, a.ID, unit, inv.ThreadID, res.MessageID, answer.Headline, nil, []cards.Card{res.Card}, nil)
				message = placed.Events
			}
			if err != nil {
				return eventstore.Decision[PostedResult]{}, err
			}
			message = append(message, eventstore.NewEvent{Subject: "thread:" + inv.ThreadID, Scope: locked.Scope, Data: res.Event})
			return eventstore.Decision[PostedResult]{Events: message, Result: PostedResult{MessageID: res.MessageID, Replaced: res.Replaced}}, nil
		})
	return out.Result, err
}

// frameOf is the hub's part of a result card, from its record of the invocation: the command and its version, who asked and
// which agent answers, the arguments and the pull requests or issues they name. The state and the layout are domain.PostResult's.
func (s *Service) frameOf(ctx context.Context, row store.CommandInvocation) (cards.CommandResultV1Frame, error) {
	inv, err := s.invocation(ctx, row.ID)
	if err != nil {
		return cards.CommandResultV1Frame{}, err
	}
	title, err := s.commandTitle(ctx, row)
	if err != nil {
		return cards.CommandResultV1Frame{}, err
	}
	frame := cards.CommandResultV1Frame{
		InvocationID: row.ID, ExtensionID: row.ExtensionID, ExtensionVersion: row.ExtensionVersion, CommandID: row.CommandID, CommandTitle: title,
		Invoker: cardActor(inv.Invoker), Agent: cardActor(inv.Agent), AnsweredAt: time.Now().UTC().Truncate(time.Second),
	}
	if len(inv.Args) > 0 {
		frame.Args = inv.Args
	}
	ids := make([]string, 0, len(inv.References))
	for id := range inv.References {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		r := inv.References[id]
		frame.References = append(frame.References, cards.CommandResultV1Reference{Kind: r.Kind, Label: r.Label, URL: r.URL, State: r.State, Title: clip(r.Title, 500)})
	}
	return frame, nil
}

// commandTitle is the title of the command an invocation ran, as the hub holds it now; its id when the hub holds it no more (an
// extension unlinked or withdrawn since).
func (s *Service) commandTitle(ctx context.Context, row store.CommandInvocation) (string, error) {
	res, err := s.resolve(ctx, s.q, row.UserID, row.ExtensionID, row.CommandID)
	if err != nil {
		return "", err
	}
	if res.cmd == nil || res.cmd.Title == "" {
		return row.CommandID, nil
	}
	return res.cmd.Title, nil
}

func cardActor(p auth.Profile) cards.ApprovalV1Actor {
	return cards.ApprovalV1Actor{ID: p.ID, Handle: p.Handle, DisplayName: p.DisplayName}
}

// clip cuts s to at most n characters, with an ellipsis.
func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}
