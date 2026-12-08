package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := runWith(context.Background(), testSystem(t, false), args, strings.NewReader(""), &out, &errOut)
	return code, out.String(), errOut.String()
}

// runDaemonUntilRunning runs `hub daemon <args>` and stops it once it says it runs. The daemon never ends by
// itself, and a fixed deadline would cut its first request short when parallel tests load the machine; the
// minute is only a ceiling for a hang. Returns the exit code and stderr.
func runDaemonUntilRunning(t *testing.T, args ...string) (int, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var out, errOut syncBuffer
	go func() {
		for ctx.Err() == nil && !strings.Contains(errOut.String(), "hub daemon running") {
			time.Sleep(10 * time.Millisecond)
		}
		cancel()
	}()
	code := runWith(ctx, testSystem(t, false), append([]string{"daemon"}, args...), strings.NewReader(""), &out, &errOut)
	return code, errOut.String()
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
