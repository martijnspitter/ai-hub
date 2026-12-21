package server

import (
	"context"

	activityapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/app"
	artifactsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/app"
	asksapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/app"
	connectionsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/app"
	extensionsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/app"
	extensionsdomain "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/domain"
	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	overviewapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/app"
	swarmsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/references"
)

// overviewSources gives the thread overview (#364) what it reads of the other modules. Messaging's read says whether
// the reader may read the thread (a thread they can't is not found); the rest is asked only after that.
func overviewSources(messaging *messagingapp.Service, activity *activityapp.Service, asks *asksapp.Service, connections *connectionsapp.Service, swarms *swarmsapp.Service, artifacts func() *artifactsapp.Service) overviewapp.Sources {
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
					CI: overviewapp.CI{State: it.CI.State, Done: it.CI.Done, Total: it.CI.Total, Failed: it.CI.Failed}, Provider: it.Provider, Status: it.Status, StateType: it.StateType, Assignee: it.Assignee, Priority: it.Priority, LinkedBy: linkedBy(it),
				}
			}
			return out, nil
		},
		// The diffs of commits the thread holds (#850): the title and the diff of a commit a message names. Artifacts is built after the
		// overview, so it is asked late.
		Commits: func(ctx context.Context, threadID string) ([]overviewapp.CommitInfo, error) {
			diffs, err := artifacts().CommitDiffsOfThread(ctx, threadID)
			if err != nil {
				return nil, err
			}
			out := make([]overviewapp.CommitInfo, len(diffs))
			for i, d := range diffs {
				out[i] = overviewapp.CommitInfo{ArtifactID: d.ArtifactID, RepoKey: d.RepoKey, SHA: d.SHA, Name: d.Name}
			}
			return out, nil
		},
		LiveEvents: connections.Liveness,
		// Whoever can read the thread may update its Overview (as for replying): a thread they can't is not found.
		Place: threadPlace(messaging),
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
		// The sub-agents of the swarms led from the thread (#612): everyone who reads the thread sees their count and state.
		SubAgents: func(ctx context.Context, threadID string) ([]overviewapp.LedSubAgent, error) {
			led, err := swarms.SubAgentsLedFrom(ctx, threadID)
			if err != nil {
				return nil, err
			}
			out := make([]overviewapp.LedSubAgent, len(led))
			for i, l := range led {
				out[i] = overviewapp.LedSubAgent{AgentID: l.AgentID, SwarmID: l.SwarmID, Number: l.Number, State: l.State, Since: l.Since}
			}
			return out, nil
		},
	}
}

// threadPlace resolves a thread an actor names to its id and the scope of its events: for whoever may read it (a thread they
// can't is not found). Updating its Overview and linking it to a Linear issue are for those who may reply.
func threadPlace(messaging *messagingapp.Service) func(ctx context.Context, a auth.Actor, ref string) (string, string, error) {
	return func(ctx context.Context, a auth.Actor, ref string) (string, string, error) {
		if _, err := messaging.ReadThread(ctx, a, ref, messagingapp.ThreadRead{Tail: 1}); err != nil {
			return "", "", err
		}
		return messaging.ThreadScope(ctx, ref)
	}
}

// threadReferences gives the extensions module a thread's pull requests and issues, as its Overview shows them, for a `reference`
// argument (#732): the Overview's read says whether the invoker may read the thread.
func threadReferences(overview *overviewapp.Service) extensionsapp.ThreadReferences {
	return func(ctx context.Context, a auth.Actor, ref string) (extensionsdomain.ThreadReferences, error) {
		repo, refs, err := overview.References(ctx, a, ref)
		if err != nil {
			return extensionsdomain.ThreadReferences{}, err
		}
		out := extensionsdomain.ThreadReferences{Repo: references.ThreadRepo(repo), Items: make([]extensionsdomain.ThreadItem, 0, len(refs))}
		for _, r := range refs {
			if r.Kind == overviewapp.KindCommit { // a command's reference argument takes a pull request or an issue
				continue
			}
			item := extensionsdomain.Reference{Kind: r.Kind, Repo: r.Repo, Number: r.Number, URL: r.URL, Label: r.Label, Title: r.Title, State: r.State}
			if r.CI.State != "" {
				item.CI = &extensionsdomain.CI{State: r.CI.State, Done: r.CI.Done, Total: r.CI.Total, Failed: r.CI.Failed}
			}
			out.Items = append(out.Items, extensionsdomain.ThreadItem{Key: r.Key, Reference: item})
		}
		return out, nil
	}
}

// linkedBy says how a live item that no message of the thread names got into it: through its agent branch, through a Linear issue
// its branch or title names, or, for a Linear issue, by a key in a message or by hand. Empty for one a message names.
func linkedBy(it connectionsapp.LinkedItem) string {
	switch {
	case it.ViaBranch:
		return overviewapp.LinkedByBranch
	case it.ViaIssue:
		return overviewapp.LinkedByIssue
	}
	return it.LinkedBy
}
