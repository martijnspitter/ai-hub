#!/bin/sh
# Tests for api-compat.sh with spec pairs (testdata/api-compat): `make test-release`.
# Usage: api-compat_test.sh <oasdiff command...>
# The versions in the fixtures are equal, so any breaking change fails (a version bump would excuse it).
set -eu

dir=$(cd "$(dirname "$0")" && pwd)
script=$dir/api-compat.sh
data=$dir/testdata/api-compat
cd "$dir/../../.."

fail() { echo "FAIL: $*" >&2; exit 1; }
check() { # check <ok|bad> <fixture>
	kind=$1 fixture=$2
	shift 2
	if API_BASE_SPEC=$data/base.yaml API_HEAD_SPEC=$data/$fixture "$script" "$@" >"${TMPDIR:-/tmp}/api-compat-test.out" 2>&1; then rc=0; else rc=1; fi
	case $kind:$rc in
	ok:0 | bad:1) ;;
	*) cat "${TMPDIR:-/tmp}/api-compat-test.out" >&2; fail "$fixture: expected $kind" ;;
	esac
}

for f in ok-response-enum-value ok-response-card-type; do check ok $f.yaml "$@"; done
for f in bad-response-field-removed bad-request-enum-restricted bad-request-required-field; do check bad $f.yaml "$@"; done
echo "api-compat tests passed"
