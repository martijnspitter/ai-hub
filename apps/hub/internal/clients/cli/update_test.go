package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/selfupdate/selfupdatetest"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/service"
)

type updateEnv struct {
	f   *selfupdatetest.Releases
	sys system
	exe string
	tty bool
}

func newUpdateEnv(t *testing.T, f *selfupdatetest.Releases, current string) *updateEnv {
	t.Helper()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	env := &updateEnv{f: f, exe: filepath.Join(t.TempDir(), "hub"), tty: true}
	if err := os.WriteFile(env.exe, []byte("OLD BINARY"), 0o755); err != nil {
		t.Fatal(err)
	}
	env.sys = testSystem(t, false)
	env.sys.updates = &updateSystem{
		source:       f.Source("hub/" + current),
		executable:   func() (string, error) { return env.exe, nil },
		goos:         "linux",
		goarch:       "arm64",
		now:          time.Now,
		stderrIsTTY:  func(io.Writer) bool { return env.tty },
		checkTimeout: 3 * time.Second,
		exitWait:     2 * time.Second,
		current:      current,
	}
	return env
}

func (e *updateEnv) run(args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := runWith(context.Background(), e.sys, args, strings.NewReader(""), &out, &errOut)
	return code, out.String(), errOut.String()
}

func (e *updateEnv) binary(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(e.exe)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestHubUpdateInstallsTheLatestReleaseInPlace(t *testing.T) {
	t.Parallel()
	env := newUpdateEnv(t, selfupdatetest.New(t, "v0.2.0", nil, nil), "v0.1.0")
	code, out, errOut := env.run("update")
	if code != ExitOK || !strings.Contains(out, "Updated hub v0.1.0 -> v0.2.0") || !strings.Contains(out, "sha256 verified") {
		t.Fatalf("update: %d %q %q", code, out, errOut)
	}
	if env.binary(t) != "NEW BINARY" {
		t.Fatal("the binary wasn't replaced")
	}
}

func TestHubUpdateJSON(t *testing.T) {
	t.Parallel()
	env := newUpdateEnv(t, selfupdatetest.New(t, "v0.2.0", nil, nil), "v0.1.0")
	code, out, errOut := env.run("update", "--version", "v0.2.0", "--json")
	var got updateResult
	if err := json.Unmarshal([]byte(out), &got); code != ExitOK || err != nil || !got.Updated || got.From != "v0.1.0" || got.To != "v0.2.0" ||
		got.Path != env.exe || len(got.SHA256) != 64 {
		t.Fatalf("update --json: %d %q %q %v", code, out, errOut, err)
	}
}

func TestHubUpdateRefusesABadOrMissingChecksum(t *testing.T) {
	t.Parallel()
	for name, sums := range map[string]string{
		"mismatch": strings.Repeat("0", 64) + "  hub_linux_arm64.tar.gz\n",
		"missing":  "",
	} {
		s := sums
		env := newUpdateEnv(t, selfupdatetest.New(t, "v0.2.0", &s, nil), "v0.1.0")
		code, _, errOut := env.run("update")
		if code == ExitOK || !strings.Contains(errOut, "nothing was changed") {
			t.Errorf("%s: %d %q", name, code, errOut)
		}
		if env.binary(t) != "OLD BINARY" {
			t.Errorf("%s: the binary changed", name)
		}
	}
}

func TestHubUpdateWhenAlreadyCurrentOrAskedForANonVersion(t *testing.T) {
	t.Parallel()
	env := newUpdateEnv(t, selfupdatetest.New(t, "v0.2.0", nil, nil), "v0.2.0")
	if code, out, _ := env.run("update"); code != ExitOK || !strings.Contains(out, "up to date") || env.binary(t) != "OLD BINARY" {
		t.Fatalf("update when current: %d %q", code, out)
	}
	if code, _, errOut := env.run("update", "--version", "latest/../x"); code != ExitUsage || !strings.Contains(errOut, "hint:") {
		t.Fatalf("update --version latest/../x: %d %q", code, errOut)
	}
}

func TestTheNoticeNamesTheNewVersionAndHubUpdate(t *testing.T) {
	t.Parallel()
	env := newUpdateEnv(t, selfupdatetest.New(t, "v0.2.0", nil, nil), "v0.1.0")
	code, out, errOut := env.run("version")
	if code != ExitOK || !strings.HasPrefix(out, "hub ") || errOut != "hub v0.2.0 is available (you have v0.1.0): run `hub update`\n" {
		t.Fatalf("version: %d %q %q", code, out, errOut)
	}
}

func TestTheNoticeIsSilentWhereItWouldGetInTheWay(t *testing.T) {
	for name, tc := range map[string]struct {
		args []string
		tty  bool
		env  map[string]string
		cur  string
	}{
		"--json":                   {[]string{"version", "--json"}, true, nil, "v0.1.0"},
		"stderr isn't a terminal":  {[]string{"version"}, false, nil, "v0.1.0"},
		"HUB_NO_UPDATE_CHECK":      {[]string{"version"}, true, map[string]string{"HUB_NO_UPDATE_CHECK": "1"}, "v0.1.0"},
		"an agent session":         {[]string{"version"}, true, map[string]string{"HUB_HARNESS": "pi"}, "v0.1.0"},
		"hub update itself":        {[]string{"update", "--version", "v0.1.0"}, true, nil, "v0.1.0"},
		"a dev build":              {[]string{"version"}, true, nil, "dev"},
		"already on the latest":    {[]string{"version"}, true, nil, "v0.2.0"},
		"newer than the latest":    {[]string{"version"}, true, nil, "v0.3.0"},
		"a build of a later patch": {[]string{"version"}, true, nil, "v0.2.1"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			env := newUpdateEnv(t, selfupdatetest.New(t, "v0.2.0", nil, nil), tc.cur)
			env.tty = tc.tty
			for k, v := range tc.env {
				setenv(t, k, v)
			}
			if _, _, errOut := env.run(tc.args...); strings.Contains(errOut, "is available") {
				t.Errorf("%s: printed the notice: %q", name, errOut)
			}
			if tc.env != nil && env.f.Hits.Load() != 0 {
				t.Errorf("%s: asked GitHub anyway", name)
			}
		})
	}
}

