package daemon

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// trashRig is a daemon on a temp clones root with one clone of acme/api (a real git repo, no worktree) and nothing else.
func trashRig(t *testing.T) (d *Daemon, root, clone string) {
	t.Helper()
	root = func() string { r, _ := filepath.EvalSymlinks(t.TempDir()); return r }()
	d = New(Config{ReposRoot: root})
	clone = filepath.Join(root, "github.com", "acme", "api")
	if err := os.MkdirAll(filepath.Dir(clone), 0o700); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(t.Context(), "git", "init", "-q", "-b", "main", clone).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	d.managed.replace(d.scanManaged())
	if _, ok := d.managed.dirOf("github.com/acme/api"); !ok {
		t.Fatal("the scan doesn't find the clone")
	}
	return d, root, clone
}

func trashEntries(t *testing.T, root string) []string {
	t.Helper()
	entries, _ := os.ReadDir(filepath.Join(root, trashDir))
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// A normal delete: the clone and its empty owner folder go, and nothing stays in the trash.
func TestDeletingAClonePutsItInTheTrashAndRemovesIt(t *testing.T) {
	t.Parallel()
	d, root, clone := trashRig(t)
	d.deleteManaged(context.Background(), "github.com/acme/api", clone)
	if _, err := os.Stat(filepath.Join(root, "github.com")); err == nil {
		t.Fatal("the clone or its empty parents are still there")
	}
	if left := trashEntries(t, root); len(left) != 0 {
		t.Fatalf("the trash still has %v", left)
	}
	if _, ok := d.managed.dirOf("github.com/acme/api"); ok {
		t.Fatal("the daemon still counts the clone")
	}
}

// A daemon killed partway through removing: the clone is not a clone any more (a scan neither uses nor reports it),
// and the next start finishes the removal.
func TestAHalfDeletedCloneIsNeverUsedAndTheStartFinishesIt(t *testing.T) {
	t.Parallel()
	d, root, clone := trashRig(t)
	d.removeAll = func(dir string) error { // takes the .git away, then the daemon "dies"
		_ = os.RemoveAll(filepath.Join(dir, ".git"))
		return errors.New("killed")
	}
	d.deleteManaged(context.Background(), "github.com/acme/api", clone)
	if _, err := os.Stat(clone); err == nil {
		t.Fatal("the clone is still at its place")
	}
	left := trashEntries(t, root)
	if len(left) != 1 {
		t.Fatalf("the trash has %v, want the one half-deleted clone", left)
	}
	if found := d.scanManaged(); len(found) != 0 {
		t.Fatalf("a scan reports %v", found)
	}
	// The next start: a new daemon, with the trash from before.
	next := New(Config{ReposRoot: root})
	next.cleanTrash(context.Background())
	next.wg.Wait()
	if left := trashEntries(t, root); len(left) != 0 {
		t.Fatalf("the start left %v in the trash", left)
	}
}

// A clone a daemon killed mid-clone left in .partial: a scan never reports it, and the next start removes it.
func TestAKilledCloneInPartialIsRemovedAtStart(t *testing.T) {
	t.Parallel()
	d, root, _ := trashRig(t)
	half := filepath.Join(root, partialDir, "0190-killed", ".git")
	if err := os.MkdirAll(half, 0o700); err != nil {
		t.Fatal(err)
	}
	if found := d.scanManaged(); len(found) != 1 {
		t.Fatalf("a scan reports %v, want only the clone", found)
	}
	next := New(Config{ReposRoot: root})
	next.cleanTrash(context.Background())
	next.wg.Wait()
	if entries, _ := os.ReadDir(filepath.Join(root, partialDir)); len(entries) != 0 {
		t.Fatalf("the start left %v in .partial", entries)
	}
	if _, err := os.Stat(filepath.Join(root, "github.com", "acme", "api")); err != nil {
		t.Fatal("the start removed a real clone")
	}
}

// A folder named like the trash is not a repo for a scan, even with a .git in it.
func TestAScanIgnoresTheTrash(t *testing.T) {
	t.Parallel()
	d, root, _ := trashRig(t)
	whole := filepath.Join(root, trashDir, "api-1", ".git")
	if err := os.MkdirAll(whole, 0o700); err != nil {
		t.Fatal(err)
	}
	if found := d.scanManaged(); len(found) != 1 {
		t.Fatalf("a scan reports %v, want only the clone", found)
	}
}
