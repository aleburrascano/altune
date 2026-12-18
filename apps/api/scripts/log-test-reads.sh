#!/usr/bin/env bash
set -euo pipefail
usage="usage: go test -exec log-test-reads.sh, with TEST_READS_DIR set to a folder: go starts every test binary through this script, which has the binary write the files it opens to TEST_READS_DIR/<the package's folder>/reads, for affected-packages.sh --verify"
[ $# -ge 1 ] && [ -n "${TEST_READS_DIR:-}" ] || { echo "$usage" >&2; exit 2; }
mkdir -p "$TEST_READS_DIR$PWD"
exec "$@" -test.testlogfile="$TEST_READS_DIR$PWD/reads"
