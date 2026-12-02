package pibridge

import (
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func bridgeFS(version string) fstest.MapFS {
	return fstest.MapFS{
		"package.json":     {Data: []byte(`{"name":"@ai-hub/pi-hub-bridge","version":"` + version + `"}`)},
		"src/index.ts":     {Data: []byte("export default function () {}\n")},
		"src/api/x.gen.ts": {Data: []byte("export type X = string;\n")},
	}
}

// The extracted bridge lives in root/<content hash>, only its owner can read it, root/current points at it, and
// nothing is left of the temporary directory it was written to.
func TestExtractWritesTheBridgeAtomicallyForItsOwnerOnly(t *testing.T) {
	root := filepath.Join(t.TempDir(), "ai-hub", "pi-hub-bridge")
	bridge := bridgeFS("1.2.3")
	dir, err := Extract(root, bridge)
	if err != nil {
		t.Fatal(err)
	}
	hash, _ := Hash(bridge)
	if dir != filepath.Join(root, hash) || !hashDirName.MatchString(hash) {
		t.Fatalf("extracted to %s, hash %s", dir, hash)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "src", "api", "x.gen.ts"))
	if err != nil || string(raw) != "export type X = string;\n" {
		t.Fatalf("extracted file: %q %v", raw, err)
	}
	for _, p := range []string{root, dir, filepath.Join(dir, "src"), filepath.Join(dir, "package.json")} {
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if perm := info.Mode().Perm(); perm&0o077 != 0 {
			t.Errorf("%s is %v: others can read it", p, perm)
		}
	}
	if target, err := os.Readlink(filepath.Join(root, Current)); err != nil || target != hash {
		t.Errorf("current -> %q %v, want %s", target, err, hash)
	}
	if got, want := names(t, root), []string{Current, hash}; !slices.Equal(got, want) {
		t.Errorf("root holds %v: a temporary directory or link was left behind", got)
	}
}

// A second run reuses the extracted bridge; a hub with another bridge extracts it next to it and repoints current.
func TestExtractReusesTheBridgeAndReplacesItWhenItChanges(t *testing.T) {
	root := t.TempDir()
	first, err := Extract(root, bridgeFS("1.2.3"))
	if err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(first, "reused")
	if err := os.WriteFile(marker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	again, err := Extract(root, bridgeFS("1.2.3"))
	if err != nil || again != first {
		t.Fatalf("second run: %s %v, want %s", again, err, first)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Errorf("the second run rewrote the bridge instead of reusing it: %v", err)
	}

	next, err := Extract(root, bridgeFS("1.3.0"))
	if err != nil || next == first {
		t.Fatalf("a changed bridge: %s %v", next, err)
	}
	if target, _ := os.Readlink(filepath.Join(root, Current)); target != filepath.Base(next) {
		t.Errorf("current -> %s, want %s", target, filepath.Base(next))
	}
	raw, err := os.ReadFile(filepath.Join(root, Current, "package.json"))
	var pkg struct{ Version string }
	if err != nil || json.Unmarshal(raw, &pkg) != nil || pkg.Version != "1.3.0" {
		t.Errorf("current's package.json: %s %v", raw, err)
	}
	if _, err := os.Stat(first); err != nil {
		t.Errorf("the previous bridge is gone, but an older daemon may still use it: %v", err)
	}
}

// Old hash directories are pruned, keeping the newest three besides the one in use; other files in the root stay.
func TestExtractPrunesOldBridges(t *testing.T) {
	root := t.TempDir()
	var old []string
	for i, v := range []string{"1.0.0", "1.1.0", "1.2.0", "1.3.0", "1.4.0"} {
		dir, err := Extract(root, bridgeFS(v))
		if err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(time.Duration(i-10) * time.Hour)
		if err := os.Chtimes(dir, at, at); err != nil {
			t.Fatal(err)
		}
		old = append(old, filepath.Base(dir))
	}
	if err := os.WriteFile(filepath.Join(root, "package.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	inUse, err := Extract(root, bridgeFS("2.0.0"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Base(inUse), old[2], old[3], old[4], Current, "package.json"}
	slices.Sort(want)
	if got := names(t, root); !slices.Equal(got, want) {
		t.Errorf("after pruning: %v, want %v", got, want)
	}
}

func TestTheEmbeddedBridgeHasItsRuntimeFilesOnly(t *testing.T) {
	files := Files()
	for _, p := range []string{"package.json", "README.md", "src/index.ts"} {
		if _, err := fs.Stat(files, p); err != nil {
			t.Fatalf("the embedded bridge lacks %s (run make assets): %v", p, err)
		}
	}
	_ = fs.WalkDir(files, ".", func(p string, _ fs.DirEntry, _ error) error {
		if strings.HasSuffix(p, ".test.ts") || path.Base(p) == "test-fixtures.ts" {
			t.Errorf("the embedded bridge carries a test file: %s", p)
		}
		return nil
	})
}

func names(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.Name())
	}
	slices.Sort(out)
	return out
}
