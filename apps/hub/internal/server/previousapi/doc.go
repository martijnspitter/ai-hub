// Package previousapi is a generated Go client for the previous API version, used only by tests: they run it against
// the current server to prove the compatibility window (ADR-0032 point 3). It is not the hub's client
// (internal/shared/client) and must not be imported by non-test code.
//
// openapi.yaml here is the spec of the previous API version, the oldest the hub still serves: the repository's
// packages/api/openapi.yaml as it was at the previous API version bump (the newest v* tag's, once there is a
// release). Today: API 0.2.1, the last 0.2 spec (the previous minor of 0.3.x). Moving the window (a breaking change) means replacing it with the spec as it is before that change, then
// `make gen`. While no breaking change has happened it equals the current spec.
package previousapi
