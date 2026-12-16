package blobstore

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Layout under the data directory (ADR-0039 decision 3).
const (
	blobsDir = "blobs/sha256" // blobs/sha256/<first two hex>/<sha256>
	tmpDir   = "tmp"          // where a blob is written before it is renamed into place; on the same filesystem
)

// Disk is the blob store on a directory the hub owns (HUB_DATA_DIR): one process per directory.
type Disk struct {
	dir string
	now func() time.Time
}

var _ Store = (*Disk)(nil)

// NewDisk opens the store on dir and checks it (Check): a missing or unwritable directory is an error that names the setting.
func NewDisk(dir string) (*Disk, error) {
	d := &Disk{dir: dir, now: time.Now}
	if err := d.Check(context.Background()); err != nil {
		return nil, err
	}
	return d, nil
}

// Dir is the data directory.
func (d *Disk) Dir() string { return d.dir }

// Check reports whether the data directory exists and the hub can write in it, which `hub-server serve` needs to start and
// /readyz to answer. The error says what to do.
func (d *Disk) Check(context.Context) error {
	if d.dir == "" {
		return errors.New("the data directory is not set: set HUB_DATA_DIR to a directory the hub owns (a volume in Docker and Kubernetes, /var/lib/ai-hub in the image)")
	}
	st, err := os.Stat(d.dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("the data directory %q does not exist: create it for the hub's user, or set HUB_DATA_DIR to another directory", d.dir)
	case err != nil:
		return fmt.Errorf("the data directory %q can't be read (%w): check HUB_DATA_DIR and its permissions", d.dir, err)
	case !st.IsDir():
		return fmt.Errorf("HUB_DATA_DIR %q is not a directory", d.dir)
	}
	if err := os.MkdirAll(filepath.Join(d.dir, tmpDir), 0o700); err != nil {
		return fmt.Errorf("the data directory %q is not writable (%w): make it writable for the hub's user, or set HUB_DATA_DIR to another directory", d.dir, err)
	}
	probe, err := os.CreateTemp(filepath.Join(d.dir, tmpDir), "probe-*")
	if err != nil {
		return fmt.Errorf("the data directory %q is not writable (%w): make it writable for the hub's user, or set HUB_DATA_DIR to another directory", d.dir, err)
	}
	name := probe.Name()
	_ = probe.Close()
	return os.Remove(name)
}

// Put implements Store: a temporary file, fsynced, renamed to blobs/sha256/<ab>/<sha256> (atomic; a no-op when the blob is already there).
func (d *Disk) Put(ctx context.Context, _ string, data []byte) (string, error) {
	sum := sha256.Sum256(data)
	key := hex.EncodeToString(sum[:])
	final := d.path(key)
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if _, err := os.Stat(final); err == nil {
		// Already stored: touch it, so a sweep that is about to delete it as old leaves it to the artifact that is being posted.
		now := d.now()
		return key, os.Chtimes(final, now, now)
	}
	if err := os.MkdirAll(filepath.Dir(final), 0o700); err != nil {
		return "", fmt.Errorf("blobstore: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(d.dir, tmpDir), 0o700); err != nil {
		return "", fmt.Errorf("blobstore: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Join(d.dir, tmpDir), "blob-*")
	if err != nil {
		return "", fmt.Errorf("blobstore: %w", err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // gone after the rename; cleans up after a failure
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return "", fmt.Errorf("blobstore: write: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return "", fmt.Errorf("blobstore: fsync: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("blobstore: %w", err)
	}
	if err := os.Rename(tmp.Name(), final); err != nil {
		return "", fmt.Errorf("blobstore: rename: %w", err)
	}
	syncDir(filepath.Dir(final))
	return key, nil
}

// syncDir makes the rename durable where the platform allows it; a failure is not worth failing the write for.
func syncDir(dir string) {
	if f, err := os.Open(dir); err == nil {
		_ = f.Sync()
		_ = f.Close()
	}
}

// Open implements Store.
func (d *Disk) Open(_ context.Context, key string) (io.ReadCloser, int64, error) {
	if !validKey(key) {
		return nil, 0, ErrNotFound
	}
	f, err := os.Open(d.path(key))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, 0, ErrNotFound
	}
	if err != nil {
		return nil, 0, fmt.Errorf("blobstore: %w", err)
	}
	st, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, 0, fmt.Errorf("blobstore: %w", err)
	}
	return f, st.Size(), nil
}

// Delete implements Store.
func (d *Disk) Delete(_ context.Context, key string) error {
	if !validKey(key) {
		return nil
	}
	if err := os.Remove(d.path(key)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("blobstore: %w", err)
	}
	return nil
}

// Blob is a file of the store, as a sweep sees it.
type Blob struct {
	SHA256  string
	ModTime time.Time
}

// List returns every blob in the store (a sweep's input).
func (d *Disk) List(ctx context.Context) ([]Blob, error) {
	var out []Blob
	root := filepath.Join(d.dir, blobsDir)
	err := filepath.WalkDir(root, func(path string, e fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if cerr := ctx.Err(); cerr != nil {
			return cerr
		}
		if e.IsDir() || !validKey(e.Name()) {
			return nil
		}
		info, err := e.Info()
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		out = append(out, Blob{SHA256: e.Name(), ModTime: info.ModTime()})
		return nil
	})
	return out, err
}

// Age is how old the blob is now: since it was written, or last put again.
func (d *Disk) Age(key string) (time.Duration, bool) {
	st, err := os.Stat(d.path(key))
	if err != nil {
		return 0, false
	}
	return d.now().Sub(st.ModTime()), true
}

// SweepTmp removes temporary files older than olderThan, left by a write that died before its rename.
func (d *Disk) SweepTmp(olderThan time.Duration) {
	entries, err := os.ReadDir(filepath.Join(d.dir, tmpDir))
	if err != nil {
		return
	}
	for _, e := range entries {
		if info, err := e.Info(); err == nil && !e.IsDir() && d.now().Sub(info.ModTime()) > olderThan {
			_ = os.Remove(filepath.Join(d.dir, tmpDir, e.Name()))
		}
	}
}

// path is where a blob lives; key is a validated hash.
func (d *Disk) path(key string) string {
	if len(key) < 2 {
		return filepath.Join(d.dir, blobsDir, "invalid")
	}
	return filepath.Join(d.dir, blobsDir, key[:2], key)
}

// validKey says whether s is a SHA-256 in lower-case hex, so a key can never name a path outside the store.
func validKey(s string) bool {
	if len(s) != sha256.Size*2 {
		return false
	}
	return strings.IndexFunc(s, func(r rune) bool { return (r < '0' || r > '9') && (r < 'a' || r > 'f') }) < 0
}
