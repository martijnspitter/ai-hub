package server_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

// GET /install is public (no token) and not an API operation (#799). The hub of a test is built without a release
// version, so it answers with the script of an untagged hub: it says there is no release, and exits non-zero. (The
// release script, its quoting and the steps are tested in installscript and deploy/install_test.sh.)
func TestInstallIsPublicAndAnUntaggedHubHasNoRelease(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, base+"/install", http.NoBody)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	body := string(raw)
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/plain") ||
		!strings.HasPrefix(body, "#!/bin/sh\n") || !strings.Contains(body, "not a release build") || !strings.Contains(body, "exit 1") {
		t.Fatalf("GET /install: %d %q\n%s", resp.StatusCode, resp.Header.Get("Content-Type"), body)
	}
	// Only GET reads it; the web app's catch-all answers the rest as it always did.
	post, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, base+"/install", http.NoBody)
	other, err := http.DefaultClient.Do(post)
	if err != nil {
		t.Fatal(err)
	}
	_ = other.Body.Close()
	if other.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("POST /install: %d", other.StatusCode)
	}
}
