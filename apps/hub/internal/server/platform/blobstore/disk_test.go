package blobstore

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func sum(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func TestPutOpenDeleteRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()
	d, err := NewDisk(dir)
	if err != nil {
		t.Fatal(err)
	}
	key, err := d.Put(ctx, "text/html", []byte("<p>hi</p>"))
	if err != nil || key != sum("<p>hi</p>") {
		t.Fatalf("Put = %q, %v", key, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "blobs", "sha256", key[:2], key)); err != nil {
		t.Fatalf("the blob is not at blobs/sha256/<ab>/<sha256>: %v", err)
	}
	r, size, err := d.Open(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(r)
	_ = r.Close()
	if string(got) != "<p>hi</p>" || size != 9 {
		t.Fatalf("Open = %q (%d bytes)", got, size)
	}
	// The same bytes again are stored once.
	if again, err := d.Put(ctx, "text/html", []byte("<p>hi</p>")); err != nil || again != key {
		t.Fatalf("second Put = %q, %v", again, err)
	}
	if blobs, _ := d.List(ctx); len(blobs) != 1 {
		t.Fatalf("blobs = %+v, want one", blobs)
	}
	if err := d.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.Open(ctx, key); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Open after Delete = %v, want ErrNotFound", err)
	}
	if err := d.Delete(ctx, key); err != nil {
		t.Fatalf("deleting what is gone is no error: %v", err)
	}
	entries, _ := os.ReadDir(filepath.Join(dir, "tmp"))
	if len(entries) != 0 {
		t.Fatalf("temporary files are left: %v", entries)
	}
}

func TestAKeyThatIsNotAHashNamesNoFile(t *testing.T) {
	t.Parallel()
	d, err := NewDisk(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"", "../../etc/passwd", strings.Repeat("A", 64), strings.Repeat("a", 63), strings.Repeat("g", 64)} {
		if _, _, err := d.Open(context.Background(), key); !errors.Is(err, ErrNotFound) {
			t.Errorf("Open(%q) = %v, want ErrNotFound", key, err)
		}
		if err := d.Delete(context.Background(), key); err != nil {
			t.Errorf("Delete(%q) = %v", key, err)
		}
	}
}

func TestPuttingAgainTouchesTheBlobSoASweepSparesIt(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()
	d, _ := NewDisk(dir)
	key, _ := d.Put(ctx, "text/html", []byte("x"))
	old := time.Now().Add(-3 * time.Hour)
	if err := os.Chtimes(d.path(key), old, old); err != nil {
		t.Fatal(err)
	}
	if age, _ := d.Age(key); age < 2*time.Hour {
		t.Fatalf("setup: age %v", age)
	}
	if _, err := d.Put(ctx, "text/html", []byte("x")); err != nil {
		t.Fatal(err)
	}
	if age, ok := d.Age(key); !ok || age > time.Minute {
		t.Fatalf("age after a second Put = %v", age)
	}
}

func TestCheckSaysWhatIsWrongAndNamesTheSetting(t *testing.T) {
	t.Parallel()
	missing := filepath.Join(t.TempDir(), "nope")
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, dir := range map[string]string{"unset": "", "missing": missing, "a file": file} {
		_, err := NewDisk(dir)
		if err == nil || !strings.Contains(err.Error(), "HUB_DATA_DIR") {
			t.Errorf("%s: error = %v, want one that names HUB_DATA_DIR", name, err)
		}
	}
	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		ro := t.TempDir()
		if err := os.Chmod(ro, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(ro, 0o700) })
		if _, err := NewDisk(ro); err == nil || !strings.Contains(err.Error(), "not writable") || !strings.Contains(err.Error(), "HUB_DATA_DIR") {
			t.Errorf("read-only: error = %v", err)
		}
	}
}

func TestSweepTmpRemovesOnlyOldFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	d, _ := NewDisk(dir)
	oldFile, newFile := filepath.Join(dir, "tmp", "blob-old"), filepath.Join(dir, "tmp", "blob-new")
	for _, f := range []string{oldFile, newFile} {
		if err := os.WriteFile(f, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	old := time.Now().Add(-2 * time.Hour)
	_ = os.Chtimes(oldFile, old, old)
	d.SweepTmp(time.Hour)
	if _, err := os.Stat(oldFile); err == nil {
		t.Error("the old temporary file is still there")
	}
	if _, err := os.Stat(newFile); err != nil {
		t.Errorf("the new one is gone: %v", err)
	}
}

func TestSweepDeletesOldBlobsNothingNames(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d, _ := NewDisk(t.TempDir())
	put := func(content string, age time.Duration) string {
		key, err := d.Put(ctx, "text/html", []byte(content))
		if err != nil {
			t.Fatal(err)
		}
		old := time.Now().Add(-age)
		if err := os.Chtimes(d.path(key), old, old); err != nil {
			t.Fatal(err)
		}
		return key
	}
	named, orphan, young := put("named", 3*time.Hour), put("orphan", 3*time.Hour), put("young orphan", time.Minute)
	var locks Locks
	n, err := d.Sweep(ctx, SweepOptions{
		MinAge: time.Hour, Lock: locks.Lock,
		Referenced: func(_ context.Context, shas []string) (map[string]bool, error) {
			out := map[string]bool{}
			for _, s := range shas {
				out[s] = s == named
			}
			return out, nil
		},
	})
	if err != nil || n != 1 {
		t.Fatalf("Sweep = %d, %v; want 1 deleted", n, err)
	}
	for key, want := range map[string]bool{named: true, orphan: false, young: true} {
		_, _, err := d.Open(ctx, key)
		if (err == nil) != want {
			t.Errorf("blob %.8s present = %v, want %v", key, err == nil, want)
		}
	}
}

func TestLocksSerializeOneBlob(t *testing.T) {
	t.Parallel()
	var l Locks
	sha := sum("x")
	unlock := l.Lock(sha)
	got := make(chan struct{})
	go func() { l.Lock(sha)(); close(got) }()
	select {
	case <-got:
		t.Fatal("a second Lock of the same blob got through")
	case <-time.After(50 * time.Millisecond):
	}
	unlock()
	select {
	case <-got:
	case <-time.After(time.Second):
		t.Fatal("the second Lock never got through")
	}
}
