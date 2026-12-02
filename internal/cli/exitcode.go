package cli

import "errors"

// Exit codes are part of the CLI contract (ADR-0016). Never renumber; only add.
const (
	ExitOK              = 0
	ExitError           = 1  // unexpected or unclassified failure
	ExitUsage           = 2  // invalid command, flag or argument
	ExitNotFound        = 3  // the target doesn't exist or isn't visible
	ExitConflict        = 4  // the state changed or the action collides
	ExitForbidden       = 5  // not allowed (e.g. blocked by policy)
	ExitSecretDetected  = 6  // the hub rejected content that looks like a secret
	ExitConfig          = 7  // invalid configuration
	ExitUnauthenticated = 8  // not signed in, or the token is invalid
	ExitUnavailable     = 10 // the hub can't be reached
	ExitNotImplemented  = 9  // command exists but is not built yet
	ExitTimeout         = 11 // waited (hub wait) and nothing arrived in time
	ExitIncompatible    = 12 // this CLI and the hub speak incompatible API versions: install the hub's version
)

// exitError carries an exit code and a hint for the caller.
type exitError struct {
	code int
	msg  string
	hint string
}

func (e *exitError) Error() string { return e.msg }

func notImplemented(what, issue string) error {
	return &exitError{
		code: ExitNotImplemented,
		msg:  what + " is not implemented yet",
		hint: "tracked in https://github.com/martijnspitter/ai-hub/issues/" + issue,
	}
}

func exitCodeAndHint(err error) (int, string) {
	var ee *exitError
	if errors.As(err, &ee) {
		return ee.code, ee.hint
	}
	return ExitError, ""
}
