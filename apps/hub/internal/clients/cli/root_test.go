package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := runWith(context.Background(), testSystem(t, false), args, strings.NewReader(""), &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestVersionHuman(t *testing.T) {
	t.Parallel()
	code, out, _ := run(t, "version")
	if code != ExitOK {
		t.Fatalf("exit code = %d, want %d", code, ExitOK)
	}
	if !strings.HasPrefix(out, "hub ") || !strings.Contains(out, "(API ") {
		t.Fatalf("unexpected output %q", out)
	}
}

func TestVersionJSON(t *testing.T) {
	t.Parallel()
	code, out, _ := run(t, "version", "--json")
	if code != ExitOK {
		t.Fatalf("exit code = %d, want %d", code, ExitOK)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v (%q)", err, out)
	}
	for _, k := range []string{"version", "api_version", "commit", "date", "go_version"} {
		if _, ok := got[k]; !ok {
			t.Errorf("missing key %q in %v", k, got)
		}
	}
}

func TestUnknownCommandIsUsageError(t *testing.T) {
	t.Parallel()
	code, _, errOut := run(t, "nope")
	if code != ExitUsage {
		t.Fatalf("exit code = %d, want %d", code, ExitUsage)
	}
	if !strings.Contains(errOut, "error:") {
		t.Fatalf("stderr should contain an error, got %q", errOut)
	}
}

// ADR-0031: the server's commands live in hub-server; hub doesn't know them.
func TestServerCommandsAreNotInHub(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"serve", "healthcheck", "init"} {
		if code, _, errOut := run(t, name); code != ExitUsage || !strings.Contains(errOut, "unknown command") {
			t.Errorf("hub %s: exit code %d, stderr %q; want a usage error", name, code, errOut)
		}
	}
}
