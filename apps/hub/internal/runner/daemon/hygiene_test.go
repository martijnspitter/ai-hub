package daemon_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// sessionsAPI is a fake hub that serves list_thread_sessions in pages of 100 over the given threads, all working.
// With failPage2 the second page is a 500.
func sessionsAPI(t *testing.T, threads []string, failPage2 bool) (*client.ClientWithResponses, *atomic.Int32) {
	t.Helper()
	var page2 atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/thread-sessions") {
			http.NotFound(w, r)
			return
		}
		start := 0
		if after := r.URL.Query().Get("after"); after != "" {
			_, _ = fmt.Sscanf(after, "c%d", &start)
			page2.Add(1)
			if failPage2 {
				http.Error(w, "boom", http.StatusInternalServerError)
				return
			}
		}
		end := min(start+100, len(threads))
		data := []client.ThreadSession{}
		for _, th := range threads[start:end] {
			data = append(data, client.ThreadSession{Id: "ses_" + th, ThreadId: th, State: client.ThreadSessionStateWorking, UpdatedAt: time.Now()})
		}
		var next *string
		if end < len(threads) {
			c := fmt.Sprintf("c%d", end)
			next = &c
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data, "next_cursor": next})
	}))
	t.Cleanup(srv.Close)
	c, err := client.NewClientWithResponses(srv.URL+"/v1", client.WithCredentials(client.Credentials{Token: "tok"}))
	if err != nil {
		t.Fatal(err)
	}
	return c, &page2
}

// addWorktree makes a clean, merged worktree of home for the thread, where the daemon puts it.
func addWorktree(t *testing.T, home, root, thread string) string {
	t.Helper()
	sum := sha256.Sum256([]byte(home))
	name := regexp.MustCompile(`[^A-Za-z0-9._-]`).ReplaceAllString(filepath.Base(home), "_") + "-" + hex.EncodeToString(sum[:3]) + "-" + thread[len(thread)-8:]
	dir := filepath.Join(root, name)
	gitIn(t, home, "worktree", "add", "-q", "-b", "agent/"+thread[len(thread)-8:], dir)
	return dir
}

func runCleanup(t *testing.T, cfg daemon.Config, until func() bool) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); _ = daemon.New(cfg).Run(ctx) }()
	defer func() { cancel(); <-done }()
	eventually(t, "the daemon looked at the sessions", until)
	time.Sleep(500 * time.Millisecond)
}

func manyThreads(live string) []string {
	threads := make([]string, 0, 150)
	for i := range 149 {
		threads = append(threads, fmt.Sprintf("msg_other%08d", i))
	}
	return append(threads, live) // the 150th: page two
}

func TestCleanupSeesALiveSessionOnALaterPage(t *testing.T) {
	t.Parallel()
	home, root := gitRepo(t), realTempDir(t)
	live, gone := "msg_0000000liveone01", "msg_0000000finished1"
	api, page2 := sessionsAPI(t, manyThreads(live), false)
	liveDir, goneDir := addWorktree(t, home, root, live), addWorktree(t, home, root, gone)
	runCleanup(t, daemon.Config{API: api, Home: home, WorktreeRoot: root, Poll: time.Second, Recipe: daemon.ClaudeCode},
		func() bool { _, err := os.Stat(goneDir); return page2.Load() > 0 && os.IsNotExist(err) })
	if _, err := os.Stat(liveDir); err != nil {
		t.Fatalf("the worktree of a live session on page 2 was removed: %v", err)
	}
}

func TestCleanupDoesNothingWhenListingSessionsFailsPartWay(t *testing.T) {
	t.Parallel()
	home, root := gitRepo(t), realTempDir(t)
	live, other := "msg_0000000liveone01", "msg_0000000finished1"
	api, page2 := sessionsAPI(t, manyThreads(live), true)
	dirs := []string{addWorktree(t, home, root, live), addWorktree(t, home, root, other)}
	runCleanup(t, daemon.Config{API: api, Home: home, WorktreeRoot: root, Poll: time.Second, Recipe: daemon.ClaudeCode},
		func() bool { return page2.Load() > 0 })
	for _, d := range dirs {
		if _, err := os.Stat(d); err != nil {
			t.Fatalf("a worktree was removed although the session list was incomplete: %v", err)
		}
	}
}

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }

func (s *syncBuf) String() string { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

// ADR-0012: a command the harness was denied may hold a token; the daemon's log must not carry it.
func TestDeniedCommandsAreNeverLogged(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	cfg := r.config(daemon.ClaudeCode, `FAKE_HARNESS_STDOUT={"type":"result","permission_denials":[{"tool_name":"Bash","tool_input":{"command":"curl -H 'Authorization: Bearer ghp_0123456789abcdefghijklmnopqrstuvwxyz' https://example.test"}}]}`)
	cfg.Home, cfg.WorktreeRoot = gitRepo(t), realTempDir(t)
	cfg.ClaudePermissionMode = ""
	buf := &syncBuf{}
	cfg.Logger = slog.New(slog.NewTextHandler(buf, nil))
	run(t, cfg)
	dm(t, r.anna, "anna/agent", "Deploy it")
	eventually(t, "the denial was logged", func() bool { return strings.Contains(buf.String(), "denied commands") })
	if out := buf.String(); strings.Contains(out, "ghp_") || strings.Contains(out, "curl") {
		t.Fatalf("the log carries a denied command:\n%s", out)
	}
}
