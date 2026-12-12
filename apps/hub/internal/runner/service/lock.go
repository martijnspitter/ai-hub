package service

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Holder is the process that runs the daemon of one runner on this machine: one per hub server and config dir.
type Holder struct {
	PID     int
	Service bool // the service manager runs it (hub daemon start), else it runs in the foreground (hub daemon run)
}

// Describe names the holder for a message.
func (h Holder) Describe() string {
	if h.Service {
		return fmt.Sprintf("the background daemon (pid %d)", h.PID)
	}
	return fmt.Sprintf("a hub daemon in the foreground (pid %d)", h.PID)
}

// LockPath is the lock file of the daemon for server: in the config dir, named by a hash of the server's URL.
func LockPath(configDir, server string) string {
	sum := sha256.Sum256([]byte(server))
	return filepath.Join(configDir, "daemon-"+hex.EncodeToString(sum[:6])+".lock")
}

// Lock is a held daemon lock; Release lets it go.
type Lock struct{ f *os.File }

// Release unlocks and closes the lock file. The file stays: a lock file without a lock is free.
func (l *Lock) Release() {
	if l == nil || l.f == nil {
		return
	}
	_ = syscall.Flock(int(l.f.Fd()), syscall.LOCK_UN)
	_ = l.f.Close()
	l.f = nil
}

// Acquire takes the lock at path for me. When another process holds it, it returns that process instead. The lock is
// the kernel's (flock): a daemon that crashed holds nothing.
func Acquire(path string, me Holder) (*Lock, *Holder, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, nil, err
	}
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600) //nolint:gosec // our own lock file in the config dir
	if err != nil {
		return nil, nil, err
	}
	err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	for try := 0; errors.Is(err, syscall.EWOULDBLOCK) && try < 3; try++ {
		time.Sleep(20 * time.Millisecond) // Held looks for a moment: don't mistake it for a daemon
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	}
	if err != nil {
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			other := readHolder(path)
			return nil, &other, nil
		}
		return nil, nil, err
	}
	content := fmt.Sprintf("pid=%d\nservice=%t\n", me.PID, me.Service)
	if err := f.Truncate(0); err != nil {
		_ = f.Close()
		return nil, nil, err
	}
	if _, err := f.WriteAt([]byte(content), 0); err != nil {
		_ = f.Close()
		return nil, nil, err
	}
	return &Lock{f: f}, nil, nil
}

// Held is the process holding the lock at path, or nil when nobody does.
func Held(path string) (*Holder, error) {
	f, err := os.Open(path) //nolint:gosec // our own lock file in the config dir
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB); err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) {
			h := readHolder(path)
			return &h, nil
		}
		return nil, err
	}
	_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	return nil, nil
}

func readHolder(path string) Holder {
	raw, _ := os.ReadFile(path) //nolint:gosec // our own lock file in the config dir
	var h Holder
	for line := range strings.Lines(string(raw)) {
		key, value, _ := strings.Cut(strings.TrimSpace(line), "=")
		switch key {
		case "pid":
			h.PID, _ = strconv.Atoi(value)
		case "service":
			h.Service = value == "true"
		}
	}
	return h
}
