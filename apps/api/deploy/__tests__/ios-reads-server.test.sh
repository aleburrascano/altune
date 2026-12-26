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

write_config_text() {
    mkdir -p "$1/$(dirname "$CONFIG")"
    printf '%s' "$2" >"$1/$CONFIG"
}

config_text() {
    printf 'generate:\n  - types\nfilter:\n  paths:\n'
    printf '    - %s\n' "$@"
    printf 'other: 1\n'
}

write_spec() {
    local dir=$1 paths='' p
    shift
    for p in "$@"; do paths="$paths\"$p\": {\"get\": {}},"; done
    mkdir -p "$dir/$(dirname "$SPEC")"
    printf '{"paths": {%s "/v1/health": {}}}\n' "$paths" >"$dir/$SPEC"
}

source_text() {
    printf '{"apps": [{"bundleIdentifier": "com.altune.app", "versions": [{"version": "9.9.9"}]}%s]}\n' "$1"
}

commit_all() {
    g "$1" add -A >/dev/null && g "$1" commit -q -m "$2" && g "$1" rev-parse HEAD
}

OLD_CONFIG=$(config_text /auth/v1/token /v1/discovery/search /v1/discovery/lyrics)

setup_case() {
    local source=$1 old_config=${2:-$OLD_CONFIG}
    REMOTE=$(mktemp -d -p "$parent")
    g "$REMOTE" init -q -b main
    write_config_text "$REMOTE" "$old_config"
    NO_SPEC=$(commit_all "$REMOTE" "0.3.2")
    g "$REMOTE" tag ios-beta-v0.3.2
    write_config_text "$REMOTE" "$(config_text /auth/v1/token /v1/search /v1/playback/lyrics)"
    commit_all "$REMOTE" "0.4.0" >/dev/null
    g "$REMOTE" tag ios-beta-v0.4.0
    write_spec "$REMOTE" /auth/v1/token /v1/discovery/search /v1/discovery/lyrics /v1/search /v1/playback/lyrics
    BOTH=$(commit_all "$REMOTE" "both route sets")
    write_spec "$REMOTE" /auth/v1/token /v1/search /v1/playback/lyrics
    NEW_ONLY=$(commit_all "$REMOTE" "old routes deleted")
    printf 'not json {\n' >"$REMOTE/$SPEC"
    BROKEN_SPEC=$(commit_all "$REMOTE" "a spec that is not JSON")
    g "$REMOTE" checkout -q --orphan altstore
    g "$REMOTE" rm -rqf .
    printf '%s' "$source" >"$REMOTE/apps.json"
    commit_all "$REMOTE" "source" >/dev/null
    g "$REMOTE" checkout -q main
    LOCAL=$(mktemp -d -p "$parent")/altune
    git clone -q --no-tags --single-branch --branch main "$REMOTE" "$LOCAL"
}

run_check() {
    (cd "$LOCAL" && bash "$SCRIPT" "$@" >"$parent/out" 2>"$parent/err")
    echo $?
}

