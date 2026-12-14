Draft release notes for the pull requests merged since {{arg.since}}.

With `gh` and a checkout of the repository: find the last tag when no tag or date was given (`git describe --tags --abbrev=0`, after `git fetch --tags`), then the pull requests merged since (`gh pr list --state merged --search "merged:>=<date>" --limit 200`, or `git log <tag>..origin/HEAD --oneline` and the pull request numbers in it). If the repository has its own changelog script or release-notes rules, follow them.

If you can't reach the repository's history (no `gh`, no checkout), say so in one line and stop; never make up pull requests.

Post the notes in the thread, as Markdown:
- Group by type: **Features**, **Fixes**, **Docs**, **Other** (Conventional Commit titles tell the type; leave out a group with nothing in it).
- One line per pull request: what it does for a user, in plain words, and its number (#812).
- Start with one sentence on the release as a whole, and name breaking changes first, under **Breaking**, if there are any.

You only advise: don't tag, publish, create a release or change anything.
