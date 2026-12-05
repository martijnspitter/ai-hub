#!/usr/bin/env bash
# Tests for roadmap-check.sh. Run: make check-roadmap (or this file directly).
set -uo pipefail
dir="$(cd "$(dirname "$0")" && pwd)"
fail=0

expect() { # want(pass|fail) files body name
	local want="$1" files="$2" body="$3" name="$4" got
	if printf '%s' "$files" | PR_BODY="$body" "$dir/roadmap-check.sh" >/dev/null 2>&1; then got=pass; else got=fail; fi
	if [ "$got" != "$want" ]; then echo "FAIL: $name: want $want, got $got"; fail=1; fi
}

code=$'apps/web/src/a.ts\napps/hub/b.go'
with_roadmap=$'apps/web/src/a.ts\ndocs/ROADMAP.md'

expect pass "$code" "Small refactor, no issue." "no closing keyword"
expect pass "$code" "Refs #12 and #13." "refs only"
expect fail "$code" "Closes #267" "closes without roadmap"
expect fail "$code" $'Adds links.\n\nFixes #12' "fixes without roadmap"
expect fail "$code" "resolved martijnspitter/ai-hub#12" "owner/repo form"
expect fail "$code" "Closes: #12" "keyword with a colon"
expect pass "$with_roadmap" "Closes #267" "roadmap updated"
expect pass "$code" $'Closes #267\n\nRoadmap: no change (a detail of #232)' "no change with reason"
expect pass "$code" $'Closes #267\n\n**Roadmap:** no change (internal)' "bold no change"
expect pass "$code" $'Closes #267\n- roadmap: No change (typo fix)' "list item, any case"
expect fail "$code" $'Closes #267\n\nRoadmap: no change' "no change without a reason"
expect pass "$code" "This encloses #3 nothing" "a word ending in close isn't a keyword"
expect fail "$code" "(closes #3)" "keyword after a parenthesis"

# The pull request template, untouched but for the issue number, must not pass by accident; filled in, it must.
template="$(cat "$dir/../pull_request_template.md")"
expect fail "$code" "${template//<issue number>/12}" "template: closes with no roadmap line"
expect pass "$with_roadmap" "${template//<issue number>/12}" "template: roadmap file updated"
expect pass "$code" "${template//<issue number>/12}"$'\n\nRoadmap: no change (docs only)' "template: no change with reason"
expect pass "$code" "$template" "template: no issue number filled in closes nothing"

if [ "$fail" -ne 0 ]; then exit 1; fi
echo "roadmap-check: all tests pass"
