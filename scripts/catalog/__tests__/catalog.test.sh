#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
cli=$PWD/cli.mjs
fixtures=$PWD/__tests__/fixtures
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

expect() {
  local want=$1 desc=$2 pattern=$3
  shift 3
  local out code=0
  out=$(node "$cli" "$@" 2>&1) || code=$?
  [ "$code" = "$want" ] || { fail "$desc: want exit $want, got $code: $out"; return; }
  [ -z "$pattern" ] || grep -qF -- "$pattern" <<<"$out" || fail "$desc: output lacks '$pattern': $out"
}

new_tree() {
  local root=$work/$1
  mkdir -p "$root"
  cp -R "$fixtures/repo/." "$root/"
  echo "$root"
}

feature() { printf '%s\n' "$2" >"$1/spec/features/${3:-feat}.json"; }

GOOD='{"says": "I do the thing", "code": {"web": ["apps/web/src/features/feat"], "ios": ["apps/ios/Altune/Feat"], "server": ["apps/api/feat"]}, "screens": ["home"], "routes": [{"id": "GET /v1/x"}], "strings": ["feat"], "cases": ["spec/cases/feat"]}'

shape() {
  local dir=$work/shape
  rm -rf "$dir"
  mkdir -p "$dir/features"
  cp "$fixtures/repo/spec/catalog.config.json" "$dir/catalog.config.json"
  printf '%s\n' "$1" >"$dir/features/feat.json"
  expect "$2" "$3" "$4" --validate "$dir/features"
}

shape "$GOOD" 0 "a well formed feature file passes" "1 feature file(s)"
shape '{"says": "x", "code": {}, "extra": 1}' 1 "an unknown field fails" 'unknown field "extra"'
shape '{"code": {}}' 1 "a missing says fails" 'missing field "says"'
shape '{"says": "unwritten", "code": {}}' 1 "the generated placeholder fails" "generated placeholder"
shape '{"says": "x", "code": {}, "absent": {"web": ""}}' 1 "an absent platform without a reason fails" "a reason is required"
shape '{"says": "x", "code": {"web": ["apps/web"]}, "absent": {"web": "no web"}}' 1 "code on an absent platform fails" "web is absent"
shape '{"says": "x", "code": {}, "absent": {"web": "a", "ios": "b", "server": "c"}}' 1 "absent on every platform fails" "cannot be absent on every platform"
shape '{"says": "x", "code": {"mac": []}}' 1 "an unknown platform fails" 'unknown field "mac"'
shape '{"says": "x", "code": {}, "routes": [{"id": "GET /v1/x", "write": "key"}]}' 1 "a write mode on a read fails" "a read has no write mode"
shape '{"says": "x", "code": {}, "actions": [{"id": "other.a.b", "screen": "home", "event": "e"}]}' 1 "an action id outside the feature fails" 'must be "feat.<noun>.<verb>"'
shape '{"says": "x", "code": {}, "actions": [{"id": "feat.a.b", "screen": "home", "event": "action_performed", "absent": {"web": "a", "ios": "b"}}]}' 1 "an action absent on both clients fails" "cannot be absent on both clients"
shape '{"says": "x", "code": {}, "actions": [{"id": "feat.a.b", "screen": "home", "event": "action_performed", "absent": {"web": ""}}]}' 1 "an action absent without a reason fails" "a reason is required"
shape '{"says": "x", "code": {}, "actions": [{"id": "feat.a.b", "screen": "home", "event": "action_performed", "absent": {"web": "iOS only"}}]}' 0 "an action absent on one client passes" ""
shape '{"says": "x", "code": {}, "usecases": []}' 1 "the dropped usecases field fails as unknown" 'unknown field "usecases"'
shape '{"says": "x", "code": {}, "routes": [{"id": "GET /v1/x", "absent": {"web": "iOS only"}}]}' 0 "a route absent on one client passes" ""
shape '{"says": "x", "code": {}, "routes": [{"id": "GET /v1/x", "absent": {"web": "a", "ios": "b"}}]}' 1 "a route absent on both clients fails" "cannot be absent on both clients"
shape '{not json' 1 "invalid JSON fails" "is not valid JSON"

