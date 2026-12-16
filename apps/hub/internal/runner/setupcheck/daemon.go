package setupcheck

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/service"
)

// DaemonProbe is what CheckDaemon looks at. The caller builds it, so the check never reaches the real service manager.
type DaemonProbe struct {
	Manager    service.Manager // the service manager; nil when there is none (ManagerErr says why)
	ManagerErr error
	// Spec is the service this hub binary would install: the service file is current when it is the one `hub daemon start`
	// writes for it, which is when the service runs this binary with these settings.
	Spec service.Spec
	// Binary is this hub binary, "" when unknown. A daemon that started before it was replaced still runs the old one.
	Binary  string
	Version string // this hub binary's version, for the detail
	// ForegroundPID is a `hub daemon run` holding this hub's runner outside the service (0: none). It counts as running.
	ForegroundPID int
	Run           service.Exec     // runs ps for the daemon's age; nil skips that check
	Now           func() time.Time // nil: time.Now
}

// CheckDaemon checks that the daemon's service is installed, running, and on this hub binary: its file is the one this
// binary would write, and the process started after the binary was last replaced (so it isn't an older version). A
// daemon in the foreground (hub daemon run) is fine too: it isn't a service, and nothing to fix.
func CheckDaemon(ctx context.Context, p DaemonProbe) Result {
	if p.Manager == nil {
		if p.ForegroundPID > 0 {
			return foregroundDaemon(p)
		}
		detail := "no service manager here"
		if p.ManagerErr != nil {
			detail = p.ManagerErr.Error()
		}
		return Failure(IDDaemon, detail, "hub daemon run")
	}
	st, err := p.Manager.Status(ctx)
	if err != nil {
		return Failure(IDDaemon, "can't ask the service manager: "+err.Error(), "hub daemon status")
	}
	if st.State != service.Running && p.ForegroundPID > 0 {
		return foregroundDaemon(p)
	}
	switch st.State {
	case service.NotInstalled:
		return Failure(IDDaemon, "the background service isn't installed", "hub daemon start")
	case service.Running:
	default:
		return Failure(IDDaemon, "the background service is installed but stopped", "hub daemon start")
	}
	if !p.Manager.Current(p.Spec) {
		return Failure(IDDaemon, fmt.Sprintf("the service (pid %d) isn't on this hub binary%s: its file differs from the one this hub writes (another binary, shell or config folder)", st.PID, ofVersion(p.Version)), "hub daemon start")
	}
	if started, ok := processStart(ctx, p, st.PID); ok && p.Binary != "" {
		if info, err := os.Stat(p.Binary); err == nil && info.ModTime().After(started.Add(binarySlack)) {
			return Failure(IDDaemon, fmt.Sprintf("the daemon (pid %d) started before this hub binary was replaced: it still runs an older version", st.PID), "hub daemon restart")
		}
	}
	return Pass(IDDaemon, fmt.Sprintf("the background service runs (pid %d)%s", st.PID, ofVersion(p.Version)))
}

// binarySlack: a binary replaced this long before the daemon started, or after, within it, counts as the same.
const binarySlack = 2 * time.Second

func foregroundDaemon(p DaemonProbe) Result {
	return Pass(IDDaemon, fmt.Sprintf("a daemon runs in the foreground (pid %d), not as a background service", p.ForegroundPID))
}

func ofVersion(v string) string {
	if v == "" {
		return ""
	}
	return ", hub " + strings.TrimPrefix(v, "v")
}

// processStart is when the process pid started, from ps's elapsed time (the same option on macOS and Linux).
func processStart(ctx context.Context, p DaemonProbe, pid int) (time.Time, bool) {
	if p.Run == nil || pid <= 0 {
		return time.Time{}, false
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := p.Run(ctx, "ps", "-o", "etime=", "-p", strconv.Itoa(pid))
	if err != nil {
		return time.Time{}, false
	}
	age, ok := parseElapsed(strings.TrimSpace(string(out)))
	if !ok {
		return time.Time{}, false
	}
	now := time.Now
	if p.Now != nil {
		now = p.Now
	}
	return now().Add(-age), true
}

// parseElapsed reads ps's elapsed time: [[dd-]hh:]mm:ss.
func parseElapsed(s string) (time.Duration, bool) {
	var days int
	if d, rest, ok := strings.Cut(s, "-"); ok {
		n, err := strconv.Atoi(d)
		if err != nil {
			return 0, false
		}
		days, s = n, rest
	}
	parts := strings.Split(s, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, false
	}
	secs := 0
	mult := []int{3600, 60, 1}[3-len(parts):]
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return 0, false
		}
		secs += n * mult[i]
	}
	return time.Duration(days*86400+secs) * time.Second, true
}
