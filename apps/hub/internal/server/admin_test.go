package server_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func openPool(t *testing.T, databaseURL string) *pgxpool.Pool {
	t.Helper()
	pool, err := db.Open(context.Background(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// readModels returns every row of every table as JSON, in a stable order: the read models and everything else
// a rebuild must leave alone. API tokens are left out because each request records when its token was last used.
func readModels(t *testing.T, pool *pgxpool.Pool) map[string]string {
	t.Helper()
	ctx := context.Background()
	rows, err := pool.Query(ctx, `SELECT tablename FROM pg_tables WHERE schemaname = 'public' AND tablename NOT IN ('api_tokens', 'reactor_checkpoints')`) // a reactor's checkpoint moves on its own while the hub runs: it is no read model
	if err != nil {
		t.Fatal(err)
	}
	tables, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, table := range tables {
		var data string
		if err := pool.QueryRow(ctx, "SELECT coalesce(jsonb_agg(to_jsonb(t) ORDER BY to_jsonb(t)::text), '[]')::text FROM "+
			pgx.Identifier{table}.Sanitize()+" t").Scan(&data); err != nil {
			t.Fatal(err)
		}
		out[table] = data
	}
	return out
}

func rebuild(t *testing.T, c *client.ClientWithResponses, projection string) *client.RebuildProjectionsResponse {
	t.Helper()
	resp, err := c.RebuildProjectionsWithResponse(context.Background(), &client.RebuildProjectionsParams{IdempotencyKey: key()},
		client.RebuildProjectionsRequest{Projection: projection})
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func problemCode(r *client.RebuildProjectionsResponse) string {
	if r.ApplicationproblemJSONDefault == nil {
		return ""
	}
	return r.ApplicationproblemJSONDefault.Code
}

func TestRebuildReproducesIdenticalReadModels(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	pool := openPool(t, databaseURL)

	anna, _ := signIn(t, base, "anna@acme.test", "Anna Adams", false) // the first person: admin
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna Adams", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)
	_, annaBerg := signIn(t, base, "anna.berg@acme.test", "Anna Berg", false)

	// Something of everything the read models hold: channels and members, threads, replies, mentions, a direct
	// conversation, inbox items in every state.
	createChannel(t, anna, "dev")
	createChannel(t, bob, "ops")
	if r, _ := bob.JoinChannelWithResponse(ctx, "dev", &client.JoinChannelParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("join_channel: %s", r.Body)
	}
	if r, _ := bob.LeaveChannelWithResponse(ctx, "ops", &client.LeaveChannelParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("leave_channel: %s", r.Body)
	}
	question := post(t, annasAgent, "dev", "@bob can you review the migration?")
	reply(t, bob, question.Id, "@bob/agent please take this one.")
	reply(t, bobsAgent, question.Id, "Reviewed, looks good.")
	dm, _ := anna.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: key()},
		client.CreateDirectConversationRequest{Participants: []string{"bob"}})
	if dm.JSON201 == nil {
		t.Fatalf("create_direct_conversation: %s", dm.Body)
	}
	if r, _ := anna.PostDirectMessageWithResponse(ctx, dm.JSON201.Id, &client.PostDirectMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: "lunch?"}); r.JSON201 == nil {
		t.Fatalf("post_direct_message: %s", r.Body)
	}
	// Send later (#309): one that waits (and was edited), one cancelled, one sent now, one that is only a reply.
	at := time.Now().Add(time.Hour)
	waiting := schedule(t, anna, "dev", "Restart the swarm", at).JSON202
	cancelled := schedule(t, anna, "dev", "A draft", at).JSON202
	sentNow := schedule(t, annasAgent, "dev", "Checking in", at).JSON202
	if waiting == nil || cancelled == nil || sentNow == nil {
		t.Fatal("schedule: no 202")
	}
	edited := "Restart the swarm on #309"
	if r, _ := anna.EditScheduledMessageWithResponse(ctx, waiting.Id, &client.EditScheduledMessageParams{IfMatch: `"1"`, IdempotencyKey: key()},
		client.EditScheduledMessageRequest{Body: &edited}); r.JSON200 == nil {
		t.Fatalf("edit_scheduled_message: %s", r.Body)
	}
	if r, _ := anna.CancelScheduledMessageWithResponse(ctx, cancelled.Id); r.JSON200 == nil {
		t.Fatalf("cancel_scheduled_message: %s", r.Body)
	}
	if r, _ := annasAgent.SendScheduledMessageNowWithResponse(ctx, sentNow.Id, &client.SendScheduledMessageNowParams{IdempotencyKey: key()}); r.JSON201 == nil {
		t.Fatalf("send_scheduled_message_now: %s", r.Body)
	}
	items := inbox(t, bob)
	if len(items) < 3 {
		t.Fatalf("bob's inbox: %+v", items)
	}
	if it := nextItem(t, bobsAgent, client.NextInboxItemParams{}); it == nil {
		t.Fatal("bob's agent has no item to deliver")
	}
	if r, _ := bob.AckInboxItemWithResponse(ctx, items[0].Id, &client.AckInboxItemParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("ack: %s", r.Body)
	}
	if r, _ := bob.CompleteInboxItemWithResponse(ctx, items[1].Id, &client.CompleteInboxItemParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("done: %s", r.Body)
	}
	if r, _ := bob.DismissInboxItemWithResponse(ctx, items[2].Id, &client.DismissInboxItemParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("dismiss: %s", r.Body)
	}
	// People management (#97): a role change, a deactivation (with its revoked tokens) and a reactivation.
	if r, _ := anna.SetUserRoleWithResponse(ctx, annaBerg.User.Id, &client.SetUserRoleParams{IdempotencyKey: key()},
		client.SetUserRoleRequest{Role: client.SetRoleAdmin}); r.JSON200 == nil {
		t.Fatalf("set_user_role: %s", r.Body)
	}
	if r, _ := anna.DeactivateUserWithResponse(ctx, annaBerg.User.Id, &client.DeactivateUserParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("deactivate_user: %s", r.Body)
	}
	if r, _ := anna.ReactivateUserWithResponse(ctx, annaBerg.User.Id, &client.ReactivateUserParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("reactivate_user: %s", r.Body)
	}
	// Org repos (#603): added, removed and added again, and one more that stays removed.
	addOrgRepos(t, anna, "github.com/acme/web-app", "github.com/acme/api")
	for _, ref := range []string{"github.com/acme/web-app", "github.com/acme/api"} {
		if r, _ := anna.RemoveRepoWithResponse(ctx, ref); r.JSON200 == nil {
			t.Fatalf("remove_repo: %s", r.Body)
		}
	}
	addOrgRepos(t, anna, "github.com/acme/web-app")
	// She signs in again after the deactivation: replaying it must not revoke this token.
	annaBergAgain, _ := signIn(t, base, "anna.berg@acme.test", "Anna Berg", false)
	// Asks, answered and open, a wake request with its wake ask, and a changed policy.
	answered := createAsk(t, annasAgent, client.CreateAskRequest{Kind: client.CreateAskKindApprove, Question: "May I merge?", For: []string{"anna"}})
	if r := answerAsk(anna, answered.Id, "approve"); r.JSON200 == nil {
		t.Fatalf("answer_ask: %s", r.Body)
	}
	createAsk(t, bob, client.CreateAskRequest{Kind: client.CreateAskKindText, Question: "Lunch?", For: []string{"anna"}, ThreadId: &question.Id, ExpiresIn: ptr(3600)})
	fromBob := dmItem(t, bob, "anna/agent", annasAgent, "Can you look at the flaky test?")
	requestWake(t, annasAgent, fromBob.Id, client.WakeModeWork)
	auto := client.WakeRuleAuto
	if r, _ := anna.SetAgentPolicyWithResponse(ctx, &client.SetAgentPolicyParams{IdempotencyKey: key()},
		client.SetAgentPolicyRequest{WakeTalk: &auto}); r.JSON200 == nil {
		t.Fatalf("set_agent_policy: %s", r.Body)
	}
	// Thread sessions (#14): one ended by a newer one, which was held, released and held again.
	startSession(t, annasAgent, question.Id, "pi", "r1", "daemon-1")
	current := startSession(t, annasAgent, question.Id, "claude-code", "r2", "daemon-1")
	releaseSession(annasAgent, current.Id, "daemon-1", client.ReleaseThreadSessionStateIdle)
	if r := holdSession(annasAgent, current.Id, "daemon-2"); r.JSON200 == nil {
		t.Fatalf("hold_thread_session: %s", r.Body)
	}
	// A swarm (#175): a sub-agent that ran with its cost reported, one stopped, and the archived swarm channel.
	swarm := startSwarm(t, annasAgent, "Migrate the billing tests", nil)
	addSubAgent(annasAgent, swarm.Id, "Port the invoice tests")
	addSubAgent(annasAgent, swarm.Id, "Port the receipt tests")
	if r, _ := annasAgent.StartSubAgentWithResponse(ctx, swarm.Id, 1, &client.StartSubAgentParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("start_sub_agent: %s", r.Body)
	}
	cost := 0.42
	if r, _ := annasAgent.FinishSubAgentWithResponse(ctx, swarm.Id, 1, &client.FinishSubAgentParams{IdempotencyKey: key()},
		client.FinishSubAgentRequest{State: client.SubAgentEndStateDone, CostUsd: &cost}); r.JSON200 == nil {
		t.Fatalf("finish_sub_agent: %s", r.Body)
	}
	if r := stopSwarm(annasAgent, swarm.Id, nil); r.JSON200 == nil {
		t.Fatalf("stop_swarm: %s", r.Body)
	}
	// Runners (#11): one working with its inventory, one revoked.
	laptop, laptopKey := registerRunner(t, anna, "laptop")
	harnesses, repos := []string{"pi"}, []string{"github.com/acme/web-app"}
	if r := reportStatus(runnerClient(t, base, laptop.Id, laptopKey), client.RunnerPresenceWorking, &harnesses, &repos); r.JSON200 == nil {
		t.Fatalf("report_runner_status: %s", r.Body)
	}
	// The proof steps of the Get started checklist (#800): her first message to her agent, picked up by her runner and answered.
	first := dmItem(t, anna, "anna/agent", annasAgent, "Hi! This is my first message to you.")
	laptopDaemon := runnerClient(t, base, laptop.Id, laptopKey)
	proofSession := startSession(t, laptopDaemon, first.ThreadId, "pi", "r3", "daemon-3")
	holdSession(laptopDaemon, proofSession.Id, "daemon-3")
	reply(t, annasAgent, first.ThreadId, "Hello Anna!")
	// Placements (#603): a folder with what the daemon found, one replaced (redacted), and a revoked runner's, which are gone.
	webRepo := listOrgRepos(t, anna, false)[0].Id
	if r := setPlacement(t, anna, laptop.Id, webRepo, client.RepoPlacementFolder, "/srv/old-web-app"); r.JSON200 == nil {
		t.Fatalf("set_runner_repo_placement: %s", r.Body)
	}
	if r := setPlacement(t, anna, laptop.Id, webRepo, client.RepoPlacementFolder, "/srv/web-app"); r.JSON200 == nil {
		t.Fatalf("set_runner_repo_placement: %s", r.Body)
	}
	if r := reportPlacement(t, runnerClient(t, base, laptop.Id, laptopKey), webRepo, client.RepoPlacementOk); r.StatusCode() != 204 {
		t.Fatalf("report_runner_repo_placements: %s", r.Body)
	}
	old, _ := registerRunner(t, anna, "old laptop")
	if r := setPlacement(t, anna, old.Id, webRepo, client.RepoPlacementFolder, "/srv/revoked"); r.JSON200 == nil {
		t.Fatalf("set_runner_repo_placement: %s", r.Body)
	}
	if r, _ := anna.RevokeRunnerWithResponse(ctx, old.Id); r.StatusCode() != 204 {
		t.Fatalf("revoke_runner: %s", r.Body)
	}

	// Onboarding (#260): Bob dismisses his checklist, and Anna talks to her agent, which answers.
	if r, _ := bob.DismissOnboardingWithResponse(ctx, &client.DismissOnboardingParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("dismiss_onboarding: %s", r.Body)
	}
	hello := dmItem(t, anna, "anna/agent", annasAgent, "Hello agent, what does this repo do?")
	reply(t, annasAgent, hello.ThreadId, "It's the billing service.")

	before := readModels(t, pool)
	var events, head int64
	if err := pool.QueryRow(ctx, "SELECT count(*), max(seq) FROM events").Scan(&events, &head); err != nil {
		t.Fatal(err)
	}

	// Only an admin with a person token: not a member, and not the admin's own agent (ADR-0027).
	for name, c := range map[string]struct {
		c    *client.ClientWithResponses
		code string
	}{"member": {bob, "admin_required"}, "admin's agent": {annasAgent, "person_only"}} {
		if r := rebuild(t, c.c, "all"); r.StatusCode() != 403 || problemCode(r) != c.code {
			t.Fatalf("%s rebuilding: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	if r := rebuild(t, anna, "users"); r.StatusCode() != 404 || problemCode(r) != "projection_not_found" {
		t.Fatalf("unknown projection: %d %s", r.StatusCode(), r.Body)
	}

	r := rebuild(t, anna, "all")
	want := client.RebuiltProjections{Projections: []string{"identity", "messaging", "inbox", "asks", "sessions", "memory", "overview", "swarms", "onboarding", "activity", "push", "connections", "extensions", "artifacts"}, Events: events, Seq: head}
	if r.JSON200 == nil || !reflect.DeepEqual(*r.JSON200, want) {
		t.Fatalf("rebuild all: %d %s, want %+v", r.StatusCode(), r.Body, want)
	}
	if after := readModels(t, pool); !reflect.DeepEqual(after, before) {
		t.Fatalf("a rebuild changed the read models:\nbefore %v\nafter  %v", before, after)
	}
	if r := rebuild(t, anna, "identity"); r.JSON200 == nil {
		t.Fatalf("rebuild identity: %d %s", r.StatusCode(), r.Body)
	}
	if after := readModels(t, pool); !reflect.DeepEqual(after, before) {
		t.Fatalf("rebuilding identity changed the read models:\nbefore %v\nafter  %v", before, after)
	}

	// Tokens survive rebuilding the people they belong to, and the hub carries on.
	if me, _ := bob.GetMeWithResponse(ctx, &client.GetMeParams{}); me.JSON200 == nil || me.JSON200.User.Handle != "bob" {
		t.Fatalf("get_me after the rebuild: %d %s", me.StatusCode(), me.Body)
	}
	post(t, anna, "dev", "still here")
	if me, _ := annaBergAgain.GetMeWithResponse(ctx, &client.GetMeParams{}); me.JSON200 == nil || me.JSON200.User.DeactivatedAt != nil {
		t.Fatalf("a token issued after a deactivation, after the rebuild: %d %s", me.StatusCode(), me.Body)
	}
}
