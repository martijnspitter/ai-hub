package transcript

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

var update = os.Getenv("UPDATE_GOLDEN") != ""

func renderFile(t *testing.T, harness, fixture string, opts Options) string {
	t.Helper()
	var out bytes.Buffer
	r := NewRenderer(&out, opts)
	err := Lines(context.Background(), filepath.Join("testdata", fixture), false, time.Millisecond, func(line []byte) error {
		for _, it := range Parse(harness, line) {
			if err := r.Render(it); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(want) != got {
		t.Errorf("%s differs:\n--- got\n%s\n--- want\n%s", name, got, want)
	}
}

func TestRenderGolden(t *testing.T) {
	for _, c := range []struct{ harness, fixture string }{{HarnessPi, "pi"}, {HarnessClaudeCode, "claude"}} {
		golden(t, c.fixture+".golden", renderFile(t, c.harness, c.fixture+".jsonl", Options{}))
		golden(t, c.fixture+".full.golden", renderFile(t, c.harness, c.fixture+".jsonl", Options{Full: true}))
	}
}

func TestFindLooksInTheHarnessFoldersAndTheSandbox(t *testing.T) {
	home, cache := t.TempDir(), t.TempDir()
	roots := Roots{Home: home, CacheDir: cache}
	put := func(path string) string {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("{}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	id := "7b1e0c52-3a4d-4f6e-8a90-1c2d3e4f5a6b"
	if _, tried, _ := Find(HarnessPi, id, roots); len(tried) != 2 {
		t.Fatalf("tried %v", tried)
	}
	own := put(filepath.Join(home, ".pi", "agent", "sessions", "--work-acme--", "2026-01-05T09-00-00Z_"+id+".jsonl"))
	if got, _, _ := Find(HarnessPi, id, roots); got != own {
		t.Errorf("pi's own folder: %q", got)
	}
	_ = os.Remove(own)
	box := put(filepath.Join(cache, "ai-hub", "sandbox", "pi", "sessions", "--work--", "2026-01-05T09-00-00Z_"+id+".jsonl"))
	if got, _, _ := Find(HarnessPi, id, roots); got != box {
		t.Errorf("pi's sandbox: %q", got)
	}
	cl := put(filepath.Join(home, ".claude", "projects", "-work-acme", id+".jsonl"))
	if got, _, _ := Find(HarnessClaudeCode, id, roots); got != cl {
		t.Errorf("claude: %q", got)
	}
	cb := put(filepath.Join(cache, "ai-hub", "sandbox", "claude-code", "claude", "projects", "-x", "abc.jsonl"))
	if got, _, _ := Find(HarnessClaudeCode, "abc", roots); got != cb {
		t.Errorf("claude sandbox: %q", got)
	}
	for _, bad := range []string{"../x", "a/b", "*", "", "a b"} {
		if _, _, err := Find(HarnessPi, bad, roots); err == nil {
			t.Errorf("resume id %q accepted", bad)
		}
	}
	if _, _, err := Find("codex", id, roots); err == nil {
		t.Error("unknown harness accepted")
	}
}

func TestLinesFollowsAppendedLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.jsonl")
	if err := os.WriteFile(path, []byte("one\ntw"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var mu sync.Mutex
	var got []string
	done := make(chan error, 1)
	go func() {
		done <- Lines(ctx, path, true, time.Millisecond, func(l []byte) error {
			mu.Lock()
			defer mu.Unlock()
			got = append(got, string(l))
			return nil
		})
	}()
	wait := func(n int) {
		t.Helper()
		for i := 0; i < 2000; i++ {
			mu.Lock()
			k := len(got)
			mu.Unlock()
			if k >= n {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatalf("waited for %d lines, got %v", n, got)
	}
	wait(1)
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	_, _ = f.WriteString("o\nthree\n")
	_ = f.Close()
	wait(3)
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != "one,two,three" {
		t.Errorf("got %v", got)
	}
}
