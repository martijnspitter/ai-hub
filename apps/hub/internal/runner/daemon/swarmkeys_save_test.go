package daemon

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"
)

// Two saves racing must leave the file of the last in-memory state, never an older one written late (#483).
func TestConcurrentSwarmKeySavesLeaveTheLastState(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "state", "swarm-keys.json")
	d := New(Config{SwarmKeyFile: file})
	var wg sync.WaitGroup
	for i := range 40 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			key := "key-" + string(rune('a'+i%26)) + string(rune('A'+i/26))
			d.keys.mu.Lock()
			d.keys.entries[hashSwarmKey(key)] = swarmKeyEntry{Windows: []keyWindow{{IssuedAt: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}}, Key: key}
			d.keys.mu.Unlock()
			d.keys.saveSwarmKeys()
		}()
	}
	wg.Wait()
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var onDisk map[string]swarmKeyEntry
	if err := json.Unmarshal(raw, &onDisk); err != nil {
		t.Fatal(err)
	}
	d.keys.mu.Lock()
	want := d.keys.entries
	d.keys.mu.Unlock()
	if !reflect.DeepEqual(want, onDisk) {
		t.Fatalf("the file holds %d keys, memory %d: it is not the last state", len(onDisk), len(want))
	}
	if info, _ := os.Stat(file); info.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", info.Mode().Perm())
	}
}
