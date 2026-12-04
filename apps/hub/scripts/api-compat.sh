#!/usr/bin/env bash
# Breaking API changes (ADR-0032 §5): compare the spec with the last release's (newest v* tag, else origin/main) with oasdiff.
# A breaking change passes only if info.version was bumped (minor at 0.x, major from 1.0: packages/api/AGENTS.md).
# Usage: api-compat.sh <oasdiff command...>
# Env: API_BASE_REF (git ref to compare with); API_BASE_SPEC / API_HEAD_SPEC (spec files instead of git, for tests).
set -euo pipefail

oasdiff=("$@")
spec=packages/api/openapi.yaml
base_file=$(mktemp)
severity_file=$(mktemp)
trap 'rm -f "$base_file" "$severity_file"' EXIT

# oasdiff's own severity-levels file (no comment syntax there): api-compat-severity.txt keeps the reasons, we strip them.
grep -v '^[[:space:]]*\(#\|$\)' "$(dirname "$0")/api-compat-severity.txt" >"$severity_file"

# oasdiff runs inside apps/hub (go -C), so hand it absolute paths.
head_spec=$(realpath "${API_HEAD_SPEC:-$spec}")
if [ -n "${API_BASE_SPEC:-}" ]; then
	base_spec=$(realpath "$API_BASE_SPEC")
	base_ref=$API_BASE_SPEC
else
	base_ref=${API_BASE_REF:-$(git tag --list 'v*' --sort=-v:refname | head -n 1)}
	if [ -z "$base_ref" ]; then
		# Where this branch left main: a branch behind main must not count main's newer additions as removals.
		base_ref=$(git merge-base HEAD origin/main 2>/dev/null || echo origin/main)
	fi
	if ! git rev-parse --verify --quiet "$base_ref^{commit}" >/dev/null; then
		echo "error: cannot find $base_ref to compare the API with"
		echo "hint: git fetch origin main --tags"
		exit 1
	fi
	base_spec=$base_file
	if ! git show "$base_ref:$spec" >"$base_spec" 2>/dev/null; then
		echo "$base_ref has no $spec: nothing to compare"
		exit 0
	fi
fi

version_of() { sed -n '/^info:/,/^[^ ]/s/^  version: *["'\'']\{0,1\}\([0-9][0-9.]*[0-9]\).*/\1/p' "$1" | head -n 1; }
base_v=$(version_of "$base_spec")
head_v=$(version_of "$head_spec")

summary() { if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then cat >>"$GITHUB_STEP_SUMMARY"; else cat >/dev/null; fi; }

status=0
breaking=$("${oasdiff[@]}" breaking "$base_spec" "$head_spec" --severity-levels "$severity_file" --fail-on ERR --format text) || status=$?
if [ "$status" -eq 0 ]; then
	echo "API compatible with $base_ref (version $base_v -> $head_v)"
	echo "### API compatibility: no breaking changes against \`$base_ref\`" | summary
	exit 0
fi
if [ -z "$breaking" ]; then
	echo "error: oasdiff failed (exit $status)"
	exit 1
fi

# Bumped enough? 0.x: the minor must rise; from 1.0: the major.
IFS=. read -r b1 b2 _ <<<"$base_v"
IFS=. read -r h1 h2 _ <<<"$head_v"
bumped=false
if [ "$b1" = 0 ]; then
	if [ "$h1" -gt 0 ] || [ "$h2" -gt "$b2" ]; then bumped=true; fi
elif [ "$h1" -gt "$b1" ]; then
	bumped=true
fi

{
	echo "### API compatibility: breaking changes against \`$base_ref\` (API $base_v -> $head_v)"
	echo
	echo '```'
	echo "$breaking"
	echo '```'
} | summary
echo "$breaking"
if [ "$bumped" = true ]; then
	echo "Breaking changes, and the API version is bumped ($base_v -> $head_v). Keep the previous version working (ADR-0032, #201)."
	exit 0
fi
echo "error: breaking API changes against $base_ref and info.version is not bumped ($base_v -> $head_v)"
echo "hint: bump the minor (0.x) or major (1.0+) in $spec and keep the previous version working (packages/api/AGENTS.md, ADR-0032), or make the change additive"
exit 1
