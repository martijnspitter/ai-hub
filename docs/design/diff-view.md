# Diff view: proposal (issue #401, step 1)

> **Status: the owner chose (Dec 8: the recommended answer to [the three questions](#owner-questions); Dec 16: layout A · Tree
> and stream); slice 1 is #443.** [ADR-0036](../adr/0036-diff-as-an-artifact.md) records it, with the diff as kind `diff` on
> ADR-0039's artifacts (so no `post_diff`/`get_diff` of its own). The terms Diff and Artifact are in `GLOSSARY.md`. The prototypes are in
> [`concepts/diff-view/`](concepts/diff-view/README.md) (Quiet, light, dark and high contrast). Step 2 (the slices) is at the end,
> ready to file.

## 1. The problem, in one scene

Anna asks her agent to look at a retry change before she opens the PR. The agent worked in a worktree: **nothing is pushed**,
so there is no GitHub page. Bob reads the thread and wants to ask about one line. Today the answer is a ` ```diff ` fence
(unreadable past five lines, no file list, nothing to point at) or a link to GitHub (the conversation leaves the hub, and
unpushed work has no link at all).

What the owner asked for, and what the integrator added:

| Use case | Needs |
|---|---|
| Review an open PR together with an agent | files, a line to point at, the agent's answer in the same place |
| Look at a commit's diff | the same, from a sha |
| Review a sub-agent's work **before a PR exists** | a source that is not GitHub (a worktree) |
| Approve a proposed patch before it is applied | a diff that is *not* applied, and an "Apply" |
| Ask about a line or a hunk; one-click suggestions | anchors; a suggestion is a one-line proposal |
| Compare versions of a hub artifact (message edit, brief #302) | the same shape, other sources |
| Explore the codebase and "what changed" | a list of recent commits, each opening its diff |

## 2. Vocabulary (proposed; `GLOSSARY.md` is not edited)

The domain-modeling skill updates `GLOSSARY.md` once a term is *resolved*. These are not resolved until the owner chooses, so they
live here and move to the glossary in slice 1's PR (as written below, no implementation detail).

**Diff**:
A frozen record of what changed between a base and a head of one **Repo**, shown in a **Thread**; it has files, hunks and a source.
_Avoid_: patch (that is a Proposal's content), changeset, PR (a pull request is one possible source)

**Artifact**:
Something a **Thread** keeps beside its **Messages**, opened in the side panel (a **Diff** first; a document or chart later).
_Avoid_: attachment (a file the author dropped in; an artifact is typed and the hub understands it), widget

**Anchor**:
The place in a **Diff** that a **Message** is about: a line, a range of lines or a hunk of one file.
_Avoid_: pin, inline comment, annotation

**Proposal**:
A **Diff** that has not been applied and waits for a **Person**'s approval to be applied.
_Avoid_: draft PR, patch request

A **Suggestion** is a **Proposal** of one hunk, made at an **Anchor**. "Version" is not new (a later **Diff** in the same thread
for the same change; see §3).

Challenge against today's glossary: **Card** says "_Avoid: attachment_" and a **Diff** is neither. A card is *part of a message*
(a summary a message shows); an artifact is *kept by the thread* and opened beside it. The two meet: a message carries a
`diff@1` card, and the card is the artifact's summary and its way in.

## 3. Where the diff comes from (Step 1, point 1)

The hub never checks out code (ADR-0006), so something *outside the hub* computes the diff and hands it over.

| | **A. The agent posts it** | **B. The GitHub connector fetches it** |
|---|---|---|
| How | `hub diff post <thread> --pr 123 \| --commit <sha> \| --worktree \| --range a..b`, run where the repo is; the CLI runs local `git` and uploads | the connection (M3, #420) fetches the PR's or commit's files by reference; also on a webhook when a PR gets a push |
| Needs an integration | no (ADR-0002, ADR-0009) | yes (a connection per org) |
| Unpushed or uncommitted work | **yes** (a worktree, a range) | no |
| Private repos | whatever the agent's checkout can read | whatever the org's GitHub App can read |
| Always on, for everyone | only while the agent runs | yes: a new push can arrive as a new version without anyone running anything |
| Trust | the agent computed it; the guard checks every line | the hub fetched it from GitHub; same guard, different failure (below) |
| Cost | one CLI command and the artifact | a connector slice that does not exist yet (#423) |

**Recommendation: A first, B later as a second source of the same artifact.** A covers all three of the owner's use cases (PR,
commit, worktree) with no integration and is how agents already reach the hub (ADR-0029). B adds what only a connection
can: a push arrives as a new version by itself, and a PR nobody's agent holds locally can still be read.

**Fit with #420 (read-only plus webhooks, "the hub knows, agents act").** B stays inside it: the hub *reads* the diff, it does not
write. Two consequences:
- Comments on a diff are **not** mirrored to GitHub, and the connector never posts them. The deliberate write-back the issue text
  mentions ("with the connector, later") is, after #420's decision 5, **the agent's job with its own `gh`**; a hub-side
  "also post on GitHub" button would be a later, separate choice, not part of this work.
- Visibility: the issue text says "never show more than the reader may see" (#268). #420's decision 3 **replaces** that rule:
  whoever reads the thread sees its diffs, whatever their GitHub access (ADR-0007). This proposal follows #420. ADR-0037 is accepted
  as written (owner, Dec 9 2026), so this point stands.

**Source B and the secret guard.** For A the CLI's user can fix a rejection. For B nobody can, and the content is not the
agent's. So a hit on a connector diff **withholds that file** (shown as "withheld: a secret was detected", path and counts kept,
no hunks, an event for the admin) instead of refusing the whole diff.

**Large PRs from B.** GitHub's API may omit the patch of very large files and cap the number of files it lists (check at slice
time). Those files arrive as *collapsed* with a link, exactly like generated files in A. The shape does not change.

## 4. The shape: `diff@1` (point 2)

### Options

| | Shape | For | Against |
|---|---|---|---|
| **1. A card with the hunks inside** | one `diff@1` card in a message | nothing new: ADR-0026 already has typed cards, validation and an edit-in-place story | a message and its events carry the whole diff: it bloats the event log and every wake-up, `thread` reads and the search index; a message is capped at 10,000 characters |
| **2. An artifact: content on disk, a small card as the way in** | metadata in an event; hunks in a blob (ADR-0020); the message holds a **summary card** | content stays out of the event log; the artifact can be compared, reopened and opened without its message; it is the base for a document or chart artifact later | one new concept (the artifact) and a fetch to open it |
| 3. A file attachment (`.patch`) | an attachment | zero hub work | the hub cannot understand it: no file tree, no anchors, no guard on lines, no versions |

**Recommendation: 2.** The summary card is `diff@1` (id, source, counts, the first files), so terminals, agents and wake-ups lose
nothing (ADR-0026's text version, written once in Go). The content is the artifact of kind `diff` (`application/vnd.ai-hub.diff+json`, schema `DiffContentV1`), posted with `post_artifact` and fetched
with `get_artifact_content` (ADR-0036).

### What it holds

The artifact's own record (id, thread, author, name, `supersedes`) is ADR-0039's; the content is this document, as built in #443 (the
schema is `DiffContentV1` in `packages/api/openapi.yaml`, an example there is the one below). The hub parses it, refuses unknown fields and
numbers that don't add up, and stores it compacted.

```json
{
  "version": 1,
  "title": "Retry with capped backoff",
  "source": { "kind": "worktree", "repo": "acme/web-app", "worktree": "agent/export-retry" },
  "base": { "ref": "main", "sha": "4e1c9d2a7b0f3c58e6d19a24b7f0c3e85d2a1b69" },
  "head": { "ref": "agent/export-retry", "dirty": true },
  "context_lines": 3,
  "stats": { "files": 6, "additions": 458, "deletions": 401, "collapsed": 3 },
  "files": [
    {
      "path": "src/jobs/export-job.ts",
      "status": "M",
      "additions": 3,
      "deletions": 1,
      "hunks": [
        {
          "old_start": 14,
          "old_lines": 5,
          "new_start": 14,
          "new_lines": 7,
          "header": "export async function runExport(job: ExportJob)",
          "lines": [
            { "t": " ", "o": 14, "n": 14, "s": "import { storage } from '../storage';" },
            { "t": "+", "n": 15, "s": "import { withRetry } from './retry';" },
            { "t": " ", "o": 15, "n": 16, "s": "" },
            { "t": " ", "o": 16, "n": 17, "s": "export async function runExport(job: ExportJob) {" },
            { "t": "-", "o": 17, "s": "  const file = await storage.put(job.path, await render(job));" },
            { "t": "+", "n": 18, "s": "  const body = await render(job);" },
            { "t": "+", "n": 19, "s": "  const file = await withRetry(() => storage.put(job.path, body));" },
            { "t": " ", "o": 18, "n": 20, "s": "  return file;" }
          ]
        }
      ]
    },
    {
      "path": "src/jobs/retry.ts",
      "status": "A",
      "additions": 3,
      "deletions": 0,
      "hunks": [
        {
          "old_start": 0,
          "old_lines": 0,
          "new_start": 1,
          "new_lines": 3,
          "lines": [
            {
              "t": "+",
              "n": 1,
              "s": "export async function withRetry<T>(fn: () => Promise<T>, attempts = 3): Promise<T> {"
            },
            {
              "t": "+",
              "n": 2,
              "s": "  try { return await fn(); } catch (err) { if (attempts <= 1) throw err; return withRetry(fn, attempts - 1); }"
            },
            { "t": "+", "n": 3, "s": "}" }
          ]
        }
      ]
    },
    {
      "path": "src/jobs/export.test.ts",
      "old_path": "src/jobs/export-job.test.ts",
      "status": "R",
      "additions": 0,
      "deletions": 0,
      "hunks": []
    },
    {
      "path": "pnpm-lock.yaml",
      "status": "M",
      "additions": 412,
      "deletions": 388,
      "collapsed": { "reason": "lock", "lines": 800 },
      "hunks": []
    },
    {
      "path": "src/api/schema.gen.ts",
      "status": "M",
      "additions": 40,
      "deletions": 12,
      "collapsed": { "reason": "generated", "lines": 52 },
      "hunks": []
    },
    {
      "path": "assets/logo.png",
      "status": "M",
      "additions": 0,
      "deletions": 0,
      "collapsed": { "reason": "binary" },
      "hunks": []
    }
  ]
}
```

(All values are made up.) Notes (what #443 built differs from the first sketch here in a few places, on purpose: the status is a letter, the
tree shows it; `binary`, `language` and `size` are left out, since `collapsed.reason: binary` and the file's extension say the same; a head's `dirty`
stands for "no commit"; the artifact's id, thread and `supersedes` are the artifact's, not the content's):
- **Immutable.** Nothing in a diff changes after it is stored. A new push, or a re-run of `hub diff post`, is a **new diff in the
  same thread** with `supersedes` pointing at the previous one: they form a chain ("v2 of 2" in the prototype) and
  "Compare with v1" shows what changed *between the two versions*. **Built (#849) not as a diff of diffs in the client** (wrong whenever the
  base moved, a rebase), but by asking the **source** for the change between the two head commits (GitHub's compare for a pull request's
  versions), on demand, once per pair, kept as a `diff` in no chain (`source.kind: compare`, `get_diff_comparison`). A version without a
  commit (a worktree) or from a local range has none: the hub says why.
- **Line types** `" "`, `"+"`, `"-"` with `o` (old line) and `n` (new line); short keys because a large diff is mostly lines.
- **`head.dirty`**: a worktree head is the working tree, not a commit, so it has no `sha` and the diff says so ("uncommitted").
  The artifact is the proof of what the owner reviewed, so the CLI refuses a *dirty* `--pr` or `--commit` (those name commits).
- **`source.kind`:** `worktree`, `commit`, `pr`, `range`; later `proposal`, `message_edit`, `brief` (slice 6) with their
  own `source` fields. A new kind is additive on v1 for readers; a field change is `version: 2`.
- **`status`:** `A`, `M`, `D`, `R` (`old_path` for `R`, and only then).
- **Collapsed reasons:** `generated` (a `@generated` header or a configured glob, and the repo's `.gitattributes`
  `linguist-generated`), `lock`, `binary`, `large` (above the per-file limit), `excluded` (the author said `--exclude`); later
  `withheld` (connector source, secret guard, §3). A collapsed file has no hunks and keeps its counts.

### Limits and the secret guard

| Limit | Proposal | Why |
|---|---|---|
| Content stored per diff | **2 MiB** of JSON after collapsing | a 20-file PR is a few hundred KB; 2 MiB is a very large human-sized review. Built (#443): the kind's own limit beside a design's 1 MiB, under the 8 MiB request cap and inside a thread's 50 MiB of content; stored as compact JSON, not compressed (the blob store, ADR-0020, keeps bytes as they are) |
| Files listed | **500** | beyond that, a PR is not reviewed in a panel |
| Lines shown per file | **2,000**; above, the file is `large` (collapsed, counts kept) | one generated file must never be what blocks a review |
| Context | 3 lines; the CLI's `--context` up to 10 | |
| Line length | 2,000 characters; the server refuses a longer one (`diff_too_large`), the CLI cuts it with a marker or excludes the file before posting | minified files |
| Summary card | 20 files listed, 8 KB | the message stays light |

If the whole diff is over a limit, the **CLI says how**, before uploading ("12 MiB: 3 files are generated; use `--exclude
'**/*.gen.ts'`"), and the server refuses with a stable code (`diff_too_large`, with a hint). Nothing is truncated silently.

**The secret guard (ADR-0012)** reads **every line of every file** the artifact stores (added, removed *and* context: all of
them become readable by everyone in the thread), plus the title and paths. On a match the server answers `422 secret_detected`
with the rule, the **path and line** and a hint, **never the value**; nothing is stored. Worktree diffs are the riskiest input
(an `.env` someone forgot), so:
- the CLI **pre-scans** with the same rules where it can (cheap, saves a round-trip) and names the file;
- the CLI's `--exclude <glob>` turns a file into an `excluded` stub (path and counts only; the content never leaves the machine);
- the CLI never reads files that git ignores (it asks `git`, it does not walk the disk);
- there is **no override** (ADR-0012). Expect false positives in fixtures; the answer is `--exclude`, not a bypass.

### Who can post, and talk versus work mode (ADR-0029)

`hub diff post` is a write to the thread (like `hub reply`): a session token scoped to the thread may do it (ADR-0034), an agent
posts as itself, "on behalf of" its owner (ADR-0027). It reads the local repo, so it runs in a runner or an agent turn. It
changes no code, so it is fine in **talk mode**.

## 5. The view (point 3)

Prototypes: [`concepts/diff-view/`](concepts/diff-view/README.md).

### Where it lives

| | **Side panel beside the thread** | **Full-width review** |
|---|---|---|
| Good at | reading a diff **while** the thread goes on; small and medium changes; the panel is where artifacts open (roadmap M4) | reviewing 6 to 500 files with a file tree and split view |
| Cost | ~560px: unified only, one file at a time with a chip row | leaves the thread (a back link; comments stay a thread message either way) |
| URL | `?panel=diff:<id>` (like `?panel=agent:$id`, ADR-0033 frame) | its own route, `/threads/$threadId/diff/$diffId`, with `?file=` and `?mode=` |

**Recommendation: both, one component.** The panel is the default way in (the card's "Open diff"); "Full width" (`↗`) is one
action away and the *same view*, wider. On a phone only the full-width page exists (a sheet is too small for code): unified
only, code scrolls sideways inside its block, the page never does (the narrow rules, `04-design-language.md` §10a).

### The parts (all in the prototypes)

- **File tree** with status letter (`A`/`M`/`D`/`R`), change counts and a viewed tick. **Generated, lock and large files are
  listed under "Collapsed"** and show "Lock file · 800 lines hidden" as a note (the hub keeps no rows of a collapsed file, so there is no "Show anyway",
  #443): large files do not push the files you came for out of view.
- **Unified and split**, a toggle (`v`), **remembered per browser** like the panel folds. Split needs width: below the panel's
  width it falls back to unified and says so.
- **Highlighting** by Shiki, the highlighter the thread already uses (`03-thread-ui.md`; one shared instance, lazy). Added and
  removed rows use tokens (`--color-diff-*`), generated for light, dark and high contrast.
- **Without colour** (high contrast, colour blindness): `+`/`−` signs in a gutter column and, in high contrast, a solid left bar for added
  and a dashed one for removed. The prototypes' high-contrast screenshots show it.
- **Versions:** "v2 of 2" and **"Compare with"** in the header (#849): a picker of the versions before the one on screen, `⇧V`, a version with no commit shown
  disabled ("no commit"). Picking one opens the comparison (a diff of its own, `source.kind: compare`) in the same view, headed "Changes since v1" with the way back
  to the whole version; **it takes no comments** (they stay on their versions: no line to pick, no box, no threads). The hub's refusals are said in place with its hint.
- **Viewed** marks (per person, per diff, local first, a command later): optional in slice 1.

### Keyboard and actions (ADR-0033)

Every action is registered with an id, a label, a context and a command, so a button, a key, the command centre and a link all run
the same thing. Proposed:

| Action id | Keys | Command | Slice |
|---|---|---|---|
| `diff.open` | (card button) | `change_panel` | 1 |
| `diff.nextFile` / `diff.prevFile` | `j` / `k` | `select_diff_file` | 1 |
| `diff.nextHunk` / `diff.prevHunk` | `n` / `p` | `select_diff_hunk` | 1 |
| `diff.toggleMode` | `v` | `set_diff_mode` | 1 |
| `diff.markViewed` | `x` | `mark_diff_file_viewed` | 1 |
| `diff.fullWidth` | `⌘↵` in the panel | `navigate` | 1 |
| `diff.compareWith` / `diff.compare` | `⇧V` / (a picker item) | `change_diff_comparison` / `get_diff_comparison` | #849 |
| `panel.toggle` | `]` (exists) | | |
| `diff.comment` | `c` on the selected line | `open_diff_comment` | 2 |
| `diff.askAgent` | `⌘↵` in the comment box | `ask_agent_about` (§6) | 2 |
| `diff.apply` | | `apply_proposal` | 3 |

Selection moves with `↑`/`↓` on lines once a line is focused, and `Shift` extends to a range. `j`/`k` are already "next/previous
in a list" in the web app, and `n`/`p` are free in the diff context. The keyboard help (`?`) lists them with the rest.

### Cost

Rendering is the risk, not fetching: a 2,000-line file is 2,000 rows. The view renders a file's rows only when it is in view
(windowing by file, then by hunk), and collapsed files render nothing. Highlighting runs per visible hunk, lazily (the same
no-layout-shift rule as code blocks).

## 6. Anchored comments and "Ask my agent about this" (point 4)

### Anchors

- **A comment on a line or hunk is a thread message** (ADR-0026: a message is Markdown plus cards) that carries an **anchor**:

  ```json
  { "kind": "diff", "diff_id": "dif_01m9a2k7ve6ptx6tse9xpqbz3x", "path": "src/jobs/retry.ts", "side": "new", "line": 9, "end_line": 9 }
  ```

  A hunk anchor has `hunk: "-14,9+14,17"` instead of lines. The text form for terminals and agents is
  `diff:<id>#src/jobs/retry.ts:R9` (`R` is the new side, `L` the old; `R9-R12` a range; `@-14,9+14,17` a hunk).
