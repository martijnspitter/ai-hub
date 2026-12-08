package daemon

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync"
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
// The lead is woken when a sub-agent ends (#195): a work-mode turn of the lead's thread gets the swarm's own key again,
// in a new window (a key holds a list of windows, one per lead turn). So the daemon keeps the raw key of each swarm it
// started, in memory and on the 0600 state file, only while that swarm works; the file is deleted of it when the swarm
// stops. Only an owner's work-mode turn makes such an entry, and only a sub-agent ending that this daemon ran wakes.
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

// swarmKeyEntry is what the daemon knows of one swarm key, by its hash: the windows its lead's turns ran in, and,
// while the swarm works, the raw key and the lead's thread, to wake the lead with.
type swarmKeyEntry struct {
	Windows    []keyWindow `json:"windows"`
	Key        string      `json:"swarm_key,omitempty"`
	LeadThread string      `json:"lead_thread,omitempty"`
	LeadSpace  string      `json:"lead_space,omitempty"`
	Repo       string      `json:"repo,omitempty"` // the repo the lead works in: its sub-agents work in a worktree of the same one (#518)
}

// swarmKeys is the daemon's swarm keys (#175): the entries by hash, the swarms at work as last seen, and the state
// file. It owns its map and its lock, and calls nothing of the daemon's while holding it.
type swarmKeys struct {
	mu      sync.Mutex
	saveMu  sync.Mutex // serialises writes of the state file
	now     func() time.Time
	entries map[string]swarmKeyEntry // SHA-256 (hex) of the keys issued to owner work-mode turns, when their turns ran, and the raw key while the swarm works (#175, #195)
	live    map[string]bool          // key hashes of the swarms at work, as last seen
	file    string                   // where the keys are remembered (SHA-256, mode 0600); "" keeps them in memory only
	skew    time.Duration            // clock skew allowed between the hub and this machine
	log     *slog.Logger
}

func newSwarmKeys(file string, skew time.Duration, now func() time.Time, log *slog.Logger) *swarmKeys {
	return &swarmKeys{now: now, entries: map[string]swarmKeyEntry{}, live: map[string]bool{}, file: file, skew: skew, log: log}
}

// swarmKeyFor issues a key for a turn in this mode, or "" when the turn mustn't start swarms: only the owner's own
// work mode gets one. The caller ends it with endSwarmKey when the turn is over.
func (d *Daemon) swarmKeyFor(mode client.WakeMode, forOthers bool, threadID, spaceID string) string {
	if mode != client.WakeModeWork || forOthers {
		return ""
	}
	return d.keys.issue(threadID, spaceID)
}

func (k *swarmKeys) issue(threadID, spaceID string) string {
	// The owner answering in the lead thread of a swarm at work directs that swarm (#264): the turn gets the swarm's
	// own key, in a new window, as a lead wake does, so `hub swarm add` works. Still only an owner's own work turn.
	if key := k.reopenLeadThreadKey(threadID); key != "" {
		return key
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		k.log.Error("couldn't make a swarm key; the turn gets none", "error", err)
		return ""
	}
	key := hex.EncodeToString(raw)
	k.mu.Lock()
	k.entries[hashSwarmKey(key)] = swarmKeyEntry{Windows: []keyWindow{{IssuedAt: k.now()}}, Key: key, LeadThread: threadID, LeadSpace: spaceID}
	k.mu.Unlock()
	k.saveSwarmKeys()
	return key
}

// entry is what is known of the swarm with this key hash.
func (k *swarmKeys) entry(hash string) (swarmKeyEntry, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	e, ok := k.entries[hash]
	return e, ok
}

// isLeadThread is whether a swarm's lead (one this daemon started) works in the thread.
func (k *swarmKeys) isLeadThread(threadID string) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	for _, e := range k.entries {
		if e.LeadThread == threadID {
			return true
		}
	}
	return false
}