mkdir -p "$work/shape/features"
printf '{"says": "x", "code": {}}\n' >"$work/shape/features/Bad_Name.json"
expect 1 "a file name that is not a kebab-case id fails" "must be <id>.json" --validate "$work/shape/features"
expect 2 "a missing directory exits 2" "cannot read the feature directory" --validate "$work/none" --config "$fixtures/repo/spec/catalog.config.json"
expect 2 "an unknown argument exits 2" "unknown argument" --nope

root=$(new_tree green)
feature "$root" "$GOOD"
expect 0 "a fully declared and wired feature passes" "are wired and every item has an owner" --root "$root"
expect 0 "--only passes for a green feature" "" --root "$root" --only feat
expect 0 "--todo says nothing is missing" "misses nothing" --root "$root" --todo feat
expect 0 "--report exits 0" "feat: green" --root "$root" --report
expect 2 "--only for an unknown feature exits 2" "does not exist" --root "$root" --only ghost

root=$(new_tree unowned-screen)
feature "$root" '{"says": "x", "code": {"web": ["apps/web/src/features/feat"], "ios": ["apps/ios/Altune/Feat"], "server": ["apps/api/feat"]}, "routes": [{"id": "GET /v1/x"}], "strings": ["feat"], "cases": ["spec/cases/feat"]}'
expect 1 "a screen no feature owns fails" "no feature owns the screen home" --root "$root"
expect 0 "--only skips the owner checks" "" --root "$root" --only feat

root=$(new_tree dangling)
feature "$root" "${GOOD%\}}, \"events\": [\"ghost_event\"]}"
expect 1 "a claim naming nothing fails" '"ghost_event" names nothing' --root "$root"

root=$(new_tree redundant)
feature "$root" "${GOOD%\}}, \"events\": [\"plan_a\"]}"
expect 1 "a claim the SLO label already derives fails" "already derived to this feature" --root "$root"

root=$(new_tree two-owners)
feature "$root" "$GOOD"
feature "$root" '{"says": "y", "code": {"web": ["apps/web/src/features/feat"], "ios": ["apps/ios/Altune/Feat"], "server": ["apps/api/feat"]}, "screens": ["home"]}' other
expect 1 "a screen claimed twice fails" "claimed by feat and other" --root "$root"

root=$(new_tree broader-claim)
printf '{"namespaces": {"x": {"owner": "apps/api/feat"}}, "codes": [{"code": "x.a", "namespace": "x", "returnedBy": ["apps/api/feat"]}]}\n' >"$root/spec/errors/codes.json"
feature "$root" "${GOOD%\}}, \"errors\": [\"x.a\"]}"
feature "$root" '{"says": "y", "absent": {"server": "none"}, "code": {"web": ["apps/web/src/features/feat"], "ios": ["apps/ios/Altune/Feat"]}, "errors": ["x.*"]}' other
expect 0 "a narrow claim a broader claim of another feature would take over is not redundant" "" --root "$root"
feature "$root" "${GOOD%\}}, \"errors\": [\"x.a\"]}" other
expect 1 "the same claim in two features is refused" "claimed by feat and other" --root "$root"

root=$(new_tree redundant-error)
printf '{"namespaces": {"x": {"owner": "apps/api/feat"}}, "codes": [{"code": "x.a", "namespace": "x", "returnedBy": ["apps/api/feat"]}]}\n' >"$root/spec/errors/codes.json"
feature "$root" "${GOOD%\}}, \"errors\": [\"x.a\"]}"
expect 1 "an error claim the module derivation already makes fails" "already derived to this feature" --root "$root"

root=$(new_tree unwired-ios)
feature "$root" "$GOOD"
printf 'struct Feat {}\n' >"$root/apps/ios/Altune/Feat/Feat.swift"
expect 1 "a route the iOS code never calls fails" "calls getV1X" --root "$root"

