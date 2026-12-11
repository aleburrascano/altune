#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/screens.mjs
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

SEARCH='{"name": "search", "route": "/search", "access": "signed_in", "platforms": ["web", "ios"]}'
LIB_ALBUM='{"name": "library_album", "route": "/library/albums/:identityKey", "access": "signed_in", "platforms": ["web", "ios"]}'
SIGN_IN='{"name": "sign_in", "route": "/sign-in", "access": "signed_out", "platforms": ["web", "ios"]}'
WEB_ONLY='{"name": "not_found", "route": "*", "access": "signed_in", "platforms": ["web"], "senderReason": "iOS has no address a person can mistype"}'
EVENT='{"name": "screen_view", "channel": "operational", "status": "live", "senders": {"web": "outbox", "ios": "outbox"}, "aliases": [], "meaning": "A screen came into view.", "fields": {}, "example": {}}'

new_tree() {
  local root=$work/$1
  mkdir -p "$root/spec/events" "$root/apps/ios/Altune/Screens"
  printf '{"idKinds": {}, "screens": [%s], "events": [%s]}\n' "$2" "$EVENT" >"$root/spec/events/catalog.json"
  echo "$root"
}

swift_source() { printf '%s\n' "$2" >"$1/apps/ios/Altune/Screens/Shown.swift"; }

expect() {
  local want=$1 desc=$2 root=$3 pattern=$4 out code=0
  out=$(node "$script" "$root" 2>&1) || code=$?
  [ "$code" = "$want" ] || { fail "$desc: want exit $want, got $code: $out"; return; }
  [ -z "$pattern" ] || grep -qF -- "$pattern" <<<"$out" || fail "$desc: output lacks '$pattern': $out"
}

root=$(new_tree ok "$SEARCH, $LIB_ALBUM, $SIGN_IN, $WEB_ONLY")
swift_source "$root" 'struct A: View { var body: some View { Text("a").screenView(.search).screenView(.signIn) } }
enum R {
    case album
    var screen: Screen {
        switch self {
        case .album: .libraryAlbum
        }
    }
}
struct B: View { let route: R; var body: some View { Text("b").screenView(route.screen) } }'
expect 0 "a screen named directly or by a screen property passes, a web-only one needs no iOS name" "$root" "3 iOS screens match"

root=$(new_tree named-property "$SEARCH, $SIGN_IN")
swift_source "$root" 'struct A: View {
    private var overlayScreen: Screen {
        switch phase {
        case .signedOut: .signIn
        default: .search
        }
    }
    var body: some View { Text("a").screenView(overlayScreen) }
}'
expect 0 "a property of any name that returns a Screen and is passed to screenView names its cases, a default case included" "$root" "2 iOS screens match"

root=$(new_tree unused-property "$SEARCH, $SIGN_IN")
swift_source "$root" 'struct A: View {
    private var overlayScreen: Screen {
        switch phase {
        case .signedOut: .signIn
        default: .search
        }
    }
}'
expect 1 "a property that returns a Screen but is never passed to screenView names nothing" "$root" "never names .search"

root=$(new_tree missing "$SEARCH, $SIGN_IN")
swift_source "$root" 'struct A: View { var body: some View { Text("a").screenView(.search) } }'
expect 1 "a catalog screen no iOS code names fails" "$root" "never names .signIn"

root=$(new_tree extra "$SEARCH")
swift_source "$root" 'struct A: View { var body: some View { Text("a").screenView(.search).screenView(.settings) } }'
expect 1 "a screen the catalog lacks fails" "$root" "names the screen .settings"

root=$(new_tree property-extra "$SEARCH")
swift_source "$root" 'enum R {
    var screen: Screen {
        switch self {
        case .a: .search
        case .b: .invented
        }
    }
    var body: some View { Text("a").screenView(screen) }
}'
expect 1 "an extra case in a screen property fails" "$root" "names the screen .invented"

root=$(new_tree empty "$SEARCH")
expect 2 "an app folder with no Swift file is an unreadable tree" "$root" "holds no .swift file"

root=$(new_tree bad-catalog "$SEARCH")
printf '{"idKinds": {}, "events": []}\n' >"$root/spec/events/catalog.json"
swift_source "$root" 'struct A {}'
expect 2 "an invalid catalog is an unreadable tree" "$root" "is not valid"

if [ "$failures" -gt 0 ]; then
  echo "$failures failure(s)"
  exit 1
fi
echo "screens tests ok"
