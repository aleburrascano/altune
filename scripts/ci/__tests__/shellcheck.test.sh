#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
script=$PWD/shellcheck.sh
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

failed() { echo "FAIL $1"; fail=1; }

new_repo() {
  local dir=$1
  mkdir -p "$dir/scripts/ci" "$dir/services/go-api/deploy" "$dir/client/deploy" "$dir/.husky" "$dir/docs"
  cp "$script" "$dir/scripts/ci/shellcheck.sh"
  git -C "$dir" init -q
}

add() {
  local dir=$1 path=$2 first_line=$3
  printf '%s\n' "$first_line" 'echo hi' >"$dir/$path"
}

stub_dir=$work/stub
mkdir -p "$stub_dir"
cat >"$stub_dir/shellcheck" <<'STUB'
#!/usr/bin/env bash
printf '%s\n' "$*" >>"$STUB_LOG"
STUB
chmod +x "$stub_dir/shellcheck"

repo=$work/repo
new_repo "$repo"
add "$repo" services/go-api/deploy/a.sh '#!/usr/bin/env bash'
add "$repo" client/deploy/b.test.sh '#!/usr/bin/env bash'
add "$repo" scripts/duckdns '#!/usr/bin/env bash'
add "$repo" .husky/pre-commit '#!/usr/bin/env sh'
add "$repo" scripts/ci/tool '#!/bin/bash'
add "$repo" docs/notes.txt '#!/usr/bin/env bash'
add "$repo" docs/Makefile '# not a script'
add "$repo" docs/untracked.sh '#!/usr/bin/env bash'
add "$repo" docs/runner '#!/usr/bin/env python3'
ln -s a.sh "$repo/services/go-api/deploy/link.sh"
git -C "$repo" add -- . ':!docs/untracked.sh'
want="-x -P SCRIPTDIR -P services/go-api .husky/pre-commit client/deploy/b.test.sh scripts/ci/shellcheck.sh scripts/ci/tool scripts/duckdns services/go-api/deploy/a.sh"

for dir in "$repo" "$repo/services/go-api" "$work"; do
  log=$work/stub.log
  : >"$log"
  out=$(cd "$dir" && PATH="$stub_dir:$PATH" STUB_LOG="$log" bash "$repo/scripts/ci/shellcheck.sh" 2>&1) || { failed "from ${dir#"$work"}: $out"; continue; }
  [ "$(cat "$log")" = "$want" ] || failed "from ${dir#"$work"} shellcheck got: $(cat "$log")"
done

: >"$log"
out=$(cd "$repo" && CDPATH="$repo" PATH="$stub_dir:$PATH" STUB_LOG="$log" bash scripts/ci/shellcheck.sh 2>&1) || failed "with CDPATH set: $out"
[ "$(cat "$log")" = "$want" ] || failed "with CDPATH set shellcheck got: $(cat "$log")"

out=$(cd "$repo" && PATH="$stub_dir:$PATH" STUB_LOG="$log" bash scripts/ci/shellcheck.sh extra 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 2 ] && grep -qF "usage: shellcheck.sh" <<<"$out"; } || failed "an argument: exit $rc, output: $out"

if command -v shellcheck >/dev/null 2>&1; then
  real_repo=$work/real
  new_repo "$real_repo"
  cat >"$real_repo/services/go-api/deploy/good.sh" <<'GOOD'
#!/usr/bin/env bash
set -euo pipefail
name=${1:-world}
echo "hello $name"
GOOD
  git -C "$real_repo" add -- .
  out=$(cd "$real_repo" && bash scripts/ci/shellcheck.sh 2>&1) || failed "a clean tree failed: $out"
  grep -qF "no findings" <<<"$out" || failed "a clean tree did not say so: $out"

  cat >"$real_repo/services/go-api/deploy/bad.sh" <<'BAD'
#!/usr/bin/env bash
name=$1
echo $name
BAD
  git -C "$real_repo" add -- .
  out=$(cd "$real_repo" && bash scripts/ci/shellcheck.sh 2>&1) && rc=0 || rc=$?
  { [ "$rc" != 0 ] && grep -qF "SC2086" <<<"$out" && grep -qF "bad.sh" <<<"$out"; } || failed "a script with an unquoted variable: exit $rc, output: $out"

  rm "$real_repo/services/go-api/deploy/bad.sh"
  cat >"$real_repo/scripts/note-only" <<'BAD'
#!/usr/bin/env bash
echo $1
BAD
  git -C "$real_repo" add -- .
  out=$(cd "$real_repo" && bash scripts/ci/shellcheck.sh 2>&1) && rc=0 || rc=$?
  { [ "$rc" != 0 ] && grep -qF "scripts/note-only" <<<"$out"; } || failed "a bad script with no extension: exit $rc, output: $out"
else
  failed "shellcheck is not installed here, so the real-run cases could not run"
fi

bare_path=$work/bare-path
mkdir -p "$bare_path"
for tool in bash git dirname; do ln -s "$(command -v "$tool")" "$bare_path/$tool"; done
out=$(cd "$repo" && PATH="$bare_path" "$bare_path/bash" scripts/ci/shellcheck.sh 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 3 ] && grep -qF "shellcheck is not installed" <<<"$out"; } || failed "no shellcheck on PATH: exit $rc, output: $out"

empty_repo=$work/empty
new_repo "$empty_repo"
git -C "$empty_repo" rm -q --cached -- scripts/ci/shellcheck.sh 2>/dev/null
out=$(cd "$empty_repo" && PATH="$stub_dir:$PATH" STUB_LOG="$log" bash scripts/ci/shellcheck.sh 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 2 ] && grep -qF "found no tracked shell scripts" <<<"$out"; } || failed "a tree with no shell scripts: exit $rc, output: $out"

mkdir -p "$work/loose/scripts/ci"
cp "$script" "$work/loose/scripts/ci/shellcheck.sh"
out=$(cd "$work/loose" && PATH="$stub_dir:$PATH" STUB_LOG="$log" bash scripts/ci/shellcheck.sh 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 2 ] && grep -qF "no git checkout was found" <<<"$out"; } || failed "a folder outside any checkout: exit $rc, output: $out"

[ "$fail" = 0 ] && echo "shellcheck.test.sh: all cases pass"
exit "$fail"
