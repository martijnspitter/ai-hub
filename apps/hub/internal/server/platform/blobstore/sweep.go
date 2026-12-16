package blobstore

import (
	"context"
	"strconv"
	"sync"
	"time"
)

// Locks serialize work on one blob inside a process: the stripe of a hash is held while an artifact is posted (the blob is
// written, then the event commits) and while a reactor or the sweep decides to delete it, so a delete can't land between a post's
// write and its commit. One hub process per data directory (ADR-0039), so a process-local lock is enough.
type Locks struct{ stripes [64]sync.Mutex }

// Lock takes the stripe of the blob with this SHA-256 and returns what releases it.
func (l *Locks) Lock(sha256 string) (unlock func()) {
	n := 0
	if len(sha256) >= 2 {
		if v, err := strconv.ParseUint(sha256[:2], 16, 8); err == nil {
			n = int(v)
		}
	}
	m := &l.stripes[n%len(l.stripes)]
	m.Lock()
	return m.Unlock
}

// SweepOptions tell Sweep what an orphan is.
type SweepOptions struct {
	// MinAge: only blobs older than this are candidates, so a blob written by a post that is still in flight is spared.
	MinAge time.Duration
	// Referenced says which of the hashes something still names. Sweep asks again for one it is about to delete, under Lock.
	Referenced func(ctx context.Context, sha256s []string) (map[string]bool, error)
	// Lock takes the lock of one blob (Locks.Lock); nil for none.
	Lock func(sha256 string) (unlock func())
}

const sweepBatch = 200

// Sweep deletes the blobs older than MinAge that nothing names (the orphan a failed post left behind, or the blob of a withdrawn
// artifact whose reactor never ran), and temporary files left by a write that died. It returns how many blobs it deleted.
func (d *Disk) Sweep(ctx context.Context, o SweepOptions) (int, error) {
	d.SweepTmp(o.MinAge)
	blobs, err := d.List(ctx)
	if err != nil {
		return 0, err
	}
	var old []string
	for _, b := range blobs {
		if d.now().Sub(b.ModTime) > o.MinAge {
			old = append(old, b.SHA256)
		}
	}
	deleted := 0
	for len(old) > 0 {
		n := min(sweepBatch, len(old))
		batch := old[:n]
		old = old[n:]
		referenced, err := o.Referenced(ctx, batch)
		if err != nil {
			return deleted, err
		}
		for _, sha := range batch {
			if referenced[sha] {
				continue
			}
			ok, err := d.deleteIfOrphan(ctx, sha, o)
			if err != nil {
				return deleted, err
			}
			if ok {
				deleted++
			}
		}
	}
	return deleted, nil
}

// deleteIfOrphan decides again, under the blob's lock and with its age as it is now, then deletes.
func (d *Disk) deleteIfOrphan(ctx context.Context, sha string, o SweepOptions) (bool, error) {
	if o.Lock != nil {
		defer o.Lock(sha)()
	}
	if age, ok := d.Age(sha); !ok || age <= o.MinAge {
		return false, nil
	}
	referenced, err := o.Referenced(ctx, []string{sha})
	if err != nil || referenced[sha] {
		return false, err
	}
	return true, d.Delete(ctx, sha)
}
