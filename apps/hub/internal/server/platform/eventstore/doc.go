// Package eventstore is the append-only event log and the write path every module uses (ADR-0015).
//
// Write path (Execute), in one transaction:
//
//	claim Idempotency-Key → decide (domain) → secret guard → append under advisory lock
//	→ projectors + in-transaction policies → store response for replay → NOTIFY on commit
//
// Side effects outside the database (SSE fanout, runner delivery, notifiers, integrations) run in
// async Reactors after commit, each with its own checkpoint, at least once.
//
// Stored events are never rewritten: Upcasters bring old versions up to date whenever the log is read (ReadAfter,
// Rebuild), and Rebuild replays the log into fresh read models.
package eventstore
