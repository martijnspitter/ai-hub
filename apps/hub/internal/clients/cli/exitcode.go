package cli

import (
	"errors"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/exitcode"
)

// Exit codes are part of the CLI contract (ADR-0016); the numbers live in internal/shared/exitcode, which
// hub-server uses too. Never renumber; only add.
const (
	ExitOK              = exitcode.OK
	ExitError           = exitcode.Error           // unexpected or unclassified failure
	ExitUsage           = exitcode.Usage           // invalid command, flag or argument
	ExitNotFound        = exitcode.NotFound        // the target doesn't exist or isn't visible
	ExitConflict        = exitcode.Conflict        // the state changed or the action collides
	ExitForbidden       = exitcode.Forbidden       // not allowed (e.g. blocked by policy)
	ExitSecretDetected  = exitcode.SecretDetected  // the hub rejected content that looks like a secret
	ExitConfig          = exitcode.Config          // invalid configuration
	ExitUnauthenticated = exitcode.Unauthenticated // not signed in, or the token is invalid
	ExitUnavailable     = exitcode.Unavailable     // the hub can't be reached
	ExitNotImplemented  = exitcode.NotImplemented  // command exists but is not built yet
	ExitTimeout         = exitcode.Timeout         // waited (hub wait) and nothing arrived in time
	ExitIncompatible    = exitcode.Incompatible    // this CLI and the hub speak incompatible API versions: install the hub's version
	ExitRateLimited     = exitcode.RateLimited     // too many writes with this agent token: wait (Retry-After) and retry
)

// exitError carries an exit code and a hint for the caller.
type exitError struct {
	code int
	msg  string
	hint string
}

func (e *exitError) Error() string { return e.msg }

func exitCodeAndHint(err error) (int, string) {
	var ee *exitError
	if errors.As(err, &ee) {
		return ee.code, ee.hint
	}
	return ExitError, ""
}
