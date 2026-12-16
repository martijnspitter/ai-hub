#!/bin/sh
# Installs the hub CLI from a GitHub release of AI Hub: picks the build for this OS and CPU, verifies its SHA-256
# checksum against the release's checksums.txt, and puts it in ~/.local/bin. Never needs sudo.
#
#   sh install.sh [--version vX.Y.Z] [--dir DIR] [--cli-only]
#
# A hub serves this script at /install with its own URL and release version filled in (the two lines below: see
# apps/hub/internal/server/installscript): `curl -fsSL https://<hub>/install | sh`. Served that way, and when there is a
# terminal (/dev/tty, so a pipe works), it then sets this machine up for that hub, saying each step before it runs it and
# skipping what is already done: hub login, hub skill install, hub daemon login, hub daemon start, hub doctor. It never
# sees, prints or stores a token: the steps are hub's own commands, which ask the person on the terminal.
#
# Downloads with the GitHub CLI when it's signed in (works for private repositories), else with curl from
# github.com. HUB_INSTALL_BASE_URL downloads the release files from somewhere else instead (a mirror, or file://…).
set -eu

# Filled in by the hub that serves this script (each line is replaced whole, the value shell-quoted). Empty here: the
# generic script, which installs hub and stops.
served_hub_url=''
served_version=''

repo="${HUB_INSTALL_REPO:-martijnspitter/ai-hub}"
version=latest
[ -z "$served_version" ] || version="$served_version"
dir="${HOME}/.local/bin"
cli_only=0

usage() {
	cat <<EOF
Install the hub CLI from a release of ${repo}.

usage: install.sh [--version vX.Y.Z] [--dir DIR] [--cli-only]

  --version vX.Y.Z  the release to install (default: ${version}); hub info shows your hub's version
  --dir DIR         where to put hub (default: ~/.local/bin)
  --cli-only        only install hub: no sign-in, skill, daemon or doctor

environment:
  HUB_INSTALL_REPO      the GitHub repository (default: martijnspitter/ai-hub)
  HUB_INSTALL_BASE_URL  download the release files from here instead of GitHub (e.g. a mirror, or file:///path/dist)
  HUB_INSTALL_TTY       the terminal the setup asks on (default: /dev/tty; a test seam)
EOF
	if [ -n "$served_hub_url" ]; then
		printf '\nServed by %s: installs that hub'"'"'s release and sets this machine up for it.\n' "$served_hub_url"
	fi
}

fail() {
	printf 'error: %s\n' "$1" >&2
	if [ $# -gt 1 ]; then
		printf 'hint: %s\n' "$2" >&2
	fi
	exit 1
}

while [ $# -gt 0 ]; do
	case "$1" in
	--version)
		[ $# -gt 1 ] || fail "--version needs a value" "e.g. --version v0.2.0"
		version="$2"
		shift 2
		;;
	--dir)
		[ $# -gt 1 ] || fail "--dir needs a value" "e.g. --dir ~/bin"
		dir="$2"
		shift 2
		;;
	--cli-only)
		cli_only=1
		shift
		;;
	--pi-bridge)
		# Removed (ADR-0029): agents reach the hub through the hub CLI, so pi needs nothing extra. Kept as a no-op so
		# old instructions still install hub.
		printf 'note: --pi-bridge is gone and does nothing: pi sessions reach the hub through the hub CLI (ADR-0029)\n' >&2
		shift
		;;
	-h | --help)
		usage
		exit 0
		;;
	*)
		usage >&2
		fail "unknown argument: $1"
		;;
	esac
done

case "$(uname -s)" in
Darwin) os=darwin ;;
Linux) os=linux ;;
*) fail "no hub build for $(uname -s)" "hub runs on macOS and Linux; on Windows, use WSL" ;;
esac
case "$(uname -m)" in
x86_64 | amd64) arch=amd64 ;;
arm64 | aarch64) arch=arm64 ;;
*) fail "no hub build for the CPU $(uname -m)" "hub is built for amd64 and arm64" ;;
esac
# A shell running under Rosetta reports x86_64 on Apple silicon: install the native build.
if [ "$os" = darwin ] && [ "$arch" = amd64 ] && [ "$(sysctl -n sysctl.proc_translated 2>/dev/null || true)" = 1 ]; then
	arch=arm64
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT INT TERM

