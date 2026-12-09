package server_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

const (
	repoWebApp = "github.com/acme/web-app"
	repoAPI    = "github.com/acme/api"
	repoInfra  = "github.com/acme/infra"
)

// postIn starts a thread in a channel with a repo ("" for none), failing the test unless it is accepted.
func postIn(t *testing.T, c *client.ClientWithResponses, channel, body, repo string) client.Message {
	t.Helper()
	req := client.PostMessageRequest{Body: body}
	if repo != "" {
		req.Repo = &repo
	}
	r, err := c.PostMessageWithResponse(context.Background(), channel, &client.PostMessageParams{IdempotencyKey: key()}, req)
	if err != nil || r.JSON201 == nil {
		t.Fatalf("post_message: %v %s", err, r.Body)
	}
	return *r.JSON201
}

// takes reports whether the runner's next_inbox_item gives it the thread's item now.
func takes(t *testing.T, runner *client.ClientWithResponses, thread string) bool {
	t.Helper()
	it := nextItem(t, runner, client.NextInboxItemParams{ThreadId: &thread})
	return it != nil
}

func TestANewThreadGoesToTheRunnerThatHasItsRepo(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, annaMe := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	laptop, laptopKey := registerRunner(t, anna, "laptop")
	desktop, desktopKey := registerRunner(t, anna, "desktop")
	bobsRunner, bobsKey := registerRunner(t, bob, "bob's laptop")
	laptopAPI, desktopAPI := runnerClient(t, base, laptop.Id, laptopKey), runnerClient(t, base, desktop.Id, desktopKey)
	bobsAPI := runnerClient(t, base, bobsRunner.Id, bobsKey)
	for _, r := range []struct {
		c     *client.ClientWithResponses
		repos []string
	}{{laptopAPI, []string{repoWebApp}}, {desktopAPI, []string{repoAPI}}, {bobsAPI, []string{repoInfra}}} {
		if res := reportStatus(r.c, client.RunnerPresenceIdle, nil, &r.repos); res.JSON200 == nil {
			t.Fatalf("report_runner_status: %s", res.Body)
		}
	}
	createChannel(t, anna, "dev")
	addOrgRepos(t, anna, repoWebApp, repoAPI, repoInfra)
	apiChannel, err := anna.CreateChannelWithResponse(ctx, &client.CreateChannelParams{IdempotencyKey: key()}, client.CreateChannelRequest{Name: "api", Repo: ptr(repoAPI)})
	if err != nil || apiChannel.JSON201 == nil || apiChannel.JSON201.Repo == nil || *apiChannel.JSON201.Repo != repoAPI {
		t.Fatalf("create_channel with a repo: %v %s", err, apiChannel.Body)
	}

	// 1. The thread's own repo.
	thread := postIn(t, anna, "dev", "@anna/agent the web app", repoWebApp)
	if takes(t, desktopAPI, thread.Id) {
		t.Error("the desktop (no web-app) took a thread of web-app while the laptop is connected")
	}
	if !takes(t, laptopAPI, thread.Id) {
		t.Error("the laptop (web-app) didn't get the thread of web-app")
	}

	// 2. Without a thread repo: the channel's.
	thread = postIn(t, anna, "api", "@anna/agent the api", "")
	if takes(t, laptopAPI, thread.Id) {
		t.Error("the laptop took a thread of the api channel")
	}
	if !takes(t, desktopAPI, thread.Id) {
		t.Error("the desktop (api) didn't get the thread of the api channel")
	}

	// The thread's repo wins over the channel's.
	thread = postIn(t, anna, "api", "@anna/agent the web app, in #api", repoWebApp)
	if takes(t, desktopAPI, thread.Id) || !takes(t, laptopAPI, thread.Id) {
		t.Error("a thread repo didn't win over the channel's")
	}

	// 3. Neither: the repo Anna prefers for her agent.
	thread = postIn(t, anna, "dev", "@anna/agent no repo, nothing preferred yet", "")
	if !takes(t, desktopAPI, thread.Id) { // today's choice: whoever polls first
		t.Error("with no repo anywhere the first runner to poll should get the thread")
	}
	if p, err := anna.SetAgentProfileWithResponse(ctx, &client.SetAgentProfileParams{IdempotencyKey: key()}, client.SetAgentProfileRequest{PreferredRepo: ptr(repoWebApp)}); err != nil ||
		p.JSON200 == nil || p.JSON200.PreferredRepo == nil || *p.JSON200.PreferredRepo != repoWebApp {
		t.Fatalf("set_agent_profile: %v %s", err, p.Body)
	}
	thread = postIn(t, anna, "dev", "@anna/agent the preferred repo decides", "")
	if takes(t, desktopAPI, thread.Id) || !takes(t, laptopAPI, thread.Id) {
		t.Error("the agent's preferred repo didn't decide")
	}
	// The channel's repo comes before the preference.
	thread = postIn(t, anna, "api", "@anna/agent channel before preference", "")
	if takes(t, laptopAPI, thread.Id) || !takes(t, desktopAPI, thread.Id) {
		t.Error("the preferred repo won over the channel's")
	}

	// A repo none of the agent's runners has (another person's runner has it): today's choice, whoever polls first.
	thread = postIn(t, anna, "dev", "@anna/agent infra", repoInfra)
	if !takes(t, desktopAPI, thread.Id) {
		t.Error("another person's runner having the repo made Anna's runner skip the thread")
	}

	// The runner that has the repo is offline: the other one takes it.
	if r := reportStatus(laptopAPI, client.RunnerPresenceOffline, nil, nil); r.JSON200 == nil {
		t.Fatalf("laptop offline: %s", r.Body)
	}
	thread = postIn(t, anna, "dev", "@anna/agent the web app again", repoWebApp)
	if !takes(t, desktopAPI, thread.Id) {
		t.Error("with the laptop offline the desktop should take a thread of web-app")
	}
	_ = annaMe
}

