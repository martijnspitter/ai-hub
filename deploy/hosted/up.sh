#!/bin/sh
# Starts or upgrades the hosted hub (#29): the version is the checkout's release tag when it sits exactly on one (a
# release build: the hub serves /install and the Get started checklist shows the one command), else its commit. There is
# nothing to set by hand.
# When a hub already runs on the database, it dumps the database first (there is no downgrade: going back is restoring
# that dump). Then it builds the image and replaces only what changed. Run it from anywhere:
#   git fetch --tags && git checkout vX.Y.Z && deploy/hosted/up.sh     (a release)
#   git checkout main && git pull && deploy/hosted/up.sh                (main: a dev build, no installer)
set -eu
cd "$(dirname "$0")"

if [ ! -f .env ] || [ ! -f config/hub.env ]; then
	echo "error: .env or config/hub.env is missing" >&2
	echo "hint: set the hub up first: deploy/hosted/README.md, steps 2 and 3" >&2
	exit 1
fi

dirty=$(git status --porcelain --untracked-files=no -- ../..)
version=$(git describe --tags --exact-match --match 'v[0-9]*.[0-9]*.[0-9]*' HEAD 2>/dev/null || git rev-parse --short HEAD)
if [ -n "$dirty" ]; then
	# Local changes: not the release, whatever the tag says.
	version="$(git rev-parse --short HEAD)-modified"
fi
export HUB_VERSION="$version"

# A dump (and the data directory) before the new hub migrates, only when there is a hub (and so a database) to dump.
if [ -n "$(docker compose ps --quiet --status running postgres 2>/dev/null)" ]; then
	echo "up: backing up the database and the data directory before the upgrade"
	# The backup service of an older checkout has no view of the data directory: recreate it with this one's definition
	# (a no-op when it is current) before it is asked to tar it. This also creates the hub's data volume on a first upgrade.
	docker compose up -d --no-deps backup
	# shellcheck disable=SC2016 # expanded by the shell in the backup container, not here
	docker compose exec -T backup sh -c \
		'f=/backups/before-upgrade-$(date -u +%Y%m%dT%H%M%SZ); tar -C /data -czf "$f.data.tar.gz.part" . && pg_dump --format=custom --file="$f.dump.part" && mv "$f.data.tar.gz.part" "$f.data.tar.gz" && mv "$f.dump.part" "$f.dump" && echo "up: wrote $f.dump and $f.data.tar.gz"'
fi

echo "up: building and starting $HUB_VERSION"
docker compose up -d --build --wait

domain=$(sed -n 's/^HUB_DOMAIN=//p' .env)
echo "up: the hub runs $HUB_VERSION: https://$domain"
echo "up: old images can be removed with: docker image prune"
