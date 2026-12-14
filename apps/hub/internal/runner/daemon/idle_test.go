package daemon_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The daemon ends the idle sessions its own runner started once they are past FreshFor (#286), and nothing else.
func TestTheDaemonEndsOnlyItsOwnRunnersSessionsThatSatIdlePastFreshFor(t *testing.T) {
	t.Parallel()
	const mine, other = "run_mine", "run_other"
	ago := func(d time.Duration) time.Time { return time.Now().Add(-d) }
	holder := "hub-daemon@elsewhere/1"
	sessions := []client.ThreadSession{
		{Id: "ses_old_mine", ThreadId: "msg_1", State: client.ThreadSessionStateIdle, RunnerId: ptr(mine), UpdatedAt: ago(13 * time.Hour)},
		{Id: "ses_fresh_mine", ThreadId: "msg_2", State: client.ThreadSessionStateIdle, RunnerId: ptr(mine), UpdatedAt: ago(11 * time.Hour)},
		{Id: "ses_old_other", ThreadId: "msg_3", State: client.ThreadSessionStateIdle, RunnerId: ptr(other), UpdatedAt: ago(30 * time.Hour)},
		{Id: "ses_old_norunner", ThreadId: "msg_4", State: client.ThreadSessionStateIdle, UpdatedAt: ago(30 * time.Hour)},
		{Id: "ses_old_working", ThreadId: "msg_5", State: client.ThreadSessionStateWorking, RunnerId: ptr(mine), UpdatedAt: ago(30 * time.Hour)},
		{Id: "ses_old_waiting", ThreadId: "msg_6", State: client.ThreadSessionStateWaiting, RunnerId: ptr(mine), UpdatedAt: ago(30 * time.Hour)},
		{Id: "ses_old_held", ThreadId: "msg_7", State: client.ThreadSessionStateIdle, RunnerId: ptr(mine), Holder: &holder, UpdatedAt: ago(30 * time.Hour)},
	}
	var mu sync.Mutex
	released := map[string]map[string]any{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/thread-sessions"):
			_ = json.NewEncoder(w).Encode(map[string]any{"data": sessions, "next_cursor": nil})
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/release"):
			var body map[string]any
			b, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(b, &body)
			id := strings.Split(strings.TrimPrefix(r.URL.Path, "/v1/thread-sessions/"), "/")[0]
			mu.Lock()
			released[id] = body
			mu.Unlock()
			for _, s := range sessions {
				if s.Id == id {
					s.State = client.ThreadSessionStateEnded
					_ = json.NewEncoder(w).Encode(s)
				}
			}
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	api, err := client.NewClientWithResponses(srv.URL+"/v1", client.WithCredentials(client.Credentials{Token: "tok"}))
	if err != nil {
		t.Fatal(err)
	}

	runCleanup(t, daemon.Config{API: api, RunnerID: mine, FreshFor: 12 * time.Hour, Poll: time.Second, Recipe: daemon.ClaudeCode},
		func() bool { mu.Lock(); defer mu.Unlock(); return len(released) > 0 })

	mu.Lock()
	defer mu.Unlock()
	if len(released) != 1 || released["ses_old_mine"] == nil {
		t.Fatalf("released sessions: %v, want only ses_old_mine", released)
	}
	if b := released["ses_old_mine"]; b["state"] != "ended" || b["reason"] != "idle_timeout" {
		t.Fatalf("release body: %v", b)
	}
}
