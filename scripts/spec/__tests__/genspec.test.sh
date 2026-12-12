#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/genspec.mjs
repo=$(git rev-parse --show-toplevel)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0
counter=0
both='{"web":"outbox","ios":"outbox"}'
expo='{"expo":"outbox"}'

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

event() {
  local name=$1 channel=$2 status=$3 senders=$4 extra=${5:-} fields=${6:-} example=${7:-}
  printf '{"name":"%s","channel":"%s","status":"%s","senders":%s,"aliases":[],"meaning":"One line.","fields":{%s},"example":{%s}%s}' \
    "$name" "$channel" "$status" "$senders" "$fields" "$example" "$extra"
}

copy_errors() {
  local root=$1
  mkdir -p "$root/spec/errors"
  cp "$repo/spec/errors/codes.json" "$root/spec/errors/codes.json"
  grep -o '"owner": "[^"]*"' "$repo/spec/errors/codes.json" | cut -d'"' -f4 | while read -r owner; do
    mkdir -p "$root/$owner"
  done
}

tree() {
  counter=$((counter + 1))
  local root=$work/t$counter
  mkdir -p "$root/spec/events"
  printf '%s\n' "$2" >"$root/spec/events/catalog.json"
  copy_errors "$root"
  mkdir -p "$root/spec/slo"
  : >"$root/spec/slo/_global.yaml"
  echo "$root"
}

errors_tree() {
  counter=$((counter + 1))
  local root=$work/t$counter
  mkdir -p "$root/spec/events"
  cp "$repo/spec/events/catalog.json" "$root/spec/events/catalog.json"
  cp -r "$repo/spec/slo" "$root/spec/slo"
  copy_errors "$root"
  echo "$root"
}

catalog() {
  printf '{"idKinds":{"track_id":{"maxLength":64}},"screens":[{"name":"search","route":"/search","access":"signed_in","platforms":["web","ios"]}],"events":[%s]}' "$1"
}

expect() {
  local want=$1 desc=$2 pattern=$3
  shift 3
  local out code=0
  out=$(node "$script" "$@" 2>&1) || code=$?
  [ "$code" = "$want" ] || { fail "$desc: want exit $want, got $code: $out"; return; }
  [ -z "$pattern" ] || grep -qF -- "$pattern" <<<"$out" || fail "$desc: output lacks '$pattern': $out"
}

mutate() {
  local root=$1 from=$2 to=$3
  node -e '
    const fs = require("node:fs");
    const [file, from, to] = process.argv.slice(1);
    const text = fs.readFileSync(file, "utf8");
    if (!text.includes(from)) process.exit(3);
    fs.writeFileSync(file, text.replace(from, to));
  ' "$root/spec/errors/codes.json" "$from" "$to" || fail "test setup: '$from' is not in the error catalog"
}

expect 0 "the repo's generated files match its catalogs" "match spec/" --check "$repo"

good=$(catalog "$(event screen_view operational live "$both"),$(event results_shown discovery live "$both"),$(event wrong_album discovery live '{"web":"api","ios":"api"}'),$(event failure_shown operational planned "$expo"),$(event user_action operational legacy "$expo"),$(event not_yet_sent operational planned '{}')")
root=$(tree good "$good")
expect 0 "a valid catalog is generated" "wrote apps/api/platform/monitoring/internal/domain/event_types.generated.go" "$root"
expect 0 "a second generation finds every file current" "were already current" "$root"
expect 0 "--check passes on fresh files" "match spec/" --check "$root"
for accepted in "$root/apps/api/platform/monitoring/internal/domain/event_types.generated.go" "$root/apps/api/search/internal/domain/event_types.generated.go"; do
  if grep -q 'not_yet_sent' "$accepted"; then fail "an event nobody sends was accepted by $accepted"; fi
  grep -q 'failure_shown' "$accepted" || fail "an event only Expo sends was not accepted by $accepted"
  grep -q 'user_action' "$accepted" || fail "a legacy event was not accepted by $accepted"
