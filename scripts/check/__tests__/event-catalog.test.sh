#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/event-catalog.mjs
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0
SCREEN_JSON='{"name": "search", "route": "/search", "access": "signed_in", "platforms": ["web", "ios"]}'

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

event_json() {
  local name=$1 status=$2 senders=$3 reason=${4:-} channel=${5:-discovery}
  local extra=""
  [ -z "$reason" ] || extra="\"senderReason\": \"$reason\","
  printf '{"name": "%s", "channel": "%s", "status": "%s", "senders": %s, %s "aliases": [], "meaning": "Something happened.", "fields": {}, "example": {}}' \
    "$name" "$channel" "$status" "$senders" "$extra"
}

new_tree() {
  local root=$work/$1
  mkdir -p "$root/spec/events" "$root/spec/cases/telemetry" "$root/apps/web/src/features" "$root/apps/web/src/__tests__" \
    "$root/apps/ios/Altune/Screens" "$root/apps/ios/AltuneKit/Sources/Kit"
  printf '{"idKinds": {}, "screens": [%s], "events": [%s]}\n' "$SCREEN_JSON" "$2" >"$root/spec/events/catalog.json"
  printf '{"wire": [{"expect": {"type": "%s"}}]}\n' "$3" >"$root/spec/cases/telemetry/events.json"
  echo "$root"
}

web_source() { printf '%s\n' "$2" >"$1/apps/web/src/features/send.ts"; }
ios_source() { printf '%s\n' "$2" >"$1/apps/ios/AltuneKit/Sources/Kit/Send.swift"; }
telemetry_source() {
  mkdir -p "$1/apps/ios/AltuneKit/Sources/AltuneTelemetry/Core"
  printf '%s\n' "$2" >"$1/apps/ios/AltuneKit/Sources/AltuneTelemetry/Core/Built.swift"
}

expect() {
  local want=$1 desc=$2 root=$3 pattern=$4 out code=0
  out=$(node "$script" "$root" 2>&1) || code=$?
  [ "$code" = "$want" ] || { fail "$desc: want exit $want, got $code: $out"; return; }
  [ -z "$pattern" ] || grep -qF -- "$pattern" <<<"$out" || fail "$desc: output lacks '$pattern': $out"
}

both='{"web": "outbox", "ios": "outbox"}'
web_only='{"web": "outbox"}'
both_api='{"web": "api", "ios": "api"}'

root=$(new_tree ok "$(event_json library_add live "$both")" library_add)
web_source "$root" "send(buildLibraryAdd(payload));"
ios_source "$root" "record(ClientEvent.buildLibraryAdd(payload: body))"
expect 0 "a live outbox event sent by both builders and shown in a case passes" "$root" "1 events match"

root=$(new_tree journey-ok "$(event_json library_add live "$both")" library_add)
web_source "$root" "const started = beginLibraryAdd(telemetry.journeyEnv); endLibraryAdd(started.journey);"
ios_source "$root" "record(ClientEvent.continueLibraryAdd(journey, env))"
expect 0 "a live outbox event sent by a journey builder passes" "$root" "1 events match"

root=$(new_tree api-ok "$(event_json wrong_album live "$both_api")" wrong_album)
web_source "$root" "const body: Schemas['DiscoveryEventRequest'] = buildWrongAlbum(payload);"
ios_source "$root" "let body = Wire.DiscoveryEventRequest(_type: .wrongAlbum)"
expect 0 "an api event sent with the generated request type passes" "$root" ""

root=$(new_tree api-untyped-ios "$(event_json wrong_album live "$both_api")" wrong_album)
web_source "$root" "const body: Schemas['DiscoveryEventRequest'] = buildWrongAlbum(payload);"
ios_source "$root" "let body = Other.Request(_type: .wrongAlbum)"
expect 1 "an iOS api event not typed with the generated request fails" "$root" "wrong_album has the api transport on ios"

root=$(new_tree api-untyped-web "$(event_json wrong_album live "$both_api")" wrong_album)
web_source "$root" "send(buildWrongAlbum(payload));"
ios_source "$root" "let body = Wire.DiscoveryEventRequest(_type: .wrongAlbum)"
expect 1 "a web api event not typed with the generated request fails" "$root" "wrong_album has the api transport on web"

root=$(new_tree api-wrong-schema "$(event_json play_start live "$both_api" "" operational)" play_start)
web_source "$root" "const body: Schemas['DiscoveryEventRequest'] = buildPlayStart(payload);"
ios_source "$root" "let body = Wire.ClientEventRequest(_type: .playStart)"
expect 1 "a request type of the wrong channel does not count" "$root" "play_start has the api transport on web"

root=$(new_tree outbox-by-api "$(event_json library_add live "$both")" library_add)
web_source "$root" "send(buildLibraryAdd(payload));"
ios_source "$root" "let body = Wire.DiscoveryEventRequest(_type: .libraryAdd)"
expect 1 "an outbox event that iOS sends through the API client fails" "$root" "library_add is live with the outbox transport on ios"

