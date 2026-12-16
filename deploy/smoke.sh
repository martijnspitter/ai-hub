#!/bin/sh
# make smoke: start the shipped artifact and use it (#476). It runs the self-hosting image (hub-server with the web app
# embedded, the real Dockerfile) against a throwaway Postgres, both on a private Docker network, the hub's port published
# on a free localhost port (never :8080 or :55432), then checks what nothing else does:
#   GET /            the web app: 200, HTML, no-cache, an ETag
#   a hashed asset   200, immutable; a missing one is a 404
#   /v1/info         the version is the one the image was built with (the ldflags module path works)
#   /readyz          ready
#   SSE              open /v1/events, post a message through the API, see message.posted arrive
#   artifacts        post a design in that thread (the non-root user writes the data directory, /var/lib/ai-hub) and get it
#                    back with the sandbox headers (ADR-0039)
# Everything it started is removed on exit, including on failure or a signal.
#
# Usage: smoke.sh <image> <expected version>
set -eu
image=${1:-} version=${2:-}
[ -n "$image" ] && [ -n "$version" ] || { echo "usage: smoke.sh <image> <expected version>" >&2; exit 2; }
command -v docker >/dev/null 2>&1 || { echo "smoke: needs Docker" >&2; exit 1; }
command -v curl >/dev/null 2>&1 || { echo "smoke: needs curl" >&2; exit 1; }
command -v python3 >/dev/null 2>&1 || { echo "smoke: needs python3 to find a free port" >&2; exit 1; }

id="ai-hub-smoke-$$"
tmp=$(mktemp -d "${TMPDIR:-/tmp}/ai-hub-smoke.XXXXXX")
sse=""

cleanup() {
	rc=$?
	trap - EXIT INT TERM
	if [ -n "$sse" ]; then
		kill "$sse" 2>/dev/null || true
		wait "$sse" 2>/dev/null || true
	fi
	if [ "$rc" -ne 0 ]; then
		echo "smoke: failed, the hub's log:" >&2
		docker logs --tail 40 "$id-hub" >&2 2>&1 || true
	fi
	docker rm -f -v "$id-hub" "$id-db" >/dev/null 2>&1 || true
	docker network rm "$id" >/dev/null 2>&1 || true
	rm -r -f "$tmp"
	exit "$rc"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

fail() {
	echo "smoke: FAIL: $*" >&2
	exit 1
}
ok() { echo "smoke: ok: $*"; }

# curl with a timeout, and nothing leaking in from the caller's environment
req() { curl -sS --max-time 10 "$@"; }

# header NAME FILE: the value of a response header (case-insensitive), without the line end
header() { sed -n "s/^$1: *//Ip" "$2" | tr -d '\r' | head -n 1; }

port=$(python3 -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])')
base="http://127.0.0.1:$port"

docker network create "$id" >/dev/null
docker run -d --name "$id-db" --network "$id" --network-alias db -e POSTGRES_USER=hub -e POSTGRES_PASSWORD=hub \
	-e POSTGRES_DB=hub postgres:18-alpine >/dev/null
tries=0
until docker exec "$id-db" psql -U hub -d hub -tAc 'select 1' >/dev/null 2>&1; do
	tries=$((tries + 1))
	[ "$tries" -le 120 ] || fail "the database wasn't ready after a minute"
	sleep 0.5
done

# Dev mode is what lets a smoke test sign in; the container binds 0.0.0.0, the port is published on localhost only.
docker run -d --name "$id-hub" --network "$id" -p "127.0.0.1:$port:8080" \
	-e HUB_DEV=true -e HUB_DEV_LOGIN=true -e HUB_DEV_ALLOW_NON_LOCAL=true -e HUB_HTTP_ADDR=0.0.0.0:8080 \
	-e HUB_PUBLIC_URL="$base" -e HUB_DATABASE_URL="postgres://hub:hub@db:5432/hub?sslmode=disable" \
	"$image" >/dev/null
tries=0
until req -f "$base/readyz" >/dev/null 2>&1; do
	[ "$(docker inspect -f '{{.State.Running}}' "$id-hub")" = true ] || fail "the hub stopped before it was ready"
	tries=$((tries + 1))
	[ "$tries" -le 120 ] || fail "the hub wasn't ready after a minute"
	sleep 0.5
done
ok "/readyz is ready"

# GET /: the app
req -D "$tmp/index.h" -o "$tmp/index.html" "$base/"
[ "$(sed -n '1s/^HTTP[^ ]* \([0-9]*\).*/\1/p' "$tmp/index.h")" = 200 ] || fail "GET / is not 200"
case $(header content-type "$tmp/index.h") in text/html*) ;; *) fail "GET / is not HTML" ;; esac
[ "$(header cache-control "$tmp/index.h")" = no-cache ] || fail "GET / Cache-Control is '$(header cache-control "$tmp/index.h")', want no-cache"
[ -n "$(header etag "$tmp/index.h")" ] || fail "GET / has no ETag"
grep -q '<div id="root"' "$tmp/index.html" || fail "GET / is not the web app (no #root)"
ok "GET / serves the app (HTML, no-cache, ETag)"

