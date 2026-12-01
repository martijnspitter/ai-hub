package cli

import (
	"strings"
	"testing"
)

func TestTUIChecksCredentialsBeforeStarting(t *testing.T) {
	t.Setenv("HUB_CONFIG_DIR", t.TempDir())
	t.Setenv("HUB_SERVER", startHub(t))
	t.Setenv("HUB_TOKEN", "")

	if code, _, errOut := run(t, "tui"); code != ExitUnauthenticated || !strings.Contains(errOut, "hub login") {
		t.Fatalf("not signed in: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "tui", "--json"); code != ExitUsage || !strings.Contains(errOut, "hub read --json") {
		t.Fatalf("--json: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "tui", "--server", "http://127.0.0.1:9"); code != ExitUnavailable {
		t.Fatalf("unreachable: %d %q", code, errOut)
	}
}