func TestTheCheckHappensAtMostOnceADay(t *testing.T) {
	t.Parallel()
	env := newUpdateEnv(t, selfupdatetest.New(t, "v0.2.0", nil, nil), "v0.1.0")
	for range 3 {
		if _, _, errOut := env.run("version"); !strings.Contains(errOut, "v0.2.0 is available") {
			t.Fatalf("no notice: %q", errOut)
		}
	}
	if n := env.f.Hits.Load(); n != 1 {
		t.Fatalf("asked GitHub %d times in a day, want 1", n)
	}
	env.sys.updates.now = func() time.Time { return time.Now().Add(25 * time.Hour) }
	env.run("version")
	if n := env.f.Hits.Load(); n != 2 {
		t.Fatalf("asked GitHub %d times after a day, want 2", n)
	}
}

// The strict budget: a GitHub that never answers costs a command at most exitWait, whatever the check's own timeout.
func TestASlowGitHubNeverSlowsACommand(t *testing.T) {
	t.Parallel()
	block := make(chan struct{})
	t.Cleanup(func() { close(block) })
	env := newUpdateEnv(t, selfupdatetest.New(t, "v0.2.0", nil, block), "v0.1.0")
	env.sys.updates.exitWait = 100 * time.Millisecond
	env.sys.updates.checkTimeout = time.Minute
	start := time.Now()
	code, out, errOut := env.run("version")
	if took := time.Since(start); took > 30*time.Second {
		t.Fatalf("hub version took %v with a GitHub that never answers", took)
	}
	if code != ExitOK || !strings.HasPrefix(out, "hub ") || strings.Contains(errOut, "is available") {
		t.Fatalf("version: %d %q %q", code, out, errOut)
	}
	// The attempt counts as today's check: the next run doesn't ask again.
	env.run("version")
	if n := env.f.Hits.Load(); n != 1 {
		t.Fatalf("asked GitHub %d times, want 1", n)
	}
}

// hub update restarts the background daemon when it runs, so it runs the new binary (#686); a stopped one stays stopped.
func TestHubUpdateRestartsARunningBackgroundDaemon(t *testing.T) {
	t.Parallel()
	for _, state := range []service.State{service.Running, service.Stopped} {
		env := newUpdateEnv(t, selfupdatetest.New(t, "v0.2.0", nil, nil), "v0.1.0")
		fake := &fakeServices{dir: t.TempDir(), state: state, pid: 4242}
		env.sys.services = &serviceSystem{manager: func() (service.Manager, error) { return fake, nil }}
		code, out, errOut := env.run("update")
		restarted := strings.Contains(out, "Restarted your agent's background daemon on v0.2.0")
		if code != ExitOK || restarted != (state == service.Running) {
			t.Fatalf("%s: %d %q %q", state, code, out, errOut)
		}
		if got := fake.took(); restarted != slices.Equal(got, []string{"restart"}) {
			t.Fatalf("%s: calls %q", state, got)
		}
	}
}