func TestAThreadWithAnOpenSessionStaysWithItsRunner(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	laptop, laptopKey := registerRunner(t, anna, "laptop")
	desktop, desktopKey := registerRunner(t, anna, "desktop")
	laptopAPI, desktopAPI := runnerClient(t, base, laptop.Id, laptopKey), runnerClient(t, base, desktop.Id, desktopKey)
	for _, r := range []struct {
		c     *client.ClientWithResponses
		repos []string
	}{{laptopAPI, []string{repoWebApp}}, {desktopAPI, []string{repoAPI}}} {
		reportStatus(r.c, client.RunnerPresenceIdle, nil, &r.repos)
	}
	createChannel(t, anna, "dev")
	addOrgRepos(t, anna, repoWebApp)
	thread := postIn(t, anna, "dev", "@anna/agent the web app", repoWebApp)
	// The desktop started a session for it (before the repo mattered); follow-ups stay on the desktop, which doesn't have
	// the repo: the thread is its own, not routed again.
	if s, err := desktopAPI.StartThreadSessionWithResponse(ctx, &client.StartThreadSessionParams{IdempotencyKey: key()}, client.StartThreadSessionRequest{
		ThreadId: thread.Id, Harness: "pi", ResumeId: "r-1", Mode: ptr(client.WakeModeTalk), Holder: "d1",
	}); err != nil || s.JSON201 == nil {
		t.Fatalf("start_thread_session: %v %s", err, s.Body)
	}
	time.Sleep(10 * time.Millisecond)
	if takes(t, laptopAPI, thread.Id) {
		t.Error("the laptop took a thread whose open session the desktop holds")
	}
	if !takes(t, desktopAPI, thread.Id) {
		t.Error("the desktop didn't get the follow-up of its own session's thread")
	}
}