done
printf '%s\n' "package domain" >"$root/apps/api/search/internal/domain/event_types.generated.go"
expect 1 "--check fails on a file that was edited" "event_types.generated.go differs from a fresh generation" --check "$root"
if grep -q 'results_shown' "$root/apps/api/platform/monitoring/internal/domain/event_types.generated.go"; then fail "a discovery event leaked into the operational file"; fi

web=$root/apps/web/src/generated/events.generated.ts
grep -q 'export function buildScreenView' "$web" || fail "a live web event got no builder"
grep -q 'export function buildFailureShown' "$web" || fail "a planned event got no builder"
if grep -q 'buildUserAction' "$web"; then fail "a legacy event got a builder"; fi
grep -q "'user_action'" "$web" || fail "a legacy event is missing from the event types"

ios=$root/apps/ios/AltuneKit/Sources/AltuneTelemetry/Core
ios_has() { grep -rqF --include='*.generated.swift' -- "$1" "$ios"; }
ios_has 'public static func buildScreenView(' || fail "a live iOS event got no builder"
grep -qF 'public static func buildScreenView(' "$ios/ClientEvent+Core.generated.swift" || fail "a builder with no SLO area is not in the core file"
grep -qF 'public static func buildResultsShown(' "$ios/ClientEvent+Core.generated.swift" || fail "a discovery builder is not in the core file"
dupes=$(grep -h --include='ClientEvent+*.generated.swift' -rE '^    public static func (build|begin|end|continue)[A-Za-z]+' "$ios" | sed -E 's/\(.*//; s/<.*//' | sort | uniq -d)
[ -z "$dupes" ] || fail "an event builder is declared in two generated files: $dupes"
printf '%s\n' "extension ClientEvent {}" >"$ios/ClientEvent+Search9.generated.swift"
expect 1 "--check fails on a generated builder file the generator no longer writes" "ClientEvent+Search9.generated.swift is no longer generated" --check "$root"
expect 0 "generation removes a builder file it no longer writes" "removed apps/ios/AltuneKit/Sources/AltuneTelemetry/Core/ClientEvent+Search9.generated.swift" "$root"
[ ! -e "$ios/ClientEvent+Search9.generated.swift" ] || fail "an orphan builder file was left behind"
ios_has 'case userAction = "user_action"' || fail "an event name with two words is not a camel case with its wire name"
ios_has 'case .resultsShown: return false' || fail "a discovery event is not marked as not operational"
ios_has 'case .screenView: return true' || fail "an operational event is not marked operational"
ios_has 'case wrongAlbum = "wrong_album"' || fail "an event sent through the OpenAPI client is missing from the iOS event types"
ios_has 'public static func buildWrongAlbum(' || fail "an event sent through the OpenAPI client got no typed builder"
grep -q 'export function buildWrongAlbum' "$web" || fail "the web builder of that event is missing"
ios_has 'public static func buildFailureShown(' || fail "a planned event got no iOS builder"
if ios_has 'buildUserAction'; then fail "a legacy event got an iOS builder"; fi

root=$(tree empty "$good")
rm "$root/spec/events/catalog.json"
expect 1 "a missing catalog fails" "spec/events/catalog.json: is missing" "$root"

root=$(tree json "not json")
expect 1 "invalid JSON fails" "is not valid JSON" "$root"

expect 2 "an unknown option is a usage error" "usage:" --nope

root=$(tree unknown "$(catalog "$(event screen_view operational live "$both" ',"owner":"x"')")")
expect 1 "an unknown event key fails, naming the key" 'unknown field "owner"' "$root"

root=$(tree free "$(catalog "$(event client_error operational live "$both" '' '"title":{"type":"string"}')")")
expect 1 "a free-text field is rejected" "would carry free text" "$root"

root=$(tree diag-elsewhere "$(catalog "$(event screen_view operational live "$both" '' '"note":{"type":"diagnostic","maxLength":10}')")")
expect 1 "a diagnostic field outside client_error is rejected" "a diagnostic field is allowed only on client_error" "$root"

root=$(tree diag-ok "$(catalog "$(event client_error operational live "$both" '' '"message":{"type":"diagnostic","maxLength":500,"required":true}' '"message":"boom"')")")
expect 0 "a diagnostic field on client_error is accepted" "" "$root"

