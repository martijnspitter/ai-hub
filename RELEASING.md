# Releasing

How AI Hub releases are cut ([ADR-0032](docs/adr/0032-versions-releases-and-compatibility.md), [ADR-0031](docs/adr/0031-the-server-never-ships-in-the-client.md)).
One command tags a release; one workflow ([`.github/workflows/release.yml`](.github/workflows/release.yml)) builds and publishes it.
Nobody builds or uploads artifacts by hand.

## When we cut a release
- a **milestone** is done (M1, M2 …),
- a **breaking API change** landed (the API version moved, ADR-0032 point 3): release it so people can follow the upgrade order,
- or **on demand**: someone needs a fix or feature in a release.

Until API 1.0 (M5) releases are `v0.Y.Z` and the hub is pre-release (ADR-0032 point 7).

## What a release is
A tag `vX.Y.Z` on a commit of `main`. The release workflow, started by the tag, builds from that commit with the tag as
the version:

| Published | Where |
|---|---|
| `hub_<os>_<arch>.tar.gz` (the client) and `hub-server_<os>_<arch>.tar.gz` (web app embedded), macOS and Linux × arm64 and amd64 | GitHub release |
| `install.sh` (installs `hub`), `checksums.txt` (SHA-256 of all of the above) | GitHub release |
| the container image `ghcr.io/martijnspitter/ai-hub:X.Y.Z` and `:X.Y` (linux/amd64, arm64) | GHCR |
| the release notes: summary, API version, changelog | the GitHub release's description |

`hub`, `hub-server` and the image share the release version. `hub version` and `hub-server version` print it **and the
API version** (`info.version` of the spec they were built from), which is versioned separately.

The workflow refuses a tag that isn't `vX.Y.Z`, isn't on `main`, has no green required checks, or has no summary file (below). There is no override: re-run the flaky check.
Its permissions are `contents: read`, except the `publish` job (`contents: write`, the release) and the `image` job (`packages: write`).

## Cutting a release
1. **Write the summary**: `docs/releases/vX.Y.Z.md`, a short hand-written text: breaking changes and what to do about them,
   upgrade notes (the order is always **server first, then clients**), the API version if it changed. No breaking changes?
   Say so in one line. Merge it to `main` with a PR (`docs: release summary vX.Y.Z`).
2. **Look at the notes**: `make release-notes VERSION=vX.Y.Z TO=origin/main`. The changelog is generated from the Conventional
   Commit titles of the squash merges on `main` since the previous tag (`deploy/changelog.sh`); a title that doesn't follow the
   convention lands under *Uncategorised*, a `!` title under *Breaking changes*. Fix a bad title in the summary, not in history.
3. **Tag**: `make release VERSION=vX.Y.Z`. It fetches, refuses unless the required checks (the ruleset's, `docs-lint` included, except `roadmap`, which only runs on pull requests) are green on `origin/main` (`deploy/check-ci.sh`; wait for CI or re-run the failed check), shows the notes, asks for confirmation, tags `origin/main` and pushes the tag.
4. **Watch the workflow** (Actions → release). When it is green the release page, the files and the image are there.
5. Check it: `curl -fsSL https://github.com/martijnspitter/ai-hub/releases/latest/download/install.sh | sh` then `hub version`.

Only `make release` creates a release. **Don't create one in GitHub's UI** (Releases → Draft a new release). That
publishes an empty release whose tag the workflow can't fill: it skips a release that's already published. If it
happens before any files are attached, delete it with `gh release delete vX.Y.Z --cleanup-tag --yes` and
`git tag -d vX.Y.Z`, then run `make release`.

A broken release is not fixed by moving the tag: cut the next patch.

**Re-running** the workflow after a failure is safe: `publish` creates the release as a **draft**, uploads the files and only then
publishes it, so a failed run leaves a draft (invisible to users), not a half-filled release. A re-run replaces the draft's files and
notes and publishes it; if the release is already published it does nothing. The `image` job overwrites its tags the same way.

**Actions are pinned by commit SHA** (`uses: owner/action@<sha> # vN`), so a moved tag can't change what runs in the release.
Bump them by hand: resolve the new tag to its commit (`gh api repos/<owner>/<action>/git/ref/tags/<tag>`; dereference an annotated
tag) and update the SHA and the comment. A Dependabot `github-actions` ecosystem would do this automatically; we haven't added one
(ask first).

## Upgrade order
Whoever runs a hub upgrades the **server first, then the clients** (`hub`, the web app comes with the server). The hub
serves its own API version and the previous one (minor before 1.0, major from 1.0; ADR-0032 point 3), so clients one
version behind keep working while people upgrade; a client *newer* than the hub is refused, which is why the order
matters. A client two versions behind is refused too (409 `client_incompatible`, exit code 12 for the CLI; the hint names
the version to install). `hub version` and `hub info` show both sides, and the CLI warns when it is older than the hub.
To step over several breaking versions, upgrade the server one release at a time, or accept that old clients must be
reinstalled (`deploy/install.sh --version`).

## Trying it without releasing
- `make dist` (`VERSION=v0.0.0-dryrun`) builds the release files into `dist/` without publishing.
- `make release-notes VERSION=v0.0.0-dryrun TO=origin/main` prints the notes.
- Pull requests that touch the release files run the whole build as a dry run (`release.yml`), including the install script,
  the version check of `hub` against `hub-server`, and the notes.
