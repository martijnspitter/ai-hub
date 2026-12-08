package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// runAs runs a command as a CLI built as v.
func runAs(t *testing.T, v cliVersions, args ...string) (int, string, string) {
	sys := testSystem(t, false)
	sys.versions = func() (cliVersions, error) { return v, nil }
	var out, errOut bytes.Buffer
	code := runWith(context.Background(), sys, args, strings.NewReader(""), &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestAnIncompatibleCLIIsRefusedWithItsOwnExitCode(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, out, errOut := run(t, "info"); code != ExitOK || !strings.Contains(out, "(compatible)") {
		t.Fatalf("info from this CLI: %d %q %q", code, out, errOut)
	}
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %d %q", code, errOut)
	}

	future := cliVersions{version: "v9.0.0", apiVersion: "9.0.0"}
	for _, args := range [][]string{{"whoami"}, {"channels"}, {"post", "dev", "from the future"}} {
		code, _, errOut := runAs(t, future, args...)
		if code != ExitIncompatible || !strings.Contains(errOut, "client_incompatible") || !strings.Contains(errOut, "hint:") || !strings.Contains(errOut, "hub update") {
			t.Fatalf("%v: %d %q", args, code, errOut)
		}
	}
	code, _, errOut := runAs(t, future, "login", "--email", "anna@acme.test")
	if code != ExitIncompatible || !strings.Contains(errOut, "can't talk to the hub") || !strings.Contains(errOut, "hint:") {
		t.Fatalf("login: %d %q", code, errOut)
	}
	// hub info never refuses: it shows what to install.
	code, out, errOut := runAs(t, future, "info")
	if code != ExitOK || !strings.Contains(out, "this CLI: hub v9.0.0 · api 9.0.0 (incompatible") {
		t.Fatalf("info: %d %q %q", code, out, errOut)
	}
	// Neither does hub logout: it still revokes the token.
	if code, _, errOut := runAs(t, future, "logout"); code != ExitOK {
		t.Fatalf("logout: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "whoami"); code != ExitUnauthenticated {
		t.Fatalf("whoami after logout: %d %q", code, errOut)
	}
}

func TestAnOlderCLIWarnsOncePerCommand(t *testing.T) {
	t.Parallel()
	hub := client.HubVersions{APIVersion: "0.1.2", Version: "v0.3.0"}
	for _, tc := range []struct {
		name string
		cli  cliVersions
		want string
	}{
		{"older release", cliVersions{version: "v0.2.0", apiVersion: "0.1.2"}, "this hub CLI (v0.2.0) is older than the hub (v0.3.0)"},
		{"older API", cliVersions{version: "dev", apiVersion: "0.1.0"}, "this hub CLI speaks API 0.1.0, older than the hub's API 0.1.2"},
		{"same", cliVersions{version: "v0.3.0", apiVersion: "0.1.2"}, ""},
		{"newer", cliVersions{version: "v0.4.0", apiVersion: "0.1.3"}, ""},
		{"dev build", cliVersions{version: "v0.2.0-3-gabc123", apiVersion: "0.1.2"}, ""},
		{"incompatible (newer API): the hub refuses it instead", cliVersions{version: "v0.1.0", apiVersion: "0.2.0"}, ""},
	} {
		var stderr bytes.Buffer
		observe := warnWhenOlder(tc.cli, &stderr)
		observe(hub)
		observe(hub)
		got := stderr.String()
		if tc.want == "" {
			if got != "" {
				t.Errorf("%s: unexpected warning %q", tc.name, got)
			}
			continue
		}
		want := "warning: " + tc.want + "\nhint: run `hub update --version v0.3.0` (or deploy/install.sh --version v0.3.0; README: Join your team's hub)\n"
		if got != want {
			t.Errorf("%s: stderr = %q, want %q", tc.name, got, want)
		}
	}
}

func TestTheCLISpeaksTheAPIVersionItWasBuiltFrom(t *testing.T) {
	t.Parallel()
	v, err := builtVersions()
	if err != nil || v.apiVersion == "" || v.clientVersion().APIVersion != v.apiVersion ||
		!strings.HasPrefix(v.clientVersion().UserAgent, "hub-cli/") {
		t.Fatalf("built versions: %+v %v", v, err)
	}
}
