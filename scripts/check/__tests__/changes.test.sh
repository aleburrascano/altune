#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/changes.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0
unset GITHUB_REF
every_flag=$'backend=true\noverseer=true\nios=true'

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

g() { git -C "$repo" -c user.email=t@example.com -c user.name=t -c commit.gpgsign=false "$@"; }

new_repo() {
  repo=$work/$1
  git init -qb main "$repo"
  g commit -q --allow-empty -m base
  base=$(g rev-parse HEAD)
}

change() {
  mkdir -p "$repo/$(dirname "$1")"
  printf '%s\n' "${2:-}" >>"$repo/$1"
  g add -A
  g commit -qm "change $1"
}

flags() { (cd "$repo" && GITHUB_OUTPUT="$work/output" bash "$script" "$@" 2>"$work/why"); }

expect() {
  local desc=$1 want=$2 out
  shift 2
  out=$(flags "$@")
  [ "$out" = "$want" ] || fail "$desc: want $(tr '\n' ' ' <<<"$want"), got $(tr '\n' ' ' <<<"$out")"
}

says() { grep -qF -- "$1" "$work/why" || fail "the reason must say '$1': $(cat "$work/why")"; }

new_repo code
change apps/api/main.go
expect "a go-api change flags only the backend" $'backend=true\noverseer=false\nios=false' "$base"
says "backend=true: apps/api/main.go changed"
says "ios=false: no changed file reaches it"

change apps/dashboard/src/x.tsx
expect "a dashboard change adds the overseer job" $'backend=true\noverseer=true\nios=false' "$base"

change apps/ios/Altune/App/AltuneApp.swift
expect "a Swift app change adds the ios job" "$every_flag" "$base"

expect "no base ref runs every job" "$every_flag"
says "no base to compare with, so everything runs"

expect "an unknown base ref runs every job" "$every_flag" no-such-ref
says "no merge base with no-such-ref, so everything runs"

[ "$(tail -n 3 "$work/output")" = "$every_flag" ] || fail "the flags are appended to GITHUB_OUTPUT"

new_repo docs-only
change docs/readme.md
expect "a docs change runs no job" $'backend=false\noverseer=false\nios=false' "$base"

out=$(cd "$repo" && GITHUB_REF=refs/heads/main bash "$script" "$base" 2>"$work/why")
[ "$out" = "$every_flag" ] || fail "main runs every job, whatever changed: $out"
says "main runs everything"

out=$(cd "$repo" && GITHUB_REF=refs/heads/pr/12 bash "$script" "$base" 2>/dev/null)
[ "$out" = $'backend=false\noverseer=false\nios=false' ] || fail "a pull request branch is filtered: $out"

change scripts/runner/node-deps.sh
expect "a runner script the jobs use runs them all but ios" $'backend=true\noverseer=true\nios=false' "$base"

flag_for() {
  local name=$1 path=$2 want=$3 out
  new_repo "$name-$(tr '/. ' '___' <<<"$path")"
  change "$path"
  out=$(flags "$base")
  grep -qx "$name=$want" <<<"$out" || fail "$path must give $name=$want: $(tr '\n' ' ' <<<"$out")"
}

for path in \
  apps/ios/Altune/Screens/Search/DiscoverScreen.swift apps/ios/AltuneTests/AuthModelTests.swift apps/ios/AltuneUITests/SmokeTests.swift \
  apps/ios/Altune.xcodeproj/project.pbxproj apps/ios/Config/Altune-Info.plist apps/ios/AltuneKit/Package.swift \
  apps/ios/AltuneKit/Sources/AltuneSearch/Core/Rank.swift apps/ios/AltuneKit/Sources/AltuneStrings/Strings.swift apps/ios/a-new-folder/x.swift \
  apps/ios/scripts/xcodebuild.sh apps/ios/scripts/app.pin apps/ios/scripts/timing-summary.sh \
  packages/design-tokens/generated/swift/Tokens.swift packages/design-tokens/fonts/Inter_400Regular.ttf \
  spec/cases/telemetry/events.json apps/api/openapi.json scripts/check/changes.sh; do
  flag_for ios "$path" true
