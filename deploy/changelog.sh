#!/bin/sh
# Release notes for a release (RELEASING.md, ADR-0032): the hand-written summary in docs/releases/<version>.md
# (breaking changes, upgrade notes), the API version, and a changelog from the Conventional Commit titles of the
# squash merges on the first-parent history since the previous release tag.
#
#   deploy/changelog.sh VERSION [--to REF] [--from REF] [--require-summary]
#
# --to REF    last commit to include (default HEAD)
# --from REF  previous release (default: the highest v* tag reachable from REF that isn't VERSION; none = everything)
# --require-summary  fail when docs/releases/<version>.md is missing (the release workflow does this)
set -eu

die() { echo "error: $*" >&2; exit 1; }

version="" to="HEAD" from="" require=0
while [ $# -gt 0 ]; do
	case "$1" in
	--to) [ $# -ge 2 ] || die "--to needs a ref"; to=$2; shift 2 ;;
	--from) [ $# -ge 2 ] || die "--from needs a ref"; from=$2; shift 2 ;;
	--require-summary) require=1; shift ;;
	-*) die "unknown flag $1" ;;
	*) [ -z "$version" ] || die "one version only"; version=$1; shift ;;
	esac
done
[ -n "$version" ] || die "usage: changelog.sh VERSION [--to REF] [--from REF] [--require-summary]"
printf '%s' "$version" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$' || die "version must look like v1.2.3, got $version"
git rev-parse --verify --quiet "$to^{commit}" >/dev/null || die "unknown ref $to"

if [ -z "$from" ]; then
	# Highest earlier release tag reachable from $to (version order, the version itself excluded).
	from=$(git tag --merged "$to" --list 'v*' --sort=-v:refname | grep -vx "$version" | head -n 1 || true)
fi
if [ -n "$from" ]; then
	git rev-parse --verify --quiet "$from^{commit}" >/dev/null || die "unknown ref $from"
	range="$from..$to"
else
	range=$to
fi

api_version() { # api_version REF: info.version of the spec at REF, or empty
	git show "$1:packages/api/openapi.yaml" 2>/dev/null |
		awk '/^info:/ {i=1; next} i && /^[^ ]/ {exit} i && $1 == "version:" {gsub(/["\047]/, "", $2); print $2; exit}'
}

summary_file="docs/releases/$version.md"
summary=$(git show "$to:$summary_file" 2>/dev/null || true)
if [ -z "$summary" ] && [ "$require" = 1 ]; then
	die "$summary_file is missing" "(write the summary of breaking changes and upgrade notes: RELEASING.md)"
fi

titles=$(mktemp)
trap 'rm -f "$titles"' EXIT
git log --first-parent --format=%s "$range" >"$titles"

section() { # section HEADING EXTENDED-REGEX-OF-TYPES
	body=$(grep -E "^($2)(\([^)]*\))?!?: " "$titles" | grep -Ev '^[a-z]+(\([^)]*\))?!: ' || true)
	[ -z "$body" ] || printf '### %s\n\n%s\n\n' "$1" "$(printf '%s\n' "$body" | sed 's/^/- /')"
}

printf '## %s\n\n' "$version"
[ -z "$summary" ] || printf '%s\n\n' "$summary"

api=$(api_version "$to")
prev_api=""
[ -z "$from" ] || prev_api=$(api_version "$from")
if [ -n "$api" ]; then
	if [ -n "$prev_api" ] && [ "$prev_api" != "$api" ]; then
		printf 'API version: **%s** (previous release: %s).\n\n' "$api" "$prev_api"
	else
		printf 'API version: **%s**.\n\n' "$api"
	fi
fi

breaking=$(grep -E '^[a-z]+(\([^)]*\))?!: ' "$titles" || true)
[ -z "$breaking" ] || printf '### Breaking changes\n\n%s\n\n' "$(printf '%s\n' "$breaking" | sed 's/^/- /')"
section "Features" "feat"
section "Fixes" "fix|perf"
section "Documentation" "docs"
section "Other changes" "refactor|chore|ci|build|test|style|revert"
other=$(grep -Ev '^(feat|fix|perf|docs|refactor|chore|ci|build|test|style|revert)(\([^)]*\))?!?: ' "$titles" || true)
[ -z "$other" ] || printf '### Uncategorised\n\n%s\n\n' "$(printf '%s\n' "$other" | sed 's/^/- /')"
if [ ! -s "$titles" ]; then printf 'No changes.\n\n'; fi
if [ -n "$from" ]; then
	printf 'Changes since %s.\n' "$from"
else
	printf 'First release.\n'
fi
