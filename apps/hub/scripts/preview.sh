#!/bin/sh
# make preview PR=<n>: look at a pull request running, on this machine only (#301). It checks the PR out in a temporary
# git worktree, builds it (web app embedded), starts a throwaway Postgres in Docker on a free port (never the dev
# database from `make db`), starts the built hub-server on another free port (never :8080) and seeds it with the demo
# org (hub-seed, built from this checkout), keeping the demo agents' runners connected. Ctrl-C stops everything, removes
# the container, the worktree and the temporary files. So does a SIGINT or SIGTERM sent to the script alone, at any
# step: the long steps run in the background and are waited for, so the signal is handled at once, and the child (with
# what it started) is killed. A run that was killed outright (SIGKILL) leaves its leftovers; the next preview of the
# same pull request removes them when it starts.
#
# Refuses a pull request from a fork unless PREVIEW_UNTRUSTED=1 (it runs the PR's code here).
#
# Usage: preview.sh <pull request number> <repository root>
set -eu
pr=${1:-} root=${2:-}
case $pr in
'' | *[!0-9]*) echo "usage: make preview PR=<number>" >&2; exit 2 ;;
esac
[ -n "$root" ] || { echo "preview: the repository root is missing" >&2; exit 2; }

# The preview runs the pull request's code here (pnpm install scripts, its Makefile, its hub-server), so only
# pull requests from this repository are trusted. A fork needs PREVIEW_UNTRUSTED=1.
if [ "${PREVIEW_UNTRUSTED:-}" != 1 ]; then
	if ! command -v gh >/dev/null 2>&1; then
		echo "preview: can't check where pull request #$pr comes from (gh is not installed). It would run its code on this machine: set PREVIEW_UNTRUSTED=1 if you trust it" >&2
		exit 1
	fi
	head_repo=$(cd "$root" && gh pr view "$pr" --json headRepository,headRepositoryOwner \
		--jq '.headRepositoryOwner.login + "/" + .headRepository.name' 2>/dev/null) || head_repo=""
	base_repo=$(cd "$root" && gh repo view --json nameWithOwner --jq .nameWithOwner 2>/dev/null) || base_repo=""
	if [ -z "$head_repo" ] || [ -z "$base_repo" ] || [ "$head_repo" != "$base_repo" ]; then
		echo "preview: pull request #$pr comes from '${head_repo:-an unknown repository}', not from '${base_repo:-this repository}'. Previewing runs its code on this machine (pnpm install scripts, its Makefile, its hub-server): set PREVIEW_UNTRUSTED=1 if you trust it" >&2
		exit 1
	fi
fi

tmp=$(mktemp -d "${TMPDIR:-/tmp}/ai-hub-preview-$pr.XXXXXX")
wt="$tmp/worktree" container="ai-hub-preview-$pr-$$"
serve="" seedpid="" added_wt="" child=""

# kill_tree stops a process and everything it started.
kill_tree() {
	for c in $(pgrep -P "$1" 2>/dev/null || true); do kill_tree "$c"; done
	kill "$1" 2>/dev/null || true
}

stop() {
	trap - INT TERM EXIT
	echo
	echo "preview: stopping"
	[ -n "$child" ] && kill_tree "$child"
	[ -n "$seedpid" ] && kill_tree "$seedpid"
	[ -n "$serve" ] && kill_tree "$serve"
	wait 2>/dev/null || true
	# The container is removed even when the signal came while docker run was starting it.
	docker rm -f "$container" >/dev/null 2>&1 || true
	[ -n "$added_wt" ] && git -C "$root" worktree remove --force "$wt" >/dev/null 2>&1 || true
	rm -r -f "$tmp"
}
# A trapped signal must end the script (the EXIT trap then cleans up), or it would carry on after the trap.
trap stop EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
echo $$ >"$tmp/pid"

# run: a command in the background and wait for it, so a signal to this script is handled at once, not after the
# command ends, and stop kills it.
run() {
	"$@" &
	child=$!
	rc=0
	wait "$child" || rc=$?
	child=""
	return "$rc"
}

