#!/bin/sh
# Runs Playwright in the official Playwright Docker image of the version the lockfile pins (#845), so the screenshots
# a laptop renders and the ones CI renders are made by the same browser, fonts and libraries. Two modes (`make` runs them):
#   run        the e2e suite (what CI's `web` job runs; E2E_ARGS narrows it)
#   baselines  the workshop's Linux screenshot baselines: the shots whose baseline is new or changed are written to
#              apps/web/e2e/workshop.spec.ts-snapshots/*-chromium-linux.png, every other file is left alone
#   image      print the image (for tests and for CI's logs)
# The image tag is derived from pnpm-lock.yaml, never written down twice; the platform is linux/amd64 (CI's), on an arm64
# laptop too (E2E_IMAGE_PLATFORM=linux/arm64 runs natively there: ~3x faster, within Playwright's threshold of amd64 but not byte
# for byte, so not for baselines you commit). Never touches a Darwin baseline: Playwright names a snapshot after the platform it ran on.
set -eu

root=$(cd "$(dirname "$0")/../../.." && pwd)

# The exact @playwright/test the lockfile resolves (package.json has a range, the lockfile the version that is installed).
playwright_version() {
	sed -n "s/^  '@playwright\\/test@\\([0-9][^']*\\)':.*/\\1/p" "$root/pnpm-lock.yaml" | head -n 1
}
pnpm_version() {
	sed -n 's/^  *"packageManager": "pnpm@\([^"]*\)".*/\1/p' "$root/package.json"
}

version=$(playwright_version)
[ -n "$version" ] || { echo "error: no @playwright/test in pnpm-lock.yaml" >&2; exit 1; }
image="mcr.microsoft.com/playwright:v${version}-noble"

mode=${1:-run}
case "$mode" in
image) echo "$image"; exit 0 ;;
run | baselines) ;;
*) echo "usage: e2e-image.sh run|baselines|image" >&2; exit 2 ;;
esac

command -v docker >/dev/null 2>&1 || { echo "error: $mode needs Docker" >&2; echo "hint: start Docker (or OrbStack), or run the suite on this machine with make e2e" >&2; exit 1; }

# The commands a mode runs inside the image. baselines: CI=1 compares every shot (a missing baseline is not skipped) and
# `--update-snapshots=changed` writes the ones that are new or differ.
args=${E2E_ARGS:-}
env_ci=${CI:-}
if [ "$mode" = baselines ]; then
	args="e2e/workshop.spec.ts --project=chromium --update-snapshots=changed"
	env_ci=1
fi

# node_modules: on linux/amd64 the host's are the image's (CI's runner), so they are used as they are; anywhere else
# (a Mac) the host's are for another platform, so named volumes hold the image's own, kept between runs. Only that
# install needs pnpm: Playwright is the workspace's own binary. `pnpm e2e` on the runner's node_modules reinstalled all
# of them first, and pnpm itself came from npm: ~8 s of CI's step (#876).
platform=${E2E_IMAGE_PLATFORM:-linux/amd64}
tag=$(echo "$platform" | tr / -)
volumes=
install=
if [ "$(uname -sm)" != "Linux x86_64" ]; then
	volumes="-v ai-hub-e2e-node-modules-$tag:/work/node_modules -v ai-hub-e2e-web-node-modules-$tag:/work/apps/web/node_modules -v ai-hub-e2e-pnpm-store-$tag:/pnpm-store"
	install="npm install --global --silent pnpm@$(pnpm_version) && pnpm install --frozen-lockfile --store-dir /pnpm-store"
fi

echo "e2e-image: $mode in $image ($platform)" >&2
# What the run wrote is chowned to whoever started it (the trap); $volumes and E2E_ARGS are lists of flags, split on purpose.
# shellcheck disable=SC2086
docker run --rm --init --ipc=host --platform "$platform" \
	-v "$root:/work" $volumes -w /work \
	-e CI="$env_ci" \
	-e HOST_UID="$(id -u)" -e HOST_GID="$(id -g)" \
	-e INSTALL="$install" -e E2E_ARGS="$args" \
	-e DESIGN_SCREENSHOTS="${DESIGN_SCREENSHOTS:-}" -e DOC_SCREENSHOTS="${DOC_SCREENSHOTS:-}" \
	"$image" sh -c '
		trap "chown -R $HOST_UID:$HOST_GID apps/web/dist apps/web/screenshots apps/web/test-results apps/web/playwright-report apps/web/e2e 2>/dev/null || true" EXIT
		[ -z "$INSTALL" ] || sh -c "$INSTALL"
		cd apps/web && PATH="$PWD/node_modules/.bin:$PATH" playwright test $E2E_ARGS
	'
