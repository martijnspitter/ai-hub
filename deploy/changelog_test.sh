#!/bin/sh
# Tests for deploy/changelog.sh against a throwaway repository: `make test-release`.
set -eu

script=$(cd "$(dirname "$0")" && pwd)/changelog.sh
tmp=$(mktemp -d)
trap 'rm -r "$tmp"' EXIT
cd "$tmp"
git init -q -b main .
git config user.email test@example.test
git config user.name Test
git config commit.gpgsign false
git config tag.gpgsign false

fail() { echo "FAIL: $*" >&2; exit 1; }
commit() { git commit -q --allow-empty -m "$1"; }
spec() { mkdir -p packages/api; printf 'openapi: 3.1.0\ninfo:\n  title: T\n  version: %s\n  summary: s\npaths: {}\n' "$1" >packages/api/openapi.yaml; git add -A; }
contains() { printf '%s\n' "$out" | grep -qF -- "$1" || fail "$2: missing '$1' in:
$out"; }
lacks() { if printf '%s\n' "$out" | grep -qF -- "$1"; then fail "$2: unexpected '$1' in:
$out"; fi; }

spec 0.1.0
commit "feat: first thing (#1)"
# The first release lists everything.
out=$(sh "$script" v0.1.0)
contains "First release." "first release"
contains "first thing" "first release content"

git tag v0.1.0
spec 0.2.0
commit "feat(web): a feature (#2)"
commit "fix: a bug (#3)"
commit "feat(api)!: remove a thing (#4)"
commit "docs: words (#5)"
commit "chore: tidy (#6)"
commit "Merge the planets"
mkdir -p docs/releases
echo "Upgrade the server first. The thing is gone." >docs/releases/v0.2.0.md
git add -A; git commit -q -m "docs: summary (#7)"

out=$(sh "$script" v0.2.0)
contains "## v0.2.0" "heading"
contains "Upgrade the server first." "summary"
contains "API version: **0.2.0** (previous release: 0.1.0)." "api version"
contains "### Breaking changes" "breaking"
contains "- feat(api)!: remove a thing (#4)" "breaking entry"
contains "- feat(web): a feature (#2)" "feature"
contains "- fix: a bug (#3)" "fix"
contains "### Documentation" "docs"
contains "### Uncategorised" "uncategorised"
contains "- Merge the planets" "uncategorised entry"
contains "Changes since v0.1.0." "range"
lacks "first thing" "range excludes the previous release"
# A breaking change is listed once, not again under Features.
[ "$(printf '%s\n' "$out" | grep -cF 'remove a thing')" = 1 ] || fail "breaking change listed twice:
$out"

# --require-summary
if sh "$script" v0.3.0 --require-summary >/dev/null 2>&1; then fail "missing summary accepted"; fi
sh "$script" v0.2.0 --require-summary >/dev/null || fail "present summary rejected"

# --to limits the range.
out=$(sh "$script" v0.2.0 --to HEAD~1)
lacks "summary" "--to"

# Bad input.
if sh "$script" 0.2.0 >/dev/null 2>&1; then fail "version without v accepted"; fi
if sh "$script" v0.2.0 --to nope >/dev/null 2>&1; then fail "unknown ref accepted"; fi

# The next release starts at the previous tag.
git tag v0.2.0
commit "fix: later (#8)"
out=$(sh "$script" v0.2.1)
contains "- fix: later (#8)" "next range"
lacks "a feature" "next range excludes older"
contains "API version: **0.2.0**." "unchanged API version"
lacks "previous release" "unchanged API version is not a change"
echo "ok"
