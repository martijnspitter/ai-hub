// Package exitcode holds the process exit codes of the hub and hub-server commands. They are part of the CLI contract
// (ADR-0016): never renumber; only add.
package exitcode

const (
	OK              = 0
	Error           = 1  // unexpected or unclassified failure
	Usage           = 2  // invalid command, flag or argument
	NotFound        = 3  // the target doesn't exist or isn't visible
	Conflict        = 4  // the state changed or the action collides
	Forbidden       = 5  // not allowed (e.g. blocked by policy)
	SecretDetected  = 6  // the hub rejected content that looks like a secret
	Config          = 7  // invalid configuration
	Unauthenticated = 8  // not signed in, or the token is invalid
	NotImplemented  = 9  // command exists but is not built yet
	Unavailable     = 10 // the hub can't be reached
	Timeout         = 11 // waited (hub wait) and nothing arrived in time
	Incompatible    = 12 // this CLI and the hub speak incompatible API versions: install the hub's version
	RateLimited     = 13 // too many writes with this agent token: wait (Retry-After) and retry
)
