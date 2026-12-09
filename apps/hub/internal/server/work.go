package server

import (
	"context"
	"fmt"
	"slices"
	"time"

	asksapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/app"
	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	overviewapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/app"
	sessionsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/app"
	sessionsdomain "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/domain"
	workapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/work/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// workSessionPage is how many sessions one page of the overview's session reads holds.
const workSessionPage = 200

// workSources gives the work overview (#176) what it reads of the other modules: your agent's sessions, the asks and
// handoffs of your unit, and what the threads say.
func workSources(directory auth.Directory, sessions *sessionsapp.Service, asks *asksapp.Service, messaging *messagingapp.Service, overviews *overviewapp.Service) workapp.Sources {
	actorOf := func(p auth.Profile) auth.Actor {
		kind := auth.KindUser
		if p.Kind == "agent" {
			kind = auth.KindAgent
		}
		return auth.Actor{Kind: kind, ID: p.ID}
	}
	return workapp.Sources{
		Unit: func(ctx context.Context, actorID string) (person, agent auth.Profile, err error) {
			ids, err := directory.Unit(ctx, actorID)
			if err != nil {
				return person, agent, err
			}
			if !slices.Contains(ids, actorID) {
				ids = append(ids, actorID)
			}
			profiles, err := directory.Profiles(ctx, ids)
			if err != nil {
				return person, agent, err
			}
			for _, id := range ids {
				switch p := profiles[id]; p.Kind {
				case "agent":
					agent = p
				case "user":
					person = p
				}
			}
			if agent.ID == "" || person.ID == "" {
				return person, agent, fmt.Errorf("no person and agent in the unit of %s", actorID)
			}
			return person, agent, nil
		},
		Sessions: func(ctx context.Context, agent auth.Profile, endedSince time.Time) ([]workapp.Session, error) {
			// Open sessions are listed explicitly and paged until the cursor is empty: an old one still working must
			// not drop off a page of the newest (#492). Ended sessions stay one bounded page, the "done lately" part.
			var views []sessionsapp.SessionView
			cursor := ""
			for {
				page, next, err := sessions.List(ctx, actorOf(agent), "", sessionsdomain.OpenStates, cursor, workSessionPage)
				if err != nil {
					return nil, err
				}
				views = append(views, page...)
				if next == "" {
					break
				}
				cursor = next
			}
			ended, _, err := sessions.List(ctx, actorOf(agent), "", []string{sessionsdomain.StateEnded}, "", workSessionPage)
			if err != nil {
				return nil, err
			}
			views = append(views, ended...)
			out := make([]workapp.Session, 0, len(views))
			for _, v := range views {
				s := v.Session
				if s.State == sessionsdomain.StateEnded && s.UpdatedAt.Before(endedSince) {
					continue
				}
				repo := ""
				if s.Repo != nil {
					repo = *s.Repo
				}
				note := ""
				if s.Note != nil {
					note = *s.Note
				}
				endReason := ""
				if s.EndReason != nil {
					endReason = *s.EndReason
				}
				out = append(out, workapp.Session{
					ID: s.ID, ThreadID: s.ThreadID, State: s.State, Mode: s.Mode, Harness: s.Harness, Repo: repo, Held: v.HeldBy() != "", StopRequested: v.Session.StopRequestedAt != nil && v.HeldBy() != "", Note: note, EndReason: endReason,
					CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
				})
			}
			return out, nil
		},
		Asks: func(ctx context.Context, person, agent auth.Profile) ([]workapp.Ask, error) {
			var out []workapp.Ask
			for _, p := range []auth.Profile{person, agent} {
				views, _, err := asks.List(ctx, actorOf(p), nil, "", 100)
				if err != nil {
					return nil, err
				}
				for _, v := range views {
					out = append(out, workapp.Ask{
						ID: v.Ask.ID, ThreadID: v.Ask.ThreadID, Question: v.Ask.Question, AskedBy: v.AskedBy, AskedFor: v.AskedFor, CreatedAt: v.Ask.CreatedAt,
					})
				}
			}
			return out, nil
		},
		Handoffs: func(ctx context.Context, person, _ auth.Profile) ([]workapp.Handoff, error) {
			views, _, err := asks.Handoffs(ctx, actorOf(person), "", 100)
			if err != nil {
				return nil, err
			}
			out := make([]workapp.Handoff, len(views))
			for i, v := range views {
				h := v.Handoff
				out[i] = workapp.Handoff{
					ID: h.ID, ThreadID: h.ThreadID, What: h.What, State: v.State, Repo: h.Repo, Mode: h.Mode, AskID: h.AskID,
					Requester: v.Requester, Agent: v.Agent, Owner: v.Owner, CreatedAt: h.CreatedAt, UpdatedAt: h.UpdatedAt,
				}
			}
			return out, nil
		},
		Threads: func(ctx context.Context, ids []string) (map[string]workapp.Thread, error) {
			sums, err := messaging.ThreadSummaries(ctx, ids)
			if err != nil {
				return nil, err
			}
			// What the agents keep in a thread's Overview (#548) is its status; a status card posted before it is the fallback.
			stated, err := overviews.StatusCards(ctx, ids)
			if err != nil {
				return nil, err
			}
			out := make(map[string]workapp.Thread, len(sums))
			for id, s := range sums {
				status := s.Status
				if c, ok := stated[id]; ok {
					status = &c
				}
				out[id] = workapp.Thread{Title: s.Title, ChannelID: s.ChannelID, ChannelName: s.ChannelName, Swarm: s.Kind == "swarm", Archived: s.Archived, Status: status}
			}
			return out, nil
		},
	}
}
