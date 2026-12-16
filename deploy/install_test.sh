#!/bin/sh
# Tests for deploy/install.sh served by a hub (#799): `make test-release`. A fake release (a `hub` that records what it is
# asked and keeps its state in files) stands in for GitHub, and a file stands in for the terminal. The script is run the
# way people run it: piped into sh, with the hub's URL and version filled in (the Go side of that is tested in
# apps/hub/internal/server/installscript).
set -eu

script=$(cd "$(dirname "$0")" && pwd)/install.sh
tmp=$(mktemp -d)
trap 'rm -r "$tmp"' EXIT

fail() { echo "FAIL: $*" >&2; exit 1; }
contains() { printf '%s\n' "$2" | grep -qF -- "$1" || fail "$3: missing '$1' in:
$2"; }
lacks() { if printf '%s\n' "$2" | grep -qF -- "$1"; then fail "$3: unexpected '$1' in:
$2"; fi; }

url=https://hub.acme.test
# The script as the hub serves it: the two lines filled in.
served="$tmp/served.sh"
sed -e "s|^served_hub_url=''\$|served_hub_url='$url'|" -e "s|^served_version=''\$|served_version='v0.1.0'|" "$script" >"$served"
grep -q "^served_hub_url='$url'\$" "$served" || fail "the test can't fill in the script"

# A fake release: the build for every OS and CPU the script may pick, and its checksums.
dist="$tmp/dist"
mkdir -p "$dist" "$tmp/pack"
cat >"$tmp/pack/hub" <<'FAKEEOF'
#!/bin/sh
# A fake hub: records what it is asked (with the token it sees and what it reads on stdin), and keeps its state in files.
state="${FAKE_STATE:?}"
if [ "$1" = version ]; then echo "hub v0.1.0 (API 0.1.0, commit fake, built now, go)"; exit 0; fi
stdin=$(cat)
echo "$* | token=${HUB_TOKEN-unset} file=${HUB_TOKEN_FILE-unset} stdin=$stdin" >>"$state/calls"
case "$1" in
whoami) [ -e "$state/signed_in" ] || { echo "error: not signed in" >&2; exit 8; } ;;
login) [ ! -e "$state/login_fails" ] || { echo "error: the sign-in failed" >&2; exit 1; }; touch "$state/signed_in" ;;
skill)
	case "$2" in
	status) if [ -e "$state/skill" ]; then echo "claude-code  /h/.claude/skills/hub: current (written by v0.1.0)"; else echo "claude-code  /h/.claude/skills/hub: not installed"; fi ;;
	install) touch "$state/skill" ;;
	esac ;;
daemon)
	case "$2" in
	status)
		if [ -e "$state/runner" ]; then echo "Runner run_1 on https://hub.acme.test: idle (hub runners)"; fi
		if [ -e "$state/started" ]; then echo "Background daemon: running (pid 7)"; else echo "Background daemon: not installed"; fi ;;
	login) touch "$state/runner" ;;
	start) touch "$state/started" ;;
	esac ;;
doctor)
	if [ "$2" = --help ]; then [ ! -e "$state/no_doctor" ] || exit 2; exit 0; fi
	exit "$(cat "$state/doctor_exit" 2>/dev/null || echo 0)" ;;
esac
FAKEEOF
chmod +x "$tmp/pack/hub"
for os in linux darwin; do for arch in amd64 arm64; do
	tar -czf "$dist/hub_${os}_${arch}.tar.gz" -C "$tmp/pack" hub
