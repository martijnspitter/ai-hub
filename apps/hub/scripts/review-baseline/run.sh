#!/bin/sh
# Raw collection for the architecture-review baseline (#434): static analysis only, no Docker, no server.
# Writes tool output under docs/reviews/2026-12/raw/ and then the tables (report.py). Run through `make review-baseline`.
# Tools are pinned here, not in go.mod, tools/go.mod or package.json (permanent guardrails are #436).
set -eu

DEADCODE=golang.org/x/tools/cmd/deadcode@v0.53.0
KNIP=knip@6.52.0
MADGE=madge@8.0.0

root=$(git rev-parse --show-toplevel)
out=$root/docs/reviews/2026-12/raw
mkdir -p "$out"
cd "$root/apps/hub"

echo "== go list (packages, imports)"
go list -json ./... >"$out/go-list.json"
go list -deps ./cmd/hub >"$out/hub-deps.txt"
go list -deps ./cmd/hub-server >"$out/hub-server-deps.txt"

echo "== golangci-lint: gocognit, gocyclo, dupl (own config)"
# exit status 1 only means "issues found"; any other failure shows up as empty output
go tool -modfile=tools/go.mod golangci-lint run -c scripts/review-baseline/golangci.yml ./... \
  >"$out/golangci.json" 2>"$out/golangci.err" || true
test -s "$out/golangci.json"

echo "== deadcode (all three binaries as roots)"
go run "$DEADCODE" -json ./cmd/hub ./cmd/hub-server ./cmd/hub-seed >"$out/deadcode.json"

echo "== binary sizes"
tmp=$(mktemp -d)
go build -o "$tmp/hub" ./cmd/hub
go build -o "$tmp/hub-server" ./cmd/hub-server
wc -c <"$tmp/hub" | tr -d ' ' >"$out/size-hub.txt"
wc -c <"$tmp/hub-server" | tr -d ' ' >"$out/size-hub-server.txt"
rm "$tmp/hub" "$tmp/hub-server"
rmdir "$tmp"

echo "== knip, madge (web)"
cd "$root/apps/web"
# knip exits non-zero when it finds issues
pnpm dlx "$KNIP" --reporter json >"$out/knip.json" 2>/dev/null || true
test -s "$out/knip.json"
pnpm dlx "$MADGE" --extensions ts,tsx --ts-config tsconfig.json --json src >"$out/madge.json" 2>/dev/null

echo "== flaky history (gh)"
echo '[]' >"$out/flaky-issues.json"
echo '[]' >"$out/flaky-prs.json"
if command -v gh >/dev/null 2>&1; then
  gh issue list --state all --search flaky --limit 100 --json number,title,state,createdAt \
    >"$out/flaky-issues.json.tmp" 2>/dev/null && mv "$out/flaky-issues.json.tmp" "$out/flaky-issues.json" || true
  gh pr list --state all --search flaky --limit 100 --json number,title,state,createdAt \
    >"$out/flaky-prs.json.tmp" 2>/dev/null && mv "$out/flaky-prs.json.tmp" "$out/flaky-prs.json" || true
fi

cd "$root"
python3 apps/hub/scripts/review-baseline/report.py "$root"
