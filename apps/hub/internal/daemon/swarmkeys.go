package daemon

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/client"
)

// Swarm keys (#175, ADR-0029). A sub-agent runs with the owner's rights, so only an owner's own work-mode turn may start
// a swarm: the daemon gives exactly those turns a random HUB_SWARM_KEY (env, never argv or logs), the hub keeps only its
// SHA-256 on the swarm, and the daemon runs sub-agents only for swarms whose hash is one of the keys it issued. A talk-mode
// session, a handoff's work or a sub-agent has no key, and a forged key matches nothing the daemon issued.

const maxRememberedKeys = 1000

// swarmKeyFor issues a key for a turn in this mode, or "" when the turn mustn't start swarms: only the owner's own
// work mode gets one.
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
	d.swarmKeys[hashSwarmKey(key)] = true
	d.mu.Unlock()
	d.saveSwarmKeys()
	return key
}

func hashSwarmKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

// issuedSwarmKey reports whether hash is the SHA-256 of a key this daemon issued.
func (d *Daemon) issuedSwarmKey(hash string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.swarmKeys[hash]
}

// loadSwarmKeys reads the hashes a previous run issued, so a restart still runs the sub-agents of its swarms.
func (d *Daemon) loadSwarmKeys() {
	if d.cfg.SwarmKeyFile == "" {
		return
	}
	raw, err := os.ReadFile(d.cfg.SwarmKeyFile)
	if err != nil {
		return
	}
	var hashes []string
	if json.Unmarshal(raw, &hashes) != nil {
		return
	}
	for _, h := range hashes {
		d.swarmKeys[h] = true
	}
}

// saveSwarmKeys writes the hashes (never the keys) to the state file, mode 0600.
func (d *Daemon) saveSwarmKeys() {
	if d.cfg.SwarmKeyFile == "" {
		return
	}
	d.mu.Lock()
	hashes := make([]string, 0, len(d.swarmKeys))
	for h := range d.swarmKeys {
		hashes = append(hashes, h)
	}
	d.mu.Unlock()
	slices.Sort(hashes)
	if len(hashes) > maxRememberedKeys {
		hashes = hashes[len(hashes)-maxRememberedKeys:]
	}
	raw, _ := json.Marshal(hashes)
	if err := os.MkdirAll(filepath.Dir(d.cfg.SwarmKeyFile), 0o700); err == nil {
		err = writePrivate(d.cfg.SwarmKeyFile, string(raw))
		if err != nil {
			d.log.Warn("couldn't save the swarm keys; a restart forgets them", "error", err)
		}
	}
}