root=$(new_tree no-ios "$(event_json library_add live "$both")" library_add)
web_source "$root" "send(buildLibraryAdd(payload));"
expect 1 "a live event that a listed sender never sends fails" "$root" "library_add is live with the outbox transport on ios"

root=$(new_tree one-platform "$(event_json library_add live "$web_only" 'iOS has no such screen')" library_add)
web_source "$root" "send(buildLibraryAdd(payload));"
expect 0 "a live event on one platform passes when the other does not send it" "$root" ""

root=$(new_tree unlisted "$(event_json library_add live "$web_only" 'iOS has no such screen')" library_add)
web_source "$root" "send(buildLibraryAdd(payload));"
ios_source "$root" "record(ClientEvent.buildLibraryAdd(payload: body))"
expect 1 "a platform that sends an event it is not listed for fails" "$root" "does not list ios as a sender, but ios code sends it"

root=$(new_tree planned-sent "$(event_json failure_shown planned '{}')" library_add)
web_source "$root" "send(buildFailureShown(payload));"
expect 1 "a planned event that is sent fails, since it must lose the mark" "$root" "failure_shown is planned, but web code sends it"

root=$(new_tree planned-quiet "$(event_json failure_shown planned '{}')" library_add)
expect 0 "a planned event that nobody sends passes" "$root" ""

expo_only='{"expo": "outbox"}'
root=$(new_tree planned-expo "$(event_json failure_shown planned "$expo_only")" library_add)
mkdir -p "$root/apps/expo/src"
printf '%s\n' "recordEvent({ type: 'failure_shown' });" >"$root/apps/expo/src/send.ts"
expect 0 "a planned event Expo sends passes with expo as its sender" "$root" ""

root=$(new_tree planned-expo-unsent "$(event_json failure_shown planned "$expo_only")" library_add)
mkdir -p "$root/apps/expo/src"
printf '%s\n' "recordEvent({ type: 'other' });" >"$root/apps/expo/src/send.ts"
expect 1 "a planned event Expo does not send fails with expo as its sender" "$root" "failure_shown is planned and lists expo as a sender, but no Expo source names it"

root=$(new_tree planned-expo-gone "$(event_json failure_shown planned "$expo_only")" library_add)
expect 0 "the expo sender check is skipped once apps/expo is deleted" "$root" ""

root=$(new_tree legacy-sent "$(event_json download_ui legacy "$expo_only")" library_add)
ios_source "$root" "record(ClientEvent.buildDownloadUi(payload: body))"
expect 1 "a legacy event that iOS sends fails" "$root" "download_ui is legacy, but ios code sends it; a legacy event has no web or iOS sender"

root=$(new_tree hand-built "$(event_json library_add live "$both")" library_add)
web_source "$root" "send(buildLibraryAdd(payload));"
ios_source "$root" "record(ClientEvent.buildLibraryAdd(payload: body))"
telemetry_source "$root" "record(ClientEvent(type: .libraryAdd, payload: body))"
expect 1 "an event built by hand inside the telemetry module fails even when its builder is also called" "$root" "builds a ClientEvent by hand"

root=$(new_tree hand-built-multiline "$(event_json library_add live "$both")" library_add)
web_source "$root" "send(buildLibraryAdd(payload));"
ios_source "$root" "record(ClientEvent.buildLibraryAdd(payload: body))"
telemetry_source "$root" "let other = ClientEvent(
    type: kind,
    payload: body)"
expect 1 "a hand-built event with a type held in a variable fails" "$root" "builds a ClientEvent by hand"

root=$(new_tree hand-built-init "$(event_json library_add live "$both")" library_add)
web_source "$root" "send(buildLibraryAdd(payload));"
ios_source "$root" "record(ClientEvent.buildLibraryAdd(payload: body))"
telemetry_source "$root" "let other = ClientEvent.init(type: .libraryAdd)"
expect 1 "a hand-built event spelled with init fails" "$root" "builds a ClientEvent by hand"

root=$(new_tree hand-built-inferred "$(event_json library_add live "$both")" library_add)
web_source "$root" "send(buildLibraryAdd(payload));"
ios_source "$root" "record(ClientEvent.buildLibraryAdd(payload: body))"
telemetry_source "$root" "let other: ClientEvent = .init(type: .libraryAdd)"
expect 1 "a hand-built event with an inferred type fails" "$root" "builds a ClientEvent by hand"

root=$(new_tree hand-built-outside "$(event_json library_add live "$both")" library_add)
web_source "$root" "send(buildLibraryAdd(payload));
const event = { type: 'library_add', payload };"
ios_source "$root" "record(ClientEvent.buildLibraryAdd(payload: body))
record(ClientEvent(type: .libraryAdd, payload: body))"
expect 0 "outside the telemetry module the compilers refuse a hand-built event, so the check leaves it to them" "$root" ""

