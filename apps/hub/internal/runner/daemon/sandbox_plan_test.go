package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"slices"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func planFor(t *testing.T, server string, mode client.WakeMode) sandboxPlan {
	t.Helper()
	d := New(Config{Recipe: piRecipeWithBin("sh"), Server: server, TokenFile: "/run/agent-token", AllowDomains: []string{"registry.acme.test"}})
	p, err := d.planSandbox(execTurn{mode: mode, dir: "/work/home"}, "/cache/sandbox/pi")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// A talk session reads the home folder and writes only its own home; a work session writes its worktree.
func TestSandboxPlanLimitsWrites(t *testing.T) {
	t.Parallel()
	talk := planFor(t, "https://hub.acme.test", client.WakeModeTalk)
	if !slices.Equal(talk.writeDirs, []string{"/cache/sandbox/pi"}) || !slices.Contains(talk.readDirs, "/work/home") {
		t.Errorf("talk: %+v", talk)
	}
	work := planFor(t, "https://hub.acme.test", client.WakeModeWork)
	if !slices.Equal(work.writeDirs, []string{"/cache/sandbox/pi", "/work/home"}) || slices.Contains(work.readDirs, "/work/home") {
		t.Errorf("work: %+v", work)
	}
	if !slices.Equal(talk.readFiles, []string{"/run/agent-token"}) {
		t.Errorf("only the agent token file is readable: %v", talk.readFiles)
	}
}

// The network is the model providers, the hub and the owner's extras; a hub on this machine is a loopback port.
func TestSandboxPlanLimitsTheNetworkToProvidersAndTheHub(t *testing.T) {
	t.Parallel()
	remote := planFor(t, "https://hub.acme.test", client.WakeModeTalk)
	for _, want := range []string{"api.anthropic.com", "hub.acme.test", "registry.acme.test"} {
		if !slices.Contains(remote.domains, want) {
			t.Errorf("domains lack %s: %v", want, remote.domains)
		}
	}
	if len(remote.openPorts) != 0 {
		t.Errorf("open ports: %v", remote.openPorts)
	}
	local := planFor(t, "http://127.0.0.1:8080", client.WakeModeTalk)
	if !slices.Equal(local.openPorts, []string{"8080"}) || slices.Contains(local.domains, "127.0.0.1") {
		t.Errorf("a local hub: %+v", local)
	}
}

func TestNonoCommandDeniesByDefault(t *testing.T) {
	t.Parallel()
	p := sandboxPlan{
		readDirs: []string{"/usr"}, readFiles: []string{"/run/token"}, writeDirs: []string{"/cache/pi"},
		domains: []string{"api.anthropic.com"}, openPorts: []string{"8080"},
	}
	name, args := p.nonoCommand("/bin/nono", "/tmp/p.json", []string{"/usr/bin/env", "pi"})
	want := []string{
		"run", "--silent", "--profile", "/tmp/p.json", "--read", "/usr", "--read-file", "/run/token", "--allow", "/cache/pi",
		"--allow-domain", "api.anthropic.com", "--open-port", "8080", "--", "/usr/bin/env", "pi",
	}
	if name != "/bin/nono" || !slices.Equal(args, want) {
		t.Errorf("nono: %s %q", name, args)
	}
}

func TestSrtSettingsDenyTheHomeAndAllowOnlyThePlan(t *testing.T) {
	t.Parallel()
	p := sandboxPlan{
		readDirs: []string{"/usr"}, readFiles: []string{"/run/token"}, writeDirs: []string{"/cache/pi"},
		domains: []string{"api.anthropic.com"}, openPorts: []string{"8080"},
	}
	raw, err := p.srtSettings("/home/anna")
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Network    struct{ AllowedDomains []string }
		Filesystem struct{ DenyRead, AllowRead, AllowWrite []string }
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(got.Filesystem.DenyRead, "/home/anna") || !slices.Equal(got.Filesystem.AllowWrite, []string{"/cache/pi"}) ||
		!slices.Contains(got.Filesystem.AllowRead, "/run/token") || slices.Contains(got.Network.AllowedDomains, "localhost") || strings.Contains(string(raw), "allowLocalBinding") {
		t.Errorf("srt settings: %s", raw)
	}
}

func TestHubIsLoopback(t *testing.T) {
	t.Parallel()
	lookup := func(_ context.Context, host string) ([]net.IPAddr, error) {
		switch host {
		case "hub.local-only.test":
			return []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}}, nil
		case "hub.acme.test":
			return []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}, {IP: net.ParseIP("203.0.113.7")}}, nil
		}
		return nil, errors.New("no such host")
	}
	for server, want := range map[string]bool{
		"http://127.0.0.1:8080":      true,
		"http://127.1.2.3:8080":      true,
		"http://[::1]:8080":          true,
		"http://localhost:8080":      true,
		"http://hub.local-only.test": true,
		"http://192.168.1.20:8080":   false,
		"https://hub.acme.test":      false,
		"https://hub.unknown.test":   false,
		"https://203.0.113.7":        false,
	} {
		got, err := hubIsLoopback(context.Background(), server, lookup)
		if err != nil || got != want {
			t.Errorf("%s: %v, %v (want %v)", server, got, err, want)
		}
	}
	if _, err := hubIsLoopback(context.Background(), "not a url", lookup); err == nil {
		t.Error("a bad URL was accepted")
	}
}

// nono's broad default groups (all of /private on macOS: /tmp, /var/folders) are not part of a turn's sandbox.
func TestNonoProfileDropsTheBroadDefaultGroups(t *testing.T) {
	t.Parallel()
	var got struct {
		Groups  struct{ Exclude []string }
		Workdir struct{ Access string }
	}
	if err := json.Unmarshal(nonoProfile(), &got); err != nil {
		t.Fatal(err)
	}
	for _, g := range []string{"system_read_macos", "system_write_macos"} {
		if !slices.Contains(got.Groups.Exclude, g) {
			t.Errorf("%s isn't excluded: %+v", g, got)
		}
	}
	if got.Workdir.Access != "none" {
		t.Errorf("the working directory is shared: %+v", got)
	}
}
