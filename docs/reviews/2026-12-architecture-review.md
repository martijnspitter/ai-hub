# Architecture review, December 2026: the consolidation

Part of #434 (epic #433). One report from the four parts, with every P1 and P2 checked against the code. Docs only: no code was changed. Inputs, all in [`2026-12/`](2026-12/): [`baseline.md`](2026-12/baseline.md) (the numbers), [`server.md`](2026-12/server.md) (24 findings), [`clients.md`](2026-12/clients.md) (25), [`web-and-build.md`](2026-12/web-and-build.md) (23: the part says 24, the table has 23 rows). 72 findings in, **41 consolidated rows out**, in 7 themes.

## 1. Verdict

1. **The grip is not lost.** The architecture holds where it is checked mechanically: `hub` links 0 server packages, domain packages are pure, the web has 0 import cycles and 0 `core`→`features` imports, authorization is declared in the spec and enforced in one place, and every one of the 92 event types has a reader.
2. **There is little dead code:** 12 unreachable Go functions (6 are test seams), 6 truly dead web exports, 0 unused tables, 0 events nobody reads. Duplication is concentrated in the CLI (16 of 24 clone pairs); the web has 0.12 %.
3. **The pain is in four places:** complexity hot spots (40 functions over cognitive 30, peaking at 91 in `newReadCmd`; two services of 1,326 and 3,449 lines), **test speed and reliability** (no `t.Parallel()` in the repo, 307 `t.Setenv` in the CLI tests, `make check` at about 3 minutes, flakes that CI retries away), a **few unsafe paths** in the runner and the live-update path, and **hand-copied event contracts** that no compiler or test ties to their owner.
4. **"Green" means three different things** (`make check`, CI, the release) and an unmocked API call in the e2e suite passes silently; both make refactoring riskier than it needs to be, so they come first.
5. **Recommended order:** fix the 6 bugs and the trust problems (themes C, B, E), then speed up the tests (A), then the refactors (D, F) that lean on them, then the cleanup (G). Nothing here needs a rewrite.

## 2. How the findings were checked

Every P1 and P2 (7 and 27 rows) was re-checked against the code at `origin/main` (8b5c44a). "Confirmed" means I opened the file and line, ran the command or ran a throwaway test (not committed); "with a correction" means the finding stands but a number, a scope or a claim in it was wrong. Nothing was dropped outright; four were narrowed. Where I could not reproduce a failure (the runner ones need a live daemon) the table says "by code".

### 2.1 P1

| Finding | Result | What I did and found |
|---|---|---|
| srv T1 no parallelism | **Confirmed** | `grep t.Parallel()` over `apps/hub`: **0**. I did not re-time the whole package (the part's 53.6 s without `-race` is plausible next to the baseline's 216 s with it), but T2's cost is measured below. |
| srv T2 migrate per test | **Confirmed** | Throwaway test in `internal/server`, 3 runs after the first: `CREATE DATABASE` **10 to 12 ms**, `db.Migrate` **102 to 115 ms** (56 migration files). The first call is 2.3 s: it starts the container. `testpg.Database` has no template database (`testpg.go:29-70`). |
| cli T1 env seam blocks parallel | **Confirmed** | `t.Setenv` in `clients/cli` tests: **307**; `os.Getenv`/`LookupEnv` in non-test CLI code: **24**. `t.Parallel()` and `t.Setenv` cannot be mixed (Go panics). |
| cli T3 flaky panic in the daemon tests | **Confirmed, panic not reproduced** | The unguarded pattern is real: `turn := turnsOf(t, r, cfg)[0]` at `session_token_test.go:119`, right after `eventually` waited for the *reply* while `TokenHashEnd` is written after it. `)[0]` appears **23 times in 11 daemon test files**, all on turn records. I did not provoke the race. |
| web H1 flakes hidden by retries | **Confirmed** | `playwright.config.ts:9-10`: `retries: process.env.CI ? 1 : 0`, `reporter: "github"`; no JSON or flaky summary step in `ci.yml`. `waitForTimeout`/`setTimeout` in `e2e`: **7**; `.first()`: **96** (part says 95). |
| web H2 unmocked `/v1` call is `200 text/html` | **Confirmed by running it** | Throwaway Playwright spec through `make e2e` (385 passed, spec deleted): `GET /v1/info` → **`200 text/html`, body `<!doctype html>`**. Cause: `vite.config.ts:20` sets `preview.proxy: {}` and Vite's preview falls back to `index.html`. No catch-all route exists in `e2e/` and no `test.extend` fixture. 34 `page.route` calls in 17 specs sit outside `hub-mocks.ts`. |
| web B1 `make check` is not CI | **Confirmed, with a correction** | `Makefile:45`: `check: lint test`. CI runs `gen-check`, `build-web`, `build-go` and the roadmap check; `make check` does not. `test-release` is in `make test` but **no workflow runs it** (`grep -rn test-release .github`: nothing). *Correction:* the part calls `gen-check` "read-only"; it depends on `gen` (`Makefile:140`), which **rewrites** generated files and fails on any pending change in them, so adding it to `make check` needs care (run it last, or on a clean tree). |

