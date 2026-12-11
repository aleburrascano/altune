#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/event-catalog.mjs
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

event_json() {
  local name=$1 status=$2 senders=$3 reason=${4:-}
  local extra=""
  [ -z "$reason" ] || extra="\"senderReason\": \"$reason\","
  printf '{"name": "%s", "channel": "discovery", "status": "%s", "senders": %s, %s "aliases": [], "meaning": "Something happened.", "fields": {}, "example": {}}' \
    "$name" "$status" "$senders" "$extra"
}

new_tree() {
  local root=$work/$1
  mkdir -p "$root/spec/events" "$root/spec/cases/telemetry" "$root/apps/web/src/features" "$root/apps/web/src/__tests__" \
    "$root/apps/ios/Altune/Screens" "$root/apps/ios/AltuneKit/Sources/Kit"
  printf '{"idKinds": {}, "events": [%s]}\n' "$2" >"$root/spec/events/catalog.json"
  printf '{"wire": [{"expect": {"type": "%s"}}]}\n' "$3" >"$root/spec/cases/telemetry/events.json"
  echo "$root"
}

web_source() { printf '%s\n' "$2" >"$1/apps/web/src/features/send.ts"; }
ios_source() { printf '%s\n' "$2" >"$1/apps/ios/AltuneKit/Sources/Kit/Send.swift"; }

expect() {
  local want=$1 desc=$2 root=$3 pattern=$4 out code=0
  out=$(node "$script" "$root" 2>&1) || code=$?
  [ "$code" = "$want" ] || { fail "$desc: want exit $want, got $code: $out"; return; }
  [ -z "$pattern" ] || grep -qF -- "$pattern" <<<"$out" || fail "$desc: output lacks '$pattern': $out"
}

both='["web", "ios"]'

root=$(new_tree ok "$(event_json library_add live "$both")" library_add)
web_source "$root" "send(buildLibraryAdd(payload));"
ios_source "$root" "record(ClientEvent.buildLibraryAdd(payload: body))"
expect 0 "a live event sent by both and shown in a case passes" "$root" "1 events match"

root=$(new_tree ios-type "$(event_json library_add live "$both")" library_add)
web_source "$root" "send(buildLibraryAdd(payload));"
ios_source "$root" "let body = Wire.Request(_type: .libraryAdd)"
expect 0 "an OpenAPI _type counts as an iOS send" "$root" ""

root=$(new_tree no-ios "$(event_json library_add live "$both")" library_add)
web_source "$root" "send(buildLibraryAdd(payload));"
expect 1 "a live event that a listed sender never sends fails" "$root" "library_add is live and lists ios as a sender"

root=$(new_tree one-platform "$(event_json library_add live '["web"]' 'iOS has no such screen')" library_add)
web_source "$root" "send(buildLibraryAdd(payload));"
expect 0 "a live event on one platform passes when the other does not send it" "$root" ""

root=$(new_tree unlisted "$(event_json library_add live '["web"]' 'iOS has no such screen')" library_add)
web_source "$root" "send(buildLibraryAdd(payload));"
ios_source "$root" "record(ClientEvent(type: .libraryAdd, payload: body))"
expect 1 "a platform that sends an event it is not listed for fails" "$root" "does not list ios as a sender, but ios code sends it"

root=$(new_tree planned-sent "$(event_json failure_shown planned "$both")" library_add)
web_source "$root" "send(buildFailureShown(payload));"
expect 1 "a planned event that is sent fails, since it must lose the mark" "$root" "failure_shown is planned, but web code sends it"

root=$(new_tree planned-quiet "$(event_json failure_shown planned "$both")" library_add)
expect 0 "a planned event that nobody sends passes" "$root" ""

root=$(new_tree legacy-sent "$(event_json download_ui legacy '[]')" library_add)
ios_source "$root" "record(ClientEvent(
    type: .downloadUi,
    payload: body))"
expect 1 "a legacy event that iOS sends fails" "$root" "download_ui is legacy, but ios code sends it; a legacy event has no web or iOS sender"

root=$(new_tree test-only "$(event_json library_add live "$both")" library_add)
printf '%s\n' "send(buildLibraryAdd(payload));" >"$root/apps/web/src/__tests__/send.test.ts"
ios_source "$root" "record(ClientEvent.buildLibraryAdd(payload: body))"
expect 1 "a send only in a test does not count" "$root" "web code never sends it"

root=$(new_tree generated-only "$(event_json library_add live "$both")" library_add)
mkdir -p "$root/apps/web/src/generated"
printf '%s\n' "export function buildLibraryAdd() {}" >"$root/apps/web/src/generated/events.generated.ts"
ios_source "$root" "record(ClientEvent.buildLibraryAdd(payload: body))"
expect 1 "the generated builder itself does not count as a send" "$root" "web code never sends it"

root=$(new_tree not-cased "$(event_json library_add live "$both")" skip)
web_source "$root" "send(buildLibraryAdd(payload));"
ios_source "$root" "record(ClientEvent.buildLibraryAdd(payload: body))"
expect 1 "a live event no case expects fails" "$root" "no expect in spec/cases/telemetry names it"

root=$(new_tree outside-expect "$(event_json library_add live "$both")" skip)
printf '{"wire": [{"event": {"type": "library_add"}, "expect": {"type": "skip"}}]}\n' >"$root/spec/cases/telemetry/events.json"
web_source "$root" "send(buildLibraryAdd(payload));"
ios_source "$root" "record(ClientEvent.buildLibraryAdd(payload: body))"
expect 1 "a name only in the input of a case does not show the event" "$root" "no expect in spec/cases/telemetry names it"

root=$(new_tree bad-catalog '{"name": "x"}' library_add)
expect 2 "an invalid catalog could not be checked" "$root" "is not valid"

root=$(new_tree no-cases "$(event_json library_add live "$both")" library_add)
rm "$root/spec/cases/telemetry/events.json"
expect 2 "a tree with no case files could not be checked" "$root" "holds no .json file"

[ "$failures" = 0 ] || { echo "event-catalog tests: $failures failed"; exit 1; }
echo "event-catalog tests ok"
