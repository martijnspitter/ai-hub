#!/bin/sh
# Tests for preview.sh with stubbed git, pnpm, make, go, docker and curl (no network, Docker or build): a SIGTERM or
# SIGINT sent to the script alone, while a slow step runs, must leave no container, worktree, temp dir or child behind,
# and a killed earlier run's leftovers are removed at the next start. `make test-release`.
set -eu
set -m # background jobs keep SIGINT (a plain sh ignores it for them, a terminal user's script does not)

script=$(cd "$(dirname "$0")" && pwd)/preview.sh
tmp=$(mktemp -d)
trap 'kill $(cat "$tmp"/*.pid 2>/dev/null) 2>/dev/null || true; rm -r -f "$tmp"' EXIT
fail() { echo "FAIL: $*" >&2; exit 1; }

bin="$tmp/bin"
mkdir -p "$bin"
# Every stub logs what it was asked to do. SLOW names the stub that hangs (and writes its pid, to see it killed).
stub() { printf '#!/bin/sh\n%s\n' "$2" >"$bin/$1"; chmod +x "$bin/$1"; }
# shellcheck disable=SC2016 # the stubs expand it, not this script
hang='if [ "${SLOW:-}" = "$(basename "$0")" ]; then echo $$ >"$STUBS/slow.pid"; exec sleep 60; fi'
stub git "$hang
echo \"git \$*\" >>\"\$STUBS/log\"
case \"\$*\" in
*'worktree add'*) for last; do :; done; mkdir -p \"\$(printf '%s' \"\$*\" | sed 's/.*--detach \\(.*\\) FETCH_HEAD/\\1/')\" ;;
*'worktree remove'*) for last; do :; done; rm -r -f \"\$last\" ;;
esac"
stub pnpm "$hang"
stub make "$hang"
stub go "$hang"
stub curl "$hang
exit 1"
stub docker "[ \"\$1\" != run ] || { $hang; }
echo \"docker \$*\" >>\"\$STUBS/log\"
[ \"\$1\" = ps ] && { cat \"\$STUBS/containers\" 2>/dev/null || true; }
[ \"\$1\" = exec ] && exit 1
exit 0"
stub gh 'exit 1'

# preview.sh with SLOW=<step>: start it, wait until the step hangs, send it the signal, expect cleanup.
case_() { # name signal step
	name=$1 sig=$2 step=$3
	export STUBS="$tmp/$name" TMPDIR="$tmp/$name/tmp"
	mkdir -p "$TMPDIR"
	: >"$STUBS/log"
	SLOW=$step PATH="$bin:$PATH" PREVIEW_UNTRUSTED=1 sh "$script" 7 "$tmp/repo" >"$STUBS/out" 2>&1 &
	pid=$!
	echo $pid >"$tmp/$name.pid"
	n=0
	until [ -f "$STUBS/slow.pid" ]; do
		kill -0 "$pid" 2>/dev/null || fail "$name: the script ended early: $(cat "$STUBS/out")"
		n=$((n + 1)); [ "$n" -lt 100 ] || fail "$name: $step never ran"
		sleep 0.1
	done
	slow=$(cat "$STUBS/slow.pid" 2>/dev/null || true)
	kill "-$sig" "$pid"
	n=0
	while kill -0 "$pid" 2>/dev/null; do
		n=$((n + 1)); [ "$n" -lt 50 ] || fail "$name: the script is still running 5s after SIG$sig: $(cat "$STUBS/out")"
		sleep 0.1
	done
	if wait "$pid"; then fail "$name: the script exited 0 after SIG$sig"; fi
	[ -z "$slow" ] || ! kill -0 "$slow" 2>/dev/null || fail "$name: the $step stub (pid $slow) still runs"
	left=$(ls "$TMPDIR") || true
	[ -z "$left" ] || fail "$name: left in the temp dir: $left"
	grep -q 'docker rm -f ai-hub-preview-7-' "$STUBS/log" || fail "$name: the container wasn't removed: $(cat "$STUBS/log")"
	if grep -q 'worktree add' "$STUBS/log"; then grep -q 'worktree remove' "$STUBS/log" || fail "$name: the worktree wasn't removed"; fi
}

mkdir -p "$tmp/repo"
case_ term-fetch TERM git
case_ term-install TERM pnpm
case_ int-install INT pnpm
case_ term-build TERM make
case_ term-seed-build TERM go
case_ term-docker TERM docker
echo "ok: a signal during each step cleans up"

# Leftovers of a killed earlier run (its script is gone) are removed at the start; a live run's are not.
export STUBS="$tmp/left" TMPDIR="$tmp/left/tmp"
mkdir -p "$TMPDIR/ai-hub-preview-7.dead/worktree" "$TMPDIR/ai-hub-preview-7.live/worktree" "$TMPDIR/ai-hub-preview-8.other"
echo 999999 >"$TMPDIR/ai-hub-preview-7.dead/pid"
echo $$ >"$TMPDIR/ai-hub-preview-7.live/pid"
echo 999999 >"$TMPDIR/ai-hub-preview-8.other/pid"
: >"$STUBS/log"
SLOW=pnpm PATH="$bin:$PATH" PREVIEW_UNTRUSTED=1 sh "$script" 7 "$tmp/repo" >"$STUBS/out" 2>&1 &
pid=$!
echo $pid >"$tmp/left.pid"
n=0
until [ -f "$STUBS/slow.pid" ]; do
	n=$((n + 1)); [ "$n" -lt 100 ] || fail "leftovers: never reached the build"
	sleep 0.1
done
[ ! -e "$TMPDIR/ai-hub-preview-7.dead" ] || fail "the leftovers of a dead run are still there"
grep -q 'docker rm -f ai-hub-preview-7-999999' "$STUBS/log" || fail "the dead run's container wasn't removed"
[ -d "$TMPDIR/ai-hub-preview-7.live" ] || fail "the leftovers of a live run were removed"
[ -d "$TMPDIR/ai-hub-preview-8.other" ] || fail "another pull request's leftovers were removed"
kill -TERM "$pid"
wait "$pid" || true
echo "ok: leftovers of an earlier run are removed"