root=$(new_tree test-only "$(event_json library_add live "$both")" library_add)
printf '%s\n' "send(buildLibraryAdd(payload));" >"$root/apps/web/src/__tests__/send.test.ts"
ios_source "$root" "record(ClientEvent.buildLibraryAdd(payload: body))"
expect 1 "a send only in a test does not count" "$root" "library_add is live with the outbox transport on web"

root=$(new_tree generated-only "$(event_json library_add live "$both")" library_add)
mkdir -p "$root/apps/web/src/generated"
printf '%s\n' "export function buildLibraryAdd() {}" >"$root/apps/web/src/generated/events.generated.ts"
ios_source "$root" "record(ClientEvent.buildLibraryAdd(payload: body))"
expect 1 "the generated builder itself does not count as a send" "$root" "library_add is live with the outbox transport on web"

root=$(new_tree not-cased "$(event_json library_add live "$both")" skip)
web_source "$root" "send(buildLibraryAdd(payload));"
ios_source "$root" "record(ClientEvent.buildLibraryAdd(payload: body))"
expect 1 "a live event no case expects fails" "$root" "no expect in spec/cases/telemetry names it"

root=$(new_tree outside-expect "$(event_json library_add live "$both")" skip)
printf '{"wire": [{"event": {"type": "library_add"}, "expect": {"type": "skip"}}]}\n' >"$root/spec/cases/telemetry/events.json"
web_source "$root" "send(buildLibraryAdd(payload));"
ios_source "$root" "record(ClientEvent.buildLibraryAdd(payload: body))"
expect 1 "a name only in the input of a case does not show the event" "$root" "no expect in spec/cases/telemetry names it"

with_field() {
  local root=$1 payload=$2
  printf '{"idKinds": {}, "screens": [%s], "events": [{"name": "skip", "channel": "discovery", "status": "live", "senders": %s, "aliases": [], "meaning": "Moved on.", "fields": {"dwell_ms": {"type": "integer", "minimum": 0, "maximum": 1000}}, "example": {}}]}\n' "$SCREEN_JSON" "$both" >"$root/spec/events/catalog.json"
  printf '{"wire": [{"expect": {"type": "skip", "payload": %s}}]}\n' "$payload" >"$root/spec/cases/telemetry/events.json"
  web_source "$root" "send(buildSkip(payload));"
  ios_source "$root" "record(ClientEvent.buildSkip(payload: body))"
}

root=$(new_tree case-ok "" skip)
with_field "$root" '{"dwell_ms": 40, "correlation_id": "c1"}'
expect 0 "a case payload with declared fields of the right type passes" "$root" ""

root=$(new_tree case-undeclared "" skip)
with_field "$root" '{"dwell_ms": 40, "title": "First Light"}'
expect 1 "a case payload holding an undeclared field fails" "$root" 'skip payload holds "title", which the catalog does not declare'

root=$(new_tree case-wrong-type "" skip)
with_field "$root" '{"dwell_ms": "40"}'
expect 1 "a case payload with a field of the wrong type fails" "$root" "skip payload.dwell_ms"

root=$(new_tree case-over-bound "" skip)
with_field "$root" '{"dwell_ms": 1001}'
expect 1 "a case payload over a declared bound fails" "$root" "skip payload.dwell_ms"

root=$(new_tree bad-catalog '{"name": "x"}' library_add)
expect 2 "an invalid catalog could not be checked" "$root" "is not valid"

root=$(new_tree old-senders "$(event_json library_add live '["web", "ios"]')" library_add)
expect 2 "senders as a list of platforms without a transport is refused" "$root" "must map a sender"

root=$(new_tree no-cases "$(event_json library_add live "$both")" library_add)
rm "$root/spec/cases/telemetry/events.json"
expect 2 "a tree with no case files could not be checked" "$root" "holds no .json file"

server_only='{"server": "pipeline"}'
SERVER_DIR=apps/api/download/internal/service

root=$(new_tree server-ok "$(event_json grade_written live "$server_only" "" operational)" library_add)
mkdir -p "$root/$SERVER_DIR"
printf '%s\n' 'const gradeWritten = "grade_written"' >"$root/$SERVER_DIR/facts.go"
expect 0 "a live server event named by the pipeline needs no web, iOS or shared case" "$root" ""

root=$(new_tree server-unnamed "$(event_json grade_written live "$server_only" "" operational)" library_add)
mkdir -p "$root/$SERVER_DIR"
printf '%s\n' 'const other = "other_event"' >"$root/$SERVER_DIR/facts.go"
expect 1 "a live server event no pipeline code names fails" "$root" "grade_written lists the server as its sender, but no Go code"

root=$(new_tree server-test-only "$(event_json grade_written live "$server_only" "" operational)" library_add)
mkdir -p "$root/$SERVER_DIR"
printf '%s\n' 'const gradeWritten = "grade_written"' >"$root/$SERVER_DIR/facts_test.go"
expect 1 "a server event named only by a test fails" "$root" "grade_written lists the server as its sender"

[ "$failures" = 0 ] || { echo "event-catalog tests: $failures failed"; exit 1; }
echo "event-catalog tests ok"
