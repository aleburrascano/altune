#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/shared-cases.mjs
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

# A scratch tree with one case file, packages/test-cases/play/queue.json, and no tests.
new_tree() {
  local root=$work/$1
  mkdir -p "$root/packages/test-cases/play" "$root/apps/web/src/__tests__" "$root/apps/ios/AltuneKit/Tests/PlayTests"
  printf '%s\n' '{}' >"$root/packages/test-cases/play/queue.json"
  echo "$root"
}

web_test() { printf '%s\n' "$2" >"$1/apps/web/src/__tests__/queue.test.ts"; }
swift_test() { printf '%s\n' "$2" >"$1/apps/ios/AltuneKit/Tests/PlayTests/QueueTests.swift"; }

expect() {
  local want=$1 desc=$2 root=$3 pattern=$4 out code=0
  out=$(node "$script" "$root" 2>&1) || code=$?
  [ "$code" = "$want" ] || { fail "$desc: want exit $want, got $code: $out"; return; }
  [ -z "$pattern" ] || grep -qF -- "$pattern" <<<"$out" || fail "$desc: output lacks '$pattern': $out"
}

root=$(new_tree both)
web_test "$root" "const cases = loadCases('play', 'queue.json');"
swift_test "$root" 'let file = try TestCases.decode(File.self, at: "play/queue.json")'
expect 0 "a case file loaded by both sides passes" "$root" "all 1 case files"

root=$(new_tree none)
expect 1 "a case file nobody loads fails" "$root" "packages/test-cases/play/queue.json is not loaded by the web and swift tests"

root=$(new_tree web-only)
web_test "$root" "const cases = namedCases('queue.json', 'rows');"
expect 1 "a case file only web loads fails, naming swift" "$root" "not loaded by the swift tests"

root=$(new_tree swift-only)
swift_test "$root" 'let data = try TestCases.data("play/queue.json")'
expect 1 "a case file only swift loads fails, naming web" "$root" "not loaded by the web tests"

root=$(new_tree comments)
web_test "$root" "// loadCases('play', 'queue.json')
/* namedCases('queue.json') */"
swift_test "$root" '// try TestCases.decode(File.self, at: "play/queue.json")
/* /* nested */ TestCases.data("play/queue.json") */'
expect 1 "a loader call inside a comment does not count" "$root" "not loaded by the web and swift tests"

root=$(new_tree list)
web_test "$root" "expect(files).toEqual(['queue.json']);"
swift_test "$root" 'let names = ["play/queue.json"]'
expect 1 "a list of expected names is not a load" "$root" "not loaded by the web and swift tests"

root=$(new_tree not-a-test)
mkdir -p "$root/apps/web/src/features"
printf '%s\n' "loadCases('play', 'queue.json');" >"$root/apps/web/src/features/queue.ts"
swift_test "$root" 'TestCases.data("play/queue.json")'
expect 1 "a loader call outside a test file does not count" "$root" "not loaded by the web tests"

root=$(new_tree dup)
mkdir -p "$root/packages/test-cases/other"
printf '%s\n' '{}' >"$root/packages/test-cases/other/queue.json"
expect 1 "two case files with one name fail, since a loader call must name one" "$root" "give each case file a unique name"

root=$work/empty
mkdir -p "$root"
expect 2 "a tree with no case files could not be checked" "$root" "nothing to check"

[ "$failures" = 0 ] || { echo "shared-cases tests: $failures failed"; exit 1; }
echo "shared-cases tests ok"
