package daemon_test

import (
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func usageOf(t *testing.T, c *client.ClientWithResponses) client.Usage {
	t.Helper()
	r, err := c.GetUsageWithResponse(context.Background(), &client.GetUsageParams{})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("get_usage: %v %s", err, r.Body)
	}
	return *r.JSON200
}

// After a turn the daemon reports what it used: pi's event stream (talk mode) is summed, and nothing the harness said
// (the prompt, the tool output, the answer) reaches the hub or the daemon's log (#297, ADR-0012).
func TestADaemonReportsAPiTurnsUsageAndNoContent(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	line := `{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"SECRET-ANSWER about the billing module"}],"model":"claude-opus-5-5",` +
		`"usage":{"input":1200,"output":80,"cacheRead":900,"cacheWrite":300,"cost":{"total":0.0095}},"stopReason":"stop"}}`
	cfg := r.config(daemon.Pi, "FAKE_HARNESS_STDOUT="+line)
	buf := &syncBuf{}
	cfg.Logger = slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	run(t, cfg)
	dm(t, r.anna, "anna/agent", "Explain the billing module")
	eventually(t, "the turn's usage was reported", func() bool { return usageOf(t, r.anna).Total.Turns == 1 })

	u := usageOf(t, r.anna)
	if u.Total.InputTokens != 1200 || u.Total.OutputTokens != 80 || u.Total.CacheReadTokens != 900 || u.Total.CacheWriteTokens != 300 || u.Total.CostUsd != 0.0095 || u.Total.TurnsWithoutCost != 0 {
		t.Fatalf("total: %+v", u.Total)
	}
	if len(u.BySession) != 1 || u.BySession[0].Harness != "pi" || len(u.BySwarm) != 0 {
		t.Fatalf("by session: %+v, by swarm: %+v", u.BySession, u.BySwarm)
	}
	if strings.Contains(buf.String(), "SECRET") {
		t.Fatalf("the log carries what the harness said:\n%s", buf.String())
	}
}

// Claude Code's work-mode result carries the cost: reported with the model, and the result's text stays behind.
func TestADaemonReportsClaudeCodesCostAndModel(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	cfg := r.config(daemon.ClaudeCode, `FAKE_HARNESS_STDOUT={"type":"result","result":"SECRET-ANSWER","total_cost_usd":0.42,"usage":{"input_tokens":81000,"output_tokens":6400,"cache_read_input_tokens":120000,"cache_creation_input_tokens":9000},"modelUsage":{"claude-sonnet-4-5":{"costUSD":0.42}}}`)
	cfg.Home, cfg.WorktreeRoot = gitRepo(t), realTempDir(t)
	cfg.ClaudePermissionMode = ""
	run(t, cfg)
	dm(t, r.anna, "anna/agent", "Deploy it")
	eventually(t, "the turn's usage was reported", func() bool { return usageOf(t, r.anna).Total.Turns == 1 })
	if u := usageOf(t, r.anna); u.Total.CostUsd != 0.42 || u.Total.InputTokens != 81000 || u.Total.CacheReadTokens != 120000 || u.BySession[0].Harness != "claude-code" {
		t.Fatalf("%+v", u)
	}
}

// A harness that says nothing reports nothing: no turn is counted with zeros.
func TestAHarnessThatReportsNothingReportsNoUsage(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	cfg := r.config(daemon.Pi, "FAKE_HARNESS_STDOUT=done.")
	run(t, cfg)
	dm(t, r.anna, "anna/agent", "Hello")
	eventually(t, "the agent answered", func() bool {
		ts := r.turns(t)
		return len(ts) == 1 && !ts[0].End.IsZero()
	})
	if u := usageOf(t, r.anna); u.Total.Turns != 0 {
		t.Fatalf("%+v", u.Total)
	}
}

// A sub-agent's turn is reported with its swarm, and the swarm's numbers match what the swarm shows for its sub-agent.
func TestASubAgentsUsageIsReportedPerSwarmAndMatchesSwarmStatus(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	cfg := r.config(daemon.ClaudeCode, "FAKE_HARNESS_SWARM=start",
		`FAKE_HARNESS_STDOUT={"type":"result","total_cost_usd":0.25,"usage":{"input_tokens":1000,"output_tokens":200}}`)
	cfg.Home, cfg.WorktreeRoot, cfg.SwarmPoll = gitRepo(t), realTempDir(t), 50*time.Millisecond
	swarm, _ := leadASwarm(t, r, cfg)
	eventually(t, "the sub-agent was reported done", func() bool { return swarmOf(t, r.anna, swarm.Id).SubAgents[0].State == client.SubAgentStateDone })
	eventually(t, "the swarm's usage was reported", func() bool { return len(usageOf(t, r.anna).BySwarm) == 1 })

	sub := swarmOf(t, r.anna, swarm.Id).SubAgents[0]
	u := usageOf(t, r.anna)
	if u.BySwarm[0].SwarmId != swarm.Id || u.BySwarm[0].Turns != 1 || sub.CostUsd == nil || u.BySwarm[0].CostUsd != *sub.CostUsd ||
		sub.InputTokens == nil || u.BySwarm[0].InputTokens != int64(*sub.InputTokens) {
		t.Fatalf("by swarm %+v, the sub-agent's status: cost %v, in %v", u.BySwarm, sub.CostUsd, sub.InputTokens)
	}
	// The lead's own turn counts for the agent and its session, not for the swarm.
	if u.Total.Turns < 2 {
		t.Fatalf("total: %+v", u.Total)
	}
}