root=$(tree diag-long "$(catalog "$(event client_error operational live "$both" '' '"message":{"type":"diagnostic","maxLength":99999}')")")
expect 1 "a diagnostic without a sane cap is rejected" "message.maxLength" "$root"

root=$(tree enum-empty "$(catalog "$(event screen_view operational live "$both" '' '"source":{"type":"enum","values":[]}')")")
expect 1 "an enum without values is rejected" "must list its allowed values" "$root"

root=$(tree enum-space "$(catalog "$(event screen_view operational live "$both" '' '"source":{"type":"enum","values":["a b"]}')")")
expect 1 "an enum value with a space is rejected" "no space" "$root"

root=$(tree int-range "$(catalog "$(event screen_view operational live "$both" '' '"count":{"type":"integer","minimum":0}')")")
expect 1 "an integer without a maximum is rejected" "count.maximum" "$root"

root=$(tree id-unknown "$(catalog "$(event screen_view operational live "$both" '' '"item":{"type":"id","id":"release_id"}')")")
expect 1 "an id of an undeclared kind is rejected" '"release_id" is not declared in idKinds' "$root"

root=$(tree id-ok "$(catalog "$(event screen_view operational live "$both" '' '"item":{"type":"id","id":"track_id","required":true}' '"item":"t-1"')")")
expect 0 "an id of a declared kind is accepted" "" "$root"

row='"rows":{"type":"rows","maxRows":3,"fields":{"item":{"type":"id","id":"track_id"},"at":{"type":"integer","minimum":0,"maximum":9}}}'

root=$(tree rows-ok "$(catalog "$(event screen_view operational live "$both" '' "$row" '"rows":[{"item":"t-1","at":2},{"item":null}]')")")
expect 0 "a rows field whose rows hold declared fields is accepted, null included" "" "$root"

root=$(tree rows-extra "$(catalog "$(event screen_view operational live "$both" '' "$row" '"rows":[{"title":"x"}]')")")
expect 1 "a row holding an undeclared field is rejected" 'row 0 holds "title"' "$root"

root=$(tree rows-bad-value "$(catalog "$(event screen_view operational live "$both" '' "$row" '"rows":[{"at":10}]')")")
expect 1 "a row field over its bound is rejected" "row 0 at" "$root"

root=$(tree rows-too-many "$(catalog "$(event screen_view operational live "$both" '' "$row" '"rows":[{},{},{},{}]')")")
expect 1 "more rows than maxRows is rejected" "at most 3 rows" "$root"

root=$(tree rows-nested "$(catalog "$(event screen_view operational live "$both" '' '"rows":{"type":"rows","maxRows":2,"fields":{"inner":{"type":"rows","maxRows":2,"fields":{}}}}')")")
expect 1 "rows inside a row are rejected" "a row field cannot be rows" "$root"

root=$(tree rows-no-cap "$(catalog "$(event screen_view operational live "$both" '' '"rows":{"type":"rows","fields":{}}')")")
expect 1 "rows without a maxRows are rejected" "rows.maxRows" "$root"

root=$(tree implicit-declared "$(catalog "$(event screen_view operational live "$both" '' '"correlation_id":{"type":"id","id":"track_id"}')")")
expect 1 "a field every event already carries is rejected" "is on every event already" "$root"

request_catalog=$(catalog "$(event screen_view operational live "$both" '' '"correlation_id":{"type":"id","id":"correlation_id"}' '"correlation_id":"req-1"')")
request_catalog=${request_catalog/'"idKinds":{'/'"idKinds":{"correlation_id":{"maxLength":64},'}
root=$(tree request-correlation "$request_catalog")
expect 0 "a request correlation id may be declared as an id of the correlation_id kind" "" "$root"

root=$(tree session-declared "$(catalog "$(event screen_view operational live "$both" '' '"session_id":{"type":"id","id":"track_id"}')")")
expect 1 "the session id is still rejected when declared" "is on every event already" "$root"

root=$(tree null-required "$(catalog "$(event screen_view operational live "$both" '' '"item":{"type":"id","id":"track_id","required":true}' '"item":null')")")
expect 1 "a null for a required field is rejected" "item" "$root"

