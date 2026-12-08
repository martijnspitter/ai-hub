#!/bin/sh
# File-size budget (#436): a non-generated, non-test Go file may hold at most BUDGET lines, unless it is in
# file-size.allow ("<file> <max lines> # reason (#issue)": the ceiling is that file's size today, so it can't grow).
set -eu

BUDGET=800
here=$(cd "$(dirname "$0")" && pwd)
cd "$here/../.."

bad=$(find . -name '*.go' ! -name '*_test.go' ! -path './tools/*' -print0 | xargs -0 grep -L '^// Code generated' |
  while read -r f; do
    n=$(wc -l <"$f" | tr -d ' ')
    f=${f#./}
    max=$(sed -e 's/#.*//' "$here/file-size.allow" | awk -v f="$f" '$1==f {print $2}')
    if [ "$n" -gt "${max:-$BUDGET}" ]; then echo "  $f: $n lines (budget ${max:-$BUDGET})"; fi
  done)
if [ -n "$bad" ]; then
  echo "error: Go files over their size budget:"
  echo "$bad"
  echo "hint: split the file by responsibility. A justified exception goes in apps/hub/scripts/guardrails/file-size.allow with a reason and an issue (the owner decides)."
  exit 1
fi
