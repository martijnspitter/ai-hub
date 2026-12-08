#!/bin/sh
# Dead code (#436): functions no binary can reach. golang.org/x/tools deadcode, run once with both shipped binaries
# (and the seed tool) as roots, so a function used by any of them is live. Pinned here, not in go.mod.
# Test seams (used only by tests) and the rest are in deadcode.allow: ONE list, a reason and an issue per line.
# A new unreachable function fails; an allow-list line that no longer matches only warns (delete it).
set -eu

DEADCODE=golang.org/x/tools/cmd/deadcode@v0.53.0
here=$(cd "$(dirname "$0")" && pwd)
cd "$here/../.."
tmp=$(mktemp -d)
trap 'rm -r "$tmp"' EXIT

# "<file> <func>" per unreachable function (line numbers drop out, so the list doesn't churn)
go run "$DEADCODE" ./cmd/hub ./cmd/hub-server ./cmd/hub-seed |
  sed -n 's|^\([^:]*\):[0-9]*:[0-9]*: unreachable func: \(.*\)$|\1 \2|p' | sort >"$tmp/found"
# allow-list line: "<file> <func> # reason (#issue)"
sed -e 's/#.*//' -e '/^[[:space:]]*$/d' "$here/deadcode.allow" | awk '{print $1" "$2}' | sort >"$tmp/allowed"

new=$(comm -23 "$tmp/found" "$tmp/allowed")
stale=$(comm -13 "$tmp/found" "$tmp/allowed")
if [ -n "$stale" ]; then
  echo "warning: deadcode.allow lists functions that are reachable or gone; delete these lines:"
  echo "$stale" | sed 's/^/  /'
fi
if [ -n "$new" ]; then
  echo "error: unreachable functions (no binary calls them):"
  echo "$new" | sed 's/^/  /'
  echo "hint: delete them. A function only a test calls is a test seam: add it to apps/hub/scripts/guardrails/deadcode.allow with a reason and an issue (the owner decides)."
  exit 1
fi
