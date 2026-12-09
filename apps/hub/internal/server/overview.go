package server

import (
	"context"

	activityapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/app"
	asksapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/app"
	connectionsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/app"
	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	overviewapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// overviewSources gives the thread overview (#364) what it reads of the other modules. Messaging's read says whether
// the reader may read the thread (a thread they can't is not found); the rest is asked only after that.
func overviewSources(messaging *messagingapp.Service, activity *activityapp.Service, asks *asksapp.Service, connections *connectionsapp.Service) overviewapp.Sources {
	return overviewapp.Sources{
		// The live state of the pull requests and issues the thread references (ADR-0037): everyone who reads the thread reads them.
		Linked: func(ctx context.Context, threadID string, keys []string) ([]overviewapp.LiveItem, error) {
			items, err := connections.Linked(ctx, threadID, keys)
			if err != nil {
				return nil, err
			}
			out := make([]overviewapp.LiveItem, len(items))
			for i, it := range items {
				out[i] = overviewapp.LiveItem{
					Key: it.Key(), Repo: it.Repository, Number: int(it.Number), Kind: it.Kind, Title: it.Title, State: it.State, Author: it.Author,
					URL: it.URL, Reviewers: it.Reviewers, Withheld: it.Withheld, Fetched: it.Fetched, ViaBranch: it.ViaBranch,
				}
			}
			return out, nil
		},
		LiveEvents: connections.Liveness,
		// Whoever can read the thread may update its Overview (as for replying): a thread they can't is not found.
		Place: func(ctx context.Context, a auth.Actor, ref string) (string, string, error) {
			if _, err := messaging.ReadThread(ctx, a, ref, messagingapp.ThreadRead{Tail: 1}); err != nil {
				return "", "", err
			}
			return messaging.ThreadScope(ctx, ref)
		},
		Thread: func(ctx context.Context, a auth.Actor, ref string, replies int) (overviewapp.Thread, error) {
			p, err := messaging.ReadThread(ctx, a, ref, messagingapp.ThreadRead{Tail: replies})
			if err != nil {
				return overviewapp.Thread{}, err
			}
			th := p.Thread.Thread
			out := overviewapp.Thread{ID: th.ID, State: th.State, Repo: th.Repo, ClosedAt: th.ClosedAt, Participants: p.Thread.Participants}
			for _, m := range p.Messages {
				out.Messages = append(out.Messages, overviewapp.Message{
					ID: m.Message.ID, Author: m.Author, Mentions: m.Mentions, Body: m.Message.Body, Cards: m.Cards,
					CreatedAt: m.Message.CreatedAt, EditedAt: m.Message.EditedAt, Deleted: m.Message.DeletedAt != nil,
				})
			}
			return out, nil
		},
		Agents: func(ctx context.Context, a auth.Actor, threadID string) ([]overviewapp.Agent, error) {
			_, list, err := activity.OfThread(ctx, a, threadID)
			if err != nil {
				return nil, err
			}
			out := make([]overviewapp.Agent, len(list))
			for i, it := range list {
				out[i] = overviewapp.Agent{Agent: it.Agent, State: it.State, RunnerOffline: it.RunnerOffline, AskID: it.AskID, Since: it.Since, QueuedIDs: it.QueuedIDs}
			}
			return out, nil
		},
		Asks: func(ctx context.Context, threadID string) ([]overviewapp.Ask, error) {
			views, err := asks.AsksOfThread(ctx, threadID)
			if err != nil {
				return nil, err
			}
			out := make([]overviewapp.Ask, len(views))
			for i, v := range views {
				out[i] = overviewapp.Ask{
					ID: v.Ask.ID, MessageID: v.Ask.MessageID, Question: v.Ask.Question, State: v.Ask.State, AskedBy: v.AskedBy, AskedFor: v.AskedFor,
					AnsweredBy: v.AnsweredBy, CreatedAt: v.Ask.CreatedAt, AnsweredAt: v.Ask.AnsweredAt,
				}
			}
			return out, nil
		},
		Handoffs: func(ctx context.Context, threadID string) ([]overviewapp.Handoff, error) {
			views, err := asks.HandoffsOfThread(ctx, threadID)
			if err != nil {
				return nil, err
			}
			out := make([]overviewapp.Handoff, len(views))
			for i, v := range views {
				h := v.Handoff
				out[i] = overviewapp.Handoff{
					ID: h.ID, MessageID: h.CardMessageID, What: h.What, State: v.State, Requester: v.Requester, Agent: v.Agent, Owner: v.Owner,
					CreatedAt: h.CreatedAt, UpdatedAt: h.UpdatedAt,
				}
			}
			return out, nil
		},
	}
}