### 2.2 P2

| Finding | Result | What I did and found |
|---|---|---|
| srv T3 visibility tests not table-driven | **Confirmed** | `handoff_test.go` and `cancel_ask_test.go` never mention a direct conversation, `thread_close_test.go` once; 20 server test files touch directs, feature by feature. Which operations already have an outsider case was not traced (the part says so too). |
| srv T4 + E2 listener reconnect | **Confirmed** | `listener.go:46-68`: `broadcast()` runs when the connection drops, *before* the retry sleep and the new `LISTEN` (a commit in that gap wakes nobody); `backoff` is declared outside the loop and only doubled, never reset (after one outage every reconnect waits up to 10 s); the SSE `heartbeat.C` case (`events.go:173`) only writes a comment and does not re-read. |
| srv E1 no guard against unversioned payload change | **Confirmed** | No golden or schema test exists (`grep golden` in server tests: 0); `versions_test.go` tests the upcast mechanism only. |
| srv M1 cross-module import not linted | **Confirmed** | `activity/app/service.go:14` imports `messaging/domain`; `.golangci.yml` has one depguard pattern on `modules/*/domain/**` and no module-to-module rule. |
| srv M2 + web E1 events through private copies | **Confirmed** | `activity/store/projector.go:15-33` re-declares nine type strings with the comment "their payloads are the contract read here"; `onboarding/store/projector.go` decodes into anonymous structs per case; `inbox/app/policy.go:49,67` has `reactionAdded`/`messagePosted`. Web: 33 `…Payload` interfaces (part: 31), 54 `event.payload` reads (part: 56), 5 payload casts (part: 7), by my regexes; the order of magnitude and the missing link to the owner stand. |
| srv M3 `messaging/app/service.go` | **Confirmed** | 1,326 lines, 58 functions; `Post` 508, `Reply` 566, `PostDirect` 1055, `ReadThread` 767 (67 cognitive). |
| srv M4 `asks/app` | **Confirmed** | 3,449 lines in the package; `Answer` `service.go:263`, `ExpireDue` `:557`. |
| srv M7 work overview truncates | **Confirmed, with a correction** | `work.go:36` calls `sessions.List(…, AllStates, "", 200)` and drops the cursor. *Correction:* the order is `seq DESC` and **`seq` is set only on insert** (`InsertSession`; `SetHeld` and `SetReleased` don't touch it), so it is *creation* order, not recent activity. A session still `working` that has 200 newer sessions of the same agent (idle and ended count: `AllStates`) vanishes from "work in progress". Needs a busy agent; not reproduced. |
| srv W1 `server.New` | **Confirmed** | `server.go:123` `New`; forward-declared `var sessions`, `var inbox`, `var asks` (`:173-181`) and late-bound closures (`:178, :185-186, :193`); `sessionTriggers` and `sessionModes` wrap `func() *Service`. |
| cli T2 real time in the daemon tests | **Confirmed** | **22** `time.Sleep` in daemon tests (part: 22); `time.Since(s.UpdatedAt) < d.cfg.FreshFor` at `session.go:51`, i.e. the wall clock, not `Config.Now`. |
| cli T4 risky runner paths untested | **Confirmed** | The 8 grep hits for `gone`/`upstream`/`unmerged`/`detached` in daemon tests are a variable called `gone` in `hygiene_test.go`; none exercises the `[gone]` branch, an unmerged branch or a detached HEAD. |
| cli D1 one object | **Confirmed** | `Daemon` struct `daemon.go:~160-185`; 15 state maps (my count of the listed names); 14 non-test files in the package. `attempts` is only ever written at `daemon.go:629-630` and never deleted. |
| cli D2 harness specifics outside the recipe | **Confirmed** | `sandbox.go:262` `switch r.Harness`; `session.go:518` runs `harnessUsage` (Claude's JSON) and `:538` `permissionDenials` for every harness; `usage.go` `usageScanner` parses pi's stream for every harness. |
| cli D3 failed worktree released idle | **Confirmed, narrowed** | Worktree failure: `session.go:236-239` releases **idle** whatever `c.resume` says, while the function's own rule (`:~205-210`) ends a new session whose first turn failed. `claim` (`:46-57`) resumes an idle, fresh session, and Claude's recipe uses `--session-id` to start and `--resume` after (`recipe.go:62-74`), so a never-created id is resumed and fails; pi uses `--session-id` for both (`:81-84`) and is unaffected. *Narrowed:* the `codeTriggerUnknown` path the part names is a **lead wake that is deliberately released idle** ("nothing to retry", `:~195-199`); I do not count it as a bug. Not reproduced (needs a daemon). |
| cli D5 shared pi login | **Confirmed** | `sandbox.go:244`: `turnHome = sandboxRoot/<harness>` is **one directory per harness**, `auth.json` is written there at `:277` and removed by `cleanup` at `:280`; `MaxParallel` defaults to 2 (`daemon.go:100-101`), so two isolated pi turns share the file. Not reproduced. |
| cli D6 `cleanWorktree` force-deletes | **Confirmed by code** | `worktree.go:134-152`: after a clean `status`, it keeps the branch only if `mergeErr != nil && track != "[gone]"`; so *unmerged and `[gone]`* proceeds to `git branch -D` (`:147`), which ignores commits made after the remote branch went away. Five unlocked callers (part). I tried to reproduce it in a scratch repo; the sandbox refused the force-delete and the remote-ref delete, so the final step was **not run**. The decision logic is unambiguous in the source. |
| cli D7 stop and panics | **Confirmed** | `cmd.Cancel` sends SIGTERM to the process only (`session.go:508`); `Setpgid` appears nowhere; `recover()` appears only in `clients/seed` (twice), not in `runner`, `cli` or `tui`. |
| cli C1 `newReadCmd` | **Confirmed** | `messaging.go:471`, 91 cognitive (baseline). |
| cli C2 one repeated shape | **Confirmed** | `unreachable(` 128, `problemError(` 123 (part: 124), `opts.json` 84 sites in non-test CLI code. |
| web L1 run-then-open copies | **Confirmed** | `bootstrap.ts:283, 285, 301` pass three separate `(path) => void router.navigate({ href: path })` closures, next to the real `createNavigateHandler` at `:276`. |
| web L3 hot files | **Confirmed** | `git log --since=2026-11-01` (226 commits): `en.ts` **63**, `bootstrap.ts` **35**, `store.ts` 26, `router.tsx` 20. |
| web H3 nothing starts the artifact | **Confirmed by reading** | `ci.yml:150-163`: the `docker` job builds with `push: false` and stops; no job starts the image or `bin/hub-server`. |
| web B5 release ignores CI | **Confirmed, with a correction** | `release.yml` `verify` checks tag shape, ancestry of `main` and the summary; `release.sh` only the summary. *Correction:* `main` only takes PRs that passed the required checks, so a red tagged commit needs a post-merge flake or a semantic conflict (the `push` run); real but narrower than "released from red". |
| web B7 web app served without cache headers, missing asset is 200 | **Confirmed by reading** | `webapp.go:37-45`: any path that is not a file gets `index.html` with 200; `Cache-Control` is set only on the SSE route (`events.go:125`). My probe hit `vite preview`, not `hub-server`, so I did not run this one on the Go server. |
| web G1 `AGENTS.md` of the web | **Confirmed** | 231 lines, **38,551 bytes** (root: 16,457); `:229` still says "`make build` embeds the built app into `bin/hub`" (ADR-0031: it is `bin/hub-server`). |

### 2.3 Corrections to the inputs, and things I did not confirm

- **web B1** `gen-check` is not read-only (above). **srv M7** is creation order, not "recent" (above). **cli D3** second path dropped (above). **web B5** narrower (above). **web part** has 23 findings, not 24.
- **Baseline §1.8** marks the three push operations as uncalled by the web; part 4 shows `push-hub.adapter.ts` calls them. Not a finding either way.
- **Not run, so not confirmed:** the runner findings D3, D5, D6, D7, D9 (no daemon was started; rule), srv W4 and E5 (no load test; they are watch-list items), web B6 and H3's image claims (no registry access), and srv T1's exact timing.
- **Downgraded** *(reasons in the table)*: none dropped; D3 (narrowed), M7 and B5 (narrowed). I kept all other priorities.

## 3. Duplicates merged across the parts

| Merged into | Source ids | The one problem |
|---|---|---|
| **A2 to A5** test speed | srv T1, T2; cli T1, T2, T5 | No parallelism, a re-migrated database per test, an environment tests cannot isolate, real sleeps. One suite, one fix order. |
| **A1, A5, B2** flaky tests | cli T3; web H1; baseline §3.3 (#331, #344, #346, #368, #439) | Flakes are retried or panic-aborted and nobody sees the count. Go side: the unguarded `[0]`; web side: `retries: 1` and `.first()`. |
| **D1/D2** one event contract | srv M2, E1; web E1, E2; cli's `tui.changeOf` (clients review note); srv M1 | Consumers decode other modules' events through private copies; nothing compiles or fails when the owner renames a field. One schema serves the Go contract tests and the generated web types. |
| **F5** the one call shape | cli C2, C3, X1, U1; web L2 (eight pagination loops) | The same call → error → render shape, the same pagination loop and the same reconnect loop, hand-written per command, per client and per adapter. |
| **B1** one definition of green | web B1, B3, B4, B5; baseline | `make check`, CI and the tag disagree on what "green" is. |
| **F3/F6** structure by state ownership | srv W1, M3, M4; cli D1, D2, D4 | Objects that own every concern (`server.New`, `Service`, `Daemon`); each needs the same split-by-owner move. |
| **G** dead code | baseline §1.5; srv D1; cli X2; web L5 | 12 Go functions (6 are test seams), 6 web exports, an unused fold. Tiny. |
| **G** docs drift | srv W5; web G1; web B4 | Guides and lists that went stale (two `bin/hub` sentences, the shellcheck list, the glossary). |
| **A3/G** inject the environment | cli T1 (24 `os.Getenv`); srv W5 (`HTTPS_PROXY` in the notifier); cli C4 (`envDuration` swallows errors) | One principle: config is read at the edge and passed in. |

## 4. The refactor list

Columns: **id** (new) · **sources** · **finding and evidence** · **fix** · **size** (S under a day, M a few days, L a week or more) · **risk** of the change · **prio** · **kind**: *bug* (fixes wrong behaviour), *refactor* (behaviour-preserving), *test*, *tooling*, *docs*. Order within a theme is the order of the ids. Verification state is in §2; rows marked ‡ are P1/P2 rows I could not reproduce and read from code.

### A. Test speed and reliability

| id | sources | finding and evidence | fix | size | risk | prio | kind |
|---|---|---|---|---|---|---|---|
| A1 | cli T3 | A daemon test indexes `turnsOf(…)[0]` before the record exists and **panics the whole package** (23 sites, 11 files; `session_token_test.go:119`) ‡ | `firstTurn(t, r, cfg)` helper that waits, then `t.Fatalf`; replace the 23 sites | S | none | **P1** | bug (test) |
| A2 | srv T2 | Each test migrates the schema again: 10 ms create + ~105 ms migrate, measured, of ~250 ms per test; grows with every migration | Migrate one template database once per test binary; `Database(t)` does `CREATE DATABASE … TEMPLATE`; old-schema tests keep an empty one | S | low | **P1** | tooling |
| A3 | srv T1 | `internal/server` runs 184 tests serially; 0 `t.Parallel()` in the repo | `t.Parallel()` first in each integration test (scripted), `-parallel 8` or pool cap for `max_connections`; keep `-race` | S–M | low | **P1** | tooling |
| A4 | cli T1 | CLI tests cannot be parallel: 307 `t.Setenv`, 24 `os.Getenv` in non-test code | `getenv` seam on `system`; tests pass an env; then `t.Parallel()` in `cli` and `daemon` | M | low | **P1** | refactor |
| A5 | cli T2 | 22 `time.Sleep` (~19 s) in daemon tests; wall clock in `session.go:51`, `idle.go:52`, `worktree.go:170`, `swarmkeys.go`; CLI reconnect min and login poll are real seconds | `d.now()` everywhere (~8 sites); CLI backoff and poll interval as fields of `system`; quiescence wait instead of fixed sleeps | S–M | low | P2 | refactor |
| A6 | cli T5 | Pure rendering and flag validation are tested through a full hub (50 `newRig`, 100 CLI tests) | After F4: test renderers and validation tables as plain functions; one end-to-end test per family | M | none | P3 | test |

*Problem:* `make check` is about 3 minutes and its three big packages are serial and wait-bound (CPU is 10 to 40 % of wall time), so tests get batched, skipped or retried, and the slowest tests hide flakes. *Order:* A1 (stops a panic from hiding results), A2, A3 (both small, no code change outside tests), A4, then A5. Only A4 is a code change; A1 is the one bug.
*Issues to file:* **A1** "test(daemon): never index a turn record before it exists"; **A2** "test(testpg): migrate once, clone a template database"; **A3** "test(server): run the integration tests in parallel"; **A4** "refactor(cli): read the environment through `system` so tests can run in parallel"; **A5** "test(daemon): one injectable clock, no fixed sleeps"; **A6** after F4.

### B. One definition of green, and flakes that are loud

| id | sources | finding and evidence | fix | size | risk | prio | kind |
|---|---|---|---|---|---|---|---|
| B1 | web B1 | `make check` ≠ CI: no `gen-check`, `build-web`, `build-go`, roadmap check; `test-release` is in `make check` and **in no workflow**; the root guide says "what CI runs" | Add `build-web` and `gen-check` (last; it rewrites files) to `make check`; run `test-release` in CI (path-filtered); fix the sentence in `AGENTS.md` | S | none | **P1** | tooling |
| B2 | web H1 | `retries: 1` + `reporter: github`: a test that passes on retry is invisible; 7 timeouts, 96 `.first()` in e2e; #346, #368, #439 | JSON reporter in CI, summary step listing `status: "flaky"` with a small failure budget; replace the 7 timeouts with waits on state; a note or lint rule against `.first()` on role queries | S | none | **P1** | tooling |
| B3 | web H2 | An unmocked `/v1` call is `200 text/html` (reproduced); 34 `page.route` outside `hub-mocks.ts` | `test.extend` fixture that registers `**/v1/**` first and fails the test with method and URL; specs that relied on the fallback will show up once | S | low | **P1** | tooling |
| B4 | web B5 | The release workflow and `release.sh` ignore the CI result of the tagged commit | Both query the check runs of the commit and refuse unless the five required checks passed | S | low | P2 | tooling |
| B5 | web H3 | Nothing starts the shipped artifact; the image build is `push: false`; `ldflags` module path is a copy | `make smoke`: Postgres, the image (or `bin/hub-server` with `webembed`), `GET /`, a hashed asset, `/v1/info` version = build-arg, one unmocked spec through SSE. After D1, so it also covers real event shapes | M | low | P2 | tooling |
| B6 | web B2, B3, B4, H4, B6 | Per-area CI filters absent (every PR runs `go-test` 362 s); docs-only filter skips the two tests that read docs; shellcheck list misses `.githooks/pre-push` and `review-baseline/run.sh` (I confirmed 13 scripts, 11 listed); visual baselines pass when absent; release not re-runnable, actions pinned by tag | One small PR each: per-area `changes` outputs; add the two docs to the carve-out; `SHELL_SCRIPTS := $(git ls-files …)`; fail when a baseline is missing under `CI`; draft-then-publish release, SHA pins | S each | low | P3 | tooling |

*Problem:* a refactor is only as safe as the checks behind it. `make check` can pass what CI fails, a release can skip `test-release`, e2e flakes become green runs, and a spec can make a request nobody mocked. *Order:* B3, B2, B1 (a day each; they make every later check trustworthy), then B4, then B5 once D1 exists. *Issues:* **B1** "ci: make check runs gen-check and build-web, CI runs test-release"; **B2** "ci(e2e): report flaky tests in the job summary"; **B3** "test(e2e): an unmocked /v1 call fails the test"; **B4** "ci(release): refuse a tag whose commit has no green required checks"; **B5** "ci: a smoke test of the real artifact (make smoke)"; **B6** the cheap five, as one issue each or one "ci: small gaps" issue.

### C. Runner: data loss and stale state

| id | sources | finding and evidence | fix | size | risk | prio | kind |
|---|---|---|---|---|---|---|---|
| C1 | cli D6, T4(a,e) | `cleanWorktree` runs `git branch -D` when the branch is `[gone]` and **not merged** (`worktree.go:134-152`): commits made after the remote branch was deleted are lost. Five unlocked callers; a detached HEAD is never cleaned. ‡ | `git branch -d`, keep the worktree when it refuses; `[gone]` is a reason to look, not to delete, unless the commits are in `origin/<default>`; mutex around `cleanWorktrees`; handle `detached`; tests for unmerged, `[gone]` and detached | S | low | P2 | **bug** |
| C2 | cli D5, T4(b) | Two isolated pi turns share `turnHome/pi/auth.json`; the first to finish deletes the login of the other, and a refreshed token is thrown away (`sandbox.go:244-280`) ‡ | Reference-count live isolated turns per harness (copy on first, remove on last), or a directory per turn; test with two turns | S | low | P2 | **bug** |
| C3 | cli D3, T4 | A failed `git worktree add` on a thread's first turn releases the new session **idle** (`session.go:236-239`); Claude Code then `--resume`s an id it never created, every attempt fails until `FreshFor` runs out. pi is unaffected ‡ | One `finish(claimed, outcome)` that maps outcome and `c.resume` to idle or ended; test: failing worktree, then a second turn starts a new session | S–M | low | P2 | **bug** |
| C4 | cli D7, T4(d) | A stop signals the harness process, not its group (`Setpgid` nowhere); no `recover()` in any daemon goroutine, so a panic ends the daemon and leaves harnesses running with their tokens ‡ | `Setpgid` + group `Cancel` then SIGKILL after `WaitDelay`; `d.guard(name, fn)` that recovers, logs and fails the turn; test with a harness that spawns a `sleep` | S | low–med | P2 | **bug** |
| C5 | cli D9 | `saveSwarmKeys` writes the key file after unlocking; two calls can land out of order and a restart then closes or keeps the wrong window | One mutex around marshal and write; fix the `SwarmKeyFile` comment (it holds the raw key) | S | low | P3 | **bug** |
| C6 | cli D8 | The last 2 KiB of a failed turn's harness output is logged at Warn/Error; no redaction on the runner | Log status and size; the tail only with `--debug` | S | low | P3 | **bug** |

*Problem:* the runner is the only code that deletes your work (worktrees), holds your logins (the sandbox copy) and starts processes with your tokens, and its risky branches have no test (T4). *Order:* C1 (unrecoverable), C2, C3, C4 as one "runner hygiene" PR each with its test, then C5, C6. All are bugs, so they may go before the refactors; none depends on another theme. *Issues:* **C1** "fix(daemon): never force-delete a branch with unmerged commits"; **C2** "fix(daemon): one pi login per harness, shared safely between isolated turns"; **C3** "fix(daemon): a failed first turn ends its session"; **C4** "fix(daemon): stop kills the harness's process group; a panic fails the turn, not the daemon"; **C5** "fix(daemon): serialise writes of the swarm key file"; **C6** "fix(daemon): no harness output in the log by default".

### D. One event contract

| id | sources | finding and evidence | fix | size | risk | prio | kind |
|---|---|---|---|---|---|---|---|
| D1 | srv M1 | `activity/app` imports `messaging/domain` for one error; no linter forbids module-to-module imports (`.golangci.yml` has the domain rule only) | `activity` returns its own not-found; depguard: `modules/<m>/**` may not import another module's `domain`/`store`/`httpapi` (tests excepted) | S | low | P2 | refactor |
| D2 | srv M2, web E1, cli (`tui.changeOf`) | Activity, onboarding, inbox and asks decode other modules' events through private constants and anonymous structs; the web reads 67 of 92 event types through ~33 hand-written payload interfaces, 54 reads, and untyped `hubEvent()` mocks (47 call sites). Nothing fails on a rename; no drift today (part 4 compared by hand) | Each module exports a read-only `events` package (constants and payload structs); consumers import it (allowed by D1's rule). Put the payloads the web reads into `openapi.yaml` (`x-events`), generate the TS interfaces and type `hubEvent()`. One Go test per module validates its structs against the schema; a two-field contract test for the TUI | M–L | low–med | P2 | refactor |
| D3 | srv E1 | A payload change without a version bump decodes old events into zero values and `Rebuild` silently differs; the log is immutable | Golden-schema test per event type (checked-in JSON of version N); registry from D2's packages | M | low | P2 | test |
| D4 | web E2 | A reducer that handles a type missing from its feature's `*EventTypes` passes every test and never fires in a browser | Test that every handled constant in a feature's `store/` is in its list (an hour) | S | none | P3 | test |

*Problem:* the real coupling between modules, and between the server and the web, is implicit: copies of strings and structs that only an end-to-end run would catch. *Order:* D1 (small, enables the rest), D2 module by module (it is the largest item of the review), D3 once D2 provides the registry, D4 anytime. D2 is a behaviour-preserving refactor and the only item here that touches `openapi.yaml`, so it needs an API version bump (ADR-0016). *Issues:* **D1** "refactor(activity): no import of messaging's domain; lint module boundaries"; **D2** "refactor: modules export their events; the web's event payloads are generated from the spec"; **D3** "test(eventstore): golden schema per event type"; **D4** "test(web): every handled event type is subscribed".

### E. Live updates and read models (correctness gaps)

| id | sources | finding and evidence | fix | size | risk | prio | kind |
|---|---|---|---|---|---|---|---|
| E1 | srv E2, T4 | `Listener.Run` broadcasts before it has re-`LISTEN`ed; `backoff` is never reset; the SSE heartbeat does not re-read, so a stream or long-poll stays stale until the next commit (`listener.go:46-68`, `events.go:173`). Never run by a test | `broadcast()` after `LISTEN` succeeded; reset `backoff` after a connection that lasted; heartbeat tick also reads after the cursor; test with `pg_terminate_backend` | S | low | P2 | **bug** |
| E2 | srv M7 | "Work in progress" reads the newest 200 sessions *by creation* and drops the cursor (`work.go:36`); an older session still `working` disappears ‡ | Query open states explicitly plus recent ended ones; page until the cursor is empty | S | low | P2 | **bug** |
| E3 | web B7 | The app is served with no cache headers; a missing hashed asset is `index.html` with 200, so a tab open across an upgrade gets HTML as JavaScript (`webapp.go:37-45`) | `/assets/*`: `immutable` and **404** when missing; `index.html` `no-cache`; ETag; tests in `webapp_internal_test.go` | S | low | P2 | **bug** |
| E4 | srv T3 | The visibility rule (a direct conversation is invisible to outsiders, ADR-0007) is asserted feature by feature | One spec-driven test: for every operation with a thread, message or conversation id, call it as Carol and as Carol's agent, require the same `not_found` as for a nonexistent id | M | low | P2 | test |
| E5 | srv M10, E3 | A loop-guard refusal runs a second `Execute` and discards the result (`loopguard.go:259`); mentions resolve outside the transaction; a failing reactor event blocks its reactor forever | Log the error; resolve through `tx`; dead-letter after N attempts before a second reactor exists | S | low | P3 | **bug** |

*Problem:* paths where the server or the page can be quietly wrong or stale. *Order:* E1 (with its test), E2, E3, then E4 (the broadest safety net), E5 when touching the area. All but E4 are bugs, all small, all independent of the other themes. *Issues:* **E1** "fix(events): the listener catches up after it reconnects"; **E2** "fix(work): list every open session, not the newest 200"; **E3** "fix(web): cache hashed assets, 404 a missing one"; **E4** "test: visibility of direct conversations for every operation"; **E5** "fix(messaging): log the swallowed notice error and resolve mentions in the transaction".

### F. Big functions and services

| id | sources | finding and evidence | fix | size | risk | prio | kind |
|---|---|---|---|---|---|---|---|
| F1 | srv M3 | `messaging/app/service.go`: 1,326 lines, 58 functions, `ReadThread` 67 cognitive, three post paths that repeat one shape, eight optional ports | Mechanical split by use case (`channels.go`, `reading.go`, `directs.go`, `views.go`); then `ReadThread` as visibility + one strategy per read mode; a shared `post(…)` helper | M | low | P2 | refactor |
| F2 | srv M4 | `asks/app` 3,449 lines; `Answer` (51) and `ExpireDue` (49) decide ask, handoff, scope and wake grant in one `decide`; the "read before the lock" rule is re-implemented four times | A `resolution` interface per approval kind (`Prepare`, `Decide`); `Answer` and `ExpireDue` iterate; decide on splitting the module afterwards | M | med (approvals) | P2 | refactor |
| F3 | srv W1 | `server.New` builds everything with `var sessions/inbox/asks` and five late-bound closures; nil-safety differs; adding a module touches four places | `wire_stores/services/http.go` with a `deps` struct, `slices.Concat` for projectors, a two-phase `Bind` that fails at start | M | med | P2 | refactor |
| F4 | cli C1 | `newReadCmd`: 91 cognitive, seven flag refusals and three commands in one closure; the command agents run most | `readFlags.validate` as a table, `readThread` and `readSpace` beside `readOverview`; unit-test the table | S–M | low | P2 | refactor |
| F5 | cli C2, C3, X1, U1; web L2 | `unreachable(` ×128, `problemError(` ×123, ten hand-rolled pagination loops, four reconnect loops, four problem→error copies, eight web pagination loops; 16 of 24 clone pairs | `s.call(…)` + `result[T]` + `listAll[T]` + `client.Backoff` + `client.ProblemOf` in `shared/client`; the task verbs as a table; command family by command family; delete the unused `Poller` | M–L | low | P2 | refactor |
| F6 | cli D1, D2, D4 | `Daemon` owns 15 maps and a 45-field `Config`; harness specifics in `sandbox.go`, `session.go`, `usage.go` against ADR-0029; `isolate` has nine hand-written cleanup exits | `Recipe.Isolation` and `Recipe.ReadResult`; extract `swarmKeys`, `worktrees`, `threadQueues`, `limitGates` by state ownership; `cleanups` type and `wrapper` interface. D2 (recipes) before a third harness | M–L | med (concurrency) | P2 | refactor |
| F7 | web L1 | Three commands take `open?` and a `navigate` closure each, bypassing the bus; the architecture test cannot see it | One mechanism (`thenOpen` on the command, run as a `NavigateCommand`); delete the three closures; lint rule: `router.navigate` only in the navigation handler | S | low | P2 | refactor |
| F8 | web L3 | `en.ts` (63 of 226 commits), `bootstrap.ts` (35), `store.ts` (26), `router.tsx` (20) are touched by almost every feature PR; parallel worktrees collide there | Per-feature i18n files merged into one typed bundle (first, the biggest); a `features` array that `bootstrap` and `store` iterate | M | low–med | P2 | refactor |
| F9 | web L4, L8; srv E4; cli D4 | `features/chat` is 18 % of the web (`useChat` 447 lines); 100 commands with a 1.85× test ratio; four projector `Project` functions with a 70-copy decode prologue | Later, when touched: cards as their own feature; a `defineReadCommand` factory (needs an ADR-0018 amendment); a typed `On[T]` registration for projectors | M–L | med | P3 | refactor |

*Problem:* the same few places absorb every slice, and each new case is another branch in a function nobody can review (40 over cognitive 30). All items are **behaviour-preserving refactors**, with the tests that exist (184 server integration tests, 105 daemon tests, 100 CLI tests, Vitest) as the net, which is why theme A and B come first. *Order:* F4 and F7 (small, no dependencies), F8 (i18n half first), F1 (mechanical split before the logic split), F3, F2, then F5 and F6 command family by command family and concern by concern; F9 only when the area is touched. *Issues:* **F1** "refactor(messaging): split service.go by use case"; **F2** "refactor(asks): one resolution per approval kind"; **F3** "refactor(server): split New into wiring files with a bound two-phase construction"; **F4** "refactor(cli): `hub read` validates flags from a table"; **F5** "refactor(cli): one call-and-render helper, one `listAll`, one `Backoff`" (one issue per command family); **F6** "refactor(daemon): harness specifics move into the recipe" and "refactor(daemon): extract swarm keys and worktrees"; **F7** "refactor(web): one way to run a command and then open"; **F8** "refactor(web): i18n per feature, features register themselves".

### G. Cleanup and docs (small, low-risk)

| id | sources | finding and evidence | fix | size | risk | prio | kind |
|---|---|---|---|---|---|---|---|
| G1 | web G1 | `apps/web/AGENTS.md` is 38.5 KB, 17 KB of it feature changelog, and has two stale sentences (`bin/hub`; the release dry run) | Move the feature descriptions to `docs/design/` or per-feature READMEs; keep Invariants, Pitfalls and the checklist; fix the two lines | S | none | P2 | docs |
| G2 | srv M5, M8, M9, W2, W5, D1 | Scope construction in inbox; `identity/httpapi` imports `store`; `taskIDOf` and eleven repeated helpers; six ticker loops; `HTTPS_PROXY` read in the notifier; `Claimable` and `push/domain.Apply` unused by production | One cleanup PR per bullet cluster: `auth.ActorScope`; app view types for identity; `Subject()` per event; `sweeper.Every`; config for the proxy and glossary lines; delete or drift-test the two functions | S each | low | P3 | refactor |
| G3 | cli C4, C5, C6, U2, S1, X2 | `envDuration` swallows a bad value (`HUB_DAEMON_LIMIT_WINDOW=5hours` becomes the default); exit code 2 decided by error text; `import-github` posts the message before the task (orphan threads on retry); English strings in `desktopnotify`; `transcript`, `skills`, `selfupdate` and one `kernel.ParseID` in the wrong place; 6 dead functions | Env helpers return errors (`ExitConfig`); typed usage errors; message key from the issue ref; formats from the TUI catalogue; move the three packages under `clients/`; delete the dead code | S each | low | P3 | bug (C4, C5, C6), refactor |
| G4 | web E3, L5, L6, L7 | `api-version.ts` is a hand copy (27 commits); 6 dead exports and ~100 surplus `export`s, knip not in `make lint-web`; the sidebar prefs hold the thread panel's folds; keybinding contexts assumed disjoint | `make gen` writes the version; delete the 6, add knip with a config; rename the store to `ui-prefs`; `excludes` between contexts with a test | S each | none–low | P3 | refactor, tooling |
| G5 | srv W3, W4, E5(rebuild) | Session-token rules in three places (maintenance only); SSE fan-out cost and rebuild under the append lock are **reasoned, not measured** | Watch list: benchmark 50 streams and events/s of `Rebuild` once; act only if the numbers say so | S (measure) | none | P3 | test |

*Problem:* small things that read as noise (dead exports, copies, stale sentences) and a few small bugs among them (G3). *Order:* G1 first (it is P2, and it conflicts with every web PR), the rest as touched. G3's `envDuration`, usage-error and orphan-thread items are bugs and may go with theme C. *Issues:* one per cluster as written; none is urgent.

## 5. What I would not do

- **Delete the 12 events whose only reader is their projector**: an event log is immutable; each feeds a read model that an API operation serves.
- **Replace the flat `switch e.Type` in the projectors.** The score of 45 to 81 is the shape; F9's typed registration removes the ceremony, not the switch.
- **Drop `-race` in CI.** It costs about 4×, and A2/A3 pay that back.
- **Split the web's `chat` feature or amend ADR-0018's "every command has a test" now** (F9): not before the next big chat change.
- **Generate event contracts for the TUI, the CLI or the daemon.** A two-field contract test is enough (D2).

## 6. Questions for the owner

One per theme, answerable from a phone. Options: **approve all** (every row of the theme), **P1 and P2 only** (rows marked P1 or P2; P3 stays on the list), **later** (file nothing now), **drop**. My recommendation is first.

1. **A. Test speed and reliability** (6 rows: A1 to A6). Recommend: **approve all P1 and P2**, so A1 to A5; A6 waits for F4. Why: it takes `make check` from about 3 minutes towards one, and every other theme runs through it.
2. **B. One definition of green** (6 rows: B1 to B6). Recommend: **approve P1 and P2 only** (B1 to B5); B6 as time allows. Why: cheap, and it makes every refactor checkable.
3. **C. Runner: data loss and stale state** (6 rows: C1 to C6). Recommend: **approve all**, and put C1 first. Why: six bugs, one of which can delete unpushed commits; C5 and C6 are an hour each.
4. **D. One event contract** (4 rows: D1 to D4). Recommend: **approve P1 and P2 only** (D1 to D3). Why: D2 is the biggest item and the one that stops silent breakage; it needs an API version bump, so please confirm that is fine.
5. **E. Live updates and read models** (5 rows: E1 to E5). Recommend: **approve P1 and P2 only** (E1 to E4). Why: four small bugs and one broad safety net; E5 when touching the area.
6. **F. Big functions and services** (9 rows: F1 to F9). Recommend: **approve P1 and P2 only** (F1 to F8), after A and B have landed, one issue at a time; F9 **later**. Why: this is where the complexity hot spots are, but it is the part that needs the safety nets of A and B first. Note F2 touches approvals and F6 concurrency (medium risk).
7. **G. Cleanup and docs** (5 rows: G1 to G5). Recommend: **approve G1 only** now; **later** for the rest, filed as "good first issue" style cleanups. Why: G1 conflicts with every web PR; the rest has no urgency.
