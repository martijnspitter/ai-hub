Draft release notes for the pull requests merged since {{arg.since}}.

With `gh` and a checkout of the repository: find the last tag when no tag or date was given (`git describe --tags --abbrev=0`, after `git fetch --tags`), then the pull requests merged since (`gh pr list --state merged --search "merged:>=<date>" --limit 200`, or `git log <tag>..origin/HEAD --oneline` and the pull request numbers in it). If the repository has its own changelog script or release-notes rules, follow them.

If you can't reach the repository's history (no `gh`, no checkout), say so in one reply in the thread, post no result and stop; never make up pull requests. (This is the one time a reply replaces the card.)

Answer with one result card, never a loose message: build the JSON and post it with `hub command result --from-file -` (a quoted heredoc; it posts for the invocation named at the top of this prompt, which `hub command context` also prints). The hub fills in the command, who asked, which agent answers and what it is about. You write the `headline` (one line, up to 200 characters: it is the message's text) and the sections by `id` (`breaking`, `features`, `fixes`, `docs`, `other`). `hub command show hub/release-notes` lists them with the elements each allows, and `hub command result --help` the fields of each element. If the hub refuses the result (a 422), its hint names the field: fix that and post again. Keep within the limits: 64 KB, at most 12 sections and 40 elements, at most 200 lines in a diff or code element.

- The headline is the release as a whole in one sentence.
- Group by type: **Breaking** (name these first, when there are any), **Features**, **Fixes**, **Docs**, **Other** (Conventional Commit titles tell the type). Leave out a group with nothing in it.
- Each section is one `list` element, one row per pull request (at most 50): in `text` what it does for a user, in plain words, and in `reference` the pull request (`acme/web-app#812`).

You only advise: don't tag, publish, create a release or change anything.
