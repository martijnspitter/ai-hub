// Package setupcheck holds the checks of a machine's setup for the hub that need no hub (#798): the hub skill is
// installed and current, the harness is found and starts, the daemon's service runs this hub binary. `hub doctor`
// runs them next to the checks that ask the hub (reachable, signed in, runner online), and the daemon will report the
// same results in its inventory (#798 part 2, #800), so they live here, in neither of the two.
//
// Everything a check touches is handed in (the service manager, an Exec, the PATH, the home folder): tests use fakes
// and never the real service manager or a real harness. A Result names its fix, and it holds nothing secret: no token,
// no key, and no path of this machine except in a few details a person reads (the daemon may drop a Detail it reports).
package setupcheck

// Status is how one check came out.
type Status string

const (
	OK      Status = "ok"
	Fail    Status = "fail"
	Skipped Status = "skipped" // an earlier check makes this one moot (the hub isn't reachable, so nothing can be asked of it)
)

// The checks' ids: stable, part of `hub doctor --json`.
const (
	IDHub     = "hub"     // the hub is reachable and this hub CLI is compatible with it
	IDLogin   = "login"   // signed in as a person
	IDSkill   = "skill"   // the hub skill is installed and current for each harness found
	IDHarness = "harness" // the daemon's harness is found and starts
	IDDaemon  = "daemon"  // the daemon's service is installed, running, and on this hub binary
	IDRunner  = "runner"  // the runner is registered and online on the hub
)

// IDs are the checks in the order `hub doctor` runs and prints them.
func IDs() []string { return []string{IDHub, IDLogin, IDSkill, IDHarness, IDDaemon, IDRunner} }

// Result is one check's outcome. Fix is the command that fixes a failed check (or, when there is none to run, what to
// do); it is empty for a check that passed or was skipped.
type Result struct {
	ID     string `json:"id"`
	Status Status `json:"status"`
	Detail string `json:"detail"`
	Fix    string `json:"fix"`
}

// Passed says whether the check passed.
func (r Result) Passed() bool { return r.Status == OK }

// Pass is a check that passed.
func Pass(id, detail string) Result { return Result{ID: id, Status: OK, Detail: detail} }

// Failure is a check that failed, with the command that fixes it.
func Failure(id, detail, fix string) Result {
	return Result{ID: id, Status: Fail, Detail: detail, Fix: fix}
}

// Skip is a check that wasn't run, and why.
func Skip(id, why string) Result { return Result{ID: id, Status: Skipped, Detail: why} }