done

for path in \
  apps/ios/README.md apps/ios/CLAUDE.md apps/ios/.swiftlint.yml apps/ios/checks/build.sh apps/ios/Tools/OpenAPIGenerator/Package.swift \
  apps/ios/AltuneKit/Tests/AltuneSearchTests/CoreTests.swift apps/ios/AltuneKit/Sources/AltuneSearch/README.md \
  apps/ios/scripts/checks.sh apps/ios/scripts/swiftlint.pin apps/ios/scripts/__tests__/xcodebuild.test.sh \
  packages/design-tokens/src/tokens.ts packages/icons/icons.json packages/strings/en/common.json apps/web/src/main.tsx; do
  flag_for ios "$path" false
done

for path in spec/events/catalog.json docs/features/search/notes.md docs/providers/schema/deezer.yaml apps/dashboard/src/test/fixtures/series.json; do
  flag_for backend "$path" true
done
flag_for backend docs/adr/one.md false

workflow=.github/workflows/pr-checks.yml
write_workflow() {
  mkdir -p "$repo/.github/workflows"
  cat >"$repo/$workflow" <<YML
name: pr-checks
env:
  SHARED: ${shared:-one}
jobs:
  changes:
    steps:
      - run: ${changes_step:-select}
  backend-tests-shard:
    steps:
      - run: ${backend_step:-go test}
  backend-tests:
    steps:
      - run: gate
  ios-simulator:
    steps:
      - run: ${ios_step:-xcodebuild}
  precheck:
    steps:
      - run: ${precheck_step:-checks}
YML
  g add -A
  g commit -qm workflow
}

edit_workflow() {
  local desc=$1 want=$2
  new_repo "workflow-$(tr -c 'a-z\n' '-' <<<"$desc")"
  (unset shared changes_step backend_step ios_step precheck_step; write_workflow)
  base=$(g rev-parse HEAD)
  write_workflow
  expect "$desc" "$want" "$base"
}

precheck_step=other edit_workflow "a change to the precheck job reaches neither the backend nor the ios job" $'backend=false\noverseer=false\nios=false'
ios_step=other edit_workflow "a change to the ios job reaches the ios job alone" $'backend=false\noverseer=false\nios=true'
says "$workflow changed outside the other jobs"
backend_step=other edit_workflow "a change to the go test job reaches the backend alone" $'backend=true\noverseer=false\nios=false'
changes_step=other edit_workflow "a change to the changes job reaches every job" "$every_flag"
shared=two edit_workflow "a change above the jobs reaches every job" "$every_flag"

new_repo workflow-without-the-job
write_workflow
base=$(g rev-parse HEAD)
sed -i 's/^  ios-simulator:/  ios-sim:/' "$repo/$workflow"
g commit -qam "rename the job"
out=$(flags "$base")
grep -qx 'ios=true' <<<"$out" || fail "a job this script cannot find in the workflow runs: $(tr '\n' ' ' <<<"$out")"

new_repo go-tests-read
count=0
while read -r pattern _; do
  case $pattern in '*!'* | '*.md') continue ;; esac
  count=$((count + 1))
  g checkout -q --detach "$base"
  change "${pattern//\*/x}"
  grep -qx 'backend=true' <<<"$(flags "$base")" || fail "apps/api/scripts/test-reads names $pattern, and a change there must start the Go jobs: $(cat "$work/why")"
done <"${script%/*}/../../apps/api/scripts/test-reads"
[ "$count" -gt 10 ] || fail "test-reads named only $count patterns, so the test of them proved nothing"

[ "$failures" = 0 ] || { echo "changes tests: $failures failed"; exit 1; }
echo "changes tests ok"
