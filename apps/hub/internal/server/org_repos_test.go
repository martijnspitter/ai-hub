package server_test

import (
	"context"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// addOrgRepos puts repos on the org's list as admin, failing the test unless each is accepted (#603).
func addOrgRepos(t *testing.T, admin *client.ClientWithResponses, remotes ...string) []client.OrgRepoChanged {
	t.Helper()
	out := make([]client.OrgRepoChanged, 0, len(remotes))
	for _, remote := range remotes {
		r, err := admin.AddRepoWithResponse(context.Background(), &client.AddRepoParams{IdempotencyKey: key()}, client.AddRepoRequest{Remote: remote})
		if err != nil || r.JSON201 == nil {
			t.Fatalf("add_repo %s: %v %s", remote, err, r.Body)
		}
		out = append(out, *r.JSON201)
	}
	return out
}

func listOrgRepos(t *testing.T, c *client.ClientWithResponses, includeRemoved bool) []client.OrgRepo {
	t.Helper()
	r, err := c.ListReposWithResponse(context.Background(), &client.ListReposParams{IncludeRemoved: &includeRemoved})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("list_repos: %v %s", err, r.Body)
	}
	return r.JSON200.Data
}

func suggestedRepos(t *testing.T, c *client.ClientWithResponses) map[string][]string {
	t.Helper()
	r, err := c.ListRepoSuggestionsWithResponse(context.Background(), &client.ListRepoSuggestionsParams{})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("list_repo_suggestions: %v %s", err, r.Body)
	}
	out := map[string][]string{}
	for _, s := range r.JSON200.Data {
		for _, a := range s.ReportedBy {
			out[s.Remote] = append(out[s.Remote], a.Handle)
		}
		if len(s.ReportedBy) == 0 {
			out[s.Remote] = nil
		}
	}
	return out
}

func TestAnAdminAddsAndRemovesOrgRepos(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false) // the first person: admin
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)

	// Any remote form is normalised; the name and branch default.
	r, err := anna.AddRepoWithResponse(ctx, &client.AddRepoParams{IdempotencyKey: key()},
		client.AddRepoRequest{Remote: "git@GitHub.com:acme/web-app.git", Name: ptr("Web app"), DefaultBranch: ptr("develop")})
	if err != nil || r.JSON201 == nil || r.JSON201.Remote != repoWebApp || r.JSON201.Name != "Web app" || r.JSON201.DefaultBranch != "develop" || r.JSON201.Seq == 0 {
		t.Fatalf("add_repo: %v %s", err, r.Body)
	}
	api := addOrgRepos(t, anna, "https://github.com/acme/api.git")[0]
	if api.Remote != repoAPI || api.Name != "api" || api.DefaultBranch != "main" {
		t.Errorf("defaults: %+v", api)
	}

	// Adding twice is a conflict; a local path is no repo.
	if r, _ := anna.AddRepoWithResponse(ctx, &client.AddRepoParams{IdempotencyKey: key()}, client.AddRepoRequest{Remote: repoWebApp}); r.StatusCode() != 409 || !contains(r.Body, "repo_already_added") {
		t.Errorf("add twice: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := anna.AddRepoWithResponse(ctx, &client.AddRepoParams{IdempotencyKey: key()}, client.AddRepoRequest{Remote: "/Users/anna/src/web-app"}); r.StatusCode() != 422 || !contains(r.Body, "invalid_repo") {
		t.Errorf("add a path: %d %s", r.StatusCode(), r.Body)
	}

	// Any member reads the list.
	if got := listOrgRepos(t, bob, false); len(got) != 2 || got[0].Remote != repoWebApp || got[1].Remote != repoAPI {
		t.Fatalf("list_repos as Bob: %+v", got)
	}

	// Remove by id; the list leaves it out unless asked; removing again or an unknown repo is 404.
	if r, _ := anna.RemoveRepoWithResponse(ctx, api.Id); r.JSON200 == nil || r.JSON200.RemovedAt == nil || r.JSON200.Seq <= api.Seq {
		t.Fatalf("remove_repo: %s", r.Body)
	}
	if got := listOrgRepos(t, bob, false); len(got) != 1 || got[0].Remote != repoWebApp {
		t.Errorf("list after remove: %+v", got)
	}
	if got := listOrgRepos(t, bob, true); len(got) != 2 || got[1].RemovedAt == nil {
		t.Errorf("list with removed: %+v", got)
	}
	for _, ref := range []string{api.Id, "repo_01jd7k6n9fexbr5q2w8y3zt4hm"} {
		if r, _ := anna.RemoveRepoWithResponse(ctx, ref); r.StatusCode() != 404 || !contains(r.Body, "repo_not_found") {
			t.Errorf("remove %s: %d %s", ref, r.StatusCode(), r.Body)
		}
	}

	// Adding it back keeps its id.
	if back := addOrgRepos(t, anna, repoAPI)[0]; back.Id != api.Id || back.RemovedAt != nil {
		t.Errorf("re-added: %+v, was %+v", back, api)
	}
}

