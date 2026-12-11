#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/genspec.mjs
repo=$(git rev-parse --show-toplevel)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

new_tree() {
  local root=$work/$1
  mkdir -p "$root/spec/errors" "$root/spec/events"
  cp "$repo/spec/errors/codes.json" "$root/spec/errors/codes.json"
  cp "$repo/spec/events/catalog.json" "$root/spec/events/catalog.json"
  grep -o '"owner": "[^"]*"' "$repo/spec/errors/codes.json" | cut -d'"' -f4 | while read -r owner; do
    mkdir -p "$root/$owner"
  done
  echo "$root"
}

expect() {
  local want=$1 desc=$2 pattern=$3 out code=0
  shift 3
  out=$(node "$script" "$@" 2>&1) || code=$?
  [ "$code" = "$want" ] || { fail "$desc: want exit $want, got $code: $out"; return; }
  [ -z "$pattern" ] || grep -qF -- "$pattern" <<<"$out" || fail "$desc: output lacks '$pattern': $out"
}

expect 0 "the repo's generated files match its catalog" "match spec/" --check "$repo"

root=$(new_tree fresh)
node "$script" "$root" >/dev/null
expect 0 "a tree generated from the catalog passes the check" "match spec/" --check "$root"
expect 0 "a second write changes nothing" "4 of 4 generated files were already current" "$root"

go_file=$root/apps/api/shared/apierror/codes.generated.go
printf '%s\n' "package apierror" >"$go_file"
expect 1 "a hand-edited generated file fails the check, naming it" "codes.generated.go differs" --check "$root"
[ "$(cat "$go_file")" = "package apierror" ] || fail "--check wrote a file"

root=$(new_tree missing-file)
expect 1 "a tree with no generated file fails the check" "differs from a fresh generation" --check "$root"

mutate() {
  local root=$1 from=$2 to=$3
  node -e '
    const fs = require("node:fs");
    const [file, from, to] = process.argv.slice(1);
    const text = fs.readFileSync(file, "utf8");
    if (!text.includes(from)) process.exit(3);
    fs.writeFileSync(file, text.replace(from, to));
  ' "$root/spec/errors/codes.json" "$from" "$to" || fail "test setup: '$from' is not in the catalog"
}

root=$(new_tree unknown-kind)
mutate "$root" '"kind": "not_found", "go": "CodeCatalogTrackNotFound"' '"kind": "gone", "go": "CodeCatalogTrackNotFound"'
expect 1 "an undeclared kind is refused with the entry and field" "codes[30] (library.track_not_found).kind" "$root"

root=$(new_tree unknown-field)
mutate "$root" '"title": "Track not found"' '"title": "Track not found", "status": 404'
expect 1 "a field of its own, such as a status on a code, is refused" 'unknown field "status"' "$root"

root=$(new_tree duplicate)
mutate "$root" '"code": "library.playlist_not_found"' '"code": "library.track_not_found"'
expect 1 "a duplicate code is refused" "already used by library.track_not_found" "$root"

root=$(new_tree missing-owner)
rmdir "$root/apps/api/library"
expect 1 "an owner folder that does not exist is refused" "apps/api/library does not exist" "$root"

root=$(new_tree auth-title)
mutate "$root" '"code": "bad_json", "surface": "auth"' '"code": "bad_json", "title": "Bad", "surface": "auth"'
expect 1 "an auth code with a title is refused" "an auth code has no title" "$root"

root=$(new_tree no-meaning)
mutate "$root" '"meaning": "The request body is not valid JSON; nothing was changed."' '"meaning": ""'
expect 1 "an empty meaning is refused" ".meaning" "$root"

expect 2 "a stray flag is a usage error" "usage:" --nope

[ "$failures" = 0 ] || exit 1
echo "genspec: all cases passed"