root=$(new_tree unwired-web)
feature "$root" "$GOOD"
printf 'export const none = 1;\n' >"$root/apps/web/src/features/feat/index.ts"
expect 1 "a route the web code never calls fails" "calls route('/v1/x'" --root "$root"
expect 1 "--todo lists what is missing" "still misses" --root "$root" --todo feat

root=$(new_tree absent-ios)
feature "$root" '{"says": "x", "absent": {"ios": "no iOS here"}, "code": {"web": ["apps/web/src/features/feat"], "server": ["apps/api/feat"]}, "screens": ["home"], "routes": [{"id": "GET /v1/x"}], "strings": ["feat"], "cases": ["spec/cases/feat"]}'
expect 0 "an absent platform is not checked" "" --root "$root"

root=$(new_tree expo-only-route)
feature "$root" '{"says": "x", "code": {"web": ["apps/web/src/features/feat"], "ios": ["apps/ios/Altune/Feat"], "server": ["apps/api/feat"]}, "screens": ["home"], "routes": [{"id": "GET /v1/x", "callers": ["expo"]}], "strings": ["feat"], "cases": ["spec/cases/feat"]}'
printf 'struct Feat {\n    func show() { telemetry.screenView(.home) }\n}\n' >"$root/apps/ios/Altune/Feat/Feat.swift"
printf 'export const none = 1;\n' >"$root/apps/web/src/features/feat/index.ts"
expect 0 "a route only Expo calls needs no web or iOS call and no absent" "" --root "$root"

shape '{"says": "x", "code": {}, "routes": [{"id": "GET /v1/x", "callers": ["web"]}]}' 1 "a caller other than expo fails" 'must be ["expo"]'
shape '{"says": "x", "code": {}, "routes": [{"id": "GET /v1/x", "callers": ["expo"], "absent": {"web": "no"}}]}' 1 "an expo-only route with absent fails" "remove absent"

action_tree() {
  local root
  root=$(new_tree "$1")
  printf '{"idKinds": {}, "screens": [{"name": "home", "route": "/", "access": "signed_in", "platforms": ["web", "ios"]}], "events": [{"name": "plan_a", "channel": "operational", "status": "planned", "senders": {}, "aliases": [], "meaning": "Something happened.", "fields": {}, "example": {}}, {"name": "action_performed", "channel": "operational", "status": "live", "senders": {"web": "outbox", "ios": "outbox"}, "aliases": [], "meaning": "A control was used.", "fields": {"action": {"type": "enum", "from": "actions", "required": true}}, "example": {"action": "feat.go.press"}}]}\n' >"$root/spec/events/catalog.json"
  feature "$root" "${GOOD%\}}, \"events\": [\"action_performed\"], \"actions\": [{\"id\": \"feat.go.press\", \"screen\": \"home\", \"event\": \"action_performed\"}]}"
  mkdir -p "$root/apps/ios/AltuneKit/Tests"
  printf 'struct Feat {\n    func load() { client.getV1X(input) }\n    func show() { telemetry.screenView(.home) }\n    var body: some View { ActionButton(.featGoPress) { } }\n}\n' >"$root/apps/ios/Altune/Feat/Feat.swift"
  printf 'export const load = () => route("/v1/x", {});\nexport const Go = () => <ActionButton action="feat.go.press" />;\n' >"$root/apps/web/src/features/feat/index.tsx"
  rm "$root/apps/web/src/features/feat/index.ts"
  printf 'it("presses [feat.go.press]", () => {});\n' >"$root/apps/web/src/features/feat/index.test.tsx"
  printf '@Test("presses [feat.go.press]") func press() {}\n' >"$root/apps/ios/AltuneKit/Tests/PressTests.swift"
  echo "$root"
}

root=$(action_tree action-wired)
expect 0 "an action named through a wrapper on web and iOS passes" "" --root "$root"

root=$(action_tree action-web-untagged)
printf 'it("presses", () => {});\n' >"$root/apps/web/src/features/feat/index.test.tsx"
expect 1 "an action with no tagged web test fails" "carries [feat.go.press]" --root "$root"

