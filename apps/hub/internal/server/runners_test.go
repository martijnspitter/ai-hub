package server_test

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/runnerauth"
)

// registerRunner registers a runner with a new keypair for the owner behind c (a person token).
func registerRunner(t *testing.T, c *client.ClientWithResponses, name string) (client.Runner, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	r, err := c.RegisterRunnerWithResponse(context.Background(), &client.RegisterRunnerParams{IdempotencyKey: key()},
		client.RegisterRunnerRequest{Name: &name, PublicKey: base64.RawURLEncoding.EncodeToString(pub)})
	if err != nil || r.JSON201 == nil {
		t.Fatalf("register_runner: %v %s", err, r.Body)
	}
	return *r.JSON201, priv
}

func instanceID(t *testing.T, base string) string {
	t.Helper()
	r, err := api(t, base, client.Credentials{}).GetServerInfoWithResponse(context.Background())
	if err != nil || r.JSON200 == nil {
		t.Fatalf("get_server_info: %v", err)
	}
	return r.JSON200.InstanceId.String()
}

func assertion(t *testing.T, key ed25519.PrivateKey, runnerID, audience string, at time.Time) string {
	t.Helper()
	a, err := runnerauth.Sign(key, runnerID, audience, at)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func exchange(t *testing.T, base, assertion string) *client.CreateRunnerTokenResponse {
	t.Helper()
	r, err := api(t, base, client.Credentials{}).CreateRunnerTokenWithResponse(context.Background(), client.RunnerTokenRequest{Assertion: assertion})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// runnerClient trades a fresh assertion for a token and returns a client acting with it.
func runnerClient(t *testing.T, base string, runnerID string, key ed25519.PrivateKey) *client.ClientWithResponses {
	t.Helper()
	r := exchange(t, base, assertion(t, key, runnerID, instanceID(t, base), time.Now()))
	if r.JSON201 == nil {
		t.Fatalf("create_runner_token: %d %s", r.StatusCode(), r.Body)
	}
	return api(t, base, client.Credentials{Token: r.JSON201.Token, Harness: "hub-daemon"})
}

func reportStatus(c *client.ClientWithResponses, presence client.RunnerPresence, harnesses, repos *[]string) *client.ReportRunnerStatusResponse {
	r, _ := c.ReportRunnerStatusWithResponse(context.Background(), &client.ReportRunnerStatusParams{IdempotencyKey: key()},
		client.RunnerStatusRequest{Presence: presence, Harnesses: harnesses, Repos: repos})
	return r
}

func presenceOf(t *testing.T, c *client.ClientWithResponses, agentID string) client.RunnerPresence {
	t.Helper()
	r, err := c.GetAgentPresenceWithResponse(context.Background(), agentID)
	if err != nil || r.JSON200 == nil {
		t.Fatalf("get_agent_presence: %v %s", err, r.Body)
	}
	return r.JSON200.Presence
}

func TestARunnerGetsShortLivedTokensThatActOnlyAsItsAgent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, annaMe := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)

	// Registering is owner-only: her agent can't register a runner for itself.
	if r, _ := annasAgent.RegisterRunnerWithResponse(ctx, &client.RegisterRunnerParams{IdempotencyKey: key()},
		client.RegisterRunnerRequest{PublicKey: base64.RawURLEncoding.EncodeToString(make([]byte, 32))}); r.StatusCode() != 403 {
		t.Fatalf("agent registering a runner: %d %s", r.StatusCode(), r.Body)
	}
	runner, priv := registerRunner(t, anna, "hub daemon on anna-mbp")
	if runner.AgentId != annaMe.Agent.Id || runner.Presence != client.RunnerPresenceOffline {
		t.Fatalf("registered: %+v", runner)
	}

	at := time.Now()
	hub := instanceID(t, base)
	signed := assertion(t, priv, runner.Id, hub, at)
	issued := exchange(t, base, signed)
	if issued.JSON201 == nil || issued.JSON201.Agent.Id != annaMe.Agent.Id || issued.JSON201.ExpiresAt.After(at.Add(time.Hour+time.Minute)) {
		t.Fatalf("create_runner_token: %d %s", issued.StatusCode(), issued.Body)
	}
	runnerAPI := api(t, base, client.Credentials{Token: issued.JSON201.Token})

	// It acts as her agent, never as her: owner-only operations refuse it.
	me, _ := runnerAPI.GetMeWithResponse(ctx, &client.GetMeParams{})
	if me.JSON200 == nil || me.JSON200.ActingAs.Id != annaMe.Agent.Id || me.JSON200.Via == nil || me.JSON200.Via.RunnerId == nil || *me.JSON200.Via.RunnerId != runner.Id {
		t.Fatalf("get_me with the runner token: %s", me.Body)
	}
	if r, _ := runnerAPI.CreateAgentTokenWithResponse(ctx, client.CreateAgentTokenRequest{}); r.StatusCode() != 403 {
		t.Fatalf("runner token issuing an agent token: %d", r.StatusCode())
	}
	if r, _ := runnerAPI.RevokeRunnerWithResponse(ctx, runner.Id); r.StatusCode() != 403 {
		t.Fatalf("runner token revoking its runner: %d", r.StatusCode())
	}

	// Refused: a replay, an expired assertion, another hub's, one signed with another key, and Bob's for her runner.
	_, otherKey, _ := ed25519.GenerateKey(nil)
	for name, a := range map[string]string{
		"replayed":       signed,
		"expired":        assertion(t, priv, runner.Id, hub, at.Add(-2*time.Minute)),
		"wrong audience": assertion(t, priv, runner.Id, "another-hub", at),
		"another key":    assertion(t, otherKey, runner.Id, hub, at),
		"unknown runner": assertion(t, priv, "run_01jd7k6n9fexbr5q2w8y3zt4hr", hub, at),
		"not a JWT":      issued.JSON201.Token,
	} {
		if r := exchange(t, base, a); r.StatusCode() != 401 || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "invalid_runner_assertion" {
			t.Errorf("%s: %d %s", name, r.StatusCode(), r.Body)
		}
	}

	// A person token or a plain agent token can't report a runner's status.
	for name, c := range map[string]*client.ClientWithResponses{"person": anna, "agent token": annasAgent} {
		if r := reportStatus(c, client.RunnerPresenceIdle, nil, nil); r.StatusCode() != 403 {
			t.Errorf("%s reporting: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	if list, _ := bob.ListRunnersWithResponse(ctx, &client.ListRunnersParams{}); list.JSON200 == nil || len(list.JSON200.Data) != 0 {
		t.Fatalf("bob sees anna's runners: %s", list.Body)
	}
}

func TestRunnerPresenceAndInventory(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, annaMe := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	runner, priv := registerRunner(t, anna, "laptop")
	desktop, desktopKey := registerRunner(t, anna, "desktop")
	laptopAPI := runnerClient(t, base, runner.Id, priv)
	desktopAPI := runnerClient(t, base, desktop.Id, desktopKey)

	if p := presenceOf(t, bob, annaMe.Agent.Id); p != client.RunnerPresenceOffline {
		t.Fatalf("presence before any runner connected: %s", p)
	}
	stream := follow(t, bob, bootstrapSeq(t, bob))
	harnesses, repos := []string{"pi", "claude-code"}, []string{"github.com/acme/web-app"}
	r := reportStatus(laptopAPI, client.RunnerPresenceIdle, &harnesses, &repos)
	if r.JSON200 == nil || r.JSON200.Presence != client.RunnerPresenceIdle || len(r.JSON200.Harnesses) != 2 || r.JSON200.Harnesses[0] != "claude-code" ||
		r.JSON200.LastSeenAt == nil {
		t.Fatalf("report_runner_status: %d %s", r.StatusCode(), r.Body)
	}
	// Others see the presence change on the stream, and the repo discovered (org-wide metadata: the remote, and
	// the agent that reported it), but not the runner's inventory (its agent's unit only).
	if e := next(t, stream); e.Type != "repo.discovered" || e.Payload["remote"] != "github.com/acme/web-app" || e.Payload["agent_id"] != annaMe.Agent.Id ||
		e.Payload["runner_id"] != nil {
		t.Fatalf("bob's stream: %+v", e)
	}
	if e := next(t, stream); e.Type != "runner.presence_changed" {
		t.Fatalf("bob's stream: %+v", e)
	}
	if p := presenceOf(t, bob, annaMe.Agent.Id); p != client.RunnerPresenceIdle {
		t.Fatalf("presence with an idle runner: %s", p)
	}
	if r := reportStatus(desktopAPI, client.RunnerPresenceWorking, nil, nil); r.JSON200 == nil {
		t.Fatalf("desktop working: %s", r.Body)
	}
	if p := presenceOf(t, bob, annaMe.Agent.Id); p != client.RunnerPresenceWorking {
		t.Fatalf("presence with a working runner: %s", p)
	}

	// Local paths never reach the hub.
	for _, path := range []string{"/Users/anna/src/web-app", "git@github.com:acme/web-app.git"} {
		if r := reportStatus(laptopAPI, client.RunnerPresenceIdle, nil, &[]string{path}); r.StatusCode() != 422 {
			t.Errorf("repo %q: %d %s", path, r.StatusCode(), r.Body)
		}
	}

	// The desktop stops: offline. The laptop is still idle.
	if r := reportStatus(desktopAPI, client.RunnerPresenceOffline, nil, nil); r.JSON200 == nil {
		t.Fatalf("desktop offline: %s", r.Body)
	}
	if p := presenceOf(t, bob, annaMe.Agent.Id); p != client.RunnerPresenceIdle {
		t.Fatalf("presence after the desktop stopped: %s", p)
	}
	list, _ := anna.ListRunnersWithResponse(ctx, &client.ListRunnersParams{})
	if list.JSON200 == nil || len(list.JSON200.Data) != 2 || list.JSON200.Data[0].Repos[0] != "github.com/acme/web-app" {
		t.Fatalf("list_runners: %s", list.Body)
	}
}

func TestARevokedRunnerIsRefusedAtOnce(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, annaMe := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	runner, priv := registerRunner(t, anna, "laptop")
	runnerAPI := runnerClient(t, base, runner.Id, priv)
	if r := reportStatus(runnerAPI, client.RunnerPresenceWorking, nil, nil); r.JSON200 == nil {
		t.Fatalf("report: %s", r.Body)
	}

	// Bob can't revoke Anna's runner.
	if r, _ := bob.RevokeRunnerWithResponse(ctx, runner.Id); r.StatusCode() != 404 {
		t.Fatalf("bob revoking: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := anna.RevokeRunnerWithResponse(ctx, runner.Id); r.StatusCode() != 204 {
		t.Fatalf("revoke_runner: %d %s", r.StatusCode(), r.Body)
	}
	// The very next request with its token fails, and it can't get a new one.
	if r, _ := runnerAPI.GetMeWithResponse(ctx, &client.GetMeParams{}); r.StatusCode() != 401 {
		t.Fatalf("revoked runner's token: %d", r.StatusCode())
	}
	if r := exchange(t, base, assertion(t, priv, runner.Id, instanceID(t, base), time.Now())); r.StatusCode() != 401 {
		t.Fatalf("revoked runner exchanging: %d", r.StatusCode())
	}
	if p := presenceOf(t, bob, annaMe.Agent.Id); p != client.RunnerPresenceOffline {
		t.Fatalf("presence after revoking: %s", p)
	}
	if r, _ := anna.RevokeRunnerWithResponse(ctx, runner.Id); r.StatusCode() != 204 {
		t.Fatalf("revoking again: %d", r.StatusCode())
	}
	if list, _ := anna.ListRunnersWithResponse(ctx, &client.ListRunnersParams{}); list.JSON200 == nil || len(list.JSON200.Data) != 0 {
		t.Fatalf("list after revoking: %s", list.Body)
	}
}

func TestDeactivatingAPersonRevokesTheirRunners(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false) // admin
	bob, bobMe := signIn(t, base, "bob@acme.test", "Bob", false)
	runner, priv := registerRunner(t, bob, "bob's laptop")
	runnerAPI := runnerClient(t, base, runner.Id, priv)

	if r, _ := anna.DeactivateUserWithResponse(ctx, bobMe.User.Id, &client.DeactivateUserParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("deactivate_user: %s", r.Body)
	}
	if r, _ := runnerAPI.GetMeWithResponse(ctx, &client.GetMeParams{}); r.StatusCode() != 401 {
		t.Fatalf("deactivated person's runner token: %d", r.StatusCode())
	}
	if r, _ := anna.ReactivateUserWithResponse(ctx, bobMe.User.Id, &client.ReactivateUserParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("reactivate_user: %s", r.Body)
	}
	// Reactivating doesn't bring the runner back: it was revoked.
	if r := exchange(t, base, assertion(t, priv, runner.Id, instanceID(t, base), time.Now())); r.StatusCode() != 401 {
		t.Fatalf("runner of a reactivated person exchanging: %d %s", r.StatusCode(), r.Body)
	}
}

// A thread session records the repo it works in and the runner that started it; a runner's sessions and the
// Hub-Repo its sessions send must name one of its reported repos, other agent tokens any well-formed one (#139).
func TestSessionsAndPostsSayWhichRepoTheyWorkedIn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	createChannel(t, anna, "dev")
	thread := post(t, anna, "dev", "@anna/agent what does the migration do?")
	laptop, priv := registerRunner(t, anna, "laptop")
	issued := exchange(t, base, assertion(t, priv, laptop.Id, instanceID(t, base), time.Now()))
	if issued.JSON201 == nil {
		t.Fatalf("create_runner_token: %s", issued.Body)
	}
	runnerAPI := api(t, base, client.Credentials{Token: issued.JSON201.Token})
	if r := reportStatus(runnerAPI, client.RunnerPresenceIdle, nil, &[]string{"github.com/acme/web-app"}); r.JSON200 == nil {
		t.Fatalf("report_runner_status: %s", r.Body)
	}
	start := func(c *client.ClientWithResponses, repo string) *client.StartThreadSessionResponse {
		r, err := c.StartThreadSessionWithResponse(ctx, &client.StartThreadSessionParams{IdempotencyKey: key()}, client.StartThreadSessionRequest{
			ThreadId: thread.Id, Harness: "pi", ResumeId: "r-" + key(), Mode: ptr(client.WakeModeTalk), Holder: "daemon-1", Repo: &repo,
		})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	s := start(runnerAPI, "github.com/acme/web-app")
	if s.JSON201 == nil || s.JSON201.Repo == nil || *s.JSON201.Repo != "github.com/acme/web-app" || s.JSON201.RunnerId == nil || *s.JSON201.RunnerId != laptop.Id {
		t.Fatalf("a runner's session: %d %s", s.StatusCode(), s.Body)
	}
	for _, repo := range []string{"github.com/acme/infra", "/Users/anna/src/web-app"} {
		if r := start(runnerAPI, repo); r.StatusCode() != 422 || !strings.Contains(string(r.Body), "invalid_repo") {
			t.Errorf("a runner's session in %q: %d %s", repo, r.StatusCode(), r.Body)
		}
	}
	// Another agent token isn't a runner: any well-formed repo, and no runner.
	if r := start(annasAgent, "github.com/acme/infra"); r.JSON201 == nil || r.JSON201.RunnerId != nil || *r.JSON201.Repo != "github.com/acme/infra" {
		t.Fatalf("an agent token's session: %d %s", r.StatusCode(), r.Body)
	}

	// Hub-Repo: the runner's sessions post with one of its repos; the message says so.
	posted, err := api(t, base, client.Credentials{Token: issued.JSON201.Token, Repo: "github.com/acme/web-app"}).ReplyToThreadWithResponse(ctx, thread.Id,
		&client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "It adds a column."})
	if err != nil || posted.JSON201 == nil || posted.JSON201.Via == nil || posted.JSON201.Via.Repo == nil || *posted.JSON201.Via.Repo != "github.com/acme/web-app" {
		t.Fatalf("a reply with Hub-Repo: %v %s", err, posted.Body)
	}
	for _, c := range []client.Credentials{
		{Token: issued.JSON201.Token, Repo: "github.com/acme/infra"},   // not the runner's
		{Token: issued.JSON201.Token, Repo: "/Users/anna/src/web-app"}, // a local path
	} {
		r, err := api(t, base, c).GetMeWithResponse(ctx, &client.GetMeParams{})
		if err != nil || r.StatusCode() != 422 || !strings.Contains(string(r.Body), "invalid_repo") {
			t.Errorf("Hub-Repo %q: %v %d %s", c.Repo, err, r.StatusCode(), r.Body)
		}
	}
	dev, err := api(t, base, client.Credentials{}).CreateDevTokenWithResponse(ctx, client.DevTokenRequest{Email: "anna@acme.test"})
	if err != nil || dev.JSON201 == nil {
		t.Fatalf("sign in: %v", err)
	}
	if r, _ := api(t, base, client.Credentials{Token: agentToken(t, base, dev.JSON201.Token), Repo: "github.com/acme/infra"}).GetMeWithResponse(ctx, &client.GetMeParams{}); r.JSON200 == nil ||
		r.JSON200.Via == nil || r.JSON200.Via.Repo == nil {
		t.Errorf("Hub-Repo with an agent token: %d %s", r.StatusCode(), r.Body)
	}
}

// The owner chooses per runner whether its computer stays awake while a turn runs (#572): off by default, only a
// person changes it (not the agent), the runner reads it with its status report and says whether it holds the assertion.
func TestAnOwnerSetsARunnersKeepAwakeAndTheRunnerReportsKeepingAwake(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	runner, priv := registerRunner(t, anna, "laptop")
	other, _ := registerRunner(t, anna, "desktop")
	runnerAPI := runnerClient(t, base, runner.Id, priv)
	set := func(c *client.ClientWithResponses, id string, on bool) *client.SetRunnerSettingsResponse {
		r, err := c.SetRunnerSettingsWithResponse(ctx, id, &client.SetRunnerSettingsParams{IdempotencyKey: key()}, client.SetRunnerSettingsRequest{KeepAwake: &on})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	if runner.KeepAwake || runner.KeepingAwake {
		t.Fatalf("a new runner keeps awake by default: %+v", runner)
	}
	if r := reportStatus(runnerAPI, client.RunnerPresenceIdle, nil, nil); r.JSON200 == nil || r.JSON200.KeepAwake || r.JSON200.KeepingAwake {
		t.Fatalf("the runner's first report: %s", r.Body)
	}

	// Another person's runner is not found, and so is a runner that doesn't exist.
	for _, id := range []string{runner.Id, "run_01jd7k6n9fexbr5q2w8y3zt4hr"} {
		if r := set(bob, id, true); r.StatusCode() != 404 {
			t.Errorf("bob setting %s: %d %s", id, r.StatusCode(), r.Body)
		}
	}
	// The agent can't decide how its owner's computer is used (ADR-0027), nor can the runner itself.
	if r := set(runnerAPI, runner.Id, true); r.StatusCode() != 403 || r.ApplicationproblemJSONDefault == nil || r.ApplicationproblemJSONDefault.Code != "person_only" {
		t.Fatalf("the runner's own token setting it: %d %s", r.StatusCode(), r.Body)
	}

	stream := follow(t, anna, bootstrapSeq(t, anna))
	if r := set(anna, runner.Id, true); r.JSON200 == nil || !r.JSON200.KeepAwake || r.JSON200.KeepingAwake || r.JSON200.Id != runner.Id {
		t.Fatalf("set_runner_settings: %d %s", r.StatusCode(), r.Body)
	}
	if e := next(t, stream); e.Type != "runner.keep_awake_set" || e.Payload["runner_id"] != runner.Id || e.Payload["keep_awake"] != true {
		t.Fatalf("the event: %+v", e)
	}
	if r := set(anna, runner.Id, true); r.JSON200 == nil {
		t.Fatalf("setting it again: %d %s", r.StatusCode(), r.Body)
	}
	// Only the one runner changed, and the runner reads its setting from its status report.
	list, _ := anna.ListRunnersWithResponse(ctx, &client.ListRunnersParams{})
	if list.JSON200 == nil || len(list.JSON200.Data) != 2 || !list.JSON200.Data[0].KeepAwake || list.JSON200.Data[1].KeepAwake || list.JSON200.Data[1].Id != other.Id {
		t.Fatalf("list_runners: %s", list.Body)
	}
	if r := reportStatus(runnerAPI, client.RunnerPresenceIdle, nil, nil); r.JSON200 == nil || !r.JSON200.KeepAwake {
		t.Fatalf("the report answers with the setting: %s", r.Body)
	}

	// The daemon says it holds the assertion while a turn runs, and releases it; going offline releases it too.
	yes, no := true, false
	status := func(presence client.RunnerPresence, keeping *bool) *client.Runner {
		r, err := runnerAPI.ReportRunnerStatusWithResponse(ctx, &client.ReportRunnerStatusParams{IdempotencyKey: key()}, client.RunnerStatusRequest{Presence: presence, KeepingAwake: keeping})
		if err != nil || r.JSON200 == nil {
			t.Fatalf("report_runner_status: %v %s", err, r.Body)
		}
		return r.JSON200
	}
	if r := status(client.RunnerPresenceWorking, &yes); !r.KeepingAwake {
		t.Fatalf("keeping awake while it works: %+v", r)
	}
	if r := status(client.RunnerPresenceWorking, nil); !r.KeepingAwake {
		t.Fatalf("a report that doesn't say keeps what it said: %+v", r)
	}
	if r := status(client.RunnerPresenceIdle, &no); r.KeepingAwake || !r.KeepAwake {
		t.Fatalf("released when the turn ended: %+v", r)
	}
	status(client.RunnerPresenceWorking, &yes)
	if r := status(client.RunnerPresenceOffline, nil); r.KeepingAwake {
		t.Fatalf("an offline runner holds nothing: %+v", r)
	}
	if r := set(anna, runner.Id, false); r.JSON200 == nil || r.JSON200.KeepAwake {
		t.Fatalf("turning it off: %d %s", r.StatusCode(), r.Body)
	}
}
