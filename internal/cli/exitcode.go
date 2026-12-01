package cli

import "errors"

// Exit codes are part of the CLI contract (ADR-0016). Never renumber; only add.
const (
	ExitOK             = 0
	ExitError          = 1 // unexpected or unclassified failure
	ExitUsage          = 2 // invalid command, flag or argument
	ExitConfig         = 7 // invalid configuration
	ExitNotImplemented = 9 // command exists but is not built yet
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