root=$(action_tree action-web-tag-outside-title)
printf '// [feat.go.press]\nit("presses", () => { const x = "[feat.go.press]"; });\ndescribe("[feat.go.press]", () => {});\n' >"$root/apps/web/src/features/feat/index.test.tsx"
expect 1 "a web tag outside an it or test title does not count" "carries [feat.go.press]" --root "$root"

root=$(action_tree action-web-test-title)
printf 'test("presses [feat.go.press]", () => {});\n' >"$root/apps/web/src/features/feat/index.test.tsx"
expect 0 "a web test title with the tag passes" "" --root "$root"

root=$(action_tree action-ios-untagged)
printf '@Test("presses") func press() {}\n' >"$root/apps/ios/AltuneKit/Tests/PressTests.swift"
expect 1 "an action with no tagged iOS test fails" "no @Test" --root "$root"

root=$(action_tree action-ios-tag-in-comment)
printf '// [feat.go.press]\nfunc press() { let s = "[feat.go.press]" }\n' >"$root/apps/ios/AltuneKit/Tests/PressTests.swift"
expect 1 "an iOS tag outside a @Test display string does not count" "no @Test" --root "$root"

root=$(action_tree action-ios-trait-before-name)
printf '@Test(.tags(.ui), "presses [feat.go.press]") func press() {}\n' >"$root/apps/ios/AltuneKit/Tests/PressTests.swift"
expect 0 "an iOS @Test with a trait and the tag passes" "" --root "$root"

root=$(action_tree action-ios-absent-untagged)
printf '{"says": "x", "code": {"web": ["apps/web/src/features/feat"], "ios": ["apps/ios/Altune/Feat"], "server": ["apps/api/feat"]}, "screens": ["home"], "routes": [{"id": "GET /v1/x"}], "strings": ["feat"], "cases": ["spec/cases/feat"], "events": ["action_performed"], "actions": [{"id": "feat.go.press", "screen": "home", "event": "action_performed", "absent": {"ios": "web only"}}]}\n' >"$root/spec/features/feat.json"
printf '@Test("presses") func press() {}\n' >"$root/apps/ios/AltuneKit/Tests/PressTests.swift"
expect 0 "an action absent on iOS needs no iOS tag" "" --root "$root"

root=$(action_tree action-web-no-wrapper)
printf 'export const load = () => route("/v1/x", {});\nexport const id = "feat.go.press";\n' >"$root/apps/web/src/features/feat/index.tsx"
expect 1 "a declared action no web wrapper names is dead" "passes the action to a wrapper" --root "$root"

root=$(action_tree action-ios-no-wrapper)
printf 'struct Feat {\n    func load() { client.getV1X(input) }\n    func show() { telemetry.screenView(.home) }\n    let name = ActionName.featGoPress\n}\n' >"$root/apps/ios/Altune/Feat/Feat.swift"
expect 1 "a declared action no iOS wrapper names is dead" "passes the action to a wrapper" --root "$root"

root=$(action_tree action-undeclared)
printf 'export const load = () => route("/v1/x", {});\nexport const Go = () => <ActionButton action="feat.go.press" />;\nexport const Other = () => <ActionButton action="feat.go.ghost" />;\n' >"$root/apps/web/src/features/feat/index.tsx"
expect 1 "a web wrapper use naming an undeclared action fails" "names feat.go.ghost" --root "$root"

root=$(action_tree action-undeclared-ios)
printf 'struct Feat {\n    func load() { client.getV1X(input) }\n    func show() { telemetry.screenView(.home) }\n    var body: some View { ActionButton(.featGoPress) { } ActionButton(.featGoGhost) { } }\n}\n' >"$root/apps/ios/Altune/Feat/Feat.swift"
expect 1 "an iOS wrapper use naming an undeclared action fails" "names featGoGhost" --root "$root"

