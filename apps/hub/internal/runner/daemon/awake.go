package daemon

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"sync"
)

// Keeping the computer awake while turns run (#572). The owner's setting per runner (hub runners keep-awake, the
// runner's keep_awake) or `hub daemon --keep-awake` decides; when on, the daemon holds an idle-sleep assertion only
// while at least one harness runs and releases it as soon as none does. Idle, the machine sleeps as usual. It asks the
// operating system and promises no more: closing a laptop's lid can still sleep it.

// Inhibitor takes idle-sleep assertions from the operating system. Acquire returns a func that releases it.
type Inhibitor interface {
	Acquire() (release func(), err error)
}

// ErrAwakeUnsupported means this operating system has no idle-sleep assertion the daemon knows how to take.
var ErrAwakeUnsupported = errors.New("keeping the computer awake isn't supported here: no caffeinate (macOS) or systemd-inhibit (Linux)")

// NewInhibitor is the operating system's: macOS `caffeinate -i -w <daemon pid>` (it also ends with the daemon),
// Linux `systemd-inhibit --what=idle:sleep` around a process that ends with the daemon. Anything else, or a missing
// tool, is ErrAwakeUnsupported.
func NewInhibitor(goos string, lookPath func(string) (string, error)) (Inhibitor, error) {
	pid := strconv.Itoa(os.Getpid())
	switch goos {
	case "darwin":
		if bin, err := lookPath("caffeinate"); err == nil {
			return commandInhibitor{name: bin, args: []string{"-i", "-w", pid}}, nil
		}
	case "linux":
		if bin, err := lookPath("systemd-inhibit"); err == nil {
			return commandInhibitor{name: bin, args: []string{
				"--what=idle:sleep", "--who=hub daemon", "--why=an agent turn runs", "--mode=block",
				"tail", "--pid=" + pid, "-f", "/dev/null",
			}}, nil
		}
	}
	return nil, ErrAwakeUnsupported
}

// commandInhibitor holds its assertion for as long as the command it starts runs.
type commandInhibitor struct {
	name string
	args []string
}

func (c commandInhibitor) Acquire() (func(), error) {
	cmd := exec.CommandContext(context.Background(), c.name, c.args...) // it must outlive any one turn's context: release ends it
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", c.name, err)
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		})
	}, nil
}

// awakeState is the daemon's keep-awake state, with its own lock.
type awakeState struct {
	mu       sync.Mutex
	setting  bool   // the owner's setting on the hub, as the last status report said
	override *bool  // hub daemon --keep-awake=…: wins over the setting
	running  int    // harnesses running now
	release  func() // the assertion, while held
	warned   bool   // the failure to take one was logged
}

func (a *awakeState) wanted() bool {
	on := a.setting
	if a.override != nil {
		on = *a.override
	}
	return on && a.running > 0
}

// harnessRunning records that a harness started (1) or ended (-1) and takes or releases the assertion.
func (d *Daemon) harnessRunning(delta int) {
	d.awake.mu.Lock()
	d.awake.running += delta
	d.awake.mu.Unlock()
	d.syncAwake()
}

// setKeepAwake follows the owner's setting, as the hub's last status answer says.
func (d *Daemon) setKeepAwake(on bool) {
	d.awake.mu.Lock()
	changed := d.awake.setting != on
	d.awake.setting = on
	d.awake.mu.Unlock()
	if changed {
		d.log.Info("the keep-awake setting changed", "keep_awake", on)
		d.syncAwake()
	}
}

// syncAwake holds the assertion exactly while it is wanted, and tells the status reporter when that changes.
func (d *Daemon) syncAwake() {
	d.awake.mu.Lock()
	changed := false
	switch want := d.awake.wanted(); {
	case want && d.awake.release == nil:
		inh := d.cfg.Inhibitor
		if inh == nil {
			var err error
			if inh, err = NewInhibitor(goos(), exec.LookPath); err != nil {
				if !d.awake.warned {
					d.awake.warned = true
					d.log.Warn("not keeping the computer awake", "error", err)
				}
				break
			}
		}
		release, err := inh.Acquire()
		if err != nil {
			if !d.awake.warned {
				d.awake.warned = true
				d.log.Warn("couldn't keep the computer awake", "error", err)
			}
			break
		}
		d.awake.release, changed = release, true
		d.log.Info("keeping the computer awake while a turn runs")
	case !want && d.awake.release != nil:
		d.awake.release()
		d.awake.release, changed = nil, true
		d.log.Info("no turn runs: the computer may sleep again")
	}
	d.awake.mu.Unlock()
	if changed {
		d.signalStatus()
	}
}

// keepingAwake is whether the daemon holds the assertion now: what the runner reports.
func (d *Daemon) keepingAwake() bool {
	d.awake.mu.Lock()
	defer d.awake.mu.Unlock()
	return d.awake.release != nil
}

// releaseAwake lets go of the assertion when the daemon stops.
func (d *Daemon) releaseAwake() {
	d.awake.mu.Lock()
	defer d.awake.mu.Unlock()
	if d.awake.release != nil {
		d.awake.release()
		d.awake.release = nil
	}
}

func goos() string { return runtime.GOOS }