func TestRepoRulesOfChannelsThreadsAndProfiles(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	runner, runnerKey := registerRunner(t, anna, "laptop")
	if r := reportStatus(runnerClient(t, base, runner.Id, runnerKey), client.RunnerPresenceIdle, nil, &[]string{repoWebApp}); r.JSON200 == nil {
		t.Fatalf("report_runner_status: %s", r.Body)
	}
	createChannel(t, anna, "dev")
	addOrgRepos(t, anna, repoWebApp)

	// Only a remote on the org's list: not a path (invalid_repo), not an unknown remote (unknown_repo).
	for repo, code := range map[string]string{"/Users/anna/src/web-app": "invalid_repo", "git@github.com:acme/web-app.git": "invalid_repo", repoInfra: "unknown_repo"} {
		if r, _ := anna.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "x", Repo: &repo}); r.StatusCode() != 422 || !contains(r.Body, code) {
			t.Errorf("post_message repo %q: %d %s", repo, r.StatusCode(), r.Body)
		}
		if r, _ := anna.CreateChannelWithResponse(ctx, &client.CreateChannelParams{IdempotencyKey: key()}, client.CreateChannelRequest{Name: "c" + key(), Repo: &repo}); r.StatusCode() != 422 || !contains(r.Body, code) {
			t.Errorf("create_channel repo %q: %d %s", repo, r.StatusCode(), r.Body)
		}
		if r, _ := anna.SetAgentProfileWithResponse(ctx, &client.SetAgentProfileParams{IdempotencyKey: key()}, client.SetAgentProfileRequest{PreferredRepo: &repo}); r.StatusCode() != 422 || !contains(r.Body, code) {
			t.Errorf("set_agent_profile repo %q: %d %s", repo, r.StatusCode(), r.Body)
		}
	}

	// The thread says its repo; a reply has none of its own and the repo never changes.
	thread := postIn(t, anna, "dev", "the web app", repoWebApp)
	list, err := anna.ListThreadsWithResponse(ctx, "dev", &client.ListThreadsParams{})
	if err != nil || list.JSON200 == nil || len(list.JSON200.Data) != 1 || list.JSON200.Data[0].Repo == nil || *list.JSON200.Data[0].Repo != repoWebApp {
		t.Fatalf("list_threads: %v %s", err, list.Body)
	}
	_ = thread

	// Any member sets the channel's repo (Bob didn't create it); a non-member can't; "" clears it.
	set := func(c *client.ClientWithResponses, repo string) *client.SetChannelRepoResponse {
		r, err := c.SetChannelRepoWithResponse(ctx, "dev", &client.SetChannelRepoParams{IdempotencyKey: key()}, client.SetChannelRepoRequest{Repo: repo})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := set(bob, repoWebApp); r.StatusCode() != 403 || !contains(r.Body, "not_channel_member") {
		t.Errorf("a non-member setting the repo: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := bob.JoinChannelWithResponse(ctx, "dev", &client.JoinChannelParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("join_channel: %s", r.Body)
	}
	if r := set(bob, repoWebApp); r.JSON200 == nil || r.JSON200.Repo == nil || *r.JSON200.Repo != repoWebApp {
		t.Errorf("a member setting the repo: %d %s", r.StatusCode(), r.Body)
	}
	if r := set(bob, ""); r.JSON200 == nil || r.JSON200.Repo != nil {
		t.Errorf("clearing the repo: %d %s", r.StatusCode(), r.Body)
	}
}

func contains(body []byte, s string) bool { return len(body) > 0 && strings.Contains(string(body), s) }

// reportServes reports a runner's inventory with the repos it has and those it can serve (#603), and the weight of its own clones.
func reportServes(t *testing.T, c *client.ClientWithResponses, has, serves []string, bytes int64) client.Runner {
	t.Helper()
	r, err := c.ReportRunnerStatusWithResponse(context.Background(), &client.ReportRunnerStatusParams{IdempotencyKey: key()},
		client.RunnerStatusRequest{Presence: client.RunnerPresenceIdle, Repos: &has, CanServe: &serves, ManagedClonesBytes: &bytes})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("report_runner_status: %v %s", err, r.Body)
	}
	return *r.JSON200
}

