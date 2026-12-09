package daemon

import (
	"context"
	"errors"
	"fmt"
	"net"
	"regexp"
	"sync"
	"time"
)

// A lost connection (#572) is a pause, not a failure, like a usage limit (#340): a turn the network cut off, or one the
// machine's sleep interrupted, isn't counted in MaxAttempts and never ends a sub-agent. The turn's session waits
// ("paused: connection lost"), the daemon probes the hub with a growing pause until it answers, then every waiting
// turn resumes its own session, leads first. This file holds what is new to it: how a cut-off is recognised, the one
// connection state all turns wait on, and the sleep detector.

// DefaultConnBackoff is the pause between probes of the hub while the connection is lost; the last repeats.
var DefaultConnBackoff = []time.Duration{5 * time.Second, 10 * time.Second, 30 * time.Second, time.Minute}

// connNote is the note of a session that waits for the connection.
const connNote = "paused: connection lost"

// NetworkRecipe is how to recognise a network error in a failed turn's output (data, not code: ADR-0029).
type NetworkRecipe struct {
	// Patterns are case-insensitive regular expressions: a turn whose own error text (ErrorText, the same reading as
	// the usage limit's) matches one was cut off by the network.
	Patterns []string
	// ErrorText reads what the harness itself says went wrong; see LimitRecipe.ErrorText.
	ErrorText func(stdout, stderr []byte, failed bool) string
}

var networkPatterns = []string{
	`\bECONNRESET\b`, `\bECONNREFUSED\b`, `\bETIMEDOUT\b`, `\bENOTFOUND\b`, `\bEAI_AGAIN\b`, `\bENETUNREACH\b`, `\bEHOSTUNREACH\b`, `\bEPIPE\b`,
	`fetch failed`, `socket hang up`, `network error`, `network is unreachable`, `connection (?:error|reset|refused|closed|lost|timed out)`,
	`unable to connect`, `could not resolve host`, `no such host`, `getaddrinfo`, `request timed out`,
	// "terminated" is undici's own fetch-stream error (`TypeError: terminated`), which the harness prints as its error.
	// It is only ever matched against the harness's error text (ErrorText), never a tool's output.
	`terminated`,
}

var (
	piNetwork         = NetworkRecipe{ErrorText: piErrorText, Patterns: networkPatterns}
	claudeCodeNetwork = NetworkRecipe{ErrorText: claudeErrorText, Patterns: networkPatterns}
)

// Matches says whether text (a turn's own error text) is a network error.
func (n NetworkRecipe) Matches(text string) bool {
	for _, p := range n.Patterns {
		if re, err := regexp.Compile(`(?i)` + p); err == nil && re.MatchString(text) {
			return true
		}
	}
	return false
}

// connLostError is a turn that a lost connection cut off: not a failure, the daemon waits and carries on.
type connLostError struct {
	err     error
	nothing bool // the harness wrote nothing: it may never have created its session
}

func (e *connLostError) Error() string { return "connection lost: " + e.err.Error() }
func (e *connLostError) Unwrap() error { return e.err }

func asConnLost(err error) (*connLostError, bool) {
	var ce *connLostError
	return ce, errors.As(err, &ce)
}

// Clock is the daemon's two readings of time, for noticing that the machine slept: the wall clock keeps going while
// the machine sleeps, a monotonic clock (on macOS, Linux's CLOCK_MONOTONIC) doesn't.
type Clock interface {
	Wall() time.Time
	Mono() time.Duration
}

type systemClock struct{ start time.Time }

func newSystemClock() systemClock         { return systemClock{start: time.Now()} }
func (c systemClock) Wall() time.Time     { return time.Now().Round(0) } // Round(0) drops the monotonic reading
func (c systemClock) Mono() time.Duration { return time.Since(c.start) }

// watchSleep counts a jump of the wall clock against the monotonic one, bigger than ClockJump, between two looks
// every ClockCheck: the machine slept (or its clock was set), and a turn running meanwhile lost its connection.
func (d *Daemon) watchSleep(ctx context.Context) {
	tick := time.NewTicker(d.cfg.ClockCheck)
	defer tick.Stop()
	d.sampleClock()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			d.sampleClock()
		}
	}
}

// sampleClock compares the two clocks with how they stood at the previous sample.
func (d *Daemon) sampleClock() {
	d.clock.mu.Lock()
	defer d.clock.mu.Unlock()
	wall, mono := d.cfg.Clock.Wall(), d.cfg.Clock.Mono()
	if d.clock.seen {
		if drift := wall.Sub(d.clock.wall) - (mono - d.clock.mono); drift > d.cfg.ClockJump || drift < -d.cfg.ClockJump {
			d.sleeps.Add(1)
			d.log.Info("the machine slept: turns running meanwhile lost their connection", "slept_for", drift.Round(time.Second))
		}
	}
	d.clock.wall, d.clock.mono, d.clock.seen = wall, mono, true
}

// clockSample is the clocks' last reading.
type clockSample struct {
	mu   sync.Mutex
	wall time.Time
	mono time.Duration
	seen bool
}

// connState is the one connection every turn waits on: the hub (and, through the harness's own retry when it resumes,
// the model provider).
type connState struct {
	mu      sync.Mutex
	down    bool
	probing bool
	waiting [classes]int
	changed chan struct{}
	// released, when set (tests), is told under mu which class connWait lets go: the order of release, not of resuming.
	released func(class int)
}

