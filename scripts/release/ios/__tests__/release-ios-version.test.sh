#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/release-ios-version.sh
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
failures=0
fail() { echo "FAIL $1"; failures=$((failures + 1)); }

run() {
  : > "$work/out"
  env -i PATH="$PATH" GITHUB_OUTPUT="$work/out" "$@" bash "$script" 2>&1
}

run EVENT=push GITHUB_REF_NAME=v2.2.7 >/dev/null || fail "Expo tag v2.2.7 was refused"
[ "$(cat "$work/out")" = "version=2.2.7" ] || fail "Expo tag gave $(cat "$work/out")"

run EVENT=push GITHUB_REF_NAME=ios-beta-v0.1.0 TAG_PREFIX=ios-beta-v >/dev/null || fail "Beta tag was refused"
[ "$(cat "$work/out")" = "version=0.1.0" ] || fail "Beta tag gave $(cat "$work/out")"

run EVENT=workflow_dispatch INPUT_VERSION=0.1.0 TAG_PREFIX=ios-beta-v GITHUB_REF_NAME=main >/dev/null || fail "dispatch was refused"
[ "$(cat "$work/out")" = "version=0.1.0" ] || fail "dispatch gave $(cat "$work/out")"

msg=$(run EVENT=push GITHUB_REF_NAME=ios-beta-v0.1.0) && fail "a Beta tag was accepted by the Expo prefix"
case "$msg" in *"does not start with v"*) ;; *) fail "wrong-prefix tag gave no clear error: $msg" ;; esac

msg=$(run EVENT=push GITHUB_REF_NAME=v2.2.7 TAG_PREFIX=ios-beta-v) && fail "an Expo tag was accepted by the Beta prefix"
case "$msg" in *"does not start with ios-beta-v"*) ;; *) fail "wrong-prefix tag gave no clear error: $msg" ;; esac

for bad in "1.0" "1.0.0-rc1" "1.0.0 --foo" "x\$(id)"; do
  msg=$(run EVENT=workflow_dispatch INPUT_VERSION="$bad") && fail "version '$bad' was accepted"
  case "$msg" in *"is not MAJOR.MINOR.PATCH"*) ;; *) fail "version '$bad' gave no clear error: $msg" ;; esac
done

msg=$(run EVENT=workflow_dispatch) && fail "dispatch with no version was accepted"
case "$msg" in *"INPUT_VERSION is not set"*) ;; *) fail "missing version gave no clear error: $msg" ;; esac

[ "$failures" -eq 0 ] || exit 1
echo "release-ios-version tests ok"
