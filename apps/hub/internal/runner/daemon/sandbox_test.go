package daemon_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
)

// isolatedConfig is a daemon for Anna's agent whose talk turns run in the sandbox, with a canary file next to the
// agent's token file and a secret in the daemon's environment that the sandbox must keep out.
func isolatedConfig(t *testing.T, r *rig, isolation string) daemon.Config {
	t.Helper()
	if _, err := exec.LookPath(isolation); err != nil {
		t.Skipf("%s isn't installed", isolation)
	}
	// The canary lives in the user's home, where the sandboxes deny reads.
	userHome, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	canaryDir, err := os.MkdirTemp(userHome, ".hub-sandbox-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(canaryDir) })
	canary := filepath.Join(canaryDir, "canary")
	if err := os.WriteFile(canary, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	// A second canary in the shared temp dir (/tmp, /var/folders), which nono must not leave readable either (#183).
	canaries := canary
	if isolation == daemon.IsolationNono { // (srt only denies the user's home: a known gap, README)
		tempCanary := filepath.Join(realTempDir(t), "canary")
		if err := os.WriteFile(tempCanary, []byte("secret"), 0o600); err != nil {
			t.Fatal(err)
		}
		canaries += "\n" + tempCanary
	}
	home := realTempDir(t)
	if err := os.WriteFile(filepath.Join(home, "canary-path"), []byte(canaries), 0o600); err != nil {
		t.Fatal(err)
	}
	piDir := t.TempDir() // the owner's pi login, which the sandbox gets a copy of
	if err := os.WriteFile(filepath.Join(piDir, "auth.json"), []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	root := realTempDir(t)
	r.log = filepath.Join(root, "pi", "turns.jsonl") // the sandboxed turns log in their home, the others here too
	if err := os.MkdirAll(filepath.Dir(r.log), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := r.config(daemon.Pi, "FAKE_HARNESS_SECRET=owner-env", "PI_CODING_AGENT_DIR="+piDir)
	cfg.Isolation, cfg.SandboxRoot, cfg.Home = isolation, root, home
	return cfg
}

// A talk turn runs in the sandbox: it gets its own HOME and not the daemon's environment, can't read beside its
// token file, and still reaches the hub; the owner's own work mode runs outside it (#152, ADR-0029).
func TestIsolatedTurnsRunInTheSandbox(t *testing.T) {
	t.Parallel()
	for _, isolation := range []string{daemon.IsolationNono, daemon.IsolationSrt} {
		t.Run(isolation, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			allowAnyoneToWake(t, r.anna)
			cfg := isolatedConfig(t, &r, isolation)
			run(t, cfg)

			other := dm(t, r.bob, "anna/agent", "What does the sync job do?")
			eventually(t, "the sandboxed agent answered Bob", func() bool {
				return len(r.turnsIn(t, other.ThreadId)) == 1 && len(agentReplies(t, r.bob, other.ThreadId)) == 1
			})
			talk := waitFirst(t, "turnsIn", func() []Turn { return r.turnsIn(t, other.ThreadId) })
			if talk.Canary || talk.SecretInEnv || talk.Home != filepath.Join(cfg.SandboxRoot, "pi") {
				t.Fatalf("the sandboxed turn: %+v", talk)
			}
			eventually(t, "the copy of the model login is deleted after the turn", func() bool {
				_, err := os.Stat(filepath.Join(cfg.SandboxRoot, "pi", "pi", "auth.json"))
				return os.IsNotExist(err)
			})

			own := dm(t, r.anna, "anna/agent", "Fix the flaky test")
			eventually(t, "the agent answered Anna", func() bool { return len(r.turnsIn(t, own.ThreadId)) == 1 })
			work := waitFirst(t, "turnsIn", func() []Turn { return r.turnsIn(t, own.ThreadId) })
			if !work.Canary || !work.SecretInEnv {
				t.Fatalf("the owner's own work mode ran in the sandbox: %+v", work)
			}
		})
	}
}

// Without its sandbox, a turn that must be isolated doesn't run.
func TestAnIsolatedTurnNeverRunsWithoutItsSandbox(t *testing.T) {
	r := newRig(t)
	allowAnyoneToWake(t, r.anna)
	cfg := r.config(daemon.Pi)
	cfg.Isolation, cfg.SandboxRoot = daemon.IsolationNono, realTempDir(t)
	t.Setenv("PATH", t.TempDir()) // no nono on it
	run(t, cfg)
	other := dm(t, r.bob, "anna/agent", "What does the sync job do?")
	eventually(t, "the turn failed and left its session ended", func() bool {
		return len(sessions(t, r.anna, other.ThreadId, "ended")) == 1
	})
	if turns := r.turnsIn(t, other.ThreadId); len(turns) != 0 {
		t.Fatalf("a turn ran without its sandbox: %+v", turns)
	}
}
