#!/bin/sh
# Prints every tracked shell script: a *.sh file or a file whose first line is a sh/bash shebang. `make lint-release`
# lints them all, so a new script is covered without editing a list (#477). One `git grep` reads the files: a process
# per tracked file took ~10 s on CI (#876).
set -eu
{
	git ls-files '*.sh'
	git grep -I -n -E '^#!.*(/|env )(ba)?sh( |$)' | awk -F: '$2 == 1 { print $1 }'
} | sort -u | while IFS= read -r f; do
	if [ -f "$f" ]; then echo "$f"; fi
done
