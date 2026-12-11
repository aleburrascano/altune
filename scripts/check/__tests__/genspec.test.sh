#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$(cd ../spec && pwd)/genspec.mjs
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0
counter=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

event() {
  local name=$1 channel=$2 status=$3 senders=$4 extra=${5:-} fields=${6:-} example=${7:-}
  printf '{"name":"%s","channel":"%s","status":"%s","senders":%s,"requiresEventId":false,"aliases":[],"meaning":"One line.","fields":{%s},"example":{%s}%s}' \
    "$name" "$channel" "$status" "$senders" "$fields" "$example" "$extra"
}

tree() {
  counter=$((counter + 1))
  local root=$work/t$counter
  mkdir -p "$root/spec/events"
  printf '%s\n' "$2" >"$root/spec/events/catalog.json"
  echo "$root"
}

catalog() {
  printf '{"idKinds":{"track_id":{"maxLength":64}},"events":[%s]}' "$1"
}

expect() {
  local want=$1 desc=$2 pattern=$3
  shift 3
  local out code=0
  out=$(node "$script" "$@" 2>&1) || code=$?
  [ "$code" = "$want" ] || { fail "$desc: want exit $want, got $code: $out"; return; }
  [ -z "$pattern" ] || grep -qF -- "$pattern" <<<"$out" || fail "$desc: output lacks '$pattern': $out"
}

good=$(catalog "$(event screen_view operational live '["web","ios"]'),$(event results_shown discovery live '["web","ios"]')")
root=$(tree good "$good")
expect 0 "a valid catalog is generated" "wrote apps/api/platform/monitoring/internal/domain/event_types.generated.go" "$root"
expect 0 "a second generation finds every file current" "were already current" "$root"
expect 0 "--check passes on fresh files" "match spec/" --check "$root"
printf '%s\n' "package domain" >"$root/apps/api/search/internal/domain/event_types.generated.go"
expect 1 "--check fails on a file that was edited" "event_types.generated.go differs from a fresh generation" --check "$root"
if grep -q 'results_shown' "$root/apps/api/platform/monitoring/internal/domain/event_types.generated.go"; then fail "a discovery event leaked into the operational file"; fi

root=$(tree empty "$good")
rm "$root/spec/events/catalog.json"
expect 1 "a missing catalog fails" "spec/events/catalog.json: is missing" "$root"

root=$(tree json "not json")
expect 1 "invalid JSON fails" "is not valid JSON" "$root"

expect 2 "an unknown option is a usage error" "usage:" --nope

root=$(tree unknown "$(catalog "$(event screen_view operational live '["web","ios"]' ',"owner":"x"')")")
expect 1 "an unknown event key fails, naming the key" 'unknown field "owner"' "$root"

root=$(tree free "$(catalog "$(event client_error operational live '["web","ios"]' '' '"title":{"type":"string"}')")")
expect 1 "a free-text field is rejected" "would carry free text" "$root"

root=$(tree diag-elsewhere "$(catalog "$(event screen_view operational live '["web","ios"]' '' '"note":{"type":"diagnostic","maxLength":10}')")")
expect 1 "a diagnostic field outside client_error is rejected" "a diagnostic field is allowed only on client_error" "$root"

root=$(tree diag-ok "$(catalog "$(event client_error operational live '["web","ios"]' '' '"message":{"type":"diagnostic","maxLength":500,"required":true}' '"message":"boom"')")")
expect 0 "a diagnostic field on client_error is accepted" "" "$root"

root=$(tree diag-long "$(catalog "$(event client_error operational live '["web","ios"]' '' '"message":{"type":"diagnostic","maxLength":99999}')")")
expect 1 "a diagnostic without a sane cap is rejected" "message.maxLength" "$root"

root=$(tree enum-empty "$(catalog "$(event screen_view operational live '["web","ios"]' '' '"source":{"type":"enum","values":[]}')")")
expect 1 "an enum without values is rejected" "must list its allowed values" "$root"

root=$(tree enum-space "$(catalog "$(event screen_view operational live '["web","ios"]' '' '"source":{"type":"enum","values":["a b"]}')")")
expect 1 "an enum value with a space is rejected" "no space" "$root"

root=$(tree int-range "$(catalog "$(event screen_view operational live '["web","ios"]' '' '"count":{"type":"integer","minimum":0}')")")
expect 1 "an integer without a maximum is rejected" "count.maximum" "$root"

root=$(tree id-unknown "$(catalog "$(event screen_view operational live '["web","ios"]' '' '"item":{"type":"id","id":"release_id"}')")")
expect 1 "an id of an undeclared kind is rejected" '"release_id" is not declared in idKinds' "$root"

root=$(tree id-ok "$(catalog "$(event screen_view operational live '["web","ios"]' '' '"item":{"type":"id","id":"track_id","required":true}' '"item":"t-1"')")")
expect 0 "an id of a declared kind is accepted" "" "$root"

root=$(tree id-bad-example "$(catalog "$(event screen_view operational live '["web","ios"]' '' '"item":{"type":"id","id":"track_id"}' '"item":"two words"')")")
expect 1 "an example id with a space is rejected" "must be an id" "$root"

root=$(tree example-missing "$(catalog "$(event screen_view operational live '["web","ios"]' '' '"item":{"type":"id","id":"track_id","required":true}')")")
expect 1 "an example without a required field is rejected" 'missing the required field "item"' "$root"

root=$(tree example-extra "$(catalog "$(event screen_view operational live '["web","ios"]' '' '' '"item":"t-1"')")")
expect 1 "an example with an undeclared field is rejected" "is not a declared field" "$root"

root=$(tree legacy-sender "$(catalog "$(event user_action operational legacy '["web"]')")")
expect 1 "a legacy event with a sender is rejected" "a legacy event is sent by no web or iOS code" "$root"

root=$(tree live-none "$(catalog "$(event screen_view operational live '[]')")")
expect 1 "a live event with no sender is rejected" "needs at least one sender" "$root"

root=$(tree one-platform "$(catalog "$(event screen_view operational live '["ios"]')")")
expect 1 "a live event sent by one platform needs a reason" "must say why in senderReason" "$root"

root=$(tree one-platform-ok "$(catalog "$(event screen_view operational live '["ios"]' ',"senderReason":"Only iOS has this screen."')")")
expect 0 "a single platform with its reason is accepted" "" "$root"

root=$(tree reason-both "$(catalog "$(event screen_view operational live '["web","ios"]' ',"senderReason":"No need."')")")
expect 1 "a reason on an event both platforms send is rejected" "only a live event sent by one platform has a senderReason" "$root"

root=$(tree underscore "$(catalog "$(event screen_ operational live '["web","ios"]')")")
expect 1 "a name ending in an underscore is rejected" "name must be lower snake case" "$root"

root=$(tree double-underscore "$(catalog "$(event a__b operational live '["web","ios"]')")")
expect 1 "a name with a doubled underscore is rejected" "name must be lower snake case" "$root"

root=$(tree dup "$(catalog "$(event screen_view operational live '["web","ios"]'),$(event screen_view operational live '["web","ios"]')")")
expect 1 "a duplicate name is rejected" 'the name "screen_view" is already used' "$root"

if [ "$failures" -gt 0 ]; then
  echo "$failures failure(s)"
  exit 1
fi
echo "ok"