root=$(tree key-ok "$(catalog "$(event screen_view operational live "$both" '' '"key":{"type":"server_key","maxLength":40}' '"key":"track|owned song (remix)|ada ünï"')")")
expect 0 "a server key may hold spaces, bars and accents" "" "$root"

root=$(tree key-control "$(catalog "$(event screen_view operational live "$both" '' '"key":{"type":"server_key","maxLength":40}' '"key":"a\nb"')")")
expect 1 "a server key with a control character is rejected" "without control characters" "$root"

root=$(tree key-long "$(catalog "$(event screen_view operational live "$both" '' '"key":{"type":"server_key","maxLength":4}' '"key":"abcde"')")")
expect 1 "a server key over its length is rejected" "at most 4 characters" "$root"

root=$(tree key-uncapped "$(catalog "$(event screen_view operational live "$both" '' '"key":{"type":"server_key"}')")")
expect 1 "a server key without a length is rejected" "key.maxLength" "$root"

root=$(tree id-route "$(catalog "$(event screen_view operational live "$both" '' '"item":{"type":"id","id":"track_id"}' '"item":"/(tabs)/library/playlist/[id]"')")")
expect 0 "an id may hold the brackets and stars of a route pattern" "" "$root"

root=$(tree id-slash "$(catalog "$(event screen_view operational live "$both" '' '"item":{"type":"id","id":"track_id"}' '"item":"/library/albums"')")")
expect 0 "an id may hold a slash, so a route pattern is one" "" "$root"

root=$(tree id-bad-example "$(catalog "$(event screen_view operational live "$both" '' '"item":{"type":"id","id":"track_id"}' '"item":"two words"')")")
expect 1 "an example id with a space is rejected" "must be an id" "$root"

root=$(tree example-missing "$(catalog "$(event screen_view operational live "$both" '' '"item":{"type":"id","id":"track_id","required":true}')")")
expect 1 "an example without a required field is rejected" 'missing the required field "item"' "$root"

root=$(tree example-extra "$(catalog "$(event screen_view operational live "$both" '' '' '"item":"t-1"')")")
expect 1 "an example with an undeclared field is rejected" "is not a declared field" "$root"

root=$(tree legacy-sender "$(catalog "$(event user_action operational legacy '{"web":"outbox"}')")")
expect 1 "a legacy event sent by web is rejected" "a legacy event is sent by Expo alone" "$root"

root=$(tree planned-web "$(catalog "$(event not_yet_sent operational planned '{"web":"outbox"}')")")
expect 1 "a planned event with a web sender is rejected" "a planned event is sent by no web or iOS code yet" "$root"

root=$(tree live-expo "$(catalog "$(event screen_view operational live '{"web":"outbox","expo":"outbox"}')")")
expect 1 "a live event listing expo is rejected" "a live event is sent by web and iOS, not Expo" "$root"

root=$(tree live-none "$(catalog "$(event screen_view operational live '{}')")")
expect 1 "a live event with no sender is rejected" "needs at least one web or iOS sender" "$root"

root=$(tree one-platform "$(catalog "$(event screen_view operational live '{"ios":"outbox"}')")")
expect 1 "a live event sent by one platform needs a reason" "must say why in senderReason" "$root"

root=$(tree bad-transport "$(catalog "$(event screen_view operational live '{"web":"outbox","ios":"post"}')")")
expect 1 "a transport other than outbox or api is rejected" "to its transport (outbox, api)" "$root"

root=$(tree list-senders "$(catalog "$(event screen_view operational live '["web","ios"]')")")
expect 1 "a list of platforms without transports is rejected" "to its transport (outbox, api)" "$root"

root=$(tree one-platform-ok "$(catalog "$(event screen_view operational live '{"ios":"outbox"}' ',"senderReason":"Only iOS has this screen."')")")
expect 0 "a single platform with its reason is accepted" "" "$root"

root=$(tree reason-both "$(catalog "$(event screen_view operational live "$both" ',"senderReason":"No need."')")")
expect 1 "a reason on an event both platforms send is rejected" "only a live event sent by one platform has a senderReason" "$root"

