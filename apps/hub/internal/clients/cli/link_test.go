package cli

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/secretbox"
)

// fakeLinear stands in for Linear's GraphQL API: it knows one workspace and one issue.
func fakeLinear(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if strings.Contains(string(raw), "viewer") {
			_, _ = io.WriteString(w, `{"data":{"viewer":{"id":"u"},"organization":{"urlKey":"acme"},"teams":{"nodes":[{"key":"ENG"}]}}}`)
			return
		}
		if !strings.Contains(string(raw), `"ENG-1234"`) {
			_, _ = io.WriteString(w, `{"data":null,"errors":[{"message":"Entity not found: Issue"}]}`)
			return
		}
		_, _ = io.WriteString(w, `{"data":{"issue":{"id":"iss-1","identifier":"ENG-1234","number":1234,"title":"Fix the login","url":"https://linear.app/acme/issue/ENG-1234/x",
			"updatedAt":"2026-12-10T10:00:00Z","priority":2,"state":{"name":"Todo","type":"unstarted"},"team":{"key":"ENG"}}}}`)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestLinkAndUnlinkAThreadToALinearIssue(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	setenv(t, "HUB_CONFIG_DIR", dir)
	key, err := secretbox.Generate("k1")
	if err != nil {
		t.Fatal(err)
	}
	linear := fakeLinear(t)
	setenv(t, "HUB_SERVER", startHubOptions(t, func(c *config.Config) { c.Secrets.MasterKey, c.Secrets.LinearAPIURL = secretbox.Format(key), linear }))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, _, errOut := run(t, "channels", "create", "dev"); code != ExitOK {
		t.Fatalf("channels create: %s", errOut)
	}
	code, out, errOut := run(t, "--json", "post", "dev", "Looking at the login")
	if code != ExitOK {
		t.Fatalf("post: %s", errOut)
	}
	thread := between(out, `"thread_id":"`, `"`)

	// Without a connection the key stays plain text and linking says why.
	if code, _, errOut := run(t, "link", thread, "ENG-1234"); code != ExitNotFound || !strings.Contains(errOut, "no_linear_connection") {
		t.Fatalf("link without a connection: %d %q", code, errOut)
	}

	keyFile, secretFile := filepath.Join(dir, "key.txt"), filepath.Join(dir, "secret.txt")
	if err := os.WriteFile(keyFile, []byte("lin_api_example0000000000000000000000000000\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(secretFile, []byte("example-linear-signing-secret-0123456789\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	create := []string{"admin", "connections", "create", "linear", "--api-key-file", keyFile, "--webhook-secret-file", secretFile}
	if code, _, errOut := run(t, create...); code != ExitForbidden || !strings.Contains(errOut, "owner-only") {
		t.Fatalf("create without a terminal: %d %q", code, errOut)
	}
	if code, _, _ := run(t, append(create, "--api-key", "lin_api_x")...); code != ExitUsage {
		t.Fatalf("a key as a flag must be refused, got %d", code)
	}
	code, out, errOut = runAtTerminal(t, "yes\n", create...)
	if code != ExitOK || !strings.Contains(out, "connected") || strings.Contains(out+errOut, "lin_api_") || strings.Contains(out+errOut, "signing-secret") {
		t.Fatalf("create: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "admin", "connections", "list"); code != ExitOK || !strings.Contains(out, "linear") || !strings.Contains(out, "acme") || !strings.Contains(out, "ENG") {
		t.Fatalf("list: %d %q", code, out)
	}

	if code, out, errOut := run(t, "link", thread, "ENG-1234"); code != ExitOK || !strings.Contains(out, "Linked ENG-1234") {
		t.Fatalf("link: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "read", thread, "--overview"); code != ExitOK || !strings.Contains(out, "ENG-1234") {
		t.Fatalf("the overview does not show the issue: %d %q", code, out)
	}
	if code, _, errOut := run(t, "link", thread, "not-a-key"); code != ExitError || !strings.Contains(errOut, "invalid_issue_key") {
		t.Fatalf("a bad key: %d %q", code, errOut)
	}
	if code, out, errOut := run(t, "--json", "unlink", thread, "ENG-1234"); code != ExitOK || !strings.Contains(out, `"linked":false`) {
		t.Fatalf("unlink: %d %q %q", code, out, errOut)
	}
}

func between(s, from, to string) string {
	i := strings.Index(s, from)
	if i < 0 {
		return ""
	}
	s = s[i+len(from):]
	if j := strings.Index(s, to); j >= 0 {
		return s[:j]
	}
	return ""
}
