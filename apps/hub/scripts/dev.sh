#!/bin/sh
# make dev: the local hub with everything you need to use it. The Makefile installs `hub` and builds `hub-server` (web app
# embedded) first, from the same source, so the CLI you use and the server that runs are the same version. This script loads your hub.env,
# starts `hub-server serve --dev`, waits until it's ready, and, when HUB_DAEMON_HARNESS is set (pi or claude-code), starts your
# agent's daemon too (HUB_DAEMON_HOMES: one folder per repo). Ctrl-C stops both.
#
# Usage: dev.sh <hub binary> <hub-server binary> <hub.env> <database URL> <listen address> <data directory>
# The data directory (HUB_DATA_DIR, ADR-0039) is where artifact content is kept as files; a HUB_DATA_DIR in your hub.env wins.
set -eu
bin=$1 server_bin=$2 env_file=$3 database_url=$4 addr=$5 data_dir=$6

if [ -f "$env_file" ]; then
	echo "loading $env_file"
	set -a
	# shellcheck disable=SC1090
	. "$env_file"
	set +a
fi

serve="" daemon=""
stop() {
	trap - INT TERM EXIT
	[ -n "$daemon" ] && kill "$daemon" 2>/dev/null || true
	[ -n "$serve" ] && kill "$serve" 2>/dev/null || true
	wait 2>/dev/null || true
}
trap stop INT TERM EXIT

data_dir=${HUB_DATA_DIR:-$data_dir}
mkdir -p "$data_dir"
HUB_DATABASE_URL=$database_url HUB_DATA_DIR=$data_dir "$server_bin" serve --dev --addr "$addr" &
serve=$!

tries=0
until curl -fsS "http://$addr/readyz" >/dev/null 2>&1; do
	kill -0 "$serve" 2>/dev/null || { echo "dev: hub-server serve stopped before it was ready" >&2; exit 1; }
	tries=$((tries + 1))
	[ "$tries" -le 240 ] || { echo "dev: hub-server serve wasn't ready after 2 minutes" >&2; exit 1; }
	sleep 0.5
done
echo "dev: hub is ready at http://$addr ($("$bin" version | head -1))"

case "${HUB_DAEMON_HARNESS:-}" in
"")
	echo "dev: no agent daemon. Set HUB_DAEMON_HARNESS=pi (or claude-code) in $env_file to run it with make dev."
	;;
pi | claude-code)
	# The foreground daemon (hub daemon run) against this hub. A background one (hub daemon start) for the same hub would
	# hold the runner, and run refuses then, naming it; one for another hub (your team's) runs on next to this one.
	if "$bin" daemon status --json 2>/dev/null | grep -q '"state": *"running"'; then
		echo "dev: your agent's daemon also runs in the background (hub daemon status); this one runs in the foreground against http://$addr"
	fi
	# One agent, several repos (#518): HUB_DAEMON_HOMES (comma-separated folders, one per repo) is read by the daemon itself.
	if [ -n "${HUB_DAEMON_HOMES:-}" ]; then
		echo "dev: starting hub daemon run --harness $HUB_DAEMON_HARNESS (homes $HUB_DAEMON_HOMES)"
		HUB_SERVER="http://$addr" "$bin" daemon run --harness "$HUB_DAEMON_HARNESS" &
	else
		echo "dev: starting hub daemon run --harness $HUB_DAEMON_HARNESS (workdir ${HUB_DAEMON_WORKDIR:-$PWD})"
		HUB_SERVER="http://$addr" "$bin" daemon run --harness "$HUB_DAEMON_HARNESS" --workdir "${HUB_DAEMON_WORKDIR:-$PWD}" &
	fi
	daemon=$!
	;;
*)
	echo "dev: HUB_DAEMON_HARNESS must be pi or claude-code, not '$HUB_DAEMON_HARNESS'; not starting the daemon" >&2
	;;
esac

wait "$serve"
