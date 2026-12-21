package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/secretbox"
)

const (
	openCommitSHA   = "4e1c9d2a7b8f0123456789abcdef0123456789ab"
	openCommitShort = "4e1c9d2"
)

// githubWithACommit stands in for GitHub's API: it issues an installation token and knows one commit of acme/web-app (the same answer
// for the short sha and the full one), counting how often the commit is read.
func githubWithACommit(t *testing.T, reads *atomic.Int32) string {
	t.Helper()
	commit, _ := json.Marshal(map[string]any{
		"sha": openCommitSHA, "commit": map[string]any{"message": "Retry with capped backoff\n\nBody."}, "parents": []map[string]string{{"sha": "9f8e7d6c5b4a39281706f5e4d3c2b1a098765432"}},
		"files": []map[string]any{{"filename": "src/retry.go", "status": "modified", "additions": 1, "deletions": 1, "patch": "@@ -1 +1 @@\n-a\n+b"}},
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost: // the installation token
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"token":"fake-installation-token","expires_at":"2030-01-01T00:00:00Z"}`)
		case r.URL.Path == "/repos/acme/web-app/commits/"+openCommitShort || r.URL.Path == "/repos/acme/web-app/commits/"+openCommitSHA:
			reads.Add(1)
			_, _ = w.Write(commit)
		default:
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestDiffOpenOpensTheDiffOfACommitTheThreadLinks(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	setenv(t, "HUB_CONFIG_DIR", dir)
	key, err := secretbox.Generate("k1")
	if err != nil {
		t.Fatal(err)
	}
	var reads atomic.Int32
	github := githubWithACommit(t, &reads)
	setenv(t, "HUB_SERVER", startHubOptions(t, func(c *config.Config) { c.Secrets.MasterKey, c.Secrets.GitHubAPIURL = secretbox.Format(key), github }))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, _, errOut := run(t, "channels", "create", "dev"); code != ExitOK {
		t.Fatalf("channels create: %s", errOut)
	}
	code, out, errOut := run(t, "--json", "post", "dev", "Fixed in https://github.com/acme/web-app/commit/"+openCommitShort)
	if code != ExitOK {
		t.Fatalf("post: %s", errOut)
	}
	thread := between(out, `"thread_id":"`, `"`)

	// Without a connection the hub says so, and what to do instead.
	if code, _, errOut := run(t, "diff", "open", thread, "acme/web-app@"+openCommitShort); code != ExitConflict || !strings.Contains(errOut, "github_not_connected") || !strings.Contains(errOut, "hub diff post --commit") {
		t.Fatalf("without a connection: %d %q", code, errOut)
	}

	keyFile, secretFile := filepath.Join(dir, "app.pem"), filepath.Join(dir, "secret.txt")
	if err := os.WriteFile(keyFile, generatedPEM(t), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(secretFile, []byte(fakeSecret+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, out, errOut := runAtTerminal(t, "yes\n", "admin", "connections", "create", "github", "--app-id", "123456", "--installation-id", "7890123", "--private-key-file", keyFile, "--webhook-secret-file", secretFile); code != ExitOK {
		t.Fatalf("create connection: %d %q %q", code, out, errOut)
	}

	// Every way of writing the commit opens the same diff, which the hub fetched once.
	var id string
	for _, link := range []string{"https://github.com/acme/web-app/commit/" + openCommitShort, "acme/web-app@" + openCommitShort, openCommitShort, "acme/web-app@" + openCommitSHA} {
		code, out, errOut := run(t, "diff", "open", thread, link)
		if link == openCommitShort { // a bare sha needs a repo the thread doesn't have: the hub says so
			if code != ExitUsage || !strings.Contains(errOut, "invalid_commit_link") {
				t.Fatalf("a bare sha: %d %q", code, errOut)
			}
			continue
		}
		if code != ExitOK || !strings.Contains(out, "Retry with capped backoff") || !strings.Contains(out, "open: ") || !strings.Contains(out, "/threads/"+thread+"/diff/art_") {
			t.Fatalf("hub diff open %s: %d %q %q", link, code, out, errOut)
		}
		got := regexp.MustCompile(`art_[0-9a-z]+`).FindString(out)
		if id != "" && got != id {
			t.Fatalf("another diff for %s: %s, was %s", link, got, id)
		}
		id = got
	}
	if reads.Load() != 1 {
		t.Fatalf("GitHub was asked for the commit %d times", reads.Load())
	}
	if code, out, _ := run(t, "--json", "diff", "open", thread, "acme/web-app@"+openCommitShort); code != ExitOK || !strings.Contains(out, `"id":"`+id+`"`) || !strings.Contains(out, `"versions"`) {
		t.Fatalf("--json: %d %q", code, out)
	}
	// The overview lists the commit with its title and its diff.
	if code, out, _ := run(t, "read", thread, "--overview"); code != ExitOK || !strings.Contains(out, "acme/web-app@4e1c9d2 commit, diff "+id+" Retry with capped backoff") {
		t.Fatalf("overview: %d %q", code, out)
	}
	// A commit the thread doesn't link is refused, whatever GitHub knows.
	if code, _, errOut := run(t, "diff", "open", thread, "acme/web-app@bbbbbbb"); code != ExitUsage || !strings.Contains(errOut, "commit_not_in_thread") {
		t.Fatalf("a commit the thread doesn't link: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "diff", "open", thread, "the retry fix"); code != ExitUsage || !strings.Contains(errOut, "invalid_pull_request_link") {
		t.Fatalf("words: %d %q", code, errOut)
	}
}

func TestIsCommitLink(t *testing.T) {
	t.Parallel()
	for link, want := range map[string]bool{
		"https://github.com/acme/web-app/commit/4e1c9d2":           true,
		"https://github.com/acme/web-app/pull/812/commits/4e1c9d2": true,
		"acme/web-app@4e1c9d2":                                     true,
		"4e1c9d2":                                                  true,
		"1234567":                                                  false, // a number
		"https://github.com/acme/web-app/pull/812":                 false,
		"acme/web-app#812":                                         false,
		"#812":                                                     false,
	} {
		if got := isCommitLink(link); got != want {
			t.Errorf("%q: %v, want %v", link, got, want)
		}
	}
}