# nap: sleep that a signal interrupts at once.
nap() {
	sleep "$1" &
	child=$!
	wait "$child" || true
	child=""
}

# Leftovers of an earlier preview of this pull request that was killed outright: its container, worktree and temp dir,
# unless the script that made them still runs.
for dir in "${TMPDIR:-/tmp}"/ai-hub-preview-"$pr".*; do
	[ -f "$dir/pid" ] && [ "$dir" != "$tmp" ] || continue
	old=$(cat "$dir/pid")
	! kill -0 "$old" 2>/dev/null || continue
	echo "preview: removing the leftovers of an earlier preview ($dir)"
	docker rm -f "ai-hub-preview-$pr-$old" >/dev/null 2>&1 || true
	git -C "$root" worktree remove --force "$dir/worktree" >/dev/null 2>&1 || true
	rm -r -f "$dir"
done

free_port() {
	python3 -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])'
}

command -v docker >/dev/null 2>&1 || { echo "preview: needs Docker for its own database" >&2; exit 1; }
command -v python3 >/dev/null 2>&1 || { echo "preview: needs python3 to find a free port" >&2; exit 1; }

echo "preview: fetching pull request #$pr"
run git -C "$root" fetch --quiet origin "pull/$pr/head"
added_wt=1 # set first: a signal while git adds it still removes whatever it made
run git -C "$root" worktree add --quiet --detach "$wt" FETCH_HEAD
echo "preview: checked out $(git -C "$wt" log -1 --format='%h %s')"

echo "preview: building (web app and hub-server)"
run pnpm --dir "$wt" install --frozen-lockfile --prefer-offline --reporter=silent
run make -C "$wt" build >/dev/null
run go -C "$root/apps/hub" build -o "$tmp/hub-seed" ./cmd/hub-seed

# Its own database: a throwaway container, on a free port, gone with the preview.
db_port=$(free_port)
run docker run -d --rm --name "$container" -e POSTGRES_USER=hub -e POSTGRES_PASSWORD=hub -e POSTGRES_DB=hub \
	-p "127.0.0.1:$db_port:5432" postgres:18-alpine >/dev/null
tries=0
until run docker exec "$container" psql -U hub -d hub -tAc 'select 1' >/dev/null 2>&1; do
	tries=$((tries + 1))
	[ "$tries" -le 120 ] || { echo "preview: the database wasn't ready after a minute" >&2; exit 1; }
	nap 0.5
done

# Nothing of this machine's hub setup (Google sign-in, tokens, the dev database) may leak into the preview.
hub_vars=$(env | cut -d= -f1 | grep ^HUB_ || true)
# shellcheck disable=SC2086 # names only, no spaces
[ -z "$hub_vars" ] || unset $hub_vars

port=$(free_port)
addr="127.0.0.1:$port"
# Its own data directory (artifact content), in the temporary folder that is removed with the preview.
mkdir -p "$tmp/data"
HUB_DEV_LOGIN=true HUB_DATABASE_URL="postgres://hub:hub@127.0.0.1:$db_port/hub?sslmode=disable" HUB_DATA_DIR="$tmp/data" "$wt/bin/hub-server" serve --dev --addr "$addr" &
serve=$!
tries=0
until curl -fsS --max-time 2 "http://$addr/readyz" >/dev/null 2>&1; do
	kill -0 "$serve" 2>/dev/null || { echo "preview: hub-server stopped before it was ready" >&2; serve=""; exit 1; }
	tries=$((tries + 1))
	[ "$tries" -le 240 ] || { echo "preview: hub-server wasn't ready after 2 minutes" >&2; exit 1; }
	nap 0.5
done

# The seed is this checkout's. A pull request that changes the API in a way it doesn't know shows an empty hub.
"$tmp/hub-seed" --server "http://$addr" --hold &
seedpid=$!

echo
echo "preview: pull request #$pr is running at http://$addr (dev login: anna@acme.test, bob@acme.test, carla@acme.test)"
echo "preview: Ctrl-C stops it and removes the worktree and the database"
wait "$serve"