// setLive records the swarms at work and says whether one that was has stopped.
func (k *swarmKeys) setLive(live map[string]bool) (stopped bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	for hash := range k.live {
		stopped = stopped || !live[hash]
	}
	k.live = live
	return stopped
}

// reopenSwarmKey opens a new window of a swarm's key for a lead turn that wakes for its sub-agents, and returns the
// raw key; "" when the daemon no longer keeps it (the swarm stopped, or it isn't one this daemon's turn started).
func (k *swarmKeys) reopenSwarmKey(hash string) string {
	k.mu.Lock()
	e, ok := k.entries[hash]
	if !ok || e.Key == "" || e.openWindow() {
		k.mu.Unlock()
		return ""
	}
	e.Windows = append(slices.Clone(e.Windows), keyWindow{IssuedAt: k.now()})
	k.entries[hash] = e
	k.mu.Unlock()
	k.saveSwarmKeys()
	return e.Key
}

// reopenLeadThreadKey reopens, for an owner work turn in threadID, the key of a swarm at work (its raw key is still
// kept) whose lead thread this is, and returns it; "" when there is none (or its lead is running a turn). Several
// swarms of one lead thread: the one whose lead's turn ended last, then the smaller hash, so the choice is stable.
func (k *swarmKeys) reopenLeadThreadKey(threadID string) string {
	k.mu.Lock()
	best := ""
	for hash, e := range k.entries {
		if e.Key == "" || e.LeadThread != threadID || e.openWindow() {
			continue
		}
		if best == "" {
			best = hash
			continue
		}
		b := k.entries[best]
		if e.lastEnd().After(b.lastEnd()) || (e.lastEnd().Equal(b.lastEnd()) && hash < best) {
			best = hash
		}
	}
	k.mu.Unlock()
	if best == "" {
		return ""
	}
	return k.reopenSwarmKey(best)
}

func (e swarmKeyEntry) openWindow() bool {
	return len(e.Windows) > 0 && e.Windows[len(e.Windows)-1].EndedAt.IsZero()
}

// endSwarmKey ends the key's open window: its turn is over, whether it succeeded or not.
func (k *swarmKeys) endSwarmKey(key string) {
	if key == "" {
		return
	}
	hash := hashSwarmKey(key)
	k.mu.Lock()
	if e, ok := k.entries[hash]; ok && e.openWindow() {
		e.Windows = slices.Clone(e.Windows)
		e.Windows[len(e.Windows)-1].EndedAt = k.now()
		k.entries[hash] = e
	}
	k.mu.Unlock()
	k.saveSwarmKeys()
}

func hashSwarmKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

// swarmKeyValidFor reports whether a sub-agent requested at requestedAt (the hub's clock) may run: its swarm's key hash
// is one this daemon issued, and the sub-agent was requested while one of that key's turns ran, give or take the clock skew.
func (k *swarmKeys) swarmKeyValidFor(hash string, requestedAt time.Time) bool {
	k.mu.Lock()
	e, ok := k.entries[hash]
	k.mu.Unlock()
	return ok && e.covers(requestedAt, k.skew)
}

func (e swarmKeyEntry) covers(at time.Time, skew time.Duration) bool {
	return slices.ContainsFunc(e.Windows, func(w keyWindow) bool { return w.covers(at, skew) })
}

func (w keyWindow) covers(at time.Time, skew time.Duration) bool {
	if at.Before(w.IssuedAt.Add(-skew)) {
		return false
	}
	return w.EndedAt.IsZero() || !at.After(w.EndedAt.Add(skew))
}

// lastEnd is when the entry's last turn ended; zero while one runs.
func (e swarmKeyEntry) lastEnd() time.Time {
	if len(e.Windows) == 0 || e.openWindow() {
		return time.Time{}
	}
	return e.Windows[len(e.Windows)-1].EndedAt
}

