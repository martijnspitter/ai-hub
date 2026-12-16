package cli

import (
	"strings"
	"testing"
)

// hub login --server remembers the hub (#799). The order everywhere: --server, HUB_SERVER, the saved hub, the local default.
func TestServerURLOrder(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	getenv := getenvFor(t)
	if got := serverURL(getenv, ""); got != defaultServer {
		t.Fatalf("nothing set: %q", got)
	}
	if err := saveServer(getenv, "https://saved.acme.test"); err != nil {
		t.Fatal(err)
	}
	if got := serverURL(getenv, ""); got != "https://saved.acme.test" {
		t.Fatalf("the saved hub: %q", got)
	}
	setenv(t, "HUB_SERVER", "https://env.acme.test/")
	if got := serverURL(getenv, ""); got != "https://env.acme.test" {
		t.Fatalf("HUB_SERVER over the saved hub: %q", got)
	}
	if got := serverURL(getenv, "https://flag.acme.test/"); got != "https://flag.acme.test" {
		t.Fatalf("--server over HUB_SERVER: %q", got)
	}
	// An empty variable is not set; a damaged file is no saved hub.
	setenv(t, "HUB_SERVER", "")
	if got := serverURL(getenv, ""); got != "https://saved.acme.test" {
		t.Fatalf("empty HUB_SERVER: %q", got)
	}
	path, _ := configPath(getenv)
	if err := writeSecretFile(path, "{not json"); err != nil {
		t.Fatal(err)
	}
	if got := serverURL(getenv, ""); got != defaultServer {
		t.Fatalf("a damaged file: %q", got)
	}
}

func TestLoginWithServerSavesItAsTheDefaultHub(t *testing.T) {
	t.Parallel()
	server := startHub(t)
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", "")
	setenv(t, "HUB_TOKEN", "")
	code, out, errOut := run(t, "login", "--server", server+"/", "--email", "anna@acme.test", "--name", "Anna")
	if code != ExitOK || !strings.Contains(out, "Signed in to "+server+" ") || !strings.Contains(errOut, server+" is your default hub now") {
		t.Fatalf("login: %d %q %q", code, out, errOut)
	}
	if got := savedServer(getenvFor(t)); got != server {
		t.Fatalf("saved: %q", got)
	}
	// No --server, no HUB_SERVER: the saved hub, and the token saved for it.
	if code, out, errOut := run(t, "whoami"); code != ExitOK || !strings.Contains(out, "Anna (@anna) on "+server) {
		t.Fatalf("whoami: %d %q %q", code, out, errOut)
	}
	// Signing in again to the same hub says nothing new.
	if code, _, errOut := run(t, "login", "--server", server, "--email", "anna@acme.test"); code != ExitOK || strings.Contains(errOut, "default hub") {
		t.Fatalf("login again: %d %q", code, errOut)
	}
	if code, _, _ := run(t, "logout"); code != ExitOK || savedServer(getenvFor(t)) != server {
		t.Fatalf("logout forgets the token, not the hub")
	}
}

// A HUB_SERVER set for one shell, or the local default, is not the person's choice of default: only --server is.
func TestLoginWithoutServerFlagLeavesTheDefaultHubAlone(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if err := saveServer(getenvFor(t), "https://saved.acme.test"); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %d %q", code, errOut)
	}
	if got := savedServer(getenvFor(t)); got != "https://saved.acme.test" {
		t.Fatalf("saved: %q", got)
	}
}

// hub daemon resolves the hub with the same order: the saved hub reaches daemon.env, and the runner status.
func TestDaemonUsesTheSavedHub(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	setenv(t, "HUB_SERVER", "")
	if err := saveServer(getenvFor(t), e.server); err != nil {
		t.Fatal(err)
	}
	if code, out, errOut := e.run("\nyes\n", "daemon", "start"); code != ExitOK || !strings.Contains(out, "hub "+e.server) {
		t.Fatalf("start: %d %q %q", code, out, errOut)
	}
	if got := e.saved()["HUB_SERVER"]; got != e.server {
		t.Fatalf("daemon.env: %q", got)
	}
	if code, out, _ := e.run("", "daemon", "status"); code != ExitOK || !strings.Contains(out, "Runner run_01test on "+e.server+":") {
		t.Fatalf("status: %d %q", code, out)
	}
}
