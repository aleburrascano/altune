#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/go-sum-paired.sh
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
  mkdir -p "$repo/apps/api" "$repo/tools"
  git -C "$repo" init -q
  printf '%s\n' 'module example/api' >"$repo/apps/api/go.mod"
  printf '%s\n' 'example.com/dep v1.0.0 h1:aaaa=' >"$repo/apps/api/go.sum"
  printf '%s\n' 'module example/tools' >"$repo/tools/go.mod"
  printf '%s\n' 'example.com/tool v1.0.0 h1:bbbb=' >"$repo/tools/go.sum"
  commit "$repo" base
  echo "$repo"
}

run_in() {
  (cd "$1" && bash "$script" "$2" 2>&1)
}

expect() {
  local want=$1 desc=$2 repo=$3 base=$4 pattern=$5 out code=0
  out=$(run_in "$repo" "$base") || code=$?
  [ "$code" = "$want" ] || { fail "$desc: want exit $want, got $code: $out"; return; }
  [ -z "$pattern" ] || grep -qF -- "$pattern" <<<"$out" || fail "$desc: output lacks '$pattern': $out"
}

repo=$(new_repo clean)
expect 0 "a range with no change passes" "$repo" HEAD ""

repo=$(new_repo gomod-only)
printf '%s\n' 'go 1.24' >>"$repo/apps/api/go.mod"
commit "$repo" "change go.mod"
expect 0 "a go.mod change without a go.sum change passes" "$repo" HEAD~1 ""

repo=$(new_repo paired)
printf '%s\n' 'go 1.24' >>"$repo/apps/api/go.mod"
printf '%s\n' 'example.com/dep v1.1.0 h1:cccc=' >>"$repo/apps/api/go.sum"
commit "$repo" "change both"
expect 0 "a go.mod and go.sum change in one commit pass" "$repo" HEAD~1 ""

repo=$(new_repo split-range)
printf '%s\n' 'go 1.24' >>"$repo/apps/api/go.mod"
commit "$repo" "change go.mod"
printf '%s\n' 'example.com/dep v1.1.0 h1:cccc=' >>"$repo/apps/api/go.sum"
commit "$repo" "change go.sum"
expect 0 "a go.mod change earlier in the same range passes" "$repo" HEAD~2 ""

repo=$(new_repo sum-only)
printf '%s\n' 'example.com/tool v2.0.0 h1:dddd=' >>"$repo/apps/api/go.sum"
commit "$repo" "lint run"
expect 1 "a go.sum change alone fails" "$repo" HEAD~1 "apps/api/go.sum changed in HEAD~1..HEAD but apps/api/go.mod did not"
expect 1 "the failure names the fix" "$repo" HEAD~1 "git checkout HEAD~1 -- apps/api/go.sum"

repo=$(new_repo other-module)
printf '%s\n' 'example.com/tool v2.0.0 h1:eeee=' >>"$repo/tools/go.sum"
commit "$repo" "tools go.sum"
expect 1 "a go.sum in a module with no go.mod change fails" "$repo" HEAD~1 "tools/go.sum changed"

repo=$(new_repo cross-module)
printf '%s\n' 'go 1.24' >>"$repo/apps/api/go.mod"
printf '%s\n' 'example.com/tool v2.0.0 h1:ffff=' >>"$repo/tools/go.sum"
commit "$repo" "go.mod in api, go.sum in tools"
expect 1 "a go.mod in another module does not pair a go.sum" "$repo" HEAD~1 "tools/go.sum changed"

repo=$(new_repo deleted)
rm "$repo/apps/api/go.sum"
commit "$repo" "drop go.sum"
expect 1 "deleting a go.sum alone fails" "$repo" HEAD~1 "apps/api/go.sum changed"

repo=$(new_repo bad-base)
expect 2 "an unknown base is a usage error, not a pass" "$repo" no-such-ref "cannot diff"

[ "$failures" = 0 ] && echo "go-sum-paired.test.sh: all cases pass"
exit "$failures"
