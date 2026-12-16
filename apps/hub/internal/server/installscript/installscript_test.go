package installscript

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// shell runs script with sh and args, in the folder dir; it returns what it printed and its exit code.
func shell(t *testing.T, dir, script string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	path := filepath.Join(dir, "install")
	if err := os.WriteFile(path, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(context.Background(), "sh", append([]string{path}, args...)...) //nolint:gosec // sh runs the script under test
	cmd.Dir = dir
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	code = 0
	if ee, ok := err.(*exec.ExitError); ok { //nolint:errorlint // exec.Cmd.Run returns the bare ExitError
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return out.String(), errOut.String(), code
}

// The URL and the version are filled in, shell-quoted: whatever they hold is a value, never a command.
func TestRenderFillsInTheHubAndQuotesIt(t *testing.T) {
	t.Parallel()
	for name, hub := range map[string]string{
		"plain":        "https://hub.acme.test",
		"trailing /":   "https://hub.acme.test/",
		"single quote": `https://hub.acme.test/it's'; touch PWNED; '`,
		"substitution": "https://hub.acme.test/$(touch PWNED)`touch PWNED`${HOME}",
		"double quote": `https://hub.acme.test/"; touch PWNED; "`,
		"newline":      "https://hub.acme.test/\ntouch PWNED\n",
		"backslash":    `https://hub.acme.test/\' touch PWNED`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			script, err := Render(generic, hub, "v0.1.0")
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			out, errOut, code := shell(t, dir, script, "--help")
			want := strings.TrimRight(hub, "/")
			if code != 0 || !strings.Contains(out, "Served by "+want+": installs") || !strings.Contains(out, "(default: v0.1.0)") {
				t.Fatalf("--help: %d\n%s\n%s", code, out, errOut)
			}
			if _, err := os.Stat(filepath.Join(dir, "PWNED")); err == nil {
				t.Fatal("the URL ran as a command")
			}
		})
	}
}

func TestRenderAcceptsTheVersionWithOrWithoutV(t *testing.T) {
	t.Parallel()
	for _, v := range []string{"0.2.0", "v0.2.0"} {
		script, err := Render(generic, "https://hub.acme.test", v)
		if err != nil || !strings.Contains(script, "\nserved_version='v0.2.0'\n") || !strings.Contains(script, "\nserved_hub_url='https://hub.acme.test'\n") {
			t.Fatalf("%q: %v", v, err)
		}
	}
}

// The markers are what the hub fills in: a script without exactly one of each is refused (so a change to install.sh
// that loses one fails when the hub starts and in this test, not for the first person who runs it).
func TestRenderRefusesAScriptWithoutItsMarkers(t *testing.T) {
	t.Parallel()
	for name, script := range map[string]string{
		"none":   "set -eu\n",
		"no url": "served_version=''\n",
		"twice":  "served_hub_url=''\nserved_hub_url=''\nserved_version=''\n",
		"indent": "  served_hub_url=''\nserved_version=''\n",
	} {
		if _, err := Render(script, "https://hub.acme.test", "v0.1.0"); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// The real one has each exactly once, and nothing of it is left unfilled.
	script, err := Render(generic, "https://hub.acme.test", "v0.1.0")
	if err != nil || strings.Contains(script, urlLine) || strings.Contains(script, versionLine) {
		t.Fatalf("the shipped script: %v", err)
	}
}

// An untagged build has no release: the script says so, how to build hub from a checkout, installs nothing, and fails.
func TestUntaggedHubSaysThereIsNoReleaseAndFails(t *testing.T) {
	t.Parallel()
	for _, version := range []string{"dev", "v0.1.0-3-gabc1234", "smoke-abc", "v0.1.0-3-gabc1234-dirty", "x'; touch PWNED; '\ntouch PWNED"} {
		t.Run(version, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			out, errOut, code := shell(t, dir, Untagged(version), "--cli-only")
			if code == 0 {
				t.Fatal("must exit non-zero")
			}
			if out != "" || !strings.Contains(errOut, "not a release build") || !strings.Contains(errOut, "make install") ||
				!strings.Contains(errOut, "no hub CLI to download") {
				t.Fatalf("stdout %q, stderr %q", out, errOut)
			}
			if _, err := os.Stat(filepath.Join(dir, "PWNED")); err == nil {
				t.Fatal("the version ran as a command")
			}
		})
	}
}

func get(t *testing.T, h http.Handler, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), method, target, nil))
	return rec
}

func TestAReleaseHubServesItsScript(t *testing.T) {
	t.Parallel()
	h, err := Handler("https://hub.acme.test/", "v0.1.0")
	if err != nil {
		t.Fatal(err)
	}
	rec := get(t, h, http.MethodGet, "/install")
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/plain") || rec.Header().Get("Cache-Control") != "no-cache" ||
		rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	if !strings.HasPrefix(body, "#!/bin/sh\n") || !strings.Contains(body, "\nserved_hub_url='https://hub.acme.test'\n") || !strings.Contains(body, "\nserved_version='v0.1.0'\n") {
		t.Fatalf("the script isn't filled in:\n%s", body[:min(len(body), 1500)])
	}
	if head := get(t, h, http.MethodHead, "/install"); head.Code != http.StatusOK || head.Body.Len() != 0 {
		t.Fatalf("HEAD: %d %q", head.Code, head.Body.String())
	}
}

// Without a public URL (a hub in dev mode that wasn't told one) the address the request came in on stands in.
func TestAReleaseHubWithoutAPublicURLUsesTheRequestsHost(t *testing.T) {
	t.Parallel()
	h, err := Handler("", "v0.1.0")
	if err != nil {
		t.Fatal(err)
	}
	rec := get(t, h, http.MethodGet, "http://127.0.0.1:8080/install")
	if !strings.Contains(rec.Body.String(), "\nserved_hub_url='http://127.0.0.1:8080'\n") {
		t.Fatalf("not the request's host:\n%s", rec.Body.String()[:600])
	}
}

func TestAnUntaggedHubServesTheFailingScriptWith200(t *testing.T) {
	t.Parallel()
	h, err := Handler("http://127.0.0.1:8080", "v0.1.0-3-gabc1234")
	if err != nil {
		t.Fatal(err)
	}
	// 200, not 404: curl -f would drop the body, and the message is the point.
	rec := get(t, h, http.MethodGet, "/install")
	if rec.Code != http.StatusOK || rec.Body.String() != Untagged("v0.1.0-3-gabc1234") || strings.Contains(rec.Body.String(), "served_version") {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
}