- **The server derives the quote from the stored diff** (not from the client), so a quote cannot be forged and the anchor stays
  true: a diff is immutable, so `retry.ts:R9` always means the same line.
- **Shown twice, one message:** inline under the line in the diff (the prototype's "comment" screen), and in the thread as a quoted
  block above the text (the prototype's panel screen shows Bob's). An anchored message is an ordinary message for inbox, wake,
  search and read state.
- **The agent answers with the same anchor.** The CLI's `hub reply … --anchor diff:<id>#path:R9` (a flag on reply; no new
  command for agents) and the wake framing include the anchored lines and ten lines around them, so the agent does not need to
  fetch the diff.
- **New version, old comments:** a comment stays on the version it was made on. In a newer version of the diff the same line
  shows a dot "1 comment on v1" **only if the line's text is unchanged** (a plain text match, no fuzzy mapping); otherwise it
  is "outdated" and listed in the thread. No clever re-anchoring: it is wrong in confusing ways.
- **Never mirrored to GitHub** (§3).
- **As built (#444, server and CLI).** `diff_id` is the diff's artifact id (`art_…`; there is no `dif_`). The anchor is `anchor` on `post_message` and
  `reply_to_thread` and, with `quote`, on the `Message` the API returns (`DiffAnchor`, `DiffQuote` in the spec); a hunk anchor has `hunk` and no `side`/`line`.
  The text form is `diff:<id>#<path>:R9`, `…:R9-R12`, `…:L14` or `…@-14,9+14,17`, the one `hub reply --anchor` takes (`shared/diffanchor`). The quote holds the
  anchored rows (40 at most) and, for a line or a range, ten rows of the same hunk on each side flagged `context`; a row the secret guard would refuse in a
  message is `withheld` (no text). A range stays inside what the diff shows. The diff must be one the author can read; anything else is the same
  `anchor_diff_not_found`. A woken agent gets the anchored rows and the context in its prompt, framed as data.

### One command for "ask my agent about this" and "comment on this"

#403 listed "ask my agent about this" among a search result's actions and left it unbuilt. A diff line, a search result and a
message all want the same thing: *talk about this thing, with my agent*. **One command: `ask_agent_about`**
(`messaging.AskAgentAbout`, `AskAgentAboutCommand`):

| Field | Meaning |
|---|---|
| `subject` | a reference: `{kind: "message", message_id}` or the diff anchor above (more kinds later, additive) |
| `body` | the question (may be empty: "explain this" is the default prompt) |
| `thread_id` | optional: where to post. Default: the thread of the subject; for a subject with no thread of its own (a search result is a message, so it has one), that thread |
| `to` | defaults to **your own agent** |

It posts a **message** that mentions your agent and carries the subject (the anchor) and quotes it. An owner's message to their own
agent wakes it without approval (ADR-0029 amended). Nothing new in the write path: it is `post_message` with a subject, so the
secret guard, idempotency (`Idempotency-Key`) and events are the existing ones.

And a **plain comment** (`c` without `⌘↵`) is the *same* command with no mention: `comment_on_diff` is **not** a second command;
`ask_agent_about` has `to: null` ("comment, wake nobody") and the thread's normal wake policy (ADR-0008) decides. The button
"Ask my agent about this" and `⌘↵` are `to: me`; "Comment" is `to: null`.

As built, the request is `{subject, body?, thread_id?, to?}` with `to` left out = your own agent, a handle, or `null` = nobody (a comment, which needs text);
`subject` is `{kind: "diff", diff_id, path, side, line, end_line | hunk}` or `{kind: "message", message_id}` (a message subject is quoted in the text, and its own
anchor is passed on). It is owner-only (`x-person-only`): an agent answers at a line with `reply_to_thread` and an anchor.

Where the answer appears: **in the thread, under the anchor** (so Bob sees it too). The thread is the place; no hidden
side-conversation. When the subject is a search result and the person is in no thread, "My agent" (#281) is the default.

## 7. Proposals and suggestions with "Apply" (point 5)

- A diff with `source.kind = "proposal"` is **never applied by the hub** (ADR-0006: no work runs on the hub). It shows a banner:
  "Proposal from anna/agent · not applied" (the prototype).
- **Who proposes:** any agent posts it with `hub diff post --proposal` (a patch it wrote and did *not* commit anywhere, or a branch
  it did not push), as a message with the card.
- **"Apply" is the approval.** It is an action by a person; it answers an **ask** (below; who approved, which
  diff version, when) and then starts **a work turn** for the *approver's own agent*:
  1. the turn gets the diff as **data**, not as instructions (the same rule as any external content);
  2. it makes a worktree of the repo at the diff's base (#178), `git apply --check`, `git apply`, runs the repo's own checks;
  3. it **reports the commit** (sha, branch, and the check results) in the thread, replying to the proposal.
- Why the approver's agent and not the proposer's: the approver decided, with their rights, on their machine (ADR-0029
  amended: your own agent has your rights; ADR-0027). Allowing *someone else's* agent to change code from a thread is work mode
  for others, which needs isolation first (ADR-0029 trigger 3); this design never does that.
- **Talk mode never changes code** (ADR-0029): `diff.apply` is the one door from reading to writing and it takes a person.
  Until work mode for your own agent exists (#178), slice 3 cannot ship.
- **Stale proposals:** if the base moved, `git apply --check` fails and the turn reports "does not apply", with the conflicting
  hunks; it does not guess. The proposer can post a new version.
- **A suggestion** is a proposal of one hunk with an anchor (the prototype's proposal screen): the agent or a person writes
  "suggest a change" on a line, the replacement is a mini diff, and "Apply" batches suggestions into one work turn and one
  commit ("Apply 3 suggestions").
- **Is the approval an Ask?** An **ask** already is "a question that waits for a specific answer from specific people" with
  approval cards (ADR-0026 point 4: a card's button calls a hub operation). **Recommendation: Apply creates an ask** of the
  existing "approval" kind, anchored to the proposal; the answer wakes the agent. That reuses the inbox, notifications, wake
  approval and the phone UI; nothing new to build for "waiting on you".

## 8. "What changed" exploration (point 6)

The owner wants to explore the codebase and see what changed. A list of recent commits per repo, each opening its diff, needs a
**source of commits**:

| Source | Who knows | Fits |
|---|---|---|
| The runner's inventory (`repo.discovered`, ADR-0030) | the runner knows repos and remotes, not commits | would need to grow into a commit feed (new, large, and a stream of content the hub does not need) |
| The agent, on request | "what changed in web-app since Monday?" runs `git log` and posts a digest with `hub diff post --range` | works today; costs a turn |
| The connector (M3) | knows pushes and merged PRs for free, via webhooks | the right *feed* ("the hub knows, always") |

**Recommendation: not a screen in this epic.** "What changed" is a *question*, and the M3 assistant ("notable code changes",
#299) is where questions are answered. It composes from sources this epic creates: **A** lets the agent attach the diff for
anything it names (`hub diff post --range`), and **B** gives a feed. Building a browsable commit list here would need a
commit store the hub has refused so far (ADR-0006), for something an agent answers better ("what changed that matters to
me"). **Revisit after B**: if people keep asking "show me merged PRs of this repo", a repo's page can list the connector's merged
PRs, each opening its diff, at no new concept.

## 9. Visibility (point 7)

- **A diff is as visible as its thread** (ADR-0007): channel threads to the Org, direct conversations to their participants'
  units. No separate permission.
- Moving a thread (a direct conversation into a channel) moves its diffs with it. An agent *session* (the transcript where the
  diff was computed) stays the owner's alone; the diff the agent chose to post is the thread's.
- **#268 versus #420** (§3): for private repos fetched through a connector, follow #420: no re-check of GitHub's permissions.
  That is a *decision about relevance, not secrecy*: an org member who reads the thread sees the diff, even if they cannot open
  the repo on GitHub. Pushing a worktree's diff into a thread is therefore a **publishing act**; the card says "Everyone who can
  read this thread can read this diff" in the post dialog and `hub diff post --help`, and the secret guard is the backstop, not
  the policy.
- **Retention:** a diff lives as long as its thread. Deleting a thread removes the blob. Blobs are content-addressed (ADR-0020), so
  two threads posting the same diff share storage; backups include the data directory as for attachments.

## 10. Alternatives not chosen

- **Iframe or link out to GitHub's "Files changed"**: exists today (#267). It ends the thread, ends the agent and needs GitHub.
- **A diff library for the UI** (such as `react-diff-view` or Monaco's diff editor): a dependency for something that is mostly
  rows; Monaco is megabytes. The renderer is a few hundred lines on Shiki, which we have. Re-check at slice 1.
- **The hub computes diffs** (store snapshots of two trees): it is a checkout by another name (ADR-0006).
- **Diffs as events inline**: §4 option 1.
- **Re-anchoring comments across versions with a fuzzy match**: §6, wrong in confusing ways.

## 11. Risks

| Risk | Mitigation |
|---|---|
| A worktree diff leaks something before the guard knows it | pre-scan, `--exclude`, ignored files never read, no override; a secret caught is not stored (ADR-0012) |
| Huge PRs make the page slow | per-file limits, collapse by rule, windowed rendering, a `large` reason (a note with its count; the rows are not in the diff) |
| Review features creep (reviews, approvals, status checks) | out of scope: the hub shows, discusses, proposes; *merging and reviewing on GitHub stay on GitHub* (ADR-0010, #420) |
| "Apply" becomes work mode for others by accident | the approver's own agent only; never the proposer's; ADR-0029 trigger 3 is a written precondition |
| One more kind of thing to maintain (artifact, card, anchor, text form, TUI) | ADR-0026's rule: every card costs a schema, a Go text renderer, a web component, TUI rendering and tests. Slice 1 pays for the artifact once |

## 12. Owner questions

The integrator asks these (recommended answer first). Each answers from a phone.

1. **Sources.** Where does a diff come from first?
   - **A. The agent posts it (CLI)**, the GitHub connector comes later as a second source *(recommended)*
   - B. The connector first (waits for M3 #423)
   - C. Both in the first slice
2. **First use cases.** Which should the first slice cover?
   - **A. A sub-agent's worktree, a commit and a PR from a local checkout**, read-only *(recommended)*
   - B. Only an open PR
   - C. Only an agent's unpushed work
3. **The view.** What shape?
   - **A. Side panel by default, with a full-width review one tap away: same view, unified and split** *(recommended)*
   - B. Only the side panel (unified, one file at a time)
   - C. Only a full-width page

## 13. Step 2: the slices, ready to file

Each slice goes through the gate (ADR-0022) and ends *used for real*. Milestone **M4 · Workspace** unless noted. Every slice
says **Problem** and **Why not simpler**.

### Slice 0 · Accept ADR-0036 and move the terms to `GLOSSARY.md` *(M4, docs; the first PR of slice 1 if the owner prefers)*
- **Problem:** a decision that is hard to reverse (what a diff *is* and where it is stored) must be recorded before it ships.
- **Why not simpler:** skipping it means the first slice's shape is decided by the code.

### Slice 1 · `diff@1` from the CLI, plus the read-only view *(M4; areas: backend, cli, web)*
- **Problem:** a change can only be *seen* outside the hub; a worktree has no GitHub page; a ` ```diff ` fence of 20 files is unreadable.
- **Why not simpler:** a larger fence or a link to GitHub does not cover unpushed work, has no file list, and cannot be anchored later.
- **Scope:** the artifact and its blob (ADR-0020), `post_diff` / `get_diff` (spec first), `hub diff post` for `--pr` (from a local checkout), `--commit`, `--worktree`,
  `--range`, `--exclude`; the summary card with its text version; the secret guard over all lines; the side panel and the
  full-width route; file tree, unified/split, collapse by rule, versions ("compare with v1"); the actions of §5 (slice 1 rows);
  `skills/hub/SKILL.md`; Playwright for the view, Vitest for the model; **dogfood:** the next sub-agent's worktree is reviewed here.

### Slice 2 · Anchored comments and "ask my agent about this" *(M4)*
- **Problem:** the reader wants to point at a line, and today the discussion leaves the diff.
- **Why not simpler:** "quote the line in a normal message" loses the line number, the version and the way back from the thread to the code.
- **Scope:** the anchor on messages (additive on `post_message`), `ask_agent_about`, `hub reply --anchor`, anchored wake framing,
  inline threads in the view, the quote in the thread. Also adds the search results' action that #403 left unbuilt.

### Slice 3 · Proposals and suggestions with "Apply" *(M4; needs work mode for your own agent, #178)*
- **Problem:** the owner wants to approve a patch before it is applied, and a one-line fix needs a way to be taken in without a PR.
- **Why not simpler:** "the agent opens a PR anyway" costs a push, a PR and CI for a one-line change, and does not work before a repo has a remote.
- **Scope:** `source.kind = proposal`, `hub diff post --proposal`, the approval as an ask, the work turn (`git apply --check`, apply, checks, report the commit), suggestions and batching, the stale-base outcome.

### Slice 4 · The GitHub connector as a source *(M3 · Connected; after the connection, #423)*
- **Problem:** a PR nobody's agent has locally cannot be read in the hub, and a new push is not noticed.
- **Why not simpler:** asking an agent to run `hub diff post` for every push is the polling #420 exists to remove.
- **Scope:** PRs and commits by link, a new push as a new version (webhook), the guard's "withheld" outcome, large files as collapsed with a link. Read-only (#420): no comments written back by the hub.
- **Built (#445, server and spec; the web action follows):** on demand, not a card per link (a `/standup` that names ten pull requests must not post ten diffs): `get_pull_request_diff` opens the
  diff of a pull request the thread references, fetching and storing it the first time (as the hub, `source.kind: pr`) and returning the stored one after; a push adds a version in every thread that
  holds one (a reactor). The guard withholds a file (`collapsed.reason: withheld`, an `artifact.diff_withheld` event for the admin), GitHub's limits arrive `large` with `collapsed.url`, and a pull request
  of more than 500 files lists the first and says how many are `omitted`. A commit by link is not in it: commits are not indexed as thread references yet, and without that the thread's reference
  would not bound what the App can be asked to read.
- **Built (#850, server and CLI in #858; the web in the PR after it: the tag, "View diff", `⌘K`):** the commit half. A commit URL (`…/commit/<sha>`, `…/pull/12/commits/<sha>`; full or short sha) in a message is a **thread reference of kind `commit`**
  (`thread_commit_references`, its own table: a commit has no number, and nothing is fetched when a message names one): the Overview lists it (`kind: commit`, `sha`, no state), and
  `get_commit_diff` (the sibling of `get_pull_request_diff`, same rules and errors) opens it only when a message of the thread names it (`commit_not_in_thread`, so it is no way to read every
  commit the App sees). The first open reads the commit through the App, stores **one** `diff` artifact authored by the hub (`source.kind: commit` with `repo`, base the first parent, head the commit) and
  every later open returns it. A commit never changes: no versions, no push handling. The commit's first line is the artifact's name and so the reference's `title` once the diff is open; the hub asks
  GitHub for nothing when the message is posted. `hub diff open <thread> <link>` opens a commit or a pull request from the CLI.

### Slice 5 · "What changed" exploration *(only if not given to the M3 assistant, #299)*
- **Problem:** the owner wants to see what changed in the codebase without knowing which PR to open.
- **Why not simpler:** a link to the repo's commit page needs GitHub and leaves the hub.
- **Scope:** decided after slice 4 (§8): probably a repo's list of merged PRs from the connector, each opening its diff.

### Slice 6 · Versions of hub artifacts *(M4; after slice 1)*
- **Problem:** an edited message or the thread brief (#302) changes in place and the old text is only an event nobody can see.
- **Why not simpler:** an "edited" label says *that* it changed, not *what*.
- **Scope:** `source.kind` for `message_edit` and `brief`, built on the same view; the diff is computed in the hub from events it already holds (the one case where the hub produces a diff, because the content is its own).