func newConnState() connState { return connState{changed: make(chan struct{})} }

func (c *connState) kickLocked() {
	close(c.changed)
	c.changed = make(chan struct{})
}

func (c *connState) better(class int) bool {
	for k := 0; k < class; k++ {
		if c.waiting[k] > 0 {
			return true
		}
	}
	return false
}

// probeHub asks the hub whether it is there: its public get_server_info, which answers whatever the client's version
// (the daemon uses the generated client only: ADR-0016).
func (d *Daemon) probeHub(ctx context.Context) error {
	if d.cfg.ConnProbe != nil {
		return d.cfg.ConnProbe(ctx)
	}
	if d.cfg.API == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	resp, err := d.cfg.API.GetServerInfoWithResponse(ctx)
	if err != nil {
		return err
	}
	if resp.StatusCode() >= 500 {
		return fmt.Errorf("the hub answers %d", resp.StatusCode())
	}
	return nil
}

// connectionLost marks the connection lost and starts probing for it, once however many turns were cut off.
func (d *Daemon) connectionLost(reason string) {
	d.conn.mu.Lock()
	if !d.conn.down {
		d.log.Warn("the connection is lost; turns wait for the hub", "reason", reason)
	}
	d.conn.down = true
	start := !d.conn.probing
	d.conn.probing = true
	d.conn.mu.Unlock()
	if start {
		d.wg.Add(1)
		go func() {
			defer d.wg.Done()
			d.guard("probe the hub", func() { d.probeUntilUp(d.baseCtx()) })
		}()
	}
}

// probeUntilUp probes the hub with the backoff until it answers, then lets the waiting turns go.
func (d *Daemon) probeUntilUp(ctx context.Context) {
	for i := 0; ; i++ {
		sleep(ctx, d.cfg.ConnBackoff[min(i, len(d.cfg.ConnBackoff)-1)])
		if ctx.Err() != nil {
			d.conn.mu.Lock()
			d.conn.probing = false
			d.conn.mu.Unlock()
			return
		}
		err := d.probeHub(ctx)
		if err == nil {
			d.conn.mu.Lock()
			d.conn.down, d.conn.probing = false, false
			d.conn.kickLocked()
			d.conn.mu.Unlock()
			d.log.InfoContext(ctx, "the hub answers again; the paused turns resume")
			return
		}
		d.log.DebugContext(ctx, "the hub doesn't answer yet", "error", err)
	}
}

// connWait blocks while the connection is lost, then lets the waiting turns go leads first, then sub-agents, then the
// rest. onWait is told when it starts to wait.
func (d *Daemon) connWait(ctx context.Context, class int, onWait func()) error {
	c := &d.conn
	registered, told := false, false
	for {
		c.mu.Lock()
		if !c.down && (!registered || !c.better(class)) {
			if registered {
				c.waiting[class]--
				c.kickLocked()
			}
			if c.released != nil {
				c.released(class)
			}
			c.mu.Unlock()
			return nil
		}
		if !registered {
			c.waiting[class]++
			registered = true
		}
		changed := c.changed
		c.mu.Unlock()
		if !told && onWait != nil {
			told = true
			onWait()
		}
		select {
		case <-ctx.Done():
			c.mu.Lock()
			c.waiting[class]--
			c.kickLocked()
			c.mu.Unlock()
			return ctx.Err()
		case <-changed:
		}
	}
}

// isTransportError says whether err is the network failing (the hub unreachable, a timeout), as opposed to the hub
// saying no.
func isTransportError(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) || errors.Is(err, context.DeadlineExceeded)
}

// lostConnection says whether a turn that failed with err failed because the hub is unreachable: a transport error,
// and the hub doesn't answer now either. It marks the connection lost when so.
func (d *Daemon) lostConnection(ctx context.Context, err error) bool {
	if err == nil || ctx.Err() != nil || !isTransportError(err) {
		return false
	}
	if d.probeHub(ctx) == nil {
		return false
	}
	d.connectionLost(err.Error())
	return true
}

// sleptSince says whether the machine slept since sleeps was read at the turn's start.
func (d *Daemon) sleptSince(before int64) bool { return d.sleeps.Load() != before }

// cutOffByConnection says whether a finished turn was cut off by a lost connection, and how it knows: the harness's own
// error text is a network error, or the turn failed and the machine slept meanwhile, or the turn failed and the hub
// doesn't answer. A turn that succeeded, or failed for any other reason, wasn't.
func (d *Daemon) cutOffByConnection(ctx context.Context, r Recipe, stdout, stderr []byte, runErr error, sleptBefore int64) (cause string, lost bool) {
	if r.Network.ErrorText != nil {
		if text := r.Network.ErrorText(stdout, stderr, runErr != nil); text != "" && r.Network.Matches(text) {
			return "the harness reports a network error", true
		}
	}
	if runErr == nil {
		return "", false
	}
	d.sampleClock()
	if d.sleptSince(sleptBefore) {
		return "the machine slept during the turn", true
	}
	if err := d.probeHub(ctx); err != nil {
		return "the hub is unreachable", true
	}
	return "", false
}
