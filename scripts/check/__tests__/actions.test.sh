#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/actions.mjs
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0
SCREEN_JSON='{"name": "sign_in", "route": "/sign-in", "access": "signed_out", "platforms": ["web", "ios"]}'
PERFORMED_FIELD='{"type": "enum", "from": "actions", "required": true}'

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

event_json() {
  local name=$1 status=$2 senders=$3 fields=${4:-} example=${5:-}
  printf '{"name": "%s", "channel": "operational", "status": "%s", "senders": %s, "aliases": [], "meaning": "Something happened.", "fields": {%s}, "example": {%s}}' \
    "$name" "$status" "$senders" "$fields" "$example"
}

new_tree() {
  local root=$work/$1
  local events
  events="$(event_json signin_submitted planned '{}'),$(event_json user_action legacy '{"expo": "outbox"}')"
  [ "${2:-performed}" = "none" ] || events="$events,$(event_json action_performed planned '{}' "\"action\": $PERFORMED_FIELD" '"action": "x"')"
  mkdir -p "$root/spec/events" "$root/spec/features"
  printf '{"idKinds": {}, "screens": [%s], "events": [%s]}\n' "$SCREEN_JSON" "$events" >"$root/spec/events/catalog.json"
  echo "$root"
}

feature() {
  printf '{"says": "x", "code": {}, "actions": [%s]}\n' "$3" >"$1/spec/features/$2.json"
}

action() {
  printf '{"id": "%s", "screen": "%s", "event": "%s"}' "$1" "$2" "$3"
}

expect() {
  local want=$1 desc=$2 pattern=$3 root=$4 out code=0
  out=$(node "$script" "$root" 2>&1) || code=$?
  [ "$code" = "$want" ] || { fail "$desc: want exit $want, got $code: $out"; return; }
  [ -z "$pattern" ] || grep -qF -- "$pattern" <<<"$out" || fail "$desc: output lacks '$pattern': $out"
}

root=$(new_tree ok)
feature "$root" sign-in "$(action sign-in.form.submit sign_in signin_submitted)"
expect 0 "an action that names a screen and an event passes" "1 actions" "$root"

root=$(new_tree empty)
expect 0 "a catalog with no action passes" "0 actions" "$root"

root=$(new_tree unknown-event)
feature "$root" sign-in "$(action sign-in.form.submit sign_in no_such_event)"
expect 1 "an action with an unknown event fails" "the event no_such_event is not in" "$root"

root=$(new_tree legacy-event)
feature "$root" sign-in "$(action sign-in.form.submit sign_in user_action)"
expect 1 "an action with a legacy event fails" "is legacy" "$root"

root=$(new_tree unknown-screen)
feature "$root" sign-in "$(action sign-in.form.submit nowhere signin_submitted)"
expect 1 "an action with an unknown screen fails" "the screen nowhere is not in" "$root"

root=$(new_tree twice)
feature "$root" sign-in "$(action sign-in.form.submit sign_in signin_submitted)"
feature "$root" other "$(action sign-in.form.submit sign_in signin_submitted)"
expect 1 "an id declared in two features fails" "is already declared in spec/features/other.json" "$root"

root=$(new_tree no-performed none)
expect 1 "a catalog without action_performed fails" "action_performed must exist" "$root"

root=$(new_tree broken)
printf '{' >"$root/spec/features/bad.json"
expect 2 "a feature file that is not JSON is an unreadable tree" "is not valid JSON" "$root"

if [ "$failures" -gt 0 ]; then
  echo "$failures failure(s)"
  exit 1
fi
echo "actions: all cases passed"
