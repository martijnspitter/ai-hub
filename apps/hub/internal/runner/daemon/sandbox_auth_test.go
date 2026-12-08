package daemon

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func piAuthDaemon(t *testing.T) (*Daemon, string) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "nono"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	owner := t.TempDir()
	if err := os.WriteFile(filepath.Join(owner, "auth.json"), []byte(`{"fake":"login"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	d := New(Config{
		Recipe: piRecipeWithBin("sh"), Server: "https://hub.acme.test", TokenFile: "/run/agent-token",
		Isolation: IsolationNono, Env: append(os.Environ(), "PI_CODING_AGENT_DIR="+owner), SandboxRoot: root,
	})
	return d, filepath.Join(root, "pi", "pi", "auth.json")
}

func isolateTurn(t *testing.T, d *Daemon) func() {
	t.Helper()
	_, _, _, cleanup, err := d.isolate(execTurn{mode: client.WakeModeTalk, dir: t.TempDir()}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return cleanup
}

// The first of two overlapping isolated pi turns to end must leave the login to the other; the last removes it (#480).
func TestOverlappingIsolatedPiTurnsShareTheLogin(t *testing.T) {
	d, auth := piAuthDaemon(t)
	first, second := isolateTurn(t, d), isolateTurn(t, d)
	first()
	first() // releasing twice must not drop the other's reference
	if _, err := os.Stat(auth); err != nil {
		t.Fatalf("the second turn lost its login: %v", err)
	}
	second()
	if _, err := os.Stat(auth); !os.IsNotExist(err) {
		t.Fatalf("the login copy outlived both turns: %v", err)
	}
	// and a later turn gets a fresh copy
	third := isolateTurn(t, d)
	if _, err := os.Stat(auth); err != nil {
		t.Fatal(err)
	}
	third()
}

// A turn that joins a live copy keeps what pi refreshed in it.
func TestJoiningTurnKeepsRefreshedLogin(t *testing.T) {
	d, auth := piAuthDaemon(t)
	first := isolateTurn(t, d)
	if err := os.WriteFile(auth, []byte(`{"refreshed":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	second := isolateTurn(t, d)
	if raw, _ := os.ReadFile(auth); string(raw) != `{"refreshed":true}` {
		t.Fatalf("the refreshed login was overwritten: %s", raw)
	}
	first()
	second()
}

// Releases (a cancelled or panicking turn runs its deferred cleanup) race safely; the count ends at zero.
func TestPiLoginReferencesUnderRace(t *testing.T) {
	d, auth := piAuthDaemon(t)
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			func() {
				defer func() { _ = recover() }()
				defer isolateTurn(t, d)()
				if _, err := os.Stat(auth); err != nil {
					t.Errorf("a live turn has no login: %v", err)
				}
			}()
		}()
	}
	wg.Wait()
	if _, err := os.Stat(auth); !os.IsNotExist(err) {
		t.Fatalf("the login copy outlived every turn: %v", err)
	}
}

// A failed copy takes no reference.
func TestFailedPiLoginCopyTakesNoReference(t *testing.T) {
	d, auth := piAuthDaemon(t)
	d.cfg.Env = append(d.cfg.Env, "PI_CODING_AGENT_DIR="+t.TempDir()) // no auth.json there
	if _, _, _, _, err := d.isolate(execTurn{mode: client.WakeModeTalk, dir: t.TempDir()}, nil, nil); err == nil {
		t.Fatal("want an error")
	}
	if len(d.shared.refs) != 0 {
		t.Fatalf("refs = %v", d.shared.refs)
	}
	_ = auth
}

func piRecipeWithBin(bin string) Recipe {
	r := Pi
	r.Bin = bin
	return r
}
