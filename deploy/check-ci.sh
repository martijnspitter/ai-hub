#!/bin/sh
# Refuse a commit that hasn't passed the required checks (#475): `sh deploy/check-ci.sh <sha> [owner/repo]`.
# Used by deploy/release.sh (before it tags) and by the `verify` job of .github/workflows/release.yml (on the tagged
# commit). The names come from the ruleset, .github/rulesets/protect-main.json, minus the checks that only run on pull
# requests (PR_ONLY_CHECKS: they have no check run on a commit of main). A skipped job counts as passed, as it does
# for the ruleset. Needs gh (authenticated; `checks: read` on a token).
set -eu

die() { echo "error: $*" >&2; exit 1; }

sha=${1:-}
[ -n "$sha" ] || die "usage: check-ci.sh <sha> [owner/repo]"
repo=${2:-${GITHUB_REPOSITORY:-}}
[ -n "$repo" ] || repo=$(gh repo view --json nameWithOwner --jq .nameWithOwner) || die "can't tell the repository" "(pass owner/repo)"

PR_ONLY_CHECKS=${PR_ONLY_CHECKS:-roadmap}
ruleset=${RULESET:-$(dirname "$0")/../.github/rulesets/protect-main.json}

required=$(sed -n 's/.*"context": *"\([^"]*\)".*/\1/p' "$ruleset")
for skip in $PR_ONLY_CHECKS; do
	required=$(printf '%s\n' "$required" | grep -v -x -F "$skip" || true)
done
[ -n "$required" ] || die "no required checks found in $ruleset"

# name<TAB>conclusion per check run; a run that hasn't finished has no conclusion.
runs=$(gh api --paginate "repos/$repo/commits/$sha/check-runs?per_page=100" \
	--jq '.check_runs[] | [.name, (.conclusion // "pending")] | @tsv') ||
	die "can't read the check runs of $sha in $repo" "(is gh signed in? gh auth status)"

bad=""
for name in $required; do
	# Several runs of one name (re-runs): any green one is enough, the API lists the latest first.
	results=$(printf '%s\n' "$runs" | awk -F'\t' -v n="$name" '$1 == n { print $2 }')
	if [ -z "$results" ]; then
		bad="$bad  $name: missing (no check run on this commit)
"
	elif ! printf '%s\n' "$results" | grep -q -x -E 'success|skipped|neutral'; then
		bad="$bad  $name: $(printf '%s\n' "$results" | head -n 1)
"
	fi
done

if [ -n "$bad" ]; then
	echo "error: $sha has no green required checks:" >&2
	printf '%s' "$bad" >&2
	echo "hint: wait for CI on main to finish, or re-run the failed checks (Actions → ci); then try again" >&2
	exit 1
fi
echo "Required checks passed on $(printf '%s' "$sha" | cut -c1-12): $(printf '%s' "$required" | tr '\n' ' ')"
