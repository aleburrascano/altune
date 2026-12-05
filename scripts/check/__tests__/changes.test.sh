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

change services/go-api/main.go
expect "a go-api change flags only the backend" $'backend=true\nmobile=false\noverseer=false' "$base"

change client/src/app.ts
expect "a client change adds the mobile job" $'backend=true\nmobile=true\noverseer=false' "$base"

change apps/dashboard/src/x.tsx
expect "a dashboard change adds the overseer job" $'backend=true\nmobile=true\noverseer=true' "$base"

expect "no base ref runs every job" $'backend=true\nmobile=true\noverseer=true'

expect "an unknown base ref runs every job" $'backend=true\nmobile=true\noverseer=true' no-such-ref

[ "$(tail -n 3 "$work/output")" = $'backend=true\nmobile=true\noverseer=true' ] || fail "the flags are appended to GITHUB_OUTPUT"

repo=$work/docs-only
git init -qb main "$repo"
g commit -q --allow-empty -m base
base=$(g rev-parse HEAD)
change docs/readme.md
expect "a docs change runs no job" $'backend=false\nmobile=false\noverseer=false' "$base"

change scripts/runner/node-deps.sh
expect "a runner script the jobs use runs them all" $'backend=true\nmobile=true\noverseer=true' "$base"

[ "$failures" = 0 ] || { echo "changes tests: $failures failed"; exit 1; }
echo "changes tests ok"
