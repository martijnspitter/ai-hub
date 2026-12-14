package daemon_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// recordingViewer is a viewer that opens nothing: it records what it was asked, and says it focused the app.
type recordingViewer struct {
	mu     sync.Mutex
	opened []daemon.View
}

func (*recordingViewer) Name() string { return daemon.ViewerRex }

func (r *recordingViewer) Open(_ context.Context, v daemon.View) (daemon.ViewOutcome, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.opened = append(r.opened, v)
	return daemon.ViewOutcome{Focused: true, Notice: "Opened in Rex: AI Hub"}, nil
}

func (r *recordingViewer) views() []daemon.View {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]daemon.View{}, r.opened...)
}

// The owner's "Watch live" reaches the daemon that ran the session within its poll, once, and the hub is told how it went.
// Without a viewer on the machine the hub refuses the request (nothing is opened).
func TestWatchLiveOpensTheViewOnTheMachineThatRanTheSessionOnce(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	cfg, runnerID := runnerDaemon(t, r, "laptop")
	viewer := &recordingViewer{}
	var viewers []daemon.Viewer // found at each report
	var mu sync.Mutex
	cfg.Viewers = func(context.Context) []daemon.Viewer { mu.Lock(); defer mu.Unlock(); return viewers }
	cfg.StatusEvery, cfg.ViewPoll = 100*time.Millisecond, 50*time.Millisecond
	createDev(t, r.anna)
	run(t, cfg)

	thread := channelThread(t, r.anna, "dev", "@anna/agent Fix the flaky sync test\nwith a second line")
	var session client.ThreadSession
	eventually(t, "the turn's session", func() bool {
		list := sessions(t, r.anna, thread.ThreadId)
		if len(list) == 0 {
			return false
		}
		session = list[0]
		return session.RunnerId != nil && *session.RunnerId == runnerID
	})
	open := func() *client.OpenSessionViewResponse {
		resp, err := r.anna.OpenSessionViewWithResponse(context.Background(), session.Id, &client.OpenSessionViewParams{IdempotencyKey: uuid.NewString()})
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}

	// No Rex: the runner reports no viewer, and the request is refused.
	eventually(t, "the runner reports no viewer", func() bool {
		list, _ := r.anna.ListRunnersWithResponse(context.Background(), &client.ListRunnersParams{})
		return list.JSON200 != nil && len(list.JSON200.Data) == 1 && list.JSON200.Data[0].Presence != client.RunnerPresenceOffline
	})
	if resp := open(); resp.StatusCode() != 409 || !strings.Contains(string(resp.Body), "runner_cannot_open_views") {
		t.Fatalf("without a viewer: %d %s", resp.StatusCode(), resp.Body)
	}

	// Rex appears: the next inventory report says so, with nothing configured.
	mu.Lock()
	viewers = []daemon.Viewer{viewer}
	mu.Unlock()
	var asked *client.OpenSessionViewResponse
	eventually(t, "the hub offers the view", func() bool {
		if asked = open(); asked.JSON202 != nil {
			return true
		}
		return false
	})
	eventually(t, "the view is opened", func() bool { return len(viewer.views()) == 1 })
	if v := viewer.views()[0]; v.SessionID != session.Id || v.Label != "@anna/agent Fix the flaky sync test" {
		t.Fatalf("opened %+v", v)
	}
	eventually(t, "the hub knows it", func() bool {
		list, _ := r.anna.OpenSessionViewWithResponse(context.Background(), session.Id, &client.OpenSessionViewParams{IdempotencyKey: uuid.NewString()})
		return list.JSON202 != nil && list.JSON202.Id != asked.JSON202.Id // answered: a new request, not the waiting one
	})
	// Only the requests made: the first is opened once, the second (made while checking) once more.
	eventually(t, "the second request is opened", func() bool { return len(viewer.views()) == 2 })
	time.Sleep(300 * time.Millisecond)
	if n := len(viewer.views()); n != 2 {
		t.Fatalf("%d views for 2 requests", n)
	}

	// Rex goes away: the report says none, and the hub refuses again.
	mu.Lock()
	viewers = nil
	mu.Unlock()
	eventually(t, "the hub stops offering it", func() bool { return open().StatusCode() == 409 })
}