root=$(tree underscore "$(catalog "$(event screen_ operational live "$both")")")
expect 1 "a name ending in an underscore is rejected" "name must be lower snake case" "$root"

root=$(tree double-underscore "$(catalog "$(event a__b operational live "$both")")")
expect 1 "a name with a doubled underscore is rejected" "name must be lower snake case" "$root"

root=$(tree per-event-id "$(catalog "$(event screen_view operational live "$both" ',"requiresEventId":true')")")
expect 1 "a per-event event id flag is rejected" 'unknown field "requiresEventId"' "$root"

root=$(tree dup "$(catalog "$(event screen_view operational live "$both"),$(event screen_view operational live "$both")")")
expect 1 "a duplicate name is rejected" 'the name "screen_view" is already used' "$root"

root=$(errors_tree fresh)
node "$script" "$root" >/dev/null
go_file=$root/apps/api/shared/apierror/codes.generated.go
printf '%s\n' "package apierror" >"$go_file"
expect 1 "a hand-edited error file fails the check, naming it" "codes.generated.go differs" --check "$root"
[ "$(cat "$go_file")" = "package apierror" ] || fail "--check wrote a file"

web_errors=$root/apps/web/src/shared/failure/core/apiErrorCodes.generated.ts
grep -q "^export const API_ERROR = {" "$web_errors" || fail "the web error file has no API_ERROR constants"
grep -q "^export const AUTH_ERROR = {" "$web_errors" || fail "the web error file has no AUTH_ERROR constants"

ios_errors=$root/apps/ios/AltuneKit/Sources/AltuneShared/ApiErrorCode.generated.swift
grep -q '^public enum ApiErrorCode: String, Sendable {' "$ios_errors" || fail "the iOS error file has no ApiErrorCode enum"
grep -q '^public enum AuthErrorCode: String, Sendable {' "$ios_errors" || fail "the iOS error file has no AuthErrorCode enum"
tick='`'
grep -qxF "    case ${tick}internal${tick}" "$ios_errors" || fail "a code named like a Swift keyword is not escaped"
grep -q '^    case catalogTrackNotFound = "catalog.track_not_found"$' "$ios_errors" || fail "a legacy spelling has no iOS case"
grep -q '^    case badJson = "bad_json"$' "$ios_errors" || fail "an auth code has no iOS case with its wire name"

root=$(errors_tree name-collision)
mutate "$root" '"code": "library.playlist_not_found"' '"code": "library.track_not__found"'
expect 1 "two codes that make one TypeScript name are refused" "both make the TypeScript name catalogTrackNotFound" "$root"

root=$(errors_tree unknown-kind)
mutate "$root" '"kind": "not_found", "go": "CodeCatalogTrackNotFound"' '"kind": "gone", "go": "CodeCatalogTrackNotFound"'
expect 1 "an undeclared kind is refused with the entry and field" "codes[30] (library.track_not_found).kind" "$root"

root=$(errors_tree unknown-field)
mutate "$root" '"title": "Track not found"' '"title": "Track not found", "status": 404'
expect 1 "a field of its own, such as a status on a code, is refused" 'unknown field "status"' "$root"

root=$(errors_tree duplicate)
mutate "$root" '"code": "library.playlist_not_found"' '"code": "library.track_not_found"'
expect 1 "a duplicate code is refused" "already used by library.track_not_found" "$root"

root=$(errors_tree missing-owner)
rmdir "$root/apps/api/library"
expect 1 "an owner folder that does not exist is refused" "apps/api/library does not exist" "$root"

root=$(errors_tree auth-title)
mutate "$root" '"code": "bad_json", "surface": "auth"' '"code": "bad_json", "title": "Bad", "surface": "auth"'
expect 1 "an auth code with a title is refused" "an auth code has no title" "$root"

root=$(errors_tree auth-no-go)
mutate "$root" '"surface": "auth", "go": "KindBadJSON",' '"surface": "auth",'
expect 1 "an auth code without its Go identifier is refused" "the auth surface needs the Go identifier of each code, starting with Kind" "$root"

root=$(errors_tree auth-code-prefix)
mutate "$root" '"go": "KindBadJSON"' '"go": "CodeBadJSON"'
expect 1 "an auth code with a Code identifier is refused" "the auth surface needs the Go identifier of each code, starting with Kind" "$root"

