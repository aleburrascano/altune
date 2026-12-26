#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/.." && pwd)
SCRIPT=$HERE/ios-reads-server.sh
parent=$(mktemp -d)
trap 'rm -rf "$parent"' EXIT
FAILURES=0
CONFIG=apps/ios/AltuneKit/Sources/AltuneAPI/openapi-generator-config.yaml
SPEC=apps/api/openapi.json

g() { git -C "$1" -c user.name=t -c user.email=t@t -c commit.gpgsign=false -c tag.gpgsign=false "${@:2}"; }

write_config() {
    local dir=$1
    shift
    mkdir -p "$dir/$(dirname "$CONFIG")"
    {
        printf 'generate:\n  - types\nfilter:\n  paths:\n'
        printf '    - %s\n' "$@"
        printf 'other: 1\n'
    } >"$dir/$CONFIG"
}

write_spec() {
    local dir=$1 paths='' p
    shift
    for p in "$@"; do paths="$paths\"$p\": {\"get\": {}},"; done
    mkdir -p "$dir/$(dirname "$SPEC")"
    printf '{"paths": {%s "/v1/health": {}}}\n' "$paths" >"$dir/$SPEC"
}

write_source() {
    local dir=$1 native=$2
    printf '{"apps": [{"bundleIdentifier": "com.altune.app", "versions": [{"version": "9.9.9"}]}%s]}\n' "$native" >"$dir/apps.json"
}

commit_all() {
    g "$1" add -A >/dev/null && g "$1" commit -q -m "$2" && g "$1" rev-parse HEAD
}

setup_case() {
    local native=$1
    REMOTE=$(mktemp -d -p "$parent")
    g "$REMOTE" init -q -b main
    write_config "$REMOTE" /auth/v1/token /v1/discovery/search /v1/discovery/lyrics
    commit_all "$REMOTE" "0.3.2" >/dev/null
    g "$REMOTE" tag ios-beta-v0.3.2
    write_config "$REMOTE" /auth/v1/token /v1/search /v1/playback/lyrics
    commit_all "$REMOTE" "0.4.0" >/dev/null
    g "$REMOTE" tag ios-beta-v0.4.0
    write_spec "$REMOTE" /auth/v1/token /v1/discovery/search /v1/discovery/lyrics /v1/search /v1/playback/lyrics
    BOTH=$(commit_all "$REMOTE" "both route sets")
    write_spec "$REMOTE" /auth/v1/token /v1/search /v1/playback/lyrics
    NEW_ONLY=$(commit_all "$REMOTE" "old routes deleted")
    g "$REMOTE" checkout -q --orphan altstore
    g "$REMOTE" rm -rqf .
    write_source "$REMOTE" "$native"
    commit_all "$REMOTE" "source" >/dev/null
    g "$REMOTE" checkout -q main
    LOCAL=$(mktemp -d -p "$parent")/altune
    git clone -q --no-tags --single-branch --branch main "$REMOTE" "$LOCAL"
}

run_check() {
    (cd "$LOCAL" && bash "$SCRIPT" "$@" >"$parent/out" 2>"$parent/err")
    echo $?
}

expect() {
    local name=$1 want=$2 got=$3
    if [ "$want" = "$got" ]; then
        echo "ok   $name"
    else
        echo "FAIL $name: want $want, got $got"
        FAILURES=$((FAILURES + 1))
    fi
}

NATIVE_032=', {"bundleIdentifier": "com.altune.app.native", "versions": [{"version": "0.3.2"}, {"version": "0.3.1"}]}'
NATIVE_040=', {"bundleIdentifier": "com.altune.app.native", "versions": [{"version": "0.4.0"}, {"version": "0.3.2"}]}'

setup_case "$NATIVE_032"
expect "0.3.2 is newest and the server serves both route sets: it passes" 0 "$(run_check "$BOTH")"

setup_case "$NATIVE_032"
code=$(run_check "$NEW_ONLY")
expect "0.3.2 is newest and the old routes are gone: it fails" 1 "$code"
expect "the failure names /v1/discovery/search" yes "$(grep -q '/v1/discovery/search' "$parent/err" && echo yes || echo no)"
expect "the failure names /v1/discovery/lyrics" yes "$(grep -q '/v1/discovery/lyrics' "$parent/err" && echo yes || echo no)"
expect "the failure names no path the server still serves" no "$(grep -q '/auth/v1/token' "$parent/err" && echo yes || echo no)"

setup_case "$NATIVE_040"
expect "0.4.0 is listed first, so its filter is the one checked: it passes" 0 "$(run_check "$NEW_ONLY")"

setup_case ''
expect "the source lists no native app: it cannot tell, and stops" 3 "$(run_check "$BOTH")"

setup_case ', {"bundleIdentifier": "com.altune.app.native", "versions": [{"version": "0.5.0"}]}'
expect "the newest version has no tag: it cannot tell, and stops" 3 "$(run_check "$BOTH")"

setup_case "$NATIVE_032"
expect "no sha is a usage error" 2 "$(run_check)"

[ "$FAILURES" -eq 0 ] || { echo "$FAILURES failure(s)"; exit 1; }
echo "all passed"
