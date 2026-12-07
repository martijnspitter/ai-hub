package server

import (
	"context"

	activityapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/app"
	asksapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/app"
	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	overviewapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/app"
	tasksapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/tasks/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// overviewSources gives the thread overview (#364) what it reads of the other modules. Messaging's read says whether
// the reader may read the thread (a thread they can't is not found); the rest is asked only after that.
func overviewSources(messaging *messagingapp.Service, activity *activityapp.Service, asks *asksapp.Service, tasks *tasksapp.Service) overviewapp.Sources {
	return overviewapp.Sources{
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
		Tasks: func(ctx context.Context, threadID string) ([]overviewapp.Task, error) {
			views, _, err := tasks.List(ctx, tasksapp.Filter{ThreadID: threadID}, "", 100)
			if err != nil {
				return nil, err
			}
			out := make([]overviewapp.Task, len(views))
			for i, v := range views {
				out[i] = overviewapp.Task{
					ID: v.Task.ID, Title: v.Task.Title, State: v.Task.State, Creator: v.Creator, Claimer: v.Claimer,
					CreatedAt: v.Task.CreatedAt, UpdatedAt: v.Task.UpdatedAt,
				}
			}
			return out, nil
		},
	}
}
