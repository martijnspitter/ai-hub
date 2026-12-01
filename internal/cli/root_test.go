package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := Run(args, strings.NewReader(""), &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestVersionHuman(t *testing.T) {
	code, out, _ := run(t, "version")
	if code != ExitOK {
		t.Fatalf("exit code = %d, want %d", code, ExitOK)
	}
	if !strings.HasPrefix(out, "hub ") {
		t.Fatalf("unexpected output %q", out)
	}
}

func TestVersionJSON(t *testing.T) {
	code, out, _ := run(t, "version", "--json")
	if code != ExitOK {
		t.Fatalf("exit code = %d, want %d", code, ExitOK)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v (%q)", err, out)
	}
	for _, k := range []string{"version", "commit", "date", "go_version"} {
		if _, ok := got[k]; !ok {
			t.Errorf("missing key %q in %v", k, got)
		}
	}
}

func TestUnknownCommandIsUsageError(t *testing.T) {
	code, _, errOut := run(t, "nope")
	if code != ExitUsage {
		t.Fatalf("exit code = %d, want %d", code, ExitUsage)
	}
	if !strings.Contains(errOut, "error:") {
		t.Fatalf("stderr should contain an error, got %q", errOut)
	}
}

func TestStubsReportNotImplementedWithHint(t *testing.T) {
	for _, cmd := range []string{"daemon"} {
		code, _, errOut := run(t, cmd)
		if code != ExitNotImplemented {
			t.Errorf("%s: exit code = %d, want %d", cmd, code, ExitNotImplemented)
		}
		if !strings.Contains(errOut, "hint:") {
			t.Errorf("%s: stderr should contain a hint, got %q", cmd, errOut)
		}
	}
}

func TestServeWithInvalidConfigExitsWithConfigCode(t *testing.T) {
	t.Setenv("HUB_DATABASE_URL", "")
	code, _, errOut := run(t, "serve", "--dev", "--addr", "0.0.0.0:8080")
	if code != ExitConfig {
		t.Fatalf("exit code = %d, want %d (stderr %q)", code, ExitConfig, errOut)
	}
	for _, want := range []string{"database.url is required", "dev mode refuses", "hint:"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr missing %q: %q", want, errOut)
		}
	}
}
