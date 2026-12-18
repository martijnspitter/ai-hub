package setupcheck_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/skills"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/service"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/setupcheck"
)

func wantResult(t *testing.T, got setupcheck.Result, id string, status setupcheck.Status, detail, fix string) {
	t.Helper()
	if got.ID != id || got.Status != status || !strings.Contains(got.Detail, detail) || got.Fix != fix {
		t.Errorf("got %+v, want %s %s containing %q, fix %q", got, id, status, detail, fix)
	}
}

func TestSkill(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	wantResult(t, setupcheck.Skill(home, "v1.0.0"), "skill", setupcheck.OK, "no harness folder", "")

	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o700); err != nil {
		t.Fatal(err)
	}
	wantResult(t, setupcheck.Skill(home, "v1.0.0"), "skill", setupcheck.Fail, "Claude Code: not installed", "hub skill install")

	dir := filepath.Join(home, ".claude", "skills", "hub")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), skills.Stub("v0.9.0"), 0o600); err != nil {
		t.Fatal(err)
	}
	wantResult(t, setupcheck.Skill(home, "v1.0.0"), "skill", setupcheck.Fail, "Claude Code: stale (written by v0.9.0, this hub is v1.0.0)", "hub skill install")

	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), skills.Stub("v1.0.0"), 0o600); err != nil {
		t.Fatal(err)
	}
	wantResult(t, setupcheck.Skill(home, "v1.0.0"), "skill", setupcheck.OK, "current for Claude Code", "")
}

func TestSkillLeavesAFolderThatIsNotOursAlone(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	dir := filepath.Join(home, ".claude", "skills", "hub")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("someone else's hub skill"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := setupcheck.Skill(home, "v1.0.0"); !got.Passed() {
		t.Errorf("a skill that isn't ours is never written, so it's no failure: %+v", got)
	}
}

// fakeExec answers programs by name and records what ran.
type fakeExec struct {
	out map[string]string
	err map[string]error
	ran []string
}

func (f *fakeExec) run(_ context.Context, name string, args ...string) ([]byte, error) {
	f.ran = append(f.ran, name+" "+strings.Join(args, " "))
	key := filepath.Base(name)
	return []byte(f.out[key]), f.err[key]
}

func binDir(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, n := range names {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("#!/bin/sh\n"), 0o755); err != nil { //nolint:gosec // a fake executable
			t.Fatal(err)
		}
	}
	return dir
}

func TestCheckHarness(t *testing.T) {
	t.Parallel()
	pi := setupcheck.Harness{Name: "pi", Bin: "pi"}
	claude := setupcheck.Harness{Name: "claude-code", Bin: "claude"}
	ctx := context.Background()

	t.Run("found and starts", func(t *testing.T) {
		t.Parallel()
		f := &fakeExec{out: map[string]string{"pi": "pi 1.6.0\n"}}
		got := setupcheck.CheckHarness(ctx, f.run, binDir(t, "pi", "claude"), pi, []setupcheck.Harness{claude})
		wantResult(t, got, "harness", setupcheck.OK, "pi starts: pi 1.6.0 (also found: claude-code)", "")
		if len(f.ran) != 1 || !strings.HasSuffix(f.ran[0], "pi --version") {
			t.Errorf("ran %q", f.ran)
		}
	})
	t.Run("not found, another is", func(t *testing.T) {
		t.Parallel()
		got := setupcheck.CheckHarness(ctx, (&fakeExec{}).run, binDir(t, "claude"), pi, []setupcheck.Harness{claude})
		wantResult(t, got, "harness", setupcheck.Fail, "pi isn't found", "hub daemon start --harness claude-code")
	})
	t.Run("not found at all", func(t *testing.T) {
		t.Parallel()
		got := setupcheck.CheckHarness(ctx, (&fakeExec{}).run, binDir(t), pi, []setupcheck.Harness{claude})
		wantResult(t, got, "harness", setupcheck.Fail, "pi isn't found", "install pi (or another harness the daemon runs), then run hub doctor again")
	})
	t.Run("found but doesn't start", func(t *testing.T) {
		t.Parallel()
		f := &fakeExec{out: map[string]string{"pi": "node: command not found\n"}, err: map[string]error{"pi": errors.New("exit status 127")}}
		got := setupcheck.CheckHarness(ctx, f.run, binDir(t, "pi"), pi, nil)
		wantResult(t, got, "harness", setupcheck.Fail, "`pi --version` fails: exit status 127 (node: command not found)", "run `pi --version` yourself and fix what it says, then run hub doctor again")
	})
	t.Run("a path to the binary", func(t *testing.T) {
		t.Parallel()
		dir := binDir(t, "my-pi")
		f := &fakeExec{out: map[string]string{"my-pi": "1.0"}}
		got := setupcheck.CheckHarness(ctx, f.run, "", setupcheck.Harness{Name: "pi", Bin: filepath.Join(dir, "my-pi")}, nil)
		wantResult(t, got, "harness", setupcheck.OK, "pi starts", "")
	})
}

// fakeManager is a service manager that only answers what the daemon check asks.
type fakeManager struct {
	service.Manager
	status  service.Status
	err     error
	current bool
}

func (f fakeManager) Status(context.Context) (service.Status, error) { return f.status, f.err }
func (f fakeManager) Current(service.Spec) bool                      { return f.current }

