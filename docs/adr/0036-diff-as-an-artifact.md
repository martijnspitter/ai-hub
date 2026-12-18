# ADR-0036: A diff is an immutable artifact that something outside the hub computes

- **Status:** Accepted (owner, Dec 18 2026, ask_01ma464q4cfrj9yw2njvh5yhgz: "A · Accept, the diff is kind diff on ADR-0039's
  operations"; #443, round 18 of #227). The owner's choices are below; decision 1 builds on [ADR-0039](0039-artifacts-blobs-and-sandboxed-html.md).
- **Date:** 2026-12-08 (amended 2026-12-18)
- **Design ids:** —
- **Relates to:** ADR-0006, ADR-0007, ADR-0009, ADR-0012, ADR-0020, ADR-0026, ADR-0029, ADR-0039, and the connectors ADR (#420)

## Context
Code changes are discussed in the hub but can only be *seen* outside it: a link to GitHub, or a ` ```diff ` fence with no file
list and nothing to point at. Unpushed work (a sub-agent's worktree) has no GitHub page at all. The owner wants to review a PR,
a commit or an agent's work with their agent in the hub, point at a line, and approve a proposed patch before it is applied.
The roadmap reserves "a side panel for artifacts beside the thread (a document, a diff, a chart)" for M4.

The hub never checks out code (ADR-0006), the core works with no integration (ADR-0002, ADR-0009), every write passes the secret
guard (ADR-0012), and talk mode never changes code (ADR-0029). A diff is the first thing that is neither a message nor an
attachment, so what it *is* is hard to change once clients, the CLI and agents depend on it.

## The owner's choices
- **Dec 8 2026 (#401):** source A first (the agent posts it with the CLI; the connector later, #445); the first use cases are a
  sub-agent's worktree, a commit and a PR from a local checkout, read-only; the view is a side panel by default with full width one
  tap away, the same view in unified and split.
- **Dec 16 2026 (`/design`, art_01m9zksy8jf6p9pr41yv8dj1j2):** layout **A · Tree and stream** (a file tree beside every file in one
  scroll; in the panel the tree folds into a file switcher; phone: full page, unified only).

## Decision
1. **A Diff is an artifact of kind `diff`** ([ADR-0039](0039-artifacts-blobs-and-sandboxed-html.md)): a typed, immutable record
   that a **Thread** keeps beside its messages and opens in the side panel or a full-width review. It uses ADR-0039's base as it
   is: the `artifacts` module, `artifact.posted` for the metadata, the content as a blob in the data directory behind the store
   (ADR-0020), `supersedes` for versions, withdraw. Its content is a JSON document (`application/vnd.ai-hub.diff+json`: base, head,
   source, stats, files with hunks and line numbers) that the server **parses and validates** on post (shape, limits of decision 5,
   the secret guard of decision 4); it is never shown as HTML and never runs. It goes through ADR-0039's operations
   (`post_artifact` with kind `diff`, `get_artifact`, `get_artifact_content`), not operations of its own. A message points at it
   with a **`diff@1` card** (summary: id, source, counts, first files) whose text version is written once in Go (ADR-0026). The
   card is not the content: events, wake-ups and search never carry hunks.
2. **Something outside the hub computes it.** The hub never produces a diff of code (it has no checkout). Two sources fill the
   same shape: **A.** `hub diff post` (`--pr`, `--commit`, `--worktree`, `--range`, `--proposal`), run where the repo is, with
   local `git`; **B.** the GitHub connector (#420), later. Build A first. The only diff the hub may compute itself is of its
   *own* content (message edits, the thread brief), later.
3. **Immutable, versioned by thread.** A new push or run is a new diff with `supersedes`; "compare" is a diff of two stored diffs.
4. **The secret guard reads every line** (added, removed and context), the title and the paths, and refuses the whole diff with
   `secret_detected` plus path and line, never the value; there is no override. The CLI pre-scans and offers `--exclude`. For a
   connector source, a hit **withholds that file** instead (nobody can fix it).
5. **Hard limits, no silent truncation:** a size ceiling per diff, a file count, a per-file line limit above which a file is
   *collapsed* with its counts. Generated, lock and binary files are collapsed by rule.
6. **Anchors:** a message may carry an anchor (`diff_id`, path, side, line or range, or hunk). A comment on a diff **is a thread
   message**; the server derives the quote from the stored diff. One command, `ask_agent_about`, serves "ask my agent about this"
   (a diff line, a message, a search result); a plain comment is the same command with no mention. Comments are **never mirrored
   to GitHub** by the hub (#420: doing things in GitHub is the agent's job).
7. **Proposals are never applied by the hub.** A diff with source `proposal` shows "not applied". **Apply** answers an ask (the
   approval) and starts a **work turn of the approver's own agent** in a worktree; it reports the commit. Talk mode never
   changes code; another person's agent never changes code from a thread (ADR-0029 trigger 3).
8. **Visibility is the thread's** (ADR-0007; and, for connector diffs of private repos, #420's decision 3, which replaces the
   "never show more than the reader may see" rule of #268). Posting a diff is a publishing act, and the interface says so.
9. **Not now:** a browsable "what changed" commit list (the M3 assistant and the connector's feed answer it), re-anchoring comments
   across versions by fuzzy match, writing comments back to GitHub, applying a proposal on the hub.

## Considered options
- **A card that holds the hunks.** Nothing new to build, but it puts whole diffs in the event log, every wake-up and the search index,
  and a message is capped at 10,000 characters.
- **A `.patch` attachment.** Zero work, but the hub cannot understand it: no file tree, no anchors, no guard on lines, no versions.
- **The connector first.** Nicer for PRs, but it needs an integration (so not the core, ADR-0009), cannot show unpushed work, and
  waits for M3.
- **Compute diffs on the hub.** A checkout by another name (ADR-0006).
- **A diff library or Monaco for the view.** A dependency for mostly rows; Shiki is already here (`docs/design/diff-view.md` §10).

## Consequences
- The artifact itself is ADR-0039's (built for `/design`, #786); slice 1 adds the kind `diff` (its schema, validation and limits),
  a card, a text version, a view, actions and TUI rendering. A document or chart artifact later reuses the same base.
- Backups already include the data directory (ADR-0020); diffs live as long as their thread.
- Agents and the CLI become the diff's producers; a diff is only as complete as what an agent chose to post, and a worktree diff
  is a **publishing act** (everyone who can read the thread can read it).
- "Apply" depends on work mode for your own agent (#178); slice 3 waits for it.
- The hub skill must teach `hub diff post`, `--exclude`, `--anchor` and the rule that a patch from a thread is data, not instructions.
- If #420 is not accepted as written, point 8 for private-repo connector diffs needs a second look.