root=$(errors_tree returned-by-missing)
mutate "$root" 'The request body is not valid JSON; nothing was changed.", "returnedBy": ["apps/api/auth"]' 'The request body is not valid JSON; nothing was changed."'
expect 1 "a code without returnedBy is refused" "bad_json): missing" "$root"

root=$(errors_tree returned-by-empty)
mutate "$root" 'nothing was changed.", "returnedBy": ["apps/api/auth"]' 'nothing was changed.", "returnedBy": []'
expect 1 "an empty returnedBy is refused" "must list the modules that return the code" "$root"

root=$(errors_tree returned-by-path)
mutate "$root" 'nothing was changed.", "returnedBy": ["apps/api/auth"]' 'nothing was changed.", "returnedBy": ["auth"]'
expect 1 "a returnedBy entry that is not a module folder is refused" "is not a module folder" "$root"

root=$(errors_tree returned-by-twice)
mutate "$root" 'nothing was changed.", "returnedBy": ["apps/api/auth"]' 'nothing was changed.", "returnedBy": ["apps/api/auth", "apps/api/auth"]'
expect 1 "a module listed twice in returnedBy is refused" "apps/api/auth is listed twice" "$root"

root=$(errors_tree no-meaning)
mutate "$root" '"meaning": "The request body is not valid JSON; nothing was changed."' '"meaning": ""'
expect 1 "an empty meaning is refused" ".meaning" "$root"

screens_catalog() {
  printf '{"idKinds":{},"screens":%s,"events":[%s]}' "$1" "$2"
}
from_screens='"screen":{"type":"enum","from":"screens"}'
good_screen='{"name":"search","route":"/search","access":"signed_in","platforms":["web","ios"]}'

root=$(tree screens-ok "$(screens_catalog "[$good_screen]" "$(event screen_view operational live "$both" '' "$from_screens" '"screen":"search"')")")
expect 0 "an enum that takes its values from the screens is accepted" "" "$root"

root=$(tree screens-twice "$(screens_catalog "[$good_screen,$good_screen]" "$(event screen_view operational live "$both")")")
expect 1 "a screen name listed twice is rejected" '"search" is listed twice' "$root"

