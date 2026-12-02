#!/bin/sh
# Installs the hub CLI from a GitHub release of AI Hub: picks the build for this OS and CPU, verifies its SHA-256
# checksum against the release's checksums.txt, and puts it in ~/.local/bin. Never needs sudo.
#
#   sh install.sh [--version vX.Y.Z] [--dir DIR] [--pi-bridge]
#
# Downloads with the GitHub CLI when it's signed in (works for private repositories), else with curl from
# github.com. HUB_INSTALL_BASE_URL downloads the release files from somewhere else instead (a mirror, or file://…).
set -eu

repo="${HUB_INSTALL_REPO:-martijnspitter/ai-hub}"
version=latest
dir="${HOME}/.local/bin"
pi_bridge=false
bridge_dir="${XDG_DATA_HOME:-${HOME}/.local/share}/ai-hub/pi-hub-bridge"

usage() {
	cat <<EOF
Install the hub CLI from a release of ${repo}.

usage: install.sh [--version vX.Y.Z] [--dir DIR] [--pi-bridge]

  --version vX.Y.Z  the release to install (default: the latest); hub info shows your hub's version
  --dir DIR         where to put hub (default: ~/.local/bin)
  --pi-bridge       also install the pi hub bridge into ${bridge_dir}

environment:
  HUB_INSTALL_REPO      the GitHub repository (default: martijnspitter/ai-hub)
  HUB_INSTALL_BASE_URL  download the release files from here instead of GitHub (e.g. a mirror, or file:///path/dist)
EOF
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
	--pi-bridge)
		pi_bridge=true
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

case ":${PATH}:" in
*":${dir}:"*) ;;
*)
	printf '\nAdd %s to your PATH, e.g. in ~/.zshrc or ~/.bashrc:\n' "$dir"
	# shellcheck disable=SC2016 # print $PATH itself: the shell expands it when the profile runs
	printf '  export PATH="%s:$PATH"\n' "$dir"
	;;
esac

if [ "$pi_bridge" = true ]; then
	fetch pi-hub-bridge.tar.gz
	verify pi-hub-bridge.tar.gz
	mkdir -p "$tmp/bridge" "$(dirname "$bridge_dir")"
	tar -xzf "$tmp/pi-hub-bridge.tar.gz" -C "$tmp/bridge"
	[ -f "$tmp/bridge/pi-hub-bridge/package.json" ] || fail "pi-hub-bridge.tar.gz has no pi-hub-bridge/package.json"
	if [ -d "$bridge_dir" ]; then
		rm -rf "${bridge_dir:?}.old"
		mv "$bridge_dir" "${bridge_dir}.old"
	fi
	mv "$tmp/bridge/pi-hub-bridge" "$bridge_dir"
	rm -rf "${bridge_dir:?}.old"
	printf '\nInstalled the pi hub bridge to %s\n  turn it on for all your pi sessions: pi install %s\n' "$bridge_dir" "$bridge_dir"
fi
