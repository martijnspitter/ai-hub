package server_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func reportUsage(c *client.ClientWithResponses, sessionID, holder string, body client.ReportThreadSessionUsageRequest) *client.ReportThreadSessionUsageResponse {
	body.Holder = holder
	r, _ := c.ReportThreadSessionUsageWithResponse(context.Background(), sessionID, &client.ReportThreadSessionUsageParams{IdempotencyKey: key()}, body)
	return r
}

func getUsage(t *testing.T, c *client.ClientWithResponses, params client.GetUsageParams) client.Usage {
	t.Helper()
	r, err := c.GetUsageWithResponse(context.Background(), &params)
	if err != nil || r.JSON200 == nil {
		t.Fatalf("get_usage: %v %s", err, r.Body)
	}
	return *r.JSON200
}

// The daemon reports what each turn used; the hub sums it per day, session, swarm and agent, and only ever holds
// numbers (#297, ADR-0012).
func TestUsageIsSummedPerSessionSwarmAndDayAndHoldsNoContent(t *testing.T) {
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	pool := openPool(t, databaseURL)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	createChannel(t, anna, "dev")
	t1 := post(t, anna, "dev", "@anna/agent first")
	t2 := post(t, anna, "dev", "@anna/agent second")
	s1 := startSession(t, annasAgent, t1.Id, "claude-code", "r1", "daemon-1")
	s2 := startSession(t, annasAgent, t2.Id, "pi", "r2", "daemon-1")
	swarm := "swm_01jd7k6n9fexbr5q2w8y3zt4hs"
	// The daemon reports with its runner's token (x-runner-only), never an agent's or a session's.
	annasRunner, annasKey := registerRunner(t, anna, "annas-mbp")
	annasDaemon := runnerClient(t, base, annasRunner.Id, annasKey)
	bobsRunner, bobsKey := registerRunner(t, bob, "bobs-mbp")
	bobsDaemon := runnerClient(t, base, bobsRunner.Id, bobsKey)

	// Claude Code reports a cost, pi doesn't: a missing number is missing, never a zero.
	for _, r := range []*client.ReportThreadSessionUsageResponse{
		reportUsage(annasDaemon, s1.Id, "daemon-1", client.ReportThreadSessionUsageRequest{
			Model: ptr("claude-sonnet-4-5"), InputTokens: ptr(int64(1000)), OutputTokens: ptr(int64(200)), CacheReadTokens: ptr(int64(5000)), CacheWriteTokens: ptr(int64(300)), CostUsd: ptr(0.25),
		}),
		reportUsage(annasDaemon, s1.Id, "daemon-1", client.ReportThreadSessionUsageRequest{
			Model: ptr("claude-sonnet-4-5"), InputTokens: ptr(int64(500)), OutputTokens: ptr(int64(100)), CostUsd: ptr(0.125), SwarmId: &swarm,
		}),
		reportUsage(annasDaemon, s2.Id, "daemon-1", client.ReportThreadSessionUsageRequest{
			Model: ptr("claude-opus-5-5"), InputTokens: ptr(int64(40)), OutputTokens: ptr(int64(60)), SwarmId: &swarm,
		}),
	} {
		if r.StatusCode() != 204 {
			t.Fatalf("report_thread_session_usage: %d %s", r.StatusCode(), r.Body)
		}
	}

	u := getUsage(t, annasAgent, client.GetUsageParams{})
	if tot := u.Total; tot.Turns != 3 || tot.InputTokens != 1540 || tot.OutputTokens != 360 || tot.CacheReadTokens != 5000 || tot.CacheWriteTokens != 300 || tot.CostUsd != 0.375 || tot.TurnsWithoutCost != 1 {
		t.Fatalf("total: %+v", tot)
	}
	if len(u.ByDay) != 1 || u.ByDay[0].Turns != 3 || u.ByDay[0].Day.Format("2006-01-02") != time.Now().UTC().Format("2006-01-02") {
		t.Fatalf("by_day: %+v", u.ByDay)
	}
	bySession := map[string]client.UsageSession{}
	for _, s := range u.BySession {
		bySession[s.SessionId] = s
	}
	if len(bySession) != 2 || bySession[s1.Id].Turns != 2 || bySession[s1.Id].InputTokens != 1500 || bySession[s1.Id].Harness != "claude-code" ||
		bySession[s1.Id].ThreadId != t1.Id || bySession[s2.Id].Turns != 1 || bySession[s2.Id].TurnsWithoutCost != 1 || bySession[s2.Id].CostUsd != 0 {
		t.Fatalf("by_session: %+v", u.BySession)
	}
	if len(u.BySwarm) != 1 || u.BySwarm[0].SwarmId != swarm || u.BySwarm[0].Turns != 2 || u.BySwarm[0].InputTokens != 540 || u.BySwarm[0].CostUsd != 0.125 || u.BySwarm[0].TurnsWithoutCost != 1 {
		t.Fatalf("by_swarm: %+v", u.BySwarm)
	}
	// One swarm only, and a window with nothing in it.
	if one := getUsage(t, annasAgent, client.GetUsageParams{SwarmId: &swarm}); one.Total.Turns != 2 || len(one.BySession) != 2 {
		t.Fatalf("one swarm: %+v", one)
	}
	past := time.Now().Add(-48 * time.Hour)
	before := time.Now().Add(-24 * time.Hour)
	if none := getUsage(t, annasAgent, client.GetUsageParams{Since: &past, Until: &before}); none.Total.Turns != 0 || len(none.ByDay) != 0 {
		t.Fatalf("an empty window: %+v", none)
	}
	// The owner reads their agent's numbers, nobody else's.
	if got := getUsage(t, anna, client.GetUsageParams{}); got.Total.Turns != 3 {
		t.Fatalf("the owner's view: %+v", got.Total)
	}
	if got := getUsage(t, bob, client.GetUsageParams{}); got.Total.Turns != 0 {
		t.Fatalf("bob sees anna's agent's usage: %+v", got.Total)
	}

	// Who may report: the holder, an agent, for its own session.
	if r := reportUsage(annasDaemon, s1.Id, "daemon-2", client.ReportThreadSessionUsageRequest{InputTokens: ptr(int64(1))}); r.StatusCode() != 409 || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "thread_session_held" {
		t.Fatalf("another holder reporting: %d %s", r.StatusCode(), r.Body)
	}
	for name, c := range map[string]*client.ClientWithResponses{"a person": anna, "a plain agent token": annasAgent} {
		if r := reportUsage(c, s1.Id, "daemon-1", client.ReportThreadSessionUsageRequest{InputTokens: ptr(int64(1))}); r.StatusCode() != 403 || r.ApplicationproblemJSONDefault == nil || r.ApplicationproblemJSONDefault.Code != "runner_only" {
			t.Fatalf("%s reporting: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	if r := reportUsage(bobsDaemon, s1.Id, "daemon-1", client.ReportThreadSessionUsageRequest{InputTokens: ptr(int64(1))}); r.StatusCode() != 404 {
		t.Fatalf("bob's agent reporting on anna's agent's session: %d %s", r.StatusCode(), r.Body)
	}
	// Numbers only: text in the model, a made-up swarm id or a negative number is refused …
	for name, body := range map[string]client.ReportThreadSessionUsageRequest{
		"a sentence as the model": {Model: ptr("please refactor the billing module")},
		"a path as the model":     {Model: ptr("../../etc/passwd\n")},
		"a swarm that isn't one":  {SwarmId: ptr("the billing job")},
		"negative tokens":         {InputTokens: ptr(int64(-1))},
		"a negative cost":         {CostUsd: ptr(-0.5)},
	} {
		if r := reportUsage(annasDaemon, s1.Id, "daemon-1", body); r.StatusCode() != 400 && r.StatusCode() != 422 {
			t.Errorf("%s: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	// … and a field with content is dropped: the request has nowhere to put a prompt, an output or a file name, so
	// the turn counts for its one number and nothing else is kept.
	raw := `{"holder":"daemon-1","input_tokens":1,"prompt":"refactor billing","output":"here is the diff","files":["billing/invoice.go"]}`
	rr, err := annasAgent.ReportThreadSessionUsageWithBodyWithResponse(ctx, s1.Id, &client.ReportThreadSessionUsageParams{IdempotencyKey: key()}, "application/json", strings.NewReader(raw))
	if err != nil || rr.StatusCode() >= 500 {
		t.Fatalf("a usage report with content fields: %v %d %s", err, rr.StatusCode(), rr.Body)
	}
	counted := int64(0)
	if rr.StatusCode() == 204 {
		counted = 1
	}

	// What the hub stored: usage events carry numbers, ids and a model identifier, and nothing else.
	rows, err := pool.Query(ctx, `SELECT payload::text FROM events WHERE type = 'thread_session.usage_reported'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var payload string
		if err := rows.Scan(&payload); err != nil {
			t.Fatal(err)
		}
		n++
		for _, content := range []string{"refactor", "diff", "invoice.go", "billing", "prompt", "passwd"} {
			if strings.Contains(payload, content) {
				t.Errorf("usage event holds %q: %s", content, payload)
			}
		}
	}
	if n != 3+int(counted) {
		t.Fatalf("%d usage events, want %d", n, 3+counted)
	}

	// A rebuild replays the events into the same numbers.
	before2 := getUsage(t, annasAgent, client.GetUsageParams{})
	admin, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	if r := rebuild(t, admin, "sessions"); r.StatusCode() != 200 && r.StatusCode() != 202 && r.StatusCode() != 204 {
		t.Fatalf("rebuild: %d %s", r.StatusCode(), r.Body)
	}
	if after := getUsage(t, annasAgent, client.GetUsageParams{}); after.Total != before2.Total || len(after.BySession) != len(before2.BySession) {
		t.Fatalf("after a rebuild: %+v, before %+v", after.Total, before2.Total)
	}
}
