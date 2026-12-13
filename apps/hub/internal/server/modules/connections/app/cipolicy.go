package app

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/references"
)

// CI of a pull request (ADR-0037 decision 4, #424). One path decides: a check_suite or check_run delivery and the fetch of a commit's
// checks are both a connection.event_received, the projector adds the checks up and takes the announcement of a finished CI once per
// commit and verdict (github_ci_finished), and this policy tells what that event changed: every thread that references the
// pull request is told its CI state (thread.linked_item_changed, with the thread's scope), and when the CI finished (and the
// projector says this event finished it) each of them gets an event line. Where an agent opened the pull request, that line
// mentions the agent, which puts "CI failed on …" into its inbox: the hub then decides its wake as for any inbox item, and for
// this one the trigger is the thread's own (asks, waker.trigger), so the wake never widens ADR-0029.

// ciOfCommit is what the checks of a pull request's head commit add up to.
func (p Policy) ciOfCommit(ctx context.Context, q *store.Queries, pr store.GithubItem) (domain.CI, error) {
	if pr.Kind != domain.ItemPullRequest || pr.HeadSha == "" {
		return domain.CI{}, nil
	}
	rows, err := q.ChecksOfCommit(ctx, store.ChecksOfCommitParams{RepoKey: pr.RepoKey, HeadSha: pr.HeadSha})
	if err != nil {
		return domain.CI{}, err
	}
	checks := make([]domain.Check, len(rows))
	for i, r := range rows {
		checks[i] = domain.Check{Key: r.CheckKey, Kind: r.Kind, Name: r.Name, Status: r.Status, Conclusion: r.Conclusion, Runs: r.Runs}
	}
	return domain.CIOf(checks), nil
}

func (p Policy) reactChecks(ctx context.Context, tx pgx.Tx, q *store.Queries, e eventstore.Recorded, recv domain.EventReceived) ([]eventstore.NewEvent, error) {
	if recv.HeadSHA == "" || recv.Repository == "" {
		return nil, nil
	}
	prs, err := q.OpenPullRequestsOfCommit(ctx, store.OpenPullRequestsOfCommitParams{RepoKey: strings.ToLower(recv.Repository), HeadSha: recv.HeadSHA})
	if err != nil {
		return nil, err
	}
	finished, err := q.CIFinishedBy(ctx, e.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		finished, err = store.GithubCiFinished{}, nil
	}
	if err != nil {
		return nil, err
	}
	var out []eventstore.NewEvent
	for _, pr := range prs {
		events, err := p.reactCI(ctx, tx, q, pr, finished.EventID == e.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, events...)
	}
	return out, nil
}

// reactCI tells the threads of one pull request what its checks came to; ended says this event finished the CI.
func (p Policy) reactCI(ctx context.Context, tx pgx.Tx, q *store.Queries, pr store.GithubItem, ended bool) ([]eventstore.NewEvent, error) {
	ci, err := p.ciOfCommit(ctx, q, pr)
	if err != nil || ci.State == "" {
		return nil, err
	}
	threadIDs, err := p.threadsOf(ctx, tx, q, pr)
	if err != nil {
		return nil, err
	}
	item := domain.Item{
		Repository: pr.Repo, Number: pr.Number, Kind: pr.Kind, Title: pr.Title, State: pr.State, Author: pr.Author, URL: pr.Url,
		Reviewers: pr.Reviewers, Withheld: pr.Withheld, CI: ci,
	}
	var out []eventstore.NewEvent
	for _, threadID := range threadIDs {
		scope, ok, err := p.threads.ScopeOfThread(ctx, tx, threadID)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		changed, _ := domain.Announce(threadID, pr.State, item, "", false)
		out = append(out, eventstore.NewEvent{Subject: "thread:" + threadID, Scope: scope, Data: changed})
		if !ended {
			continue
		}
		agents, err := p.agentsOfPullRequest(ctx, tx, q, pr, threadID)
		if err != nil {
			return nil, err
		}
		card, err := (cards.ExternalEventV1{
			Source: domain.KindGitHub, Kind: item.Kind, Repo: item.Repository, Number: int(item.Number), Change: domain.CIChange(ci), State: item.State,
			Title: item.Title, URL: item.URL, TitleWithheld: slices.Contains(item.Withheld, "title"),
		}).Card()
		if err != nil {
			return nil, err
		}
		placed, err := p.threads.PostNoticeWithCards(ctx, tx, threadID, kernel.NewID("msg"), domain.CILine(item.Repository, item.Number, ci), agents, []cards.Card{card})
		if err != nil {
			return nil, err
		}
		out = append(out, placed.Events...)
	}
	return out, nil
}

// agentsOfPullRequest are the agents a finished CI of the pull request is for in the thread: the agents that opened it. That is
// an agent whose message in the thread names the pull request (it said where it opened it), and, for the pull request on the
// thread's agent branch, an agent that worked in the thread (it posted from a work-mode session). Someone else's pull request,
// named by a person or by another agent only to talk about it, has none: it wakes nobody.
func (p Policy) agentsOfPullRequest(ctx context.Context, tx pgx.Tx, q *store.Queries, pr store.GithubItem, threadID string) ([]string, error) {
	var agents []string
	add := func(id string) {
		if kernel.HasPrefix(id, "agt") && !slices.Contains(agents, id) {
			agents = append(agents, id)
		}
	}
	if pr.HeadBranch != "" && pr.HeadBranch == AgentBranch(threadID) {
		workers, err := p.threads.WorkAgents(ctx, tx, threadID)
		if err != nil {
			return nil, err
		}
		for _, id := range workers {
			add(id)
		}
	}
	named, err := q.MessagesReferencing(ctx, store.MessagesReferencingParams{RepoKey: pr.RepoKey, Number: pr.Number})
	if err != nil {
		return nil, err
	}
	var messages []string
	for _, r := range named {
		if r.ThreadID == threadID {
			messages = append(messages, r.MessageID)
		}
	}
	bare, err := q.BareMessagesReferencing(ctx, pr.Number)
	if err != nil {
		return nil, err
	}
	if inThread := slices.DeleteFunc(bare, func(r store.BareMessagesReferencingRow) bool { return r.ThreadID != threadID }); len(inThread) > 0 {
		repos, err := p.threads.ThreadRepos(ctx, tx, []string{threadID})
		if err != nil {
			return nil, err
		}
		if strings.EqualFold(references.ThreadRepo(repos[threadID]), pr.RepoKey) {
			for _, r := range inThread {
				messages = append(messages, r.MessageID)
			}
		}
	}
	for _, id := range messages {
		author, ok, err := p.threads.MessageAuthor(ctx, tx, id)
		if err != nil {
			return nil, err
		}
		if ok {
			add(author)
		}
	}
	slices.Sort(agents)
	return agents, nil
}
