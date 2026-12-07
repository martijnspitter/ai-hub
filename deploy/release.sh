#!/bin/sh
# Cut a release (RELEASING.md): `make release VERSION=vX.Y.Z`. Checks that the release is ready, then creates the
# annotated tag vX.Y.Z on origin/main and pushes it. Pushing the tag starts .github/workflows/release.yml, which builds
# and publishes everything. Nothing else is built or uploaded by hand.
set -eu

die() { echo "error: $*" >&2; exit 1; }

version=${1:-}
[ -n "$version" ] || die "usage: make release VERSION=vX.Y.Z"
printf '%s' "$version" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$' || die "version must look like v1.2.3, got $version"

git fetch --quiet origin main --tags
git rev-parse --verify --quiet "refs/tags/$version" >/dev/null && die "tag $version exists"
sha=$(git rev-parse origin/main)
git show "$sha:docs/releases/$version.md" >/dev/null 2>&1 ||
	die "docs/releases/$version.md is not on origin/main" "(merge the summary first: RELEASING.md)"

sh "$(dirname "$0")/check-ci.sh" "$sha" || die "refusing to tag $version: the required checks of $(git rev-parse --short "$sha") are not green"

echo "Release notes for $version:"
echo
sh "$(dirname "$0")/changelog.sh" "$version" --to "$sha" --require-summary
echo
printf 'Tag %s on origin/main (%s) and push the tag? [y/N] ' "$version" "$(git rev-parse --short "$sha")"
read -r answer
[ "$answer" = y ] || die "not confirmed"
git tag -a "$version" -m "$version" "$sha"
git push origin "refs/tags/$version"
echo "Pushed $version: follow the release workflow in the Actions tab."
