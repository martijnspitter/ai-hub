package server_test

import (
	"context"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// healthOf reads the runner back with list_runners and returns the hub's verdict on it.
func healthOf(t *testing.T, c *client.ClientWithResponses) client.RunnerHealth {
	t.Helper()
	r, err := c.ListRunnersWithResponse(context.Background(), &client.ListRunnersParams{})
	if err != nil || r.JSON200 == nil || len(r.JSON200.Data) != 1 {
		t.Fatalf("list_runners: %v %d %s", err, r.StatusCode(), r.Body)
	}
	return r.JSON200.Data[0].Health
}

// line renders a verdict as the proof's tests do: ✓key or ✗key, in order.
func line(h client.RunnerHealth) string {
	var out []string
	for _, c := range h.Checks {
		mark := "✗"
		if c.Ok {
			mark = "✓"
		}
		out = append(out, mark+c.Key)
	}
	return strings.Join(out, " ")
}

// list_runners carries the hub's verdict on each runner (#813): derived at read time from what its daemon reported and the
// hub's release, so it follows the daemon's report and the same call tells an old daemon from a current one.
func TestListRunnersCarriesTheHubsVerdictOnEachRunner(t *testing.T) {
	t.Parallel()
	const install = "curl -fsSL https://hub.acme.test/install | sh"
	base, _ := startServerOptions(t, true, testpg.Database(t), func(c *config.Config) { c.HTTP.PublicURL = "https://hub.acme.test" }, server.WithRelease("0.4.36"))
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	runner, priv := registerRunner(t, anna, "laptop")
	daemon := runnerClient(t, base, runner.Id, priv)

	// A runner that never reported its setup: the version check only, failing, with the install command as its fix.
	if line(runner.Health) != "✗versions" || runner.Health.Ok {
		t.Fatalf("register_runner: %+v", runner.Health)
	}
	h := healthOf(t, anna)
	v := h.Checks[0]
	if h.Ok || line(h) != "✗versions" || v.Fix == nil || *v.Fix != install || v.Detail == nil || !strings.Contains(*v.Detail, "hasn't said which version") {
		t.Fatalf("never reported: %+v", h)
	}

	// An older daemon: the hub says which versions, in its own words, and how to fix it.
	reportSetup(t, daemon, client.RunnerPresenceIdle, "0.4.35", setupChecks(client.RunnerSetupOk)...)
	h = healthOf(t, anna)
	if h.Ok || line(h) != "✗versions ✓skill ✓harness ✓daemon" || *h.Checks[0].Detail != "Your daemon is version 0.4.35 and this hub is 0.4.36." || *h.Checks[0].Fix != "hub update --version v0.4.36" {
		t.Fatalf("outdated: %+v", h)
	}
	if c := h.Checks[1]; c.Detail != nil || c.Fix != nil {
		t.Fatalf("a passing check says nothing more: %+v", c)
	}

	// A failing check: the hub's words for it, never what the machine said; the fix is the daemon's.
	reportSetup(t, daemon, client.RunnerPresenceIdle, "0.4.36", setupChecks(client.RunnerSetupFail)...)
	h = healthOf(t, anna)
	skill := h.Checks[1]
	if h.Ok || line(h) != "✓versions ✗skill ✓harness ✓daemon" || skill.Detail == nil || !strings.Contains(*skill.Detail, "instructions hub gives your agent") || skill.Fix == nil || *skill.Fix != "hub skill install" {
		t.Fatalf("a failing check: %+v", h)
	}

	// The fix worked and the daemon matches: healthy, live.
	reportSetup(t, daemon, client.RunnerPresenceIdle, "v0.4.36", setupChecks(client.RunnerSetupOk)...)
	if h = healthOf(t, anna); !h.Ok || line(h) != "✓versions ✓skill ✓harness ✓daemon" {
		t.Fatalf("healthy: %+v", h)
	}
	// An offline runner can be healthy: health is about the setup, presence says the rest.
	reportSetup(t, daemon, client.RunnerPresenceOffline, "0.4.36", setupChecks(client.RunnerSetupOk)...)
	if h = healthOf(t, anna); !h.Ok {
		t.Fatalf("offline but set up: %+v", h)
	}
}

// A dev build has no release to compare a daemon's version with: any version passes once the daemon has said which it is
// (and a daemon that hasn't, fails), and there is no install command to fix it with.
func TestOnADevBuildAnyDaemonVersionPasses(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	runner, priv := registerRunner(t, anna, "laptop")
	daemon := runnerClient(t, base, runner.Id, priv)

	h := healthOf(t, anna)
	if h.Ok || line(h) != "✗versions" || h.Checks[0].Fix != nil {
		t.Fatalf("never reported: %+v", h)
	}
	reportSetup(t, daemon, client.RunnerPresenceIdle, "0.1.0-3-gabc123", setupChecks(client.RunnerSetupOk)...)
	if h = healthOf(t, anna); !h.Ok || line(h) != "✓versions ✓skill ✓harness ✓daemon" {
		t.Fatalf("a dev hub compares nothing: %+v", h)
	}
}

// get_server_info says whether the hub is a release or a dev build, and how to install hub from it: dev mode is a different
// thing, and stays what it was.
func TestServerInfoSaysReleaseOrDevBuild(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	info := func(t *testing.T, base string) client.ServerInfo {
		t.Helper()
		r, err := api(t, base, client.Credentials{}).GetServerInfoWithResponse(ctx)
		if err != nil || r.JSON200 == nil {
			t.Fatalf("get_server_info: %v %d %s", err, r.StatusCode(), r.Body)
		}
		return *r.JSON200
	}
	publicURL := func(c *config.Config) { c.HTTP.PublicURL = "https://hub.acme.test/" }

	t.Run("a release for real", func(t *testing.T) {
		t.Parallel()
		base, _ := startServerOptions(t, false, testpg.Database(t), func(c *config.Config) { publicURL(c); c.Auth.AllowedDomains = []string{"acme.test"} }, server.WithRelease("0.4.36"))
		got := info(t, base)
		if got.Build != client.ServerBuildRelease || got.Dev || got.InstallCommand != "curl -fsSL https://hub.acme.test/install | sh" {
			t.Fatalf("%+v", got)
		}
	})
	t.Run("a release in dev mode is still a release", func(t *testing.T) {
		t.Parallel()
		base, _ := startServerOptions(t, true, testpg.Database(t), publicURL, server.WithRelease("0.4.36"))
		if got := info(t, base); got.Build != client.ServerBuildRelease || !got.Dev || got.InstallCommand == "" {
			t.Fatalf("%+v", got)
		}
	})
	t.Run("a release that doesn't know its public URL has no command to show", func(t *testing.T) {
		t.Parallel()
		base, _ := startServerOptions(t, true, testpg.Database(t), func(*config.Config) {}, server.WithRelease("0.4.36"))
		if got := info(t, base); got.Build != client.ServerBuildRelease || got.InstallCommand != "" {
			t.Fatalf("%+v", got)
		}
	})
	t.Run("a dev build has no installer", func(t *testing.T) {
		t.Parallel()
		base, _ := startServerWith(t, true, testpg.Database(t), publicURL)
		if got := info(t, base); got.Build != client.ServerBuildDev || !got.Dev || got.InstallCommand != "" {
			t.Fatalf("%+v", got)
		}
	})
}
