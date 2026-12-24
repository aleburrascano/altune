#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
script=$PWD/search-suite-limits.sh
head_root=$(CDPATH='' cd -- "$PWD/../../.." >/dev/null 2>&1 && pwd)
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

failed() { echo "FAIL $1"; fail=1; }

repo=$work/repo
app=$repo/apps/ios
DIR="$app/AltuneKit/Tests/AltuneSearchTests"
mkdir -p "$app/scripts" "$DIR/Support"
cp "$PWD/app.pin" "$app/scripts/"
git -C "$repo" init -q

run() { git -C "$repo" add -A -- .; OUT=$(bash "$script" "$repo" 2>&1); CODE=$?; }
expect() { [ "$CODE" = "$1" ] || failed "want exit $1 got $CODE: $2: $OUT"; }
expect_out() { grep -qF -- "$1" <<<"$OUT" || failed "output should mention '$1': $OUT"; }

cat >"$DIR/Clean.swift" <<'SWIFT'
import Testing

@MainActor
@Suite("A suite on one line (with brackets in its title)", .timeLimit(.minutes(1)))
struct CleanTests {
    @Test("a test")
    func works() {}
}

@Suite(
    "A suite whose title is on its own line",
    .timeLimit(.minutes(1)))
@MainActor
struct WrappedTests {
    @Test func works() {}
}

extension CleanTests {
    @Test("a test in an extension of a suite")
    func alsoWorks() {}
}

private struct Helper {
    let value = 1
}
SWIFT
cat >"$DIR/Support/Elsewhere.swift" <<'SWIFT'
extension WrappedTests {
    @Test func fromAnotherFile() {}
}
SWIFT
run
expect 0 "suites with limits, a title on its own line and extensions of suites pass"
expect_out "every one of 2 suites in 2 Swift files has a time limit"

cat >"$DIR/NoLimit.swift" <<'SWIFT'
import Testing

@Suite("A suite with no limit")
struct NoLimitTests {
    @Test func works() {}
}

@Suite(
    "A wrapped suite with no limit (and a bracket in its title)"
)
struct WrappedNoLimitTests {
    @Test func works() {}
}
SWIFT
run
expect 1 "a suite with no time limit fails"
expect_out "apps/ios/AltuneKit/Tests/AltuneSearchTests/NoLimit.swift:3: an @Suite with no .timeLimit("
expect_out "NoLimit.swift:8: an @Suite with no .timeLimit("
grep -q "Clean.swift" <<<"$OUT" && failed "the clean file should not be named: $OUT"
rm "$DIR/NoLimit.swift"

cat >"$DIR/Bare.swift" <<'SWIFT'
@Suite
struct BareTests {
    @Test func works() {}
}
SWIFT
run
expect 1 "a bare @Suite with no traits fails"
expect_out "Bare.swift:1: an @Suite with no .timeLimit("
rm "$DIR/Bare.swift"

cat >"$DIR/Implicit.swift" <<'SWIFT'
import Testing

@MainActor
struct ImplicitTests {
    @Test func works() {}
}
SWIFT
run
expect 1 "a type with @Test members and no @Suite fails"
expect_out "Implicit.swift:4: ImplicitTests holds @Test members and has no @Suite"
rm "$DIR/Implicit.swift"

cat >"$DIR/Orphan.swift" <<'SWIFT'
extension UnknownTests {
    @Test func works() {}
}
SWIFT
run
expect 1 "an extension with @Test members of a type no @Suite declares fails"
expect_out "Orphan.swift:1: an extension holds @Test members for UnknownTests, which no @Suite declares"
rm "$DIR/Orphan.swift"

run
expect 0 "the tree passes again once the violations are gone"

rm -rf "$DIR"
mkdir -p "$DIR"
cat >"$DIR/Plain.swift" <<'SWIFT'
struct Plain {}
SWIFT
run
expect 2 "a tree with Swift files but no @Suite is an error, not a pass"

rm -rf "$DIR"
run
expect 2 "a tree with no file to check is an error, not a pass"

OUT=$(bash "$script" "$work" 2>&1); CODE=$?
expect 2 "a folder that is not a checkout is an error"

OUT=$(bash "$script" "$head_root" 2>&1); CODE=$?
expect 0 "the checkout itself passes"

[ "$fail" = 0 ] && echo "search-suite-limits tests passed"
exit "$fail"
