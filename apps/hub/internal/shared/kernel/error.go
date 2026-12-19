package kernel

import "fmt"

// Kind classifies a domain error. The HTTP edge maps kinds to status codes (platform/problem).
type Kind int

const (
	KindInvalid         Kind = iota + 1 // the request is malformed or violates an invariant (422)
	KindNotFound                        // the target doesn't exist or isn't visible (404)
	KindConflict                        // the state changed or the action collides (409)
	KindForbidden                       // the actor may not do this (403)
	KindUnauthenticated                 // no or bad credentials (401)
	KindPrecondition                    // If-Match / version mismatch (412)
	KindLimit                           // a limit stops the action, e.g. the agent loop guard (429)
	KindGone                            // it existed and is gone for good, e.g. a withdrawn artifact's content (410)
	KindUnavailable                     // a service the hub reads from couldn't answer, e.g. GitHub (502)
)

// Error is a typed domain error with a stable machine-readable code and a hint for the caller (ADR-0016).
type Error struct {
	Kind    Kind
	Code    string // snake_case, stable, e.g. "ask_already_answered"
	Message string // what went wrong, safe to show
	Hint    string // what the caller should do next
	Fields  []FieldError
}

// FieldError points at the part of the input that caused an error.
type FieldError struct {
	Field  string // JSON pointer, e.g. "/body"
	Code   string // snake_case
	Detail string // safe to show; never echoes sensitive input
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }

func newErr(k Kind, code, msg, hint string) *Error {
	return &Error{Kind: k, Code: code, Message: msg, Hint: hint}
}

// Invalid reports a request that breaks a rule.
func Invalid(code, msg, hint string) *Error { return newErr(KindInvalid, code, msg, hint) }

// NotFound reports a missing or invisible target.
func NotFound(code, msg, hint string) *Error { return newErr(KindNotFound, code, msg, hint) }

// Conflict reports a collision with the current state.
func Conflict(code, msg, hint string) *Error { return newErr(KindConflict, code, msg, hint) }

// Forbidden reports an action the actor may not perform.
func Forbidden(code, msg, hint string) *Error { return newErr(KindForbidden, code, msg, hint) }

// Unauthenticated reports missing or invalid credentials.
func Unauthenticated(code, msg, hint string) *Error {
	return newErr(KindUnauthenticated, code, msg, hint)
}

// PreconditionFailed reports an optimistic-concurrency mismatch.
func PreconditionFailed(code, msg, hint string) *Error {
	return newErr(KindPrecondition, code, msg, hint)
}

// Limit reports an action a limit stops, e.g. an agent past its hop limit.
func Limit(code, msg, hint string) *Error { return newErr(KindLimit, code, msg, hint) }

// Gone reports something that existed and is gone, unlike NotFound, which never was or isn't visible.
func Gone(code, msg, hint string) *Error { return newErr(KindGone, code, msg, hint) }

// Unavailable reports an outside service the hub depends on for this request that couldn't be reached or answered badly.
func Unavailable(code, msg, hint string) *Error { return newErr(KindUnavailable, code, msg, hint) }
