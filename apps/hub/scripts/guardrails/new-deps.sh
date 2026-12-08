#!/bin/sh
# New direct dependencies (#436): prints the ones added since $BASE (default origin/main), Go and web. Information, not a
# failure: AGENTS.md wants every new dependency justified in the PR description, and this makes the list visible.
set -eu

BASE=${NEWDEPS_BASE:-origin/main}
root=$(git rev-parse --show-toplevel)
cd "$root"
git rev-parse --verify -q "$BASE" >/dev/null || { echo "new dependencies: skipped ($BASE not found)"; exit 0; }
base=$(git merge-base "$BASE" HEAD)

# direct requirements of a go.mod on stdin: "module" per line, `// indirect` ones dropped
go_direct() {
  awk '/^require \(/ {in_req=1; next} /^\)/ {in_req=0} in_req && !/\/\/ indirect/ && NF {print $1} /^require [^(]/ && !/\/\/ indirect/ {print $2}' | sort
}
# dependencies and devDependencies names of a package.json on stdin
web_direct() {
  node -e 'const p=JSON.parse(require("fs").readFileSync(0,"utf8"));console.log(Object.keys({...p.dependencies,...p.devDependencies}).sort().join("\n"))'
}

added=""
for f in apps/hub/go.mod apps/hub/tools/go.mod; do
  old=$(git show "$base:$f" 2>/dev/null | go_direct || true)
  new=$(go_direct <"$f")
  for d in $(printf '%s\n' "$new" | grep -vxF "$old" || true); do added="$added $d ($f)"; done
done
for f in apps/web/package.json package.json; do
  [ -f "$f" ] || continue
  old=$(git show "$base:$f" 2>/dev/null | web_direct || true)
  new=$(web_direct <"$f")
  for d in $(printf '%s\n' "$new" | grep -vxF "$old" || true); do added="$added $d ($f)"; done
done

if [ -n "$added" ]; then
  echo "new direct dependencies since $BASE:$added"
  echo "  (not a failure: justify each in the PR description, AGENTS.md)"
else
  echo "new direct dependencies since $BASE: none"
fi
