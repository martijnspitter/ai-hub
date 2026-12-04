#!/usr/bin/env bash
# roadmap-check.sh: a pull request that completes an issue updates docs/ROADMAP.md, or says why not
# (project-management skill). Reads the changed files on stdin and the PR description from PR_BODY.
#   git diff --name-only "$BASE" HEAD | PR_BODY="…" .github/scripts/roadmap-check.sh
set -euo pipefail

body="${PR_BODY:-}"
files="$(cat)"

# GitHub's closing keywords: close(s/d), fix(es/ed), resolve(s/d), followed by #n or owner/repo#n.
closes='(^|[^[:alnum:]])(close[sd]?|fix(e[sd])?|resolve[sd]?):?[[:space:]]+([[:alnum:]_.-]+/[[:alnum:]_.-]+)?#[0-9]+'
# "Roadmap: no change (<why>)", optionally bold or in a list item; the reason is required.
nochange='roadmap:?(\*\*)?:?[[:space:]]*no change[[:space:]]*\([^)]+\)'

if ! grep -qiE "$closes" <<<"$body"; then
	echo "roadmap: this pull request closes no issue, nothing to check"
	exit 0
fi
if grep -qx 'docs/ROADMAP.md' <<<"$files"; then
	echo "roadmap: docs/ROADMAP.md is updated"
	exit 0
fi
if grep -qiE "$nochange" <<<"$body"; then
	echo "roadmap: no change, with a reason"
	exit 0
fi
echo "error: this pull request closes an issue but doesn't update docs/ROADMAP.md"
echo "hint: update the issue's milestone in docs/ROADMAP.md (the project-management skill says how), or add a line"
echo "      'Roadmap: no change (<why>)' to the pull request's description"
exit 1
