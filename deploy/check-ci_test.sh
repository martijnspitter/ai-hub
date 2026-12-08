#!/bin/sh
# Tests for check-ci.sh with a stubbed gh (no network): all green proceeds; a failed, pending or missing required
# check refuses and names it. `make test-release`.
set -eu

here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -r -f "$tmp"' EXIT
fail() { echo "FAIL: $*" >&2; exit 1; }

mkdir "$tmp/bin"
cat >"$tmp/bin/gh" <<'STUB'
#!/bin/sh
cat "$RUNS"
STUB
chmod +x "$tmp/bin/gh"

run() { # name expected(pass|fail) want-in-output  (RUNS file already written)
	if out=$(PATH="$tmp/bin:$PATH" RUNS="$tmp/runs" sh "$here/check-ci.sh" abc123 acme/hub 2>&1); then got=pass; else got=fail; fi
	[ "$got" = "$2" ] || fail "$1: want $2, got $got: $out"
	[ -z "${3:-}" ] || printf '%s' "$out" | grep -q -F "$3" || fail "$1: output lacks '$3': $out"
}
tab=$(printf '\t')
green="docs-lint${tab}skipped
go-lint${tab}success
go-test${tab}success
api${tab}success
web${tab}skipped
docker${tab}success
unrelated${tab}failure"

printf '%s\n' "$green" >"$tmp/runs"
run "all green (roadmap is PR-only, an unrelated failure is ignored)" pass

printf '%s\n' "$green" | sed "s/^go-test${tab}success/go-test${tab}failure/" >"$tmp/runs"
run "one failed" fail "go-test: failure"

printf '%s\n' "$green" | grep -v '^docker' >"$tmp/runs"
run "one missing" fail "docker: missing"

printf '%s\n' "$green" | grep -v '^docs-lint' >"$tmp/runs"
run "docs-lint missing" fail "docs-lint: missing"

printf '%s\n' "$green" | sed "s/^api${tab}success/api${tab}pending/" >"$tmp/runs"
run "one pending" fail "api: pending"

{ printf '%s\n' "$green" | sed "s/^api${tab}success/api${tab}failure/"; printf 'api%ssuccess\n' "$tab"; } >"$tmp/runs"
run "re-run went green" pass

: >"$tmp/runs"
run "nothing at all" fail "go-lint: missing"

echo "check-ci: all tests pass"
