#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/changes.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

repo=$work/repo
git init -qb main "$repo"
g() { git -C "$repo" -c user.email=t@example.com -c user.name=t -c commit.gpgsign=false "$@"; }
g commit -q --allow-empty -m base
base=$(g rev-parse HEAD)

change() {
  mkdir -p "$repo/$(dirname "$1")"
  : >"$repo/$1"
  g add -A
  g commit -qm "change $1"
}

flags() { (cd "$repo" && GITHUB_OUTPUT="$work/output" bash "$script" "$@" 2>&1); }

expect() {
  local desc=$1 want=$2 out
  shift 2
  out=$(flags "$@")
  [ "$out" = "$want" ] || fail "$desc: want $(tr '\n' ' ' <<<"$want"), got $(tr '\n' ' ' <<<"$out")"
}

change apps/api/main.go
expect "a go-api change flags only the backend" $'backend=true\nmobile=false\noverseer=false\nios=false' "$base"

change apps/expo/src/app.ts
expect "a client change adds the mobile job" $'backend=true\nmobile=true\noverseer=false\nios=false' "$base"

change apps/dashboard/src/x.tsx
expect "a dashboard change adds the overseer job" $'backend=true\nmobile=true\noverseer=true\nios=false' "$base"

change apps/ios/Altune/App/AltuneApp.swift
expect "a Swift app change adds the ios job" $'backend=true\nmobile=true\noverseer=true\nios=true' "$base"

before_strings=$(g rev-parse HEAD)
change packages/strings/en/common.json
expect "a strings change alone adds the ios job" $'backend=false\nmobile=false\noverseer=false\nios=true' "$before_strings"

expect "no base ref runs every job" $'backend=true\nmobile=true\noverseer=true\nios=true'

expect "an unknown base ref runs every job" $'backend=true\nmobile=true\noverseer=true\nios=true' no-such-ref

[ "$(tail -n 4 "$work/output")" = $'backend=true\nmobile=true\noverseer=true\nios=true' ] || fail "the flags are appended to GITHUB_OUTPUT"

repo=$work/docs-only
git init -qb main "$repo"
g commit -q --allow-empty -m base
base=$(g rev-parse HEAD)
change docs/readme.md
expect "a docs change runs no job" $'backend=false\nmobile=false\noverseer=false\nios=false' "$base"

change scripts/runner/node-deps.sh
expect "a runner script the jobs use runs them all but ios" $'backend=true\nmobile=true\noverseer=true\nios=false' "$base"

for path in packages/design-tokens/src/tokens.ts packages/icons/icons.json spec/cases/telemetry/events.json apps/api/openapi.json scripts/check/xcodebuild-ios.sh scripts/check/swift-app.pin; do
  repo=$work/ios-$(tr '/.' '__' <<<"$path")
  git init -qb main "$repo"
  g commit -q --allow-empty -m base
  base=$(g rev-parse HEAD)
  change "$path"
  out=$(flags "$base")
  grep -qx 'ios=true' <<<"$out" || fail "$path flags ios: $(tr '\n' ' ' <<<"$out")"
done

repo=$work/web-only
git init -qb main "$repo"
g commit -q --allow-empty -m base
base=$(g rev-parse HEAD)
change apps/web/src/main.tsx
out=$(flags "$base")
grep -qx 'ios=false' <<<"$out" || fail "a web-only change leaves ios off: $(tr '\n' ' ' <<<"$out")"

[ "$failures" = 0 ] || { echo "changes tests: $failures failed"; exit 1; }
echo "changes tests ok"
