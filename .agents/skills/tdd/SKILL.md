---
name: tdd
description: Test-driven development. Use when the user wants to build features or fix bugs test-first, mentions "red-green-refactor", or wants integration tests.
---

# Test-Driven Development

TDD is the red → green loop. This skill is the reference that makes that loop produce tests worth keeping: what a good test is, where tests go, the anti-patterns, and the rules of the loop. Every section applies on every cycle: consult them before and during the loop, not after.

When exploring the codebase, read `GLOSSARY.md` (if it exists) so test names and interface vocabulary match the project's domain language, and respect ADRs in the area you're touching.

## What a good test is

Tests verify behavior through public interfaces, not implementation details. Code can change entirely; tests shouldn't. A good test reads like a specification: "user can checkout with valid cart" tells you exactly what capability exists, and it survives refactors because it doesn't care about internal structure.

See [tests.md](tests.md) for examples and [mocking.md](mocking.md) for mocking guidelines.

## Seams: where tests go

A **seam** is the public boundary you test at: the interface where you observe behavior without reaching inside. Tests live at seams, never against internals.

**Test only at pre-agreed seams.** Before writing any test, write down the seams under test and confirm them with the user. No test is written at an unconfirmed seam. You can't test everything, so agreeing the seams up front is how testing effort lands on the critical paths and complex logic instead of every edge case.

Ask: "What's the public interface, and which seams should we test?" Give each proposed seam a one-line note on what it catches and what it misses.

When the shape of that interface is itself in question (how deep the module is, where the seam belongs, what the interface should expose), call the Skill tool with "codebase-design" for the vocabulary. It is the shared source of the module, interface, depth, seam, adapter, leverage and locality terms, and it is a reference to consult, not a session to run.

## Anti-patterns

- **Implementation-coupled**: mocks internal collaborators, tests private methods, or verifies through a side channel (querying the database instead of using the interface). The tell: the test breaks when you refactor but behavior hasn't changed.
- **Tautological**: the assertion recomputes the expected value the way the code does (`expect(add(a, b)).toBe(a + b)`, a snapshot derived by hand the same way, a constant asserted equal to itself), so it passes by construction and can never disagree with the code. Expected values must come from an independent source of truth: a known-good literal, a worked example, the spec.
- **Horizontal slicing**: writing all tests first, then all implementation. Bulk tests verify _imagined_ behavior: you test the _shape_ of things rather than user-facing behavior, the tests go insensitive to real changes, and you commit to test structure before understanding the implementation. Work in **vertical slices** instead: one test → one implementation → repeat, each test a **tracer bullet** that responds to what the last cycle taught you.

## Rules of the loop

- **Red before green.** Write the failing test first, then only enough code to pass it. Don't anticipate future tests or add speculative features.
- **One slice at a time.** One seam, one test, one minimal implementation per cycle.
- **Refactoring is not part of the loop.** It belongs to the review stage (see the `code-review` skill), not the red → green implementation cycle.

## Writing tests that don't flake

A flaky test is worse than no test: it teaches everyone to ignore red. Flakes have a few causes; remove the cause, don't add a retry or a longer timeout.

- **Never `sleep` to wait for something.** Wait on the signal that says it happened: a channel, a `sync.WaitGroup`, an event on the stream, a request the fake hub received, a poll on state (`require.Eventually` / `expect.poll`) with a generous deadline that only a real failure reaches.
- **Time is an input, inject it.** Code that waits, expires or rate-limits takes a clock (`Now func() time.Time`, a ticker or `After` you can fire); the test moves the clock and never waits for the real one. Go daemon and server tests drive time that way. Don't assert on how long something took.
- **Deadlines are for failure, not for pacing.** Under CI load (`go test -race`, parallel packages, `t.Parallel()`) a request that takes 5ms locally can take seconds. A per-request timeout in a test is a ceiling for a hang, 30s or more, never a tight value the test relies on.
- **No shared global state.** Each test gets its own database (`testpg.Database`), port (`:0`), directory (`t.TempDir()`), and environment (`t.Setenv`; a test that sets it can't be parallel). Ids and idempotency keys are generated per test, never hard-coded.
- **A stopped daemon or server may still be running, and the hub may still show what it reported.** Wait for it to exit (`stop()` joins `Run`), and wait until the state is *exactly* the new one (the runner's repos are `[api]`, not "contains api") before the next step; a "contains" check passes on the old state.
- **Nothing in the background may race an assertion.** A started server runs sweeps and reactors (idempotency-key cleanup, projectors, fanout) that change rows on their own. Take the measurement before they start, or wait for them to settle; never count rows or read state while they may still run.
- **Don't depend on order or on count.** Maps iterate in random order, goroutines finish in any order, and a list may gain rows from another event. Assert on the item you mean (by id or name), sort before comparing, and wait for state, not for "N things happened".
- **Playwright:** locate by role and accessible name, scoped to a region (`within(region).getByRole(...)`), never `.first()`, `.nth()` or a CSS class. Wait on state with web-first assertions (`expect(locator).toHaveText`, `expect.poll`), never `waitForTimeout`, and never on a count that other rows can change. Mock every `/v1` call; see `apps/web/AGENTS.md`.
- **A flake is a bug in the test (or the code).** When one shows up: reproduce it (`make test-go PKG=… COUNT=50`, `make e2e-flaky`), find which of the causes above it is, fix that, and keep the repeat run green before merging. CI retries once in e2e only to *list* flakes, not to hide them.
- **Prove a risky-path test can fail.** A test of a refusal, a scope or a redaction is only worth having if it goes red when the rule breaks: break the rule once locally (skip the check, widen the scope) and watch it fail, then restore it.