run_from() {
    local remote=$1
    shift
    (cd "$LOCAL" && IOS_READS_REMOTE=$remote bash "$SCRIPT" "$@" >"$parent/out" 2>"$parent/err")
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

said() {
    grep -qF -- "$1" "$parent/err" && echo yes || echo no
}

SOURCE_032=$(source_text ', {"bundleIdentifier": "com.altune.app.native", "versions": [{"version": "0.3.2"}, {"version": "0.3.1"}]}')
SOURCE_040=$(source_text ', {"bundleIdentifier": "com.altune.app.native", "versions": [{"version": "0.4.0"}, {"version": "0.3.2"}]}')

setup_case "$SOURCE_032"
expect "0.3.2 is newest and the server serves both route sets: it passes" 0 "$(run_check "$BOTH")"

setup_case "$SOURCE_032"
code=$(run_check "$NEW_ONLY")
expect "0.3.2 is newest and the old routes are gone: it fails" 1 "$code"
expect "the failure names /v1/discovery/search" yes "$(said /v1/discovery/search)"
expect "the failure names /v1/discovery/lyrics" yes "$(said /v1/discovery/lyrics)"
expect "the failure names no path the server still serves" no "$(said /auth/v1/token)"

setup_case "$SOURCE_040"
expect "0.4.0 is listed first, so its filter is the one checked: it passes" 0 "$(run_check "$NEW_ONLY")"

setup_case "$SOURCE_032"
expect "a remote named by its URL is read as origin is: it passes" 0 "$(run_from "file://$REMOTE" "$BOTH")"
expect "a remote named by its URL still finds the missing paths" 1 "$(run_from "file://$REMOTE" "$NEW_ONLY")"

setup_case "$(source_text '')"
expect "the source lists no native app: it cannot tell, and stops" 3 "$(run_check "$BOTH")"

setup_case "$(source_text ', {"bundleIdentifier": "com.altune.app.native", "versions": [{"version": "0.5.0"}]}')"
expect "the newest version has no tag: it cannot tell, and stops" 3 "$(run_check "$BOTH")"

setup_case "$SOURCE_032"
expect "the remote cannot be reached: it cannot tell, and stops" 3 "$(run_from "$parent/no-such-remote" "$BOTH")"
expect "the stop says the fetch failed" yes "$(said 'could not be fetched')"

setup_case 'not json {'
expect "apps.json is not JSON: it cannot tell, and stops" 3 "$(run_check "$BOTH")"
expect "the stop says apps.json is not JSON" yes "$(said 'is not JSON')"

setup_case "$SOURCE_032" "$(printf 'generate:\n  - types\nfilter:\n  paths:\nother: 1\n')"
expect "the tag's filter lists no paths: it cannot tell, and stops" 3 "$(run_check "$BOTH")"
expect "the stop says the filter lists no paths" yes "$(said 'lists no filter paths')"

setup_case "$SOURCE_032" "$(printf 'filter:\n  paths:\n    - /auth/v1/token\n\n    - /v1/discovery/search\n')"
expect "a blank line inside the tag's path list stops, so no path is left out" 3 "$(run_check "$NEW_ONLY")"

setup_case "$SOURCE_032" "$(printf 'filter:\n  paths:\n    - /auth/v1/token\n    # old\n    - /v1/discovery/search\n')"
expect "a comment inside the tag's path list stops, so no path is left out" 3 "$(run_check "$NEW_ONLY")"
expect "the stop says the path list cannot be read whole" yes "$(said 'cannot be read whole')"

setup_case "$SOURCE_032" "$(printf 'filter:\n  paths:\n    - /auth/v1/token extra\n    - /v1/search\n')"
expect "a path item with a word after its path stops, so no path is read wrong" 3 "$(run_check "$BOTH")"
expect "the stop names the item it cannot read" yes "$(said 'cannot be read whole')"

setup_case "$SOURCE_032" "$(printf 'filter:\n  paths:\n    - /auth/v1/token\n    - \n    - /v1/search\n')"
expect "an empty path item stops, so no path is left out" 3 "$(run_check "$BOTH")"

setup_case "$SOURCE_032"
expect "the sha has no openapi.json: it cannot tell, and stops" 3 "$(run_check "$NO_SPEC")"
expect "the stop says the sha has no spec" yes "$(said "has no $SPEC")"

setup_case "$SOURCE_032"
expect "the sha's openapi.json is not JSON: it cannot tell, and stops" 3 "$(run_check "$BROKEN_SPEC")"
expect "the stop says the spec is not JSON" yes "$(said "$SPEC is not JSON")"

setup_case "$SOURCE_032"
expect "no sha is a usage error" 2 "$(run_check)"

[ "$FAILURES" -eq 0 ] || { echo "$FAILURES failure(s)"; exit 1; }
echo "all passed"
