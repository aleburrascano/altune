#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
here=$PWD
fixture=$here/__tests__/fixtures/apps.json
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
failures=0
fail() { echo "FAIL $1"; failures=$((failures + 1)); }

beta=(BUNDLE_ID=com.altune.app.native MIN_OS=17.0 APP_NAME="Altune Beta" TAG_PREFIX=ios-beta-v IPA_NAME=AltuneBeta.ipa)

update() {
  env VERSION=0.1.0 SIZE=1234 REPO=aleburrascano/altune SOURCE="$work/apps.json" "$@" node "$here/update-altstore-source.mjs" 2>&1
}
check() {
  env VERSION=0.1.0 BUNDLE_ID=com.altune.app.native MIN_OS=17.0 node "$here/check-altstore-source.mjs" "$@" 2>&1
}
field() { node -e 'const s=JSON.parse(require("fs").readFileSync(process.argv[1]));const a=s.apps.filter(x=>x.bundleIdentifier===process.argv[2]);console.log(eval("a[0]."+process.argv[3]))' "$work/apps.json" "$1" "$2"; }

cp "$fixture" "$work/apps.json"
node -e 'const f=process.argv[1];if(JSON.stringify(JSON.parse(require("fs").readFileSync(f)),null,2)+"\n"!==require("fs").readFileSync(f,"utf8"))process.exit(1)' "$fixture" \
  || fail "the fixture is not in the script's output format, so the byte-identical test proves nothing"

update "${beta[@]}" >/dev/null || fail "adding the Beta app failed"
[ "$(node -e 'console.log(JSON.parse(require("fs").readFileSync(process.argv[1])).apps.length)' "$work/apps.json")" = 2 ] || fail "Beta did not become a second app"
[ "$(field com.altune.app.native name)" = "Altune Beta" ] || fail "Beta name: $(field com.altune.app.native name)"
[ "$(field com.altune.app.native minOSVersion)" = "17.0" ] || fail "Beta minOSVersion"
[ "$(field com.altune.app.native 'versions[0].downloadURL')" = "https://github.com/aleburrascano/altune/releases/download/ios-beta-v0.1.0/AltuneBeta.ipa" ] || fail "Beta downloadURL"
[ "$(field com.altune.app.native developerName)" = "Alessandro Burrascano" ] || fail "Beta did not take the developer from the source"
[ "$(field com.altune.app minOSVersion)" = "15.1" ] || fail "the com.altune.app minOSVersion changed"
check "$fixture" "$work/apps.json" >/dev/null || fail "check refused a correct source: $(check "$fixture" "$work/apps.json")"

node -e '
const fs = require("fs");
const text = (p) => JSON.parse(fs.readFileSync(p, "utf8")).apps[0];
if (JSON.stringify(text(process.argv[1]), null, 2) !== JSON.stringify(text(process.argv[2]), null, 2)) process.exit(1);
' "$fixture" "$work/apps.json" || fail "the com.altune.app entry is not byte-identical after the Beta update"

cp "$work/apps.json" "$work/once.json"
update "${beta[@]}" >/dev/null || fail "a second run failed"
[ "$(field com.altune.app.native 'versions.length')" = 1 ] || fail "a rerun at the same version duplicated it"
node -e 'const [a,b]=process.argv.slice(1).map(p=>JSON.parse(require("fs").readFileSync(p)).apps[1]);delete a.versionDate;delete b.versionDate;process.exit(JSON.stringify(a)===JSON.stringify(b)?0:1)' "$work/once.json" "$work/apps.json" \
  || fail "a rerun changed the Beta entry"

update "${beta[@]}" VERSION=0.2.0 SIZE=99 >/dev/null || fail "a newer Beta version failed"
[ "$(field com.altune.app.native 'versions.map(v=>v.version).join()')" = "0.2.0,0.1.0" ] || fail "the new Beta version did not go first"
[ "$(field com.altune.app.native 'version')" = "0.2.0" ] || fail "the Beta top-level version is stale"

cp "$fixture" "$work/apps.json"
update VERSION=2.2.7 >/dev/null || fail "the defaults failed"
[ "$(field com.altune.app 'versions[0].version')" = "2.2.7" ] || fail "the default version was not added"
[ "$(field com.altune.app 'versions[0].minOSVersion')" = "15.1" ] || fail "the default minOS is not 15.1"
[ "$(field com.altune.app 'versions[0].downloadURL')" = "https://github.com/aleburrascano/altune/releases/download/v2.2.7/Altune.ipa" ] || fail "the default downloadURL changed shape"
[ "$(field com.altune.app 'versions.length')" = 3 ] || fail "the history was lost"

cp "$fixture" "$work/apps.json"
update "${beta[@]}" SIZE=abc >/dev/null && fail "a bad SIZE was accepted"
update "${beta[@]}" REPO= >/dev/null && fail "a missing REPO was accepted"
cmp -s "$fixture" "$work/apps.json" || fail "a failed run still wrote the source"
node -e 'const f=JSON.parse(require("fs").readFileSync(process.argv[1]));f.apps.push(structuredClone(f.apps[0]));require("fs").writeFileSync(process.argv[1],JSON.stringify(f))' "$work/apps.json"
out=$(update "${beta[@]}" BUNDLE_ID=com.altune.app) && fail "a duplicated bundle id was accepted"
case "$out" in *"lists com.altune.app 2 times"*) ;; *) fail "duplicate gave no clear error: $out" ;; esac

cp "$fixture" "$work/apps.json"
update "${beta[@]}" >/dev/null
node -e 'const f=JSON.parse(require("fs").readFileSync(process.argv[1]));f.apps[0].size=1;require("fs").writeFileSync(process.argv[1],JSON.stringify(f,null,2))' "$work/apps.json"
out=$(check "$fixture" "$work/apps.json") && fail "check missed a changed com.altune.app entry"
case "$out" in *"an app other than com.altune.app.native changed"*) ;; *) fail "changed com.altune.app entry gave no clear error: $out" ;; esac

cp "$fixture" "$work/apps.json"
out=$(check "$fixture" "$work/apps.json") && fail "check passed a source with no Beta entry"
case "$out" in *"lists com.altune.app.native 0 times"*) ;; *) fail "missing Beta gave no clear error: $out" ;; esac

[ "$failures" -eq 0 ] || exit 1
echo "update-altstore-source tests ok"