// #603: the inventory says which repos a runner has and which it can serve; routing prefers a runner with a checkout,
// then one on automatic, and a session may name a repo the runner will clone at its first wake.
func TestANewThreadGoesToARunnerWithACheckoutThenToOneThatCanServeIt(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	laptop, laptopKey := registerRunner(t, anna, "laptop")
	desktop, desktopKey := registerRunner(t, anna, "desktop")
	cloud, cloudKey := registerRunner(t, anna, "cloud")
	laptopAPI, desktopAPI, cloudAPI := runnerClient(t, base, laptop.Id, laptopKey), runnerClient(t, base, desktop.Id, desktopKey), runnerClient(t, base, cloud.Id, cloudKey)
	createChannel(t, anna, "dev")
	addOrgRepos(t, anna, repoWebApp, repoAPI)

	// The laptop has the web app and serves the api; the desktop serves both (automatic), has nothing; the cloud runner can
	// serve only the web app (the owner chose a folder for the api that isn't there).
	got := reportServes(t, laptopAPI, []string{repoWebApp}, []string{repoWebApp, repoAPI}, 0)
	if len(got.Repos) != 1 || len(got.CanServe) != 2 || got.ManagedClonesBytes != 0 {
		t.Fatalf("the laptop's inventory: has %v, can serve %v, %d bytes", got.Repos, got.CanServe, got.ManagedClonesBytes)
	}
	got = reportServes(t, desktopAPI, nil, []string{repoWebApp, repoAPI}, 482344960)
	if len(got.Repos) != 0 || len(got.CanServe) != 2 || got.ManagedClonesBytes != 482344960 {
		t.Fatalf("the desktop's inventory: has %v, can serve %v, %d bytes", got.Repos, got.CanServe, got.ManagedClonesBytes)
	}
	reportServes(t, cloudAPI, nil, []string{repoWebApp}, 0)
	// What can serve doesn't make the hub discover repos, and the owner sees both lists with a size.
	if list, _ := anna.ListRunnersWithResponse(context.Background(), &client.ListRunnersParams{}); list.JSON200 == nil || len(list.JSON200.Data) != 3 {
		t.Fatalf("list_runners: %s", list.Body)
	}

	// Has beats can serve: the web app goes to the laptop.
	thread := postIn(t, anna, "dev", "@anna/agent the web app", repoWebApp)
	if takes(t, desktopAPI, thread.Id) || takes(t, cloudAPI, thread.Id) {
		t.Error("a runner that only can serve the repo took a thread while a runner that has it is connected")
	}
	if !takes(t, laptopAPI, thread.Id) {
		t.Error("the runner that has the repo didn't get the thread")
	}
	// Nobody has the api: those that can serve it share it; the cloud runner (can't) doesn't take it.
	thread = postIn(t, anna, "dev", "@anna/agent the api", repoAPI)
	if takes(t, cloudAPI, thread.Id) {
		t.Error("a runner that can't serve the repo took its thread")
	}
	if !takes(t, desktopAPI, thread.Id) {
		t.Error("a runner on automatic didn't get the thread of a repo nobody has")
	}
	// A session of the desktop names the api, which it will clone: the hub accepts it; one it can't serve is refused.
	s, err := desktopAPI.StartThreadSessionWithResponse(context.Background(), &client.StartThreadSessionParams{IdempotencyKey: key(), HubRepo: ptr(repoAPI)},
		client.StartThreadSessionRequest{ThreadId: thread.Id, Harness: "pi", ResumeId: "r-1", Mode: ptr(client.WakeModeTalk), Holder: "d1", Repo: ptr(repoAPI)})
	if err != nil || s.JSON201 == nil {
		t.Fatalf("a session in a repo the runner can serve: %v %s", err, s.Body)
	}
	s, err = cloudAPI.StartThreadSessionWithResponse(context.Background(), &client.StartThreadSessionParams{IdempotencyKey: key()},
		client.StartThreadSessionRequest{ThreadId: thread.Id, Harness: "pi", ResumeId: "r-2", Mode: ptr(client.WakeModeTalk), Holder: "c1", Repo: ptr(repoAPI)})
	if err != nil || s.JSON201 != nil {
		t.Fatalf("a session in a repo the runner can't serve: %v %s", err, s.Body)
	}
}