// pruneSwarmKeys drops the keys whose last turn ended more than keyRetention before now and that no swarm at work uses.
func pruneSwarmKeys(keys map[string]swarmKeyEntry, live map[string]bool, now time.Time) map[string]swarmKeyEntry {
	kept := make(map[string]swarmKeyEntry, len(keys))
	for hash, e := range keys {
		if end := e.lastEnd(); !end.IsZero() && now.Sub(end) > keyRetention && !live[hash] {
			continue
		}
		kept[hash] = e
	}
	return kept
}

// forgetRawKeys drops the raw key (and the lead's thread) of every entry whose swarm isn't at work: not in live (the
// swarms listed at listedAt), and no lead turn running or ended after listedAt (its swarm may have started after the
// list). The windows stay, so sub-agents requested earlier still run.
func forgetRawKeys(keys map[string]swarmKeyEntry, live map[string]bool, listedAt time.Time) map[string]swarmKeyEntry {
	out := make(map[string]swarmKeyEntry, len(keys))
	for hash, e := range keys {
		if e.Key != "" && !live[hash] && !e.openWindow() && e.lastEnd().Before(listedAt) {
			e.Key, e.LeadThread, e.LeadSpace = "", "", ""
		}
		out[hash] = e
	}
	return out
}

// forgetStoppedSwarms drops the raw keys of the swarms that are no longer at work, as seen by a poll that listed them at listedAt.
func (k *swarmKeys) forgetStoppedSwarms(live map[string]bool, listedAt time.Time) {
	k.mu.Lock()
	k.entries = forgetRawKeys(k.entries, live, listedAt)
	k.mu.Unlock()
	k.saveSwarmKeys()
}

// loadSwarmKeys reads the keys a previous run issued, so a restart still runs the sub-agents of its swarms and wakes
// their leads. A turn that was running when that process stopped is over: its window ends when the file was last
// written, the last moment that process is known to have run, never at this restart (a window across the downtime
// would let a leaked key in).
func (k *swarmKeys) loadSwarmKeys() {
	if k.file == "" {
		return
	}
	info, err := os.Stat(k.file)
	if err != nil {
		return
	}
	raw, err := os.ReadFile(k.file)
	if err != nil {
		return
	}
	var keys map[string]swarmKeyEntry
	if json.Unmarshal(raw, &keys) != nil {
		return
	}
	for hash, e := range keys {
		if n := len(e.Windows); n > 0 {
			e.Windows = slices.Clone(e.Windows)
			e.Windows[n-1] = closeOpenWindow(e.Windows[n-1], info.ModTime())
		}
		k.entries[hash] = e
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

// saveSwarmKeys writes the hashes, their windows and the raw keys of swarms at work to the state file, mode 0600,
// after pruning.
func (k *swarmKeys) saveSwarmKeys() {
	if k.file == "" {
		return
	}
	// saveMu is held from the snapshot to the end of the write: a save that snapshotted earlier can't land after a
	// later one and leave an older state on disk (#483).
	k.saveMu.Lock()
	defer k.saveMu.Unlock()
	k.mu.Lock()
	k.entries = pruneSwarmKeys(k.entries, k.live, k.now())
	raw, _ := json.Marshal(k.entries)
	k.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(k.file), 0o700); err == nil {
		if err = writePrivate(k.file, string(raw)); err != nil {
			k.log.Warn("couldn't save the swarm keys; a restart forgets them", "error", err)
		}
	}
}

// setLeadRepo remembers the repo the lead of the swarm with this key works in, so its sub-agents go to the same repo.
func (k *swarmKeys) setLeadRepo(key, repo string) {
	if key == "" || repo == "" {
		return
	}
	hash := hashSwarmKey(key)
	k.mu.Lock()
	e, ok := k.entries[hash]
	if ok && e.Repo != repo {
		e.Repo = repo
		k.entries[hash] = e
	} else {
		ok = false
	}
	k.mu.Unlock()
	if ok {
		k.saveSwarmKeys()
	}
}
