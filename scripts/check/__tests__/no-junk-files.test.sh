#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/no-junk-files.mjs
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

commit() {
  git -C "$1" add -A
  git -C "$1" -c user.name=test -c user.email=test@example.invalid -c commit.gpgsign=false commit -q -m "$2"
}

new_repo() {
  local repo=$work/$1
  mkdir -p "$repo/apps/api/overseer/webui/dist" "$repo/scripts/check"
  git -C "$repo" init -q
  printf '%s\n' 'package main' >"$repo/apps/api/main.go"
  printf '%s\n' '# Notes' >"$repo/README.md"
  : >"$repo/apps/api/overseer/webui/dist/.gitkeep"
  : >"$repo/scripts/check/__init__.py"
  commit "$repo" base
  echo "$repo"
}

run_in() {
  (cd "$1" && node "$script" 2>&1)
}

expect() {
  local want=$1 desc=$2 repo=$3 pattern=$4 out code=0
  out=$(run_in "$repo") || code=$?
  [ "$code" = "$want" ] || { fail "$desc: want exit $want, got $code: $out"; return; }
  [ -z "$pattern" ] || grep -qF -- "$pattern" <<<"$out" || fail "$desc: output lacks '$pattern': $out"
}

repo=$(new_repo clean)
expect 0 "a tree with source, docs, and allowed empty files passes" "$repo" "none is empty"

repo=$(new_repo empty)
: >"$repo/apps/api/notes.txt"
commit "$repo" "empty file"
expect 1 "an empty file with no reason fails" "$repo" "apps/api/notes.txt is an empty file"
expect 1 "the empty-file failure names the fix" "$repo" "git rm -- apps/api/notes.txt"

repo=$(new_repo zz)
printf '%s\n' 'package main' >"$repo/apps/api/zz_long.go"
commit "$repo" "probe file"
expect 1 "a zz_ file fails" "$repo" "apps/api/zz_long.go is a zz_ scratch file"

for junk in .DS_Store notes.orig notes.rej notes.swp notes~; do
  repo=$(new_repo "junk-$junk")
  printf '%s\n' 'x' >"$repo/scripts/check/$junk"
  commit "$repo" "junk"
  expect 1 "editor or OS junk $junk fails" "$repo" "scripts/check/$junk is editor or OS junk"
done

repo=$(new_repo elf)
printf '\177ELF\002\001\001\000' >"$repo/apps/api/vet"
commit "$repo" "stray vet binary"
expect 1 "a tracked ELF binary fails" "$repo" "apps/api/vet is a stray ELF executable"

repo=$(new_repo macho)
printf '\317\372\355\376\007\000\000\001' >"$repo/apps/api/tool"
commit "$repo" "stray mach-o binary"
expect 1 "a tracked Mach-O binary fails" "$repo" "apps/api/tool is a stray Mach-O executable"

repo=$(new_repo untracked)
printf '%s\n' 'x' >"$repo/scratch.orig"
: >"$repo/apps/api/vet"
expect 0 "junk that is not tracked is not this check's concern" "$repo" "none is empty"

[ "$failures" = 0 ] && echo "no-junk-files.test.sh: all cases pass"
exit "$failures"