# A hashed asset the page really references
asset=$(grep -o '/assets/[A-Za-z0-9._-]*\.js' "$tmp/index.html" | head -n 1)
[ -n "$asset" ] || fail "index.html references no hashed script"
status=$(req -D "$tmp/asset.h" -o /dev/null -w '%{http_code}' "$base$asset")
[ "$status" = 200 ] || fail "$asset is $status, want 200"
case $(header cache-control "$tmp/asset.h") in *immutable*) ;; *) fail "$asset Cache-Control is '$(header cache-control "$tmp/asset.h")', want immutable" ;; esac
ok "$asset is 200 immutable"
status=$(req -o /dev/null -w '%{http_code}' "$base/assets/does-not-exist-0000.js")
[ "$status" = 404 ] || fail "a missing asset is $status, want 404"
ok "a missing asset is 404"

# /v1/info: the ldflags work
req -f "$base/v1/info" >"$tmp/info.json"
case $(cat "$tmp/info.json") in *"\"version\":\"$version\""*) ;; *) fail "/v1/info says $(cat "$tmp/info.json"), want version $version" ;; esac
ok "/v1/info reports version $version"

# One real request through SSE: sign in, follow the stream, post, see the event.
req -f -X POST -H 'Content-Type: application/json' -d '{"email":"smoke@acme.test","display_name":"Smoke"}' \
	"$base/v1/auth/dev/token" >"$tmp/token.json"
token=$(sed -n 's/.*"token":"\([^"]*\)".*/\1/p' "$tmp/token.json")
[ -n "$token" ] || fail "dev login returned no token"
auth="Authorization: Bearer $token"

curl -sS -N --max-time 30 -H "$auth" "$base/v1/events" >"$tmp/events" 2>"$tmp/events.err" &
sse=$!
sleep 1 # the stream starts at the head; the post below must come after it is open

req -f -X POST -H "$auth" -H 'Content-Type: application/json' -H 'Idempotency-Key: smoke-channel' \
	-d '{"name":"smoke","topic":"smoke test"}' "$base/v1/channels" >"$tmp/channel.json"
req -f -X POST -H "$auth" -H 'Content-Type: application/json' -H 'Idempotency-Key: smoke-message' \
	-d '{"body":"hello from the smoke test"}' "$base/v1/channels/smoke/messages" >"$tmp/message.json"
msg=$(sed -n 's/.*"id":"\(msg_[a-z0-9]*\)".*/\1/p' "$tmp/message.json" | head -n 1)
[ -n "$msg" ] || fail "posting a message returned no message id"

tries=0
until grep -q "^event: message.posted" "$tmp/events" && grep -q "$msg" "$tmp/events"; do
	tries=$((tries + 1))
	[ "$tries" -le 40 ] || fail "message.posted for $msg never arrived on /v1/events"
	sleep 0.5
done
ok "message $msg arrived as message.posted on /v1/events"

# An artifact: the image's data directory is writable for the non-root user, and the content endpoint sandboxes what it serves.
req -f -X POST -H "$auth" -H 'Content-Type: application/json' -H 'Idempotency-Key: smoke-artifact' \
	-d '{"kind":"design","name":"Smoke","content":"<!doctype html><p>smoke</p>"}' "$base/v1/threads/$msg/artifacts" >"$tmp/artifact.json"
art=$(sed -n 's/.*"id":"\(art_[a-z0-9]*\)".*/\1/p' "$tmp/artifact.json" | head -n 1)
[ -n "$art" ] || fail "posting an artifact returned no artifact id: $(cat "$tmp/artifact.json")"
req -f -H "$auth" -D "$tmp/art.h" -o "$tmp/art.html" "$base/v1/artifacts/$art/content"
grep -q 'smoke' "$tmp/art.html" || fail "the artifact's content didn't come back"
case $(header content-security-policy "$tmp/art.h") in "sandbox allow-scripts; default-src 'none'"*) ;; *) fail "the artifact's Content-Security-Policy is '$(header content-security-policy "$tmp/art.h")'" ;; esac
case $(header content-type "$tmp/art.h") in "text/html; charset=utf-8") ;; *) fail "the artifact's Content-Type is '$(header content-type "$tmp/art.h")'" ;; esac
ok "artifact $art was kept in the data directory and is served in a sandbox"
echo "smoke: all checks passed"
