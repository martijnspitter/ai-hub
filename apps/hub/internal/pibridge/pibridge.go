// Package pibridge carries the pi hub bridge (packages/pi-hub-bridge) inside the hub binary (#142), so pi sessions
// get their hub tools from the bridge of this very hub: hub daemon --harness pi and hub pi install extract it to
// $XDG_DATA_HOME/ai-hub/pi-hub-bridge/<content hash> and load it from there. bridge/ here is a copy of the bridge's
// runtime files (package.json stamped with the hub's version, README.md, src/ without tests) that `make assets`
// writes; it is gitignored build output. Edit packages/pi-hub-bridge, never the copy.
package pibridge

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"
)

// Missing bridge/? Run `make assets` from the repository root (a fresh clone: `make setup`).
//
//go:embed bridge
var embedded embed.FS

// Files are the embedded bridge's files, rooted at its package.json.
func Files() fs.FS {
	sub, err := fs.Sub(embedded, "bridge")
	if err != nil {
		panic(err) // the embed pattern guarantees bridge/ exists
	}
	return sub
}

// Current is the name of the symlink in the root that points at the most recently extracted bridge: hub pi install
// registers it with pi, so pi keeps one entry that every extraction (a newer hub) repoints.
const Current = "current"

// keepOld is how many hash directories besides the one in use an extraction keeps (newest first): dev builds stamp
// a new version per commit, and an older daemon that's still running may use one.
const keepOld = 3

// hashDirName matches the directories Extract creates, the only ones it prunes.
var hashDirName = regexp.MustCompile(`^[0-9a-f]{16}$`)

// Root is where extracted bridges live: $XDG_DATA_HOME/ai-hub/pi-hub-bridge, default ~/.local/share/…. A data
// directory, not a cache: pi's settings refer to it.
func Root() (string, error) {
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		data = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(data, "ai-hub", "pi-hub-bridge"), nil
}

// Hash names a bridge by its content: its files' paths and bytes.
func Hash(bridge fs.FS) (string, error) {
	h := sha256.New()
	err := fs.WalkDir(bridge, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := fs.ReadFile(bridge, p)
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintf(h, "%s\x00%d\x00", p, len(raw))
		_, _ = h.Write(raw)
		return nil
	})
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil))[:16], nil
}

// Extract makes the bridge available in root/<hash> and returns that directory. It reuses the directory when it's
// there; otherwise it writes the files to a temporary directory (0700) and renames it into place, so a directory
// with the hash is always complete, also when two hubs extract at once. It then repoints root/current at it and
// prunes old hash directories; pruning never fails the extraction.
func Extract(root string, bridge fs.FS) (string, error) {
	hash, err := Hash(bridge)
	if err != nil {
		return "", fmt.Errorf("hash the pi hub bridge: %w", err)
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return "", err
	}
	dir := filepath.Join(root, hash)
	if info, err := os.Stat(dir); err == nil && info.IsDir() {
		now := time.Now()
		_ = os.Chtimes(dir, now, now) // most recently used, so pruning keeps it longest
	} else if err := writeAtomically(root, dir, bridge); err != nil {
		return "", fmt.Errorf("extract the pi hub bridge to %s: %w", dir, err)
	}
	if err := pointCurrent(root, hash); err != nil {
		return "", fmt.Errorf("point %s at the pi hub bridge: %w", filepath.Join(root, Current), err)
	}
	prune(root, hash)
	return dir, nil
}

func writeAtomically(root, dir string, bridge fs.FS) error {
	tmp, err := os.MkdirTemp(root, ".extract-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }() // nothing left after a successful rename
	err = fs.WalkDir(bridge, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == "." {
			return err
		}
		target := filepath.Join(tmp, filepath.FromSlash(p))
		if d.IsDir() {
			return os.Mkdir(target, 0o700)
		}
		raw, err := fs.ReadFile(bridge, p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, raw, 0o600)
	})
	if err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0o700); err != nil {
		return err
	}
	if err := os.Rename(tmp, dir); err != nil {
		// Another hub extracted the same bridge meanwhile: its directory is just as complete.
		if info, statErr := os.Stat(dir); statErr == nil && info.IsDir() {
			return nil
		}
		return err
	}
	return nil
}

// pointCurrent replaces root/current with a symlink to hash (relative, so the root may move) in one rename.
func pointCurrent(root, hash string) error {
	link := filepath.Join(root, Current)
	if target, err := os.Readlink(link); err == nil && target == hash {
		return nil
	}
	tmp := filepath.Join(root, fmt.Sprintf(".current-%d", time.Now().UnixNano()))
	if err := os.Symlink(hash, tmp); err != nil {
		return err
	}
	if err := os.Rename(tmp, link); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// prune removes hash directories other than the one in use and current's target, keeping the newest keepOld.
func prune(root, inUse string) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	current, _ := os.Readlink(filepath.Join(root, Current))
	type old struct {
		name    string
		modTime time.Time
	}
	var olds []old
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || !hashDirName.MatchString(name) || name == inUse || name == filepath.Base(current) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		olds = append(olds, old{name, info.ModTime()})
	}
	slices.SortFunc(olds, func(a, b old) int { return b.modTime.Compare(a.modTime) })
	for _, o := range olds[min(keepOld, len(olds)):] {
		_ = os.RemoveAll(filepath.Join(root, o.name))
	}
}

// ExtractEmbedded extracts the embedded bridge into Root.
func ExtractEmbedded() (string, error) {
	root, err := Root()
	if err != nil {
		return "", err
	}
	return Extract(root, Files())
}
