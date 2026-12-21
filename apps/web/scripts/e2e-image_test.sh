#!/bin/sh
# Tests for e2e-image.sh with a stubbed docker (no image is pulled): the image is the lockfile's Playwright version, the
# baselines mode renders the workshop on linux/amd64 and only updates what changed, the run mode passes E2E_ARGS on, and
# CI runs the same script instead of installing its own browser (#845). `make test-release`.
set -eu

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../.." && pwd)
tmp=$(mktemp -d)
trap 'rm -r -f "$tmp"' EXIT
fail() { echo "FAIL: $*" >&2; exit 1; }
has() { printf '%s' "$1" | grep -q -F -- "$2" || fail "$3: lacks '$2' in: $1"; }

mkdir "$tmp/bin"
cat >"$tmp/bin/docker" <<'STUB'
#!/bin/sh
# Records the flags and the environment the script hands to `docker run`.
{
	printf '%s\n' "$@"
} >"$DOCKER_ARGS"
STUB
chmod +x "$tmp/bin/docker"
run() { PATH="$tmp/bin:$PATH" DOCKER_ARGS="$tmp/args" "$@" >/dev/null 2>&1 || fail "$*: exit $?"; }

# The image follows the lockfile, not a copy of the version.
version=$(sed -n "s/^  '@playwright\\/test@\\([0-9][^']*\\)':.*/\\1/p" "$root/pnpm-lock.yaml" | head -n 1)
[ -n "$version" ] || fail "no @playwright/test in pnpm-lock.yaml"
got=$(sh "$here/e2e-image.sh" image)
[ "$got" = "mcr.microsoft.com/playwright:v$version-noble" ] || fail "image: $got"

# baselines: the workshop's spec, written where changed (never Darwin: the platform names the file), on CI's platform.
run sh "$here/e2e-image.sh" baselines
args=$(cat "$tmp/args")
has "$args" "--platform" baselines
has "$args" "linux/amd64" baselines
has "$args" "mcr.microsoft.com/playwright:v$version-noble" baselines
has "$args" "E2E_ARGS=e2e/workshop.spec.ts --project=chromium --update-snapshots=changed" baselines
has "$args" "CI=1" baselines

# run: E2E_ARGS narrows the suite, CI is the caller's.
PATH="$tmp/bin:$PATH" DOCKER_ARGS="$tmp/args" E2E_ARGS="--project=phone" CI=true sh "$here/e2e-image.sh" run >/dev/null 2>&1 || fail "run"
args=$(cat "$tmp/args")
has "$args" "E2E_ARGS=--project=phone" run
has "$args" "CI=true" run

# A mode that does not exist is a usage error.
if sh "$here/e2e-image.sh" nonsense >/dev/null 2>&1; then fail "an unknown mode passed"; fi

# CI renders in the same image through the same script: no browser of its own on the runner.
ci="$root/.github/workflows/ci.yml"
grep -q -F "make e2e-image" "$ci" || fail "ci.yml does not run make e2e-image"
if grep -q -F "playwright install" "$ci"; then fail "ci.yml installs its own Playwright browser"; fi
echo "ok"