done; done
(cd "$dist" && if command -v sha256sum >/dev/null 2>&1; then sha256sum ./*.tar.gz; else shasum -a 256 ./*.tar.gz; fi | sed 's| \./| |' >checksums.txt)

n=0
# fresh: a new machine (empty home, no state) with a terminal; sets $home, $state, $tty.
fresh() {
	n=$((n + 1))
	home="$tmp/m$n/home"
	state="$tmp/m$n/state"
	tty="$tmp/m$n/tty"
	mkdir -p "$home" "$state"
	echo "answers-from-the-terminal" >"$tty"
}
# install [ARGS…]: runs script on this machine, piped into sh like curl does; sets $out (stdout and stderr) and $code.
install() {
	code=0
	out=$(cat "${script_under_test:-$served}" | HOME="$home" FAKE_STATE="$state" HUB_INSTALL_BASE_URL="file://$dist" HUB_INSTALL_TTY="$tty" sh -s -- "$@" 2>&1) || code=$?
}
calls() { cat "$state/calls" 2>/dev/null || true; }
bin() { echo "$home/.local/bin/hub"; }

# --- a fresh machine: every step, in order, said before it runs, asking only on the terminal --------------------------
fresh
install
[ "$code" = 0 ] || fail "fresh: exit $code:
$out"
[ -x "$(bin)" ] || fail "fresh: hub isn't installed"
contains "Installed hub v0.1.0" "$out" "fresh"
contains "Add $home/.local/bin to your PATH" "$out" "fresh"
want="whoami --server $url
login --server $url
skill status
skill install
daemon status --server $url
daemon login --server $url
daemon status --server $url
daemon start --server $url
doctor --help
doctor --server $url"
got=$(calls | sed 's/ | .*//')
[ "$got" = "$want" ] || fail "fresh: the steps were
$got
want
$want"
# Each step is said before it runs.
for say in "Signing in to $url (hub login)" "Teaching your agent the hub (hub skill install)" "Registering this machine as your agent's runner (hub daemon login)" \
	"Starting your agent's daemon in the background (hub daemon start)" "Checking this machine (hub doctor)"; do
	contains "==> $say" "$out" "fresh"
done
contains "All set." "$out" "fresh"
# The steps ask on the terminal, not on the script (stdin is the pipe the script comes in on), and never as an agent.
[ "$(calls | grep -c 'stdin=answers-from-the-terminal')" = "$(calls | wc -l | tr -d ' ')" ] || fail "fresh: a step didn't read the terminal:
$(calls)"

# --- again: nothing to do, nothing changes -----------------------------------------------------------------------------
before=$(ls -li "$(bin)")
: >"$state/calls"
install
[ "$code" = 0 ] || fail "again: exit $code:
$out"
contains "hub v0.1.0 is already installed" "$out" "again"
lacks "Installed hub" "$out" "again"
[ "$(ls -li "$(bin)")" = "$before" ] || fail "again: the hub file changed"
got=$(calls | sed 's/ | .*//')
want="whoami --server $url
skill status
daemon status --server $url
daemon status --server $url
doctor --help
doctor --server $url"
[ "$got" = "$want" ] || fail "again: the steps were
$got
want
$want"
for step in "hub login" "hub skill install" "hub daemon login" "hub daemon start"; do
	lacks "($step)" "$out" "again: $step was announced"
done
contains "already signed in to $url: skipping" "$out" "again"
contains "your agent's daemon is already running: skipping" "$out" "again"

# --- a repair: a half-done machine runs only what is missing ----------------------------------------------------------
fresh
touch "$state/signed_in" "$state/skill"
install
[ "$code" = 0 ] || fail "repair: exit $code:
$out"
got=$(calls | sed 's/ | .*//' | tr '\n' ',')
[ "$got" = "whoami --server $url,skill status,daemon status --server $url,daemon login --server $url,daemon status --server $url,daemon start --server $url,doctor --help,doctor --server $url," ] ||
	fail "repair: the steps were $got"
# A stale skill is written again.
rm "$state/skill"
touch "$state/runner" "$state/started"
: >"$state/calls"
install
contains "skill install" "$(calls)" "repair: stale skill"

# --- --cli-only: hub and nothing else ----------------------------------------------------------------------------------
fresh
install --cli-only
[ "$code" = 0 ] || fail "cli-only: exit $code:
$out"
[ -x "$(bin)" ] || fail "cli-only: hub isn't installed"
[ -z "$(calls)" ] || fail "cli-only: ran hub:
$(calls)"
contains "hub login --server $url" "$out" "cli-only"

# --- no terminal: hub and nothing else ---------------------------------------------------------------------------------
fresh
tty="$tmp/m$n/no-such-terminal"
install
[ "$code" = 0 ] || fail "no terminal: exit $code:
$out"
[ -x "$(bin)" ] || fail "no terminal: hub isn't installed"
[ -z "$(calls)" ] || fail "no terminal: ran hub:
$(calls)"
contains "No terminal to ask on, so only hub is installed" "$out" "no terminal"

# --- the generic script (no hub filled in): hub and nothing else -------------------------------------------------------
fresh
script_under_test="$script" install
[ "$code" = 0 ] || fail "generic: exit $code:
$out"
[ -x "$(bin)" ] || fail "generic: hub isn't installed"
[ -z "$(calls)" ] || fail "generic: ran hub:
$(calls)"
contains "Next: hub login --server <your hub's URL>" "$out" "generic"
# ... at the version asked for, as before.
fresh
script_under_test="$script" install --version v0.1.0 --dir "$tmp/elsewhere"
[ "$code" = 0 ] && [ -x "$tmp/elsewhere/hub" ] || fail "generic --version --dir: $code:
$out"
unset script_under_test

# --- an agent's token in the shell is never used by the setup ----------------------------------------------------------
fresh
code=0
out=$(cat "$served" | HUB_TOKEN=hubt_fake_agent_token_for_the_test HUB_TOKEN_FILE=/fake/agent-token HOME="$home" FAKE_STATE="$state" HUB_INSTALL_BASE_URL="file://$dist" HUB_INSTALL_TTY="$tty" sh -s 2>&1) || code=$?
[ "$code" = 0 ] || fail "agent token: exit $code:
$out"
[ "$(calls | grep -c 'token=unset file=unset')" = "$(calls | wc -l | tr -d ' ')" ] || fail "agent token: a step saw it:
$(calls)"
lacks hubt_fake_agent_token_for_the_test "$out" "agent token: printed"

# --- a failing step stops the setup, says where, and the next run continues from there --------------------------------
fresh
touch "$state/login_fails"
install
[ "$code" = 1 ] || fail "failed login: exit $code:
$out"
contains "Setup stopped at: hub login" "$out" "failed login"
contains "run the same command again" "$out" "failed login"
lacks "skill install" "$(calls)" "failed login: went on"
rm "$state/login_fails"
install
[ "$code" = 0 ] || fail "after the fix: exit $code:
$out"
contains "daemon start --server $url" "$(calls)" "after the fix"

# --- hub doctor: its failure is the script's; a hub without one is not a failure ---------------------------------------
fresh
echo 1 >"$state/doctor_exit"
install
[ "$code" = 1 ] || fail "doctor fails: exit $code:
$out"
contains "Setup stopped at: hub doctor" "$out" "doctor fails"
fresh
touch "$state/no_doctor"
install
[ "$code" = 0 ] || fail "no doctor: exit $code:
$out"
contains "has no doctor yet" "$out" "no doctor"
lacks "doctor --server" "$(calls)" "no doctor"

# --- the install itself is still checked ------------------------------------------------------------------------------
fresh
bad="$tmp/bad-dist"
mkdir -p "$bad"
cp "$dist"/*.tar.gz "$bad/"
sed 's/^[0-9a-f]*/0000/' "$dist/checksums.txt" >"$bad/checksums.txt"
code=0
out=$(cat "$served" | HOME="$home" FAKE_STATE="$state" HUB_INSTALL_BASE_URL="file://$bad" HUB_INSTALL_TTY="$tty" sh -s 2>&1) || code=$?
[ "$code" = 1 ] && [ ! -e "$(bin)" ] || fail "bad checksum: exit $code, installed: $(ls "$(bin)" 2>&1)"
contains "checksum mismatch" "$out" "bad checksum"
[ -z "$(calls)" ] || fail "bad checksum: went on to set up"

# --help names the hub that serves it
out=$(sh "$served" --help)
contains "Served by $url" "$out" "help"
contains "--cli-only" "$out" "help"

echo "install.sh: ok"
