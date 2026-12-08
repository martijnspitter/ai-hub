#!/bin/sh
# Prints every tracked shell script: a *.sh file or a file whose first line is a sh/bash shebang. `make lint-release`
# lints them all, so a new script is covered without editing a list (#477).
set -eu
git ls-files | while IFS= read -r f; do
	[ -f "$f" ] || continue
	case "$f" in
	*.sh) echo "$f" ;;
	*) if head -n 1 "$f" | grep -qE '^#!.*(/|env )(ba)?sh( |$)'; then echo "$f"; fi ;;
	esac
done