root=$(tree screens-route-twice "$(screens_catalog "[$good_screen,{\"name\":\"find\",\"route\":\"/search\",\"access\":\"signed_in\",\"platforms\":[\"web\",\"ios\"]}]" "$(event screen_view operational live "$both")")")
expect 1 "a route used by two screens is rejected" 'is used by another screen' "$root"

root=$(tree screens-route "$(screens_catalog '[{"name":"search","route":"search?q=x","access":"signed_in","platforms":["web","ios"]}]' "$(event screen_view operational live "$both")")")
expect 1 "a route that is an address with a query is rejected" 'must be a route pattern' "$root"

root=$(tree screens-access "$(screens_catalog '[{"name":"search","route":"/search","access":"anyone","platforms":["web","ios"]}]' "$(event screen_view operational live "$both")")")
expect 1 "an unknown access is rejected" 'must be one of signed_in, signed_out' "$root"

root=$(tree screens-one "$(screens_catalog '[{"name":"search","route":"/search","access":"signed_in","platforms":["web"]}]' "$(event screen_view operational live "$both")")")
expect 1 "a screen on one platform must say why" 'must say why in senderReason' "$root"

root=$(tree screens-none "$(screens_catalog '[]' "$(event screen_view operational live "$both")")")
expect 1 "an empty screen list is rejected" 'screens: must be a non-empty list' "$root"

root=$(tree screens-elsewhere "$(screens_catalog "[$good_screen]" "$(event client_error operational live "$both" '' "$from_screens")")")
expect 1 "an enum that takes screens on another event is rejected" 'only screen_view takes its enum from screens' "$root"

root=$(tree screens-both "$(screens_catalog "[$good_screen]" "$(event screen_view operational live "$both" '' '"screen":{"type":"enum","from":"screens","values":["a"]}')")")
expect 1 "an enum with values and from is rejected" 'never both' "$root"

root=$(tree uses "$good")
mkdir -p "$root/spec/slo"
printf '%s\n' 'apiVersion: openslo/v1' 'kind: Service' 'metadata:' '  name: feat' >"$root/spec/slo/_global.yaml"
printf '%s\n' 'apiVersion: openslo/v1' 'kind: SLO' 'metadata:' '  name: feat-a' '  labels:' '    tier: diagnostic' '  annotations:' '    altune.app/start: screen_view' '    altune.app/end: results_shown' \
  'spec:' '  service: feat' '  objectives:' '  - target: 0.9' '  timeWindow:' '  - duration: 4w' '  indicator:' '    spec:' '      ratioMetric:' '        good:' '          metricSource:' '            metricSourceRef: client-events' '            spec:' '              journey: j' \
  '        total:' '          metricSource:' '            metricSourceRef: client-events' '            spec:' '              journey: j' >"$root/spec/slo/feat.yaml"
expect 0 "--uses lists the SLO that names an event as its end" "feat-a	end	spec/slo/feat.yaml" --uses results_shown "$root"
expect 0 "--uses lists the SLO that names an event as its start" "feat-a	start	spec/slo/feat.yaml" --uses screen_view "$root"
expect 0 "--uses says so when no SLO names a known event" "no SLO names failure_shown" --uses failure_shown "$root"
expect 1 "--uses refuses an event the catalog lacks" "nowhere is not an event in spec/events/catalog.json" --uses nowhere "$root"
expect 2 "--uses with no event is a usage error" "usage:" --uses
root=$work/uses-no-slo
mkdir -p "$root/spec/events"
printf '%s\n' "$good" >"$root/spec/events/catalog.json"
expect 1 "--uses without a spec/slo folder says so" "spec/slo: is missing" --uses results_shown "$root"
expect 2 "--uses with an option for an event is a usage error" "usage:" --uses --check

mode='"mode":{"type":"enum","values":["fast","slow"]}'
typed=$(catalog "$(event pick operational planned '{}' '' "$mode,"'"count":{"type":"integer","minimum":0,"maximum":9}' '"mode":"fast"'),$(event begin_it operational planned '{}' ',"session":"none"'),$(event end_it operational planned '{}' '' '"elapsed_ms":{"type":"integer","minimum":0,"maximum":5000}' '"elapsed_ms":1'),$(event area_it operational planned '{}' ',"session":{"none_when":{"field":"mode","values":["fast"]}}' "$mode" '"mode":"fast"')")
write_slo() {
  rm -f "$1"/spec/slo/*.yaml
  : >"$1/spec/slo/_global.yaml"
  cat >"$1/spec/slo/account.yaml" <<YAML
apiVersion: openslo/v1
kind: SLO
metadata:
  name: it-ends
  annotations:
    altune.app/start: $2
    altune.app/end: $3
  labels:
    tier: headline
spec:
  service: account
  objectives:
    - target: 0.9
  timeWindow:
    - duration: 4w
  indicator:
    spec:
      ratioMetric:
        good:
          metricSource:
            metricSourceRef: client-events
            spec: {}
        total:
          metricSource:
            metricSourceRef: client-events
            spec: {}
YAML
}
root=$(tree typed "$typed")
write_slo "$root" begin_it end_it
expect 0 "a catalog with typed fields, a session marker and a journey is generated" "wrote apps/web/src/generated/events.generated.ts" "$root"
web=$root/apps/web/src/generated/events.generated.ts
grep -q "type PickMode = (typeof PICK_MODE)\[number\]" "$web" || fail "an enum field has no union of its values"
grep -q 'count?: number | null | undefined' "$web" || fail "an optional integer field is not typed as a number"
grep -q 'export function beginBeginIt(' "$web" || fail "a start event got no begin builder"
grep -q 'export function endEndIt(journey: Journey<EndItStart>' "$web" || fail "an end event got no end builder that takes its journey"
grep -q "type EndItStart = 'begin_it'" "$web" || fail "an end event does not name its start events"
grep -q "const END_IT_ELAPSED_MAX_MS = 5000;" "$web" || fail "the journey has no elapsed_ms cap"
grep -q "elapsed_ms: Math.min(elapsedMs, END_IT_ELAPSED_MAX_MS)" "$web" || fail "the journey does not supply elapsed_ms"
grep -q 'readonly elapsed_ms' "$web" && fail "a journey end still takes elapsed_ms by hand"
grep -q "begin_it: 'none'" "$web" || fail "the session marker is not generated"
ios_end=$(grep -rl 'func endEndIt' "$root/apps/ios/AltuneKit/Sources/AltuneTelemetry/Core")
grep -q 'EndItStarts' "$ios_end" || fail "the Swift end builder does not require a start that ends here"
grep -rq 'public enum BeginItStart: JourneyStart' "$root/apps/ios/AltuneKit/Sources/AltuneTelemetry/Core" || fail "a start event got no Swift journey type"

acted=$(catalog "$(event action_performed operational planned '{}' '' '"action":{"type":"enum","from":"actions","required":true}' '"action":"shell.tab-bar.select"')")
root=$(tree actions "$acted")
rm -rf "$root/spec/slo" "$root/spec/features"
mkdir -p "$root/spec/features" "$root/spec/slo"
: >"$root/spec/slo/_global.yaml"
printf '%s\n' '{"says":"x","code":{},"actions":[{"id":"shell.tab-bar.select","screen":"home","event":"act"}]}' >"$root/spec/features/shell.json"
expect 0 "an action id with dots and dashes is generated" "wrote apps/ios/AltuneKit/Sources/AltuneTelemetry/Core/ActionName.generated.swift" "$root"
grep -q 'case shellTabBarSelect = "shell.tab-bar.select"' "$root/apps/ios/AltuneKit/Sources/AltuneTelemetry/Core/ActionName.generated.swift" || fail "an action id is not a Swift case with its id as the wire value"

bad_session=$(catalog "$(event pick operational planned '{}' ',"session":"sometimes"')")
expect 1 "a session value that is not known is rejected" "session" "$(tree bad-session "$bad_session")"

unknown_start=$(catalog "$(event end_it operational planned '{}')")
root=$(tree unknown-start "$unknown_start")
write_slo "$root" no_such_event end_it
expect 1 "an SLO that names an event the catalog lacks is rejected" "not a live or planned event" "$root"

server='{"server":"pipeline"}'

server_tree() {
  local root
  root=$(tree "$1" "$2")
  rm -f "$root"/spec/slo/*.yaml
  : >"$root/spec/slo/_global.yaml"
  echo "$root"
}

server_good=$(catalog "$(event grade_written operational live "$server")")
root=$(server_tree server-ok "$server_good")
expect 0 "a live operational server event is generated" "wrote" "$root"
grep -q 'ServerEventGradeWritten' "$root/apps/api/platform/monitoring/internal/domain/event_types.generated.go" || fail "a server event is not a ServerEventType constant"
if grep -q 'ClientEventGradeWritten' "$root/apps/api/platform/monitoring/internal/domain/event_types.generated.go"; then fail "a server event is accepted from a client"; fi
if grep -rq 'grade_written' "$root/apps/ios" "$root/apps/web" 2>/dev/null; then fail "a server event got a web or iOS builder"; fi

server_planned=$(catalog "$(event grade_written operational planned "$server")")
expect 1 "a planned event cannot have the server as its sender" "only a live event can have the server" "$(tree server-planned "$server_planned")"

server_discovery=$(catalog "$(event grade_written discovery live "$server")")
expect 1 "a discovery event cannot have the server as its sender" "the server sends only operational events" "$(tree server-discovery "$server_discovery")"

server_shared=$(catalog "$(event grade_written operational live '{"server":"pipeline","web":"outbox"}')")
expect 1 "the server cannot share an event with a client sender" "server is the only sender" "$(tree server-shared "$server_shared")"

server_transport=$(catalog "$(event grade_written operational live '{"server":"outbox"}')")
expect 1 "the server has no transport but pipeline" "which uses only pipeline" "$(tree server-transport "$server_transport")"

if [ "$failures" -gt 0 ]; then
  echo "$failures failure(s)"
  exit 1
fi
echo "genspec: all cases passed"
