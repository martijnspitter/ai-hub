// Package setuphealth is the hub's verdict on a runner's setup (#813): whether its daemon runs this hub's release, and
// which of the checks it reported failed, each in the hub's own words with the command that fixes it.
//
// It is pure (stdlib only), so the modules that need the verdict, onboarding's "Your agent is running" step and
// identity's runners, both use it without importing each other (ADR-0015). The server decides every ✓ and ✗
// (ADR-0018); clients only draw them.
package setuphealth

import (
	"fmt"
	"strings"
)

// Statuses of a setup check a daemon reports. Anything else (`skipped`) is not proof either.
const (
	StatusOK   = "ok"
	StatusFail = "fail"
)

// KeyVersions is the key of the check the hub derives itself: the daemon's version against this hub's release.
const KeyVersions = "versions"

// SetupCheck is one check of a machine's setup as its daemon reported it: an id, a status and the command that fixes it.
type SetupCheck struct{ ID, Status, Fix string }

// Check is one line of a runner's health, as the hub tells it.
type Check struct {
	Key, Detail, Fix string // Detail and Fix are "" when there is none
	OK               bool
}

// Checks is the version check the hub derives, then the daemon's checks. A runner that never reported its setup has the
// version check only, failing: nothing proves the machine is set up until its daemon says so. release is this hub's release
// version ("" for a dev or untagged build, which has nothing to compare a daemon's version with); install is the command
// that installs it ("" when there is none).
func Checks(daemonVersion string, reported []SetupCheck, release, install string) []Check {
	out := []Check{VersionCheck(daemonVersion, release, install)}
	for _, c := range reported {
		check := Check{Key: c.ID, OK: c.Status == StatusOK}
		if !check.OK {
			check.Detail, check.Fix = DetailOf(c), c.Fix
		}
		out = append(out, check)
	}
	return out
}

// Health is the verdict on one machine: OK when every check passes.
type Health struct {
	OK     bool
	Checks []Check
}

// HealthOf is the verdict on a machine whose daemon reported version and checks (Checks); hubURL and release are this
// hub's public URL and release version ("" for none), from which the install command is derived.
func HealthOf(daemonVersion string, reported []SetupCheck, hubURL, release string) Health {
	checks := Checks(daemonVersion, reported, release, InstallCommand(hubURL, release))
	return Health{OK: AllOK(checks), Checks: checks}
}

// AllOK reports whether every check passed.
func AllOK(checks []Check) bool {
	for _, c := range checks {
		if !c.OK {
			return false
		}
	}
	return true
}

// VersionCheck compares the daemon's version with the hub's release. On a dev build (release "") it compares nothing and
// passes, once the daemon has said which version it is. The fix of a daemon on another version is `hub update --version`
// with this hub's release: that machine has hub already, and it restarts the daemon on the new binary (#686); pinned,
// so it never goes past this hub. A daemon that never said its version gets the install command.
func VersionCheck(daemon, release, install string) Check {
	check := Check{Key: KeyVersions, OK: true}
	switch {
	case daemon == "":
		check.OK, check.Detail = false, "Your daemon hasn't said which version it is yet. Update hub on that machine, then start its daemon again."
	case release != "" && strings.TrimPrefix(daemon, "v") != strings.TrimPrefix(release, "v"):
		check.OK, check.Detail = false, fmt.Sprintf("Your daemon is version %s and this hub is %s.", strings.TrimPrefix(daemon, "v"), strings.TrimPrefix(release, "v"))
	}
	switch {
	case check.OK:
	case daemon == "":
		check.Fix = install
	default:
		check.Fix = UpdateCommand(release)
	}
	return check
}

// UpdateCommand is the command that brings hub on a machine to this hub's release ("" for none).
func UpdateCommand(release string) string {
	if release == "" {
		return ""
	}
	return "hub update --version v" + strings.TrimPrefix(release, "v")
}

// DetailOf is the hub's own words for a failing check; never what the machine said.
func DetailOf(c SetupCheck) string {
	if c.Status != StatusFail {
		return "Not checked: an earlier check on your machine failed."
	}
	switch c.ID {
	case "skill":
		return "The instructions hub gives your agent are missing or out of date on that machine."
	case "harness":
		return "Your agent's harness wasn't found, or doesn't start, on that machine."
	case "daemon":
		return "The daemon isn't set up to keep running on that machine, or it runs an older hub."
	}
	return "This check failed on your machine."
}

// InstallCommand is the one command that installs the hub's release on another machine: "" for a dev or untagged build
// (no release, no installer: people build hub from source) and for a hub that doesn't know its public URL.
func InstallCommand(hubURL, release string) string {
	if release == "" || hubURL == "" {
		return ""
	}
	return "curl -fsSL " + ShellQuote(strings.TrimRight(hubURL, "/")+"/install") + " | sh"
}

// ShellQuote quotes s for a POSIX shell unless it only holds characters that need none.
func ShellQuote(s string) string {
	safe := s != ""
	for _, r := range s {
		letterOrDigit := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
		if !letterOrDigit && !strings.ContainsRune("_@%+=:,./-", r) {
			safe = false
			break
		}
	}
	if safe {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
