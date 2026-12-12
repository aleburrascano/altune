#!/usr/bin/env bash
set -uo pipefail

script=$(cd "$(dirname "$0")/.." && pwd)/auth-compat.sh
fail=0

expect() {
  local want=$1 desc=$2 contains=$3
  shift 3
  local out rc=0
  out=$(env -u LEGACY_AUTH_URL -u AUTH_TEST_DATABASE_URL "$@" bash "$script" 2>&1) || rc=$?
  if [ "$rc" != "$want" ] || ! grep -qF -- "$contains" <<<"$out"; then
    echo "FAIL want exit $want and '$contains': $desc (exit $rc): $out"
    fail=1
  fi
}

expect 2 "no legacy URL is refused" "LEGACY_AUTH_URL is not set"
expect 2 "no database URL is refused" "AUTH_TEST_DATABASE_URL is not set" LEGACY_AUTH_URL=http://127.0.0.1:19999
expect 2 "a remote legacy URL is refused" "must be a local address" LEGACY_AUTH_URL=https://auth.example.com AUTH_TEST_DATABASE_URL=postgres://x

[ "$fail" = 0 ] && echo "auth-compat.test.sh: every refusal holds"
exit "$fail"