func TestCheckDaemon(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	running := fakeManager{status: service.Status{State: service.Running, PID: 4242}, current: true}

	binary := filepath.Join(t.TempDir(), "hub")
	if err := os.WriteFile(binary, []byte("x"), 0o755); err != nil { //nolint:gosec // a fake executable
		t.Fatal(err)
	}
	replacedAt := func(at time.Time) {
		if err := os.Chtimes(binary, at, at); err != nil {
			t.Fatal(err)
		}
	}
	ps := func(elapsed string) service.Exec {
		return func(_ context.Context, name string, args ...string) ([]byte, error) {
			if name != "ps" || strings.Join(args, " ") != "-o etime= -p 4242" {
				t.Errorf("ran %s %q", name, args)
			}
			return []byte("  " + elapsed + "\n"), nil
		}
	}
	probe := func(m service.Manager) setupcheck.DaemonProbe {
		return setupcheck.DaemonProbe{Manager: m, Binary: binary, Version: "v1.0.0", Run: ps("01:00:00"), Now: func() time.Time { return now }}
	}

	t.Run("running on this binary", func(t *testing.T) {
		replacedAt(now.Add(-24 * time.Hour))
		wantResult(t, setupcheck.CheckDaemon(ctx, probe(running)), "daemon", setupcheck.OK, "the background service runs (pid 4242), hub 1.0.0", "")
	})
	t.Run("started before the binary was replaced", func(t *testing.T) {
		replacedAt(now.Add(-10 * time.Minute)) // the daemon is an hour old
		wantResult(t, setupcheck.CheckDaemon(ctx, probe(running)), "daemon", setupcheck.Fail, "started before this hub binary was replaced", "hub daemon restart")
	})
	t.Run("ps age in days", func(t *testing.T) {
		replacedAt(now.Add(-100 * time.Hour))
		p := probe(running)
		p.Run = ps("3-02:00:00") // 74 hours: older than the binary
		wantResult(t, setupcheck.CheckDaemon(ctx, p), "daemon", setupcheck.OK, "runs (pid 4242)", "")
		replacedAt(now.Add(-24 * time.Hour))
		wantResult(t, setupcheck.CheckDaemon(ctx, p), "daemon", setupcheck.Fail, "older version", "hub daemon restart")
	})
	t.Run("ps unavailable is no failure", func(t *testing.T) {
		replacedAt(now)
		p := probe(running)
		p.Run = func(context.Context, string, ...string) ([]byte, error) { return nil, errors.New("no ps") }
		if got := setupcheck.CheckDaemon(ctx, p); !got.Passed() {
			t.Errorf("%+v", got)
		}
	})
	t.Run("another binary's service file", func(t *testing.T) {
		replacedAt(now.Add(-24 * time.Hour))
		other := running
		other.current = false
		wantResult(t, setupcheck.CheckDaemon(ctx, probe(other)), "daemon", setupcheck.Fail, "isn't on this hub binary, hub 1.0.0", "hub daemon start")
	})
	t.Run("not installed", func(t *testing.T) {
		m := fakeManager{status: service.Status{State: service.NotInstalled}}
		wantResult(t, setupcheck.CheckDaemon(ctx, probe(m)), "daemon", setupcheck.Fail, "isn't installed", "hub daemon start")
	})
	t.Run("stopped", func(t *testing.T) {
		m := fakeManager{status: service.Status{State: service.Stopped}}
		wantResult(t, setupcheck.CheckDaemon(ctx, probe(m)), "daemon", setupcheck.Fail, "installed but stopped", "hub daemon start")
	})
	t.Run("the service manager fails", func(t *testing.T) {
		m := fakeManager{err: errors.New("launchctl: boom")}
		wantResult(t, setupcheck.CheckDaemon(ctx, probe(m)), "daemon", setupcheck.Fail, "launchctl: boom", "hub daemon status")
	})
	t.Run("no service manager", func(t *testing.T) {
		p := setupcheck.DaemonProbe{ManagerErr: errors.New("only macOS and Linux")}
		wantResult(t, setupcheck.CheckDaemon(ctx, p), "daemon", setupcheck.Fail, "only macOS and Linux", "hub daemon run")
	})
	t.Run("a daemon in the foreground", func(t *testing.T) {
		m := fakeManager{status: service.Status{State: service.NotInstalled}}
		p := probe(m)
		p.ForegroundPID = 77
		wantResult(t, setupcheck.CheckDaemon(ctx, p), "daemon", setupcheck.OK, "in the foreground (pid 77)", "")
		p.Manager, p.ManagerErr = nil, errors.New("no manager")
		wantResult(t, setupcheck.CheckDaemon(ctx, p), "daemon", setupcheck.OK, "in the foreground (pid 77)", "")
	})
}

func TestResultsHaveTheStableShape(t *testing.T) {
	t.Parallel()
	if got := setupcheck.IDs(); len(got) != 6 || got[0] != "hub" || got[5] != "runner" {
		t.Errorf("ids %q", got)
	}
	if r := setupcheck.Skip("runner", "the hub isn't reachable"); r.Status != setupcheck.Skipped || r.Passed() || r.Fix != "" {
		t.Errorf("%+v", r)
	}
}

// A recipe that can't run hub fails the harness check, under the harness check's id (ids stay stable, #813), with a fix that
// contains no path and no secret (#819).
func TestHubBlocked(t *testing.T) {
	t.Parallel()
	got := setupcheck.HubBlocked(setupcheck.Harness{Name: "claude-code", Bin: "claude"}, []string{"work mode", "work mode (resumed)"})
	wantResult(t, got, "harness", setupcheck.Fail, "claude-code's recipe can't run `hub` in work mode, work mode (resumed)", "hub update, then hub daemon restart (this hub binary's recipe for claude-code doesn't allow `Bash(hub *)`)")
}
