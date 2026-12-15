package daemon

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// How many sub-agents run at once on this machine (#770): --max-sub-agents when given, else the owner's swarm setting,
// read live; never a number of the hub's own.

// limitRig is a daemon whose hub answers get_swarm_settings with max_sub_agents (or 500 while that is 0 and down is set).
func limitRig(t *testing.T, flag int) (d *Daemon, setting *atomic.Int64, down *atomic.Bool, asked *atomic.Int64) {
	t.Helper()
	setting, down, asked = new(atomic.Int64), new(atomic.Bool), new(atomic.Int64)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		if down.Load() {
			http.Error(w, "down", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		n := setting.Load()
		_, _ = fmt.Fprintf(w, `{"model":"","sub_agent_model":"","max_sub_agents":%d,"hub_max_sub_agents":%d}`, n, n)
	}))
	t.Cleanup(srv.Close)
	api, err := client.NewClientWithResponses(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	d = New(Config{Recipe: Pi, API: api, MaxSubAgents: flag, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	return d, setting, down, asked
}

func TestTheSubAgentLimitFollowsTheOwnersSettingLive(t *testing.T) {
	t.Parallel()
	d, setting, _, _ := limitRig(t, 0)
	ctx := context.Background()
	setting.Store(4)
	if got := d.subAgentLimit(ctx); got != 4 {
		t.Fatalf("limit = %d, want the setting, 4", got)
	}
	setting.Store(6) // the owner raises it in the web: the next look sees it, no restart
	if got := d.subAgentLimit(ctx); got != 6 {
		t.Fatalf("limit = %d, want the raised setting, 6", got)
	}
	setting.Store(64) // the hub caps nothing
	if got := d.subAgentLimit(ctx); got != 64 {
		t.Fatalf("limit = %d, want 64", got)
	}
}

func TestTheFlagOrEnvironmentWinsForThisMachine(t *testing.T) {
	t.Parallel()
	d, setting, _, asked := limitRig(t, 2)
	setting.Store(6)
	if got := d.subAgentLimit(context.Background()); got != 2 {
		t.Fatalf("limit = %d, want the flag's 2", got)
	}
	if asked.Load() != 0 {
		t.Fatalf("the hub was asked %d times although the flag decides", asked.Load())
	}
}

func TestTheSubAgentLimitKeepsTheLastNumberWhenTheHubCantBeAsked(t *testing.T) {
	t.Parallel()
	d, setting, down, _ := limitRig(t, 0)
	ctx := context.Background()
	down.Store(true)
	if got := d.subAgentLimit(ctx); got != 4 {
		t.Fatalf("limit = %d, want the default 4 before it was ever read", got)
	}
	setting.Store(8)
	down.Store(false)
	if got := d.subAgentLimit(ctx); got != 8 {
		t.Fatalf("limit = %d, want 8", got)
	}
	down.Store(true)
	if got := d.subAgentLimit(ctx); got != 8 {
		t.Fatalf("limit = %d, want the last number, 8", got)
	}
}

func TestSubAgentsAreTakenUpToTheLimitAndAFinishedOneMakesRoom(t *testing.T) {
	t.Parallel()
	d, _, _, _ := limitRig(t, 0)
	for i := range 6 {
		if !d.reserveSubAgent(6) {
			t.Fatalf("sub-agent %d refused under a limit of 6", i+1)
		}
	}
	if d.reserveSubAgent(6) {
		t.Fatal("a seventh sub-agent was taken under a limit of 6")
	}
	if !d.reserveSubAgent(7) { // the owner raised it: one more at once
		t.Fatal("a seventh sub-agent refused after the limit was raised to 7")
	}
	d.releaseSubAgent()
	d.releaseSubAgent()
	if !d.reserveSubAgent(6) {
		t.Fatal("a finished sub-agent made no room")
	}
}
