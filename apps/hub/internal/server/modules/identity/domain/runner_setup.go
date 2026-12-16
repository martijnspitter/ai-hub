package domain

import (
	"regexp"
	"slices"
)

// A runner's setup (#798): what its daemon found when it checked this machine's setup for the hub (`hub doctor`), reported
// with its inventory. Ids, statuses and the command that fixes each: never a path of the machine, never a detail (ADR-0013).

// Statuses of a setup check.
const (
	SetupOK      = "ok"
	SetupFail    = "fail"
	SetupSkipped = "skipped"
)

// Setup limits.
const (
	MaxSetupChecks = 10
	maxSetupFix    = 200
)

var (
	setupIDPattern      = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,19}$`)
	setupVersionPattern = regexp.MustCompile(`^[0-9A-Za-z.+_-]{0,50}$`)
)

// SetupCheck is one check of the setup: its id (skill, harness, daemon), how it came out and, when it failed, the fix.
type SetupCheck struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Fix    string `json:"fix"`
}

// RunnerSetup is the daemon's version and its checks. The zero value is "never reported".
type RunnerSetup struct {
	Version string       `json:"version"`
	Checks  []SetupCheck `json:"checks"`
}

func (s RunnerSetup) valid() bool {
	if len(s.Checks) > MaxSetupChecks || !setupVersionPattern.MatchString(s.Version) {
		return false
	}
	seen := map[string]bool{}
	for _, c := range s.Checks {
		if !setupIDPattern.MatchString(c.ID) || seen[c.ID] || !slices.Contains([]string{SetupOK, SetupFail, SetupSkipped}, c.Status) {
			return false
		}
		if c.Fix != "" && !printableUpTo(c.Fix, maxSetupFix) {
			return false
		}
		seen[c.ID] = true
	}
	return true
}

func (s RunnerSetup) equal(o RunnerSetup) bool {
	return s.Version == o.Version && slices.Equal(s.Checks, o.Checks)
}

// forEvent is the setup of an inventory event: nil when there is none to say, so the event stays what it was before #798.
func (s RunnerSetup) forEvent() *RunnerSetup {
	if s.Version == "" && len(s.Checks) == 0 {
		return nil
	}
	if s.Checks == nil {
		s.Checks = []SetupCheck{}
	}
	return &s
}