func TestOnlyAdminPeopleChangeTheOrgRepos(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	repo := addOrgRepos(t, anna, repoWebApp)[0]

	for name, c := range map[string]*client.ClientWithResponses{"a member": bob, "an admin's agent": annasAgent} {
		want := "admin_required"
		if c == annasAgent {
			want = "person_only"
		}
		if r, _ := c.AddRepoWithResponse(ctx, &client.AddRepoParams{IdempotencyKey: key()}, client.AddRepoRequest{Remote: repoAPI}); r.StatusCode() != 403 || !contains(r.Body, want) {
			t.Errorf("add_repo as %s: %d %s", name, r.StatusCode(), r.Body)
		}
		if r, _ := c.RemoveRepoWithResponse(ctx, repo.Id); r.StatusCode() != 403 || !contains(r.Body, want) {
			t.Errorf("remove_repo as %s: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	if got := listOrgRepos(t, bob, false); len(got) != 1 {
		t.Errorf("a refused change changed the list: %+v", got)
	}
	// An agent reads the list like a member.
	if got := listOrgRepos(t, annasAgent, false); len(got) != 1 {
		t.Errorf("list_repos as an agent: %+v", got)
	}
}

func TestSuggestionsComeFromRunnerInventoriesOfActiveAgents(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, annaMe := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, bobMe := signIn(t, base, "bob@acme.test", "Bob", false)
	carol, _ := signIn(t, base, "carol@acme.test", "Carol", false)
	annasRunner, annasKey := registerRunner(t, anna, "anna's laptop")
	bobsRunner, bobsKey := registerRunner(t, bob, "bob's laptop")
	annasAPI, bobsAPI := runnerClient(t, base, annasRunner.Id, annasKey), runnerClient(t, base, bobsRunner.Id, bobsKey)
	reportStatus(annasAPI, client.RunnerPresenceIdle, nil, &[]string{repoWebApp, repoAPI})
	reportStatus(bobsAPI, client.RunnerPresenceIdle, nil, &[]string{repoAPI})

	// Everyone sees the same: the agents that report each repo, never a runner.
	for name, c := range map[string]*client.ClientWithResponses{"anna": anna, "carol": carol} {
		got := suggestedRepos(t, c)
		if len(got) != 2 || len(got[repoWebApp]) != 1 || got[repoWebApp][0] != "anna/agent" || len(got[repoAPI]) != 2 {
			t.Errorf("suggestions for %s: %v", name, got)
		}
	}
	if got := listOrgRepos(t, carol, true); len(got) != 0 {
		t.Errorf("a runner report put a repo on the list: %+v", got)
	}
	// What runners report can't be picked until an admin adds it (#603).
	createChannel(t, anna, "dev")
	if r, _ := anna.SetChannelRepoWithResponse(ctx, "dev", &client.SetChannelRepoParams{IdempotencyKey: key()}, client.SetChannelRepoRequest{Repo: repoWebApp}); r.StatusCode() != 422 || !contains(r.Body, "unknown_repo") {
		t.Errorf("a suggested repo on a channel: %d %s", r.StatusCode(), r.Body)
	}

	// Adding a repo ends its suggestion; removing it brings it back while a runner reports it.
	added := addOrgRepos(t, anna, repoAPI)[0]
	if got := suggestedRepos(t, carol); len(got) != 1 || got[repoWebApp] == nil {
		t.Errorf("after adding the api: %v", got)
	}
	if r, _ := anna.RemoveRepoWithResponse(ctx, added.Id); r.JSON200 == nil {
		t.Fatalf("remove_repo: %s", r.Body)
	}
	if got := suggestedRepos(t, carol); len(got) != 2 {
		t.Errorf("after removing the api: %v", got)
	}

	// A deactivated person's agent reports nothing anyone can see.
	if r, _ := anna.DeactivateUserWithResponse(ctx, bobMe.User.Id, &client.DeactivateUserParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("deactivate_user: %s", r.Body)
	}
	if got := suggestedRepos(t, carol); len(got[repoAPI]) != 1 || got[repoAPI][0] != "anna/agent" {
		t.Errorf("after deactivating Bob: %v", got)
	}
	_ = annaMe
}

func TestAChannelAndAThreadKeepARemovedRepo(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	repo := addOrgRepos(t, anna, repoWebApp)[0]
	ch, err := anna.CreateChannelWithResponse(ctx, &client.CreateChannelParams{IdempotencyKey: key()}, client.CreateChannelRequest{Name: "web", Repo: ptr(repoWebApp)})
	if err != nil || ch.JSON201 == nil || ch.JSON201.RepoRemoved != nil {
		t.Fatalf("create_channel: %v %s", err, ch.Body)
	}
	root := postIn(t, anna, "web", "the web app", repoWebApp)

	if r, _ := anna.RemoveRepoWithResponse(ctx, repo.Id); r.JSON200 == nil {
		t.Fatalf("remove_repo: %s", r.Body)
	}
	got, _ := anna.GetChannelWithResponse(ctx, "web")
	if got.JSON200 == nil || got.JSON200.Repo == nil || *got.JSON200.Repo != repoWebApp || got.JSON200.RepoRemoved == nil || !*got.JSON200.RepoRemoved {
		t.Errorf("get_channel after the removal: %s", got.Body)
	}
	threads, _ := anna.ListThreadsWithResponse(ctx, "web", &client.ListThreadsParams{})
	if threads.JSON200 == nil || len(threads.JSON200.Data) != 1 || threads.JSON200.Data[0].Repo == nil ||
		threads.JSON200.Data[0].RepoRemoved == nil || !*threads.JSON200.Data[0].RepoRemoved {
		t.Errorf("list_threads after the removal: %s", threads.Body)
	}
	thread, _ := anna.GetThreadWithResponse(ctx, root.Id, &client.GetThreadParams{})
	if thread.JSON200 == nil || thread.JSON200.Thread.RepoRemoved == nil || !*thread.JSON200.Thread.RepoRemoved {
		t.Errorf("get_thread after the removal: %s", thread.Body)
	}
	// Nothing new can pick it, until it is added again.
	if r, _ := anna.PostMessageWithResponse(ctx, "web", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "x", Repo: ptr(repoWebApp)}); r.StatusCode() != 422 {
		t.Errorf("a new thread in a removed repo: %d %s", r.StatusCode(), r.Body)
	}
	addOrgRepos(t, anna, repoWebApp)
	got, _ = anna.GetChannelWithResponse(ctx, "web")
	if got.JSON200 == nil || got.JSON200.RepoRemoved != nil {
		t.Errorf("get_channel after adding it again: %s", got.Body)
	}
}

// A repo the org never added is not a removed one: a channel that points at one (set before the org's list
// existed) reads no flag.
func TestAChannelWithARepoTheOrgNeverAddedIsNotRemoved(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	pool := openPool(t, databaseURL)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	addOrgRepos(t, anna, repoWebApp)
	if r, err := anna.CreateChannelWithResponse(ctx, &client.CreateChannelParams{IdempotencyKey: key()}, client.CreateChannelRequest{Name: "legacy", Repo: ptr(repoWebApp)}); err != nil || r.JSON201 == nil {
		t.Fatalf("create_channel: %v %s", err, r.Body)
	}
	// What the old path left behind: a repo on the channel that was never on the list.
	if _, err := pool.Exec(ctx, `UPDATE spaces SET repo = $1 WHERE name = 'legacy'`, "github.com/acme/never-added"); err != nil {
		t.Fatal(err)
	}
	got, _ := anna.GetChannelWithResponse(ctx, "legacy")
	if got.JSON200 == nil || got.JSON200.Repo == nil || got.JSON200.RepoRemoved != nil {
		t.Errorf("get_channel with a repo that was never added: %s", got.Body)
	}
}
