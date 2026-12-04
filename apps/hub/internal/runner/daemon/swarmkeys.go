package daemon

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Swarm keys (#175, ADR-0029). A sub-agent runs with the owner's rights, so only an owner's own work-mode turn may start
// a swarm: the daemon gives exactly those turns a random HUB_SWARM_KEY (env, never argv or logs), the hub keeps only its
// SHA-256 on the swarm, and the daemon runs a sub-agent only if its swarm's hash is one of the keys it issued AND the
// sub-agent was requested while that turn ran. A key is good only while its turn runs: one that leaks (a transcript, a
// thread) is useless afterwards. A talk-mode session, a handoff's work or a sub-agent has no key, and a forged key
// matches nothing the daemon issued.
//
// Residual risk (ADR-0029, accepted): an unisolated pi talk session has bash and could read a running work turn's
// environment while that turn runs. Isolation (--isolation) closes it.

// keyRetention is how long a key whose turn ended is remembered, unless a swarm at work still uses it.
const keyRetention = 7 * 24 * time.Hour

// keyWindow is when a swarm key was good: from its turn's start until it ended (zero while it runs).
type keyWindow struct {
	IssuedAt time.Time `json:"issued_at"`
	EndedAt  time.Time `json:"ended_at"`
}

// swarmKeyFor issues a key for a turn in this mode, or "" when the turn mustn't start swarms: only the owner's own
// work mode gets one. The caller ends it with endSwarmKey when the turn is over.
func (d *Daemon) swarmKeyFor(mode client.WakeMode, forOthers bool) string {
	if mode != client.WakeModeWork || forOthers {
		return ""
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		d.log.Error("couldn't make a swarm key; the turn gets none", "error", err)
		return ""
	}
	key := hex.EncodeToString(raw)
	d.mu.Lock()
	d.swarmKeys[hashSwarmKey(key)] = keyWindow{IssuedAt: time.Now()}
	d.mu.Unlock()
	d.saveSwarmKeys()
	return key
}

// endSwarmKey ends the key's window: its turn is over, whether it succeeded or not.
func (d *Daemon) endSwarmKey(key string) {
	if key == "" {
		return
	}
	hash := hashSwarmKey(key)
	d.mu.Lock()
	if w, ok := d.swarmKeys[hash]; ok && w.EndedAt.IsZero() {
		w.EndedAt = time.Now()
		d.swarmKeys[hash] = w
	}
	d.mu.Unlock()
	d.saveSwarmKeys()
}

func hashSwarmKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

// swarmKeyValidFor reports whether a sub-agent requested at requestedAt (the hub's clock) may run: its swarm's key hash
// is one this daemon issued, and the sub-agent was requested while that key's turn ran, give or take the clock skew.
func (d *Daemon) swarmKeyValidFor(hash string, requestedAt time.Time) bool {
	d.mu.Lock()
	w, ok := d.swarmKeys[hash]
	d.mu.Unlock()
	return ok && w.covers(requestedAt, d.cfg.SwarmKeySkew)
}

func (w keyWindow) covers(at time.Time, skew time.Duration) bool {
	if at.Before(w.IssuedAt.Add(-skew)) {
		return false
	}
	return w.EndedAt.IsZero() || !at.After(w.EndedAt.Add(skew))
}

// pruneSwarmKeys drops the keys whose turn ended more than keyRetention before now and that no swarm at work uses,
// oldest first by what it keeps: age, never the hash.
func pruneSwarmKeys(keys map[string]keyWindow, live map[string]bool, now time.Time) map[string]keyWindow {
	kept := make(map[string]keyWindow, len(keys))
	for hash, w := range keys {
		if !w.EndedAt.IsZero() && now.Sub(w.EndedAt) > keyRetention && !live[hash] {
			continue
		}
		kept[hash] = w
	}
	return kept
}

// loadSwarmKeys reads the keys a previous run issued, so a restart still runs the sub-agents of its swarms. A turn
// that was running when that process stopped is over: its window ends when the file was last written, the last moment
// that process is known to have run, never at this restart (a window across the downtime would let a leaked key in).
func (d *Daemon) loadSwarmKeys() {
	if d.cfg.SwarmKeyFile == "" {
		return
	}
	info, err := os.Stat(d.cfg.SwarmKeyFile)
	if err != nil {
		return
	}
	raw, err := os.ReadFile(d.cfg.SwarmKeyFile)
	if err != nil {
		return
	}
	var keys map[string]keyWindow
	if json.Unmarshal(raw, &keys) != nil {
		return
	}
	for hash, w := range keys {
		d.swarmKeys[hash] = closeOpenWindow(w, info.ModTime())
	}
}

// closeOpenWindow ends a window that was still open when its daemon stopped at lastKnown (never before it began).
func closeOpenWindow(w keyWindow, lastKnown time.Time) keyWindow {
	if w.EndedAt.IsZero() {
		w.EndedAt = lastKnown
		if w.EndedAt.Before(w.IssuedAt) {
			w.EndedAt = w.IssuedAt
		}
	}
	return w
}

// saveSwarmKeys writes the hashes (never the keys) and their windows to the state file, mode 0600, after pruning.
func (d *Daemon) saveSwarmKeys() {
	if d.cfg.SwarmKeyFile == "" {
		return
	}
	d.mu.Lock()
	d.swarmKeys = pruneSwarmKeys(d.swarmKeys, d.liveSwarms, time.Now())
	raw, _ := json.Marshal(d.swarmKeys)
	d.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(d.cfg.SwarmKeyFile), 0o700); err == nil {
		if err = writePrivate(d.cfg.SwarmKeyFile, string(raw)); err != nil {
			d.log.Warn("couldn't save the swarm keys; a restart forgets them", "error", err)
		}
	}
}
