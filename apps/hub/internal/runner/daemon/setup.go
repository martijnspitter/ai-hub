package daemon

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/setupcheck"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The runner's setup checks (#798): the checks of `hub doctor` that need no hub (the hub skill, the harness, the daemon's
// service), computed by Config.Setup at the start and then slowly, and reported with the inventory. Only ids, statuses
// and fixes leave the machine: a check's detail can hold a path (ADR-0013), so it is dropped here, and what is reported
// is cut to what the hub accepts, so an odd value can never make the status report itself fail.

const (
	defaultSetupEvery = 5 * time.Minute
	// setupRecheckGap is the least time between two checks, however often turns fail: a harness that doesn't start fails
	// every turn, and each check starts it.
	setupRecheckGap = time.Minute
	maxSetupChecks  = 10
	maxSetupFix     = 200
)

var (
	setupIDPattern      = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,19}$`)
	setupVersionInvalid = regexp.MustCompile(`[^0-9A-Za-z.+_-]`)
)

// setupState is the latest setup checks, with when they ran.
type setupState struct {
	mu      sync.Mutex
	latest  *client.RunnerSetup // nil until the first check ran
	checked time.Time
	again   chan struct{} // a turn failed: look again soon
}

// watchSetup checks the setup at the start and then every SetupEvery, and again when a turn failed (at most once per
// setupRecheckGap), until ctx is cancelled. A change is reported at once.
func (d *Daemon) watchSetup(ctx context.Context) {
	if d.cfg.Setup == nil {
		return
	}
	every := d.cfg.SetupEvery
	if every <= 0 {
		every = defaultSetupEvery
	}
	d.checkSetup(ctx)
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-d.setup.again:
			d.setup.mu.Lock()
			recent := d.now().Sub(d.setup.checked) < setupRecheckGap
			d.setup.mu.Unlock()
			if recent {
				continue
			}
		}
		d.checkSetup(ctx)
	}
}

// checkSetup runs the checks and keeps what they found; a change goes to the hub with the next report, sent now.
func (d *Daemon) checkSetup(ctx context.Context) {
	found := setupOf(d.cfg.Version, d.cfg.Setup(ctx))
	if ctx.Err() != nil {
		return // cut short by the daemon stopping: what it found is not a result
	}
	d.setup.mu.Lock()
	changed := d.setup.latest == nil || d.setup.latest.Version != found.Version || !slices.Equal(d.setup.latest.Checks, found.Checks)
	d.setup.latest, d.setup.checked = &found, d.now()
	d.setup.mu.Unlock()
	if changed {
		d.signalStatus()
	}
}

// recheckSetup asks watchSetup to look again: a turn failed, and the harness may not start any more.
func (d *Daemon) recheckSetup() {
	select {
	case d.setup.again <- struct{}{}:
	default:
	}
}

// setupReport is the setup the report carries: the latest checks; nil when there are none yet, and when going offline.
func (d *Daemon) setupReport(presence client.RunnerPresence) *client.RunnerSetup {
	d.setup.mu.Lock()
	defer d.setup.mu.Unlock()
	if d.setup.latest == nil || presence == client.RunnerPresenceOffline {
		return nil
	}
	out := *d.setup.latest
	out.Checks = slices.Clone(out.Checks)
	return &out
}

// setupOf turns the checks' results into what the hub takes: id, status and fix per check, and the version, all cut to its limits.
func setupOf(version string, results []setupcheck.Result) client.RunnerSetup {
	out := client.RunnerSetup{Version: cleanVersion(version), Checks: []client.RunnerSetupCheck{}}
	for _, r := range results {
		if len(out.Checks) == maxSetupChecks || !setupIDPattern.MatchString(r.ID) {
			continue
		}
		c := client.RunnerSetupCheck{Id: r.ID}
		switch r.Status {
		case setupcheck.OK:
			c.Status = client.RunnerSetupOk
		case setupcheck.Skipped:
			c.Status = client.RunnerSetupSkipped
		default:
			c.Status, c.Fix = client.RunnerSetupFail, cleanFix(r.Fix)
		}
		out.Checks = append(out.Checks, c)
	}
	return out
}

// cleanVersion is a version in the characters the hub takes (v0.4.36, 0.4.36-dirty), at most 50 of them.
func cleanVersion(v string) string {
	v = setupVersionInvalid.ReplaceAllString(strings.TrimSpace(v), "")
	if len(v) > 50 {
		v = v[:50]
	}
	return v
}

// cleanFix is a fix on one line without control characters and without a path of the machine (a word holding a path,
// such as a harness binary set by HUB_DAEMON_HARNESS_BIN, keeps only its last element: ADR-0013), cut to the hub's limit.
func cleanFix(fix string) string {
	words := strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && !unicode.IsSpace(r) {
			return -1
		}
		return r
	}, fix))
	for i, w := range words {
		words[i] = withoutPath(w)
	}
	fix = strings.Join(words, " ")
	if r := []rune(fix); len(r) > maxSetupFix {
		fix = string(r[:maxSetupFix-1]) + "…"
	}
	return fix
}

// withoutPath is a word with any path in it cut to its last element: `/opt/tools/pi` → `pi`, "`~/bin/pi" → "`pi".
func withoutPath(w string) string {
	i := strings.IndexAny(w, "/~")
	if i < 0 {
		return w
	}
	end := strings.LastIndex(w, "/")
	if end < i {
		return w[:i] + w[i+1:]
	}
	return w[:i] + w[end+1:]
}