root=$(new_tree route-no-web-call)
feature "$root" '{"says": "x", "code": {"web": ["apps/web/src/features/feat"], "ios": ["apps/ios/Altune/Feat"], "server": ["apps/api/feat"]}, "screens": ["home"], "routes": [{"id": "GET /v1/x"}], "strings": ["feat"], "cases": ["spec/cases/feat"]}'
printf 'export const none = 1;\n' >"$root/apps/web/src/features/feat/index.ts"
expect 1 "a route no web file calls fails" "calls route('/v1/x'" --root "$root"

root=$(new_tree route-absent-web)
feature "$root" '{"says": "x", "code": {"web": ["apps/web/src/features/feat"], "ios": ["apps/ios/Altune/Feat"], "server": ["apps/api/feat"]}, "screens": ["home"], "routes": [{"id": "GET /v1/x", "absent": {"web": "iOS only"}}], "strings": ["feat"], "cases": ["spec/cases/feat"]}'
printf 'export const none = 1;\n' >"$root/apps/web/src/features/feat/index.ts"
expect 0 "a route absent on web needs no web call" "" --root "$root"

root=$(new_tree no-code)
feature "$root" '{"says": "x", "code": {}, "screens": ["home"], "routes": [{"id": "GET /v1/x"}], "strings": ["feat"], "cases": ["spec/cases/feat"]}'
expect 1 "a present platform with no code fails" "no code directory is declared" --root "$root"

root=$(new_tree missing-dir)
feature "$root" "${GOOD/apps\/api\/feat/apps\/api\/nowhere}"
expect 1 "a code directory that is missing fails" "apps/api/nowhere does not exist" --root "$root"

root=$(new_tree unlabelled-slo)
feature "$root" "$GOOD"
printf 'apiVersion: openslo/v1\nkind: SLO\nmetadata:\n  name: feat-b\n  annotations:\n    altune.app/end: plan_a\n  labels:\n    tier: diagnostic\n' >"$root/spec/slo/feat2.yaml"
expect 1 "an SLO with no feature label has no owner" "no feature owns the SLO feat-b" --root "$root"

root=$(new_tree unused-icon)
feature "$root" "$GOOD"
printf '{"play": {"ios": "play", "svg": "play.svg"}}\n' >"$root/packages/icons/icons.json"
expect 1 "an icon no feature code uses fails" "the icon play is used by no feature" --root "$root"

root=$(new_tree no-events)
feature "$root" "$GOOD"
rm "$root/spec/events/catalog.json"
expect 2 "a missing event catalog exits 2" "cannot read" --root "$root"

root=$(new_tree empty-dir)
expect 2 "a directory with no feature file exits 2" "holds no feature file" --root "$root"

root=$(new_tree bad-config)
printf '{"platforms": []}\n' >"$root/spec/catalog.config.json"
expect 2 "an invalid config exits 2" "missing field" --root "$root"

root=$(new_tree draft)
expect 0 "the draft writes the seed's features" "wrote 1 file(s)" --root "$root" --draft "$root/spec/features"
expect 0 "the draft never overwrites a file" "wrote 0 file(s)" --root "$root" --draft "$root/spec/features"
grep -q '"says": "I do the thing"' "$root/spec/features/feat.json" || fail "the drafted file keeps the seed's says"
expect 0 "a drafted file is well formed" "well formed" --root "$root" --validate "$root/spec/features" --config "$root/spec/catalog.config.json"
expect 0 "the drafted feature is green" "are wired" --root "$root"

root=$(new_tree draft-bad-seed)
printf '{"codeSets": {}, "features": {"feat": {"says": "x", "code": {"web": ["apps/web/src/features/feat"]}, "screens": ["ghost"]}}}\n' >"$root/scripts/catalog/draft.seed.json"
expect 2 "a seed that contradicts the catalogs writes nothing" "the seed contradicts the catalogs" --root "$root" --draft "$root/out"
[ ! -e "$root/out/feat.json" ] || fail "a refused seed must write no file"

[ "$failures" = 0 ] || { echo "catalog tests: $failures failed"; exit 1; }
echo "catalog tests ok"