# fetch ASSET: downloads one file of the release into $tmp.
fetch() {
	if [ -n "${HUB_INSTALL_BASE_URL:-}" ]; then
		curl -fsSL -o "$tmp/$1" "${HUB_INSTALL_BASE_URL%/}/$1" ||
			fail "couldn't download $1 from ${HUB_INSTALL_BASE_URL}"
	elif command -v gh >/dev/null 2>&1 && gh auth status >/dev/null 2>&1; then
		if [ "$version" = latest ]; then
			gh release download --repo "$repo" --pattern "$1" --dir "$tmp" ||
				fail "couldn't download $1 from the latest release of ${repo}" "check gh auth status, and that ${repo} has a release"
		else
			gh release download "$version" --repo "$repo" --pattern "$1" --dir "$tmp" ||
				fail "couldn't download $1 from release ${version} of ${repo}" "check the version (e.g. v0.2.0) and gh auth status"
		fi
	else
		if [ "$version" = latest ]; then
			url="https://github.com/${repo}/releases/latest/download/$1"
		else
			url="https://github.com/${repo}/releases/download/${version}/$1"
		fi
		curl -fsSL -o "$tmp/$1" "$url" ||
			fail "couldn't download $url" "for a private repository, install the GitHub CLI and run gh auth login, then run this again"
	fi
}

sha256() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | cut -d ' ' -f 1
	else
		shasum -a 256 "$1" | cut -d ' ' -f 1
	fi
}

# verify ASSET: compares its SHA-256 with the line for it in the release's checksums.txt.
verify() {
	expected="$(awk -v f="$1" '$2 == f || $2 == "*" f { print $1 }' "$tmp/checksums.txt")"
	[ -n "$expected" ] || fail "checksums.txt has no entry for $1"
	actual="$(sha256 "$tmp/$1")"
	[ "$actual" = "$expected" ] || fail "checksum mismatch for $1 (got $actual, want $expected)" "don't use this download; try again, or report it"
}

# installed_version: the version of the hub already in $dir, or nothing.
installed_version() {
	[ -x "$dir/hub" ] || return 0
	"$dir/hub" version 2>/dev/null | awk 'NR == 1 { print $2 }'
}

if [ "$version" != latest ] && [ "$(installed_version)" = "$version" ]; then
	# Running this again on a set-up machine changes nothing: no download, no new file.
	printf 'hub %s is already installed in %s\n' "$version" "$dir"
else
	asset="hub_${os}_${arch}.tar.gz"
	fetch checksums.txt
	fetch "$asset"
	verify "$asset"

	mkdir -p "$tmp/hub" "$dir"
	tar -xzf "$tmp/$asset" -C "$tmp/hub"
	# Copy next to the target, then rename: a hub that's running keeps working, and nothing is ever half-written.
	cp "$tmp/hub/hub" "$dir/.hub.new"
	chmod 0755 "$dir/.hub.new"
	mv -f "$dir/.hub.new" "$dir/hub"
	printf 'Installed %s\n' "$("$dir/hub" version)"
	printf '  to %s/hub\n' "$dir"
fi

case ":${PATH}:" in
*":${dir}:"*) ;;
*)
	printf '\nAdd %s to your PATH, e.g. in ~/.zshrc or ~/.bashrc:\n' "$dir"
	# shellcheck disable=SC2016 # print $PATH itself: the shell expands it when the profile runs
	printf '  export PATH="%s:$PATH"\n' "$dir"
	;;
esac

# ---- the setup: this machine for the hub that served this script ----

tty="${HUB_INSTALL_TTY:-/dev/tty}"

# have_terminal: there is a terminal to ask on. A subshell: a failed redirect would end a POSIX shell at `:`.
have_terminal() { (: <"$tty") 2>/dev/null; }

