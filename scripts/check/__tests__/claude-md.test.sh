#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/claude-md.mjs
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

commit() {
  git -C "$1" add -A
  git -C "$1" -c user.name=test -c user.email=test@example.invalid -c commit.gpgsign=false commit -q -m "$2"
}

lines() {
  local n=$1 i
  for ((i = 1; i <= n; i++)); do echo "- line $i"; done
}

new_repo() {
  local repo=$work/$1
  mkdir -p "$repo/apps/api/search" "$repo/apps/web" "$repo/packages/icons" "$repo/apps/api/scripts"
  git -C "$repo" init -q
  lines 15 >"$repo/CLAUDE.md"
  printf '%s\n' 'package main' >"$repo/apps/api/main.go"
  for folder in apps/api apps/web apps/api/search packages/icons; do
    printf '%s\n' 'The job.' >"$repo/$folder/README.md"
    printf '%s\n' '@README.md' >"$repo/$folder/CLAUDE.md"
  done
  printf '%s\n' 'Scripts.' >"$repo/apps/api/scripts/README.md"
  commit "$repo" base
  echo "$repo"
}

expect() {
  local want=$1 desc=$2 repo=$3 pattern=$4 out code=0
  out=$(cd "$repo" && node "$script" 2>&1) || code=$?
  [ "$code" = "$want" ] || { fail "$desc: want exit $want, got $code: $out"; return; }
  [ -z "$pattern" ] || grep -qF -- "$pattern" <<<"$out" || fail "$desc: output lacks '$pattern': $out"
}

repo=$(new_repo clean)
expect 0 "a 15-line root and one-line area and module files pass, and a scripts README needs none" "$repo" "the root, 2 areas and 2 module"

repo=$(new_repo root-16)
lines 16 >"$repo/CLAUDE.md"
commit "$repo" "long root"
expect 1 "a 16-line root CLAUDE.md fails" "$repo" "CLAUDE.md: 16 lines; the root holds at most 15"

repo=$(new_repo area-extra)
printf '%s\n' '@README.md' 'Run npm test.' >"$repo/apps/web/CLAUDE.md"
commit "$repo" "area extra"
expect 1 "an area CLAUDE.md with a second line fails" "$repo" "put commands, traps and rules in apps/web/README.md"

repo=$(new_repo root-missing)
git -C "$repo" rm -q CLAUDE.md
commit "$repo" "no root"
expect 1 "a missing root CLAUDE.md fails" "$repo" "CLAUDE.md: missing; the root"

repo=$(new_repo area-missing)
mkdir -p "$repo/apps/ios"
printf '%s\n' 'iOS.' >"$repo/apps/ios/README.md"
commit "$repo" "new app"
expect 1 "a new app without a CLAUDE.md fails" "$repo" "apps/ios/CLAUDE.md: missing"

repo=$(new_repo area-blank)
printf '%s\n' '@README.md' '' >"$repo/apps/web/CLAUDE.md"
commit "$repo" "import and a blank line"
expect 1 "an area CLAUDE.md with a blank second line fails" "$repo" "apps/web/CLAUDE.md: is not exactly the one line"

repo=$(new_repo area-symlink)
rm "$repo/apps/web/CLAUDE.md"
ln -s README.md "$repo/apps/web/CLAUDE.md"
commit "$repo" "area symlink"
expect 1 "an area CLAUDE.md that is a symlink fails" "$repo" "apps/web/CLAUDE.md: is a symlink"

repo=$(new_repo area-no-readme)
git -C "$repo" rm -q apps/web/README.md
commit "$repo" "no area README"
expect 1 "an area CLAUDE.md with no README beside it fails" "$repo" "imports apps/web/README.md, which is not tracked"

repo=$(new_repo root-empty)
printf '\n\n' >"$repo/CLAUDE.md"
commit "$repo" "blank root"
expect 1 "a root CLAUDE.md of blank lines fails" "$repo" "CLAUDE.md: holds no rules"

repo=$(new_repo module-extra)
printf '%s\n' '@README.md' 'Run go test.' >"$repo/apps/api/search/CLAUDE.md"
commit "$repo" "module extra"
expect 1 "a module CLAUDE.md with a second line fails" "$repo" "apps/api/search/CLAUDE.md: is not exactly the one line"

repo=$(new_repo module-missing)
git -C "$repo" rm -q packages/icons/CLAUDE.md
commit "$repo" "no module doc"
expect 1 "a module README without a CLAUDE.md fails" "$repo" "packages/icons/CLAUDE.md: missing"

repo=$(new_repo module-symlink)
rm "$repo/packages/icons/CLAUDE.md"
ln -s README.md "$repo/packages/icons/CLAUDE.md"
commit "$repo" "symlink"
expect 1 "a module CLAUDE.md that is a symlink fails" "$repo" "packages/icons/CLAUDE.md: is a symlink"

repo=$(new_repo no-readme)
mkdir -p "$repo/apps/api/library"
printf '%s\n' '@README.md' >"$repo/apps/api/library/CLAUDE.md"
commit "$repo" "orphan"
expect 1 "a module CLAUDE.md with no README beside it fails" "$repo" "imports apps/api/library/README.md, which is not tracked"

repo=$(new_repo usage)
code=0
out=$(cd "$repo" && node "$script" extra 2>&1) || code=$?
[ "$code" = 2 ] || fail "an argument is a usage error: want exit 2, got $code: $out"

[ "$failures" = 0 ] && echo "claude-md.test.sh: all cases pass"
exit "$failures"