say() { printf '\n==> %s\n' "$1"; }
skip() { printf '    %s: skipping\n' "$1"; }

# hubc ARGS: runs the hub just installed, as the person (an agent's token in this shell is never used), on the terminal:
# the commands ask the person themselves. /dev/tty and not stdin: with `curl | sh` stdin is this script.
hubc() { env -u HUB_TOKEN -u HUB_TOKEN_FILE -u HUB_AS "$dir/hub" "$@" <"$tty"; }

# stopped WHAT: a step failed; what it printed is above. Running the script again continues from here.
stopped() {
	printf '\nSetup stopped at: %s\n' "$1" >&2
	printf 'Fix what is shown above, then run the same command again: it skips what is done.\n' >&2
	exit 1
}

if [ "$cli_only" = 1 ] || [ -z "$served_hub_url" ] || ! have_terminal; then
	if [ -n "$served_hub_url" ]; then
		if [ "$cli_only" = 1 ]; then
			printf '\nNext, for %s: hub login --server %s\n' "$served_hub_url" "$served_hub_url"
		else
			printf '\nNo terminal to ask on, so only hub is installed. In a terminal, run this command again to set up this machine,\n'
			printf 'or by hand: hub login --server %s, hub skill install, hub daemon login, hub daemon start, hub doctor\n' "$served_hub_url"
		fi
	else
		printf '\nNext: hub login --server <your hub'"'"'s URL> (your hub'"'"'s own /install link also sets up this machine)\n'
	fi
	exit 0
fi

PATH="$dir:$PATH"
export PATH

# 1. Sign in. whoami succeeds only with a valid sign-in to this hub.
if hubc whoami --server "$served_hub_url" >/dev/null 2>&1; then
	skip "already signed in to $served_hub_url"
else
	say "Signing in to $served_hub_url (hub login): it shows a code and opens your browser, where you approve it"
	hubc login --server "$served_hub_url" || stopped "hub login"
fi

# 2. The skill stub, for the harnesses found. A missing harness folder isn't a reason to stop.
if hubc skill status 2>&1 | grep -Eq ': (not installed|stale|an old stub)'; then
	say "Teaching your agent the hub (hub skill install): it lists what it writes and asks first"
	hubc skill install || printf 'note: no skill written (see above); hub skill install does it later\n'
else
	skip "the hub skill is installed, or there is no harness folder to put it in"
fi

# 3. Register this machine as your agent's runner. The status line `Runner <id> on <hub>: <presence>` says it is
# registered; with the presence unknown (revoked, or the hub didn't answer) it is registered again.
if hubc daemon status --server "$served_hub_url" 2>&1 | grep -Eq '^Runner [^ ]+ on .*: (working|idle|offline)'; then
	skip "this machine is already registered as your agent's runner"
else
	say "Registering this machine as your agent's runner (hub daemon login): you confirm it"
	hubc daemon login --server "$served_hub_url" || stopped "hub daemon login"
fi

# 4. The daemon in the background (hub daemon login may have just offered it): it asks which harness.
daemon_status="$(hubc daemon status --server "$served_hub_url" 2>&1 || true)"
if printf '%s\n' "$daemon_status" | grep -Eq '^(Background daemon: running|A hub daemon runs in the foreground)'; then
	skip "your agent's daemon is already running"
else
	say "Starting your agent's daemon in the background (hub daemon start): it asks which harness wakes your agent"
	hubc daemon start --server "$served_hub_url" || stopped "hub daemon start"
fi

# 5. The proof: what works, and how to fix what doesn't.
if hubc doctor --help >/dev/null 2>&1; then
	say "Checking this machine (hub doctor)"
	hubc doctor --server "$served_hub_url" || stopped "hub doctor: something needs fixing"
	printf '\nAll set. Say hello to your agent in %s\n' "$served_hub_url"
else
	printf '\nSet up. (This hub has no doctor yet: hub daemon status shows the daemon.)\n'
fi
