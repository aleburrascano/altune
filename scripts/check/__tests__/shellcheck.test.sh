#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
script=$PWD/shellcheck.sh
install=$PWD/shellcheck-install.sh
keys=$PWD/shellcheck-keys.mjs
pin=$PWD/shellcheck.pin
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
export SHELLCHECK_JOBS=1
unset CHECK_CACHE_DIR

failed() { echo "FAIL $1"; fail=1; }

new_repo() {
  local dir=$1
  mkdir -p "$dir/scripts/check" "$dir/apps/api/deploy" "$dir/apps/web/deploy" "$dir/.husky" "$dir/docs"
  cp "$script" "$dir/scripts/check/shellcheck.sh"
  cp "$install" "$dir/scripts/check/shellcheck-install.sh"
  cp "$keys" "$dir/scripts/check/shellcheck-keys.mjs"
  cp "$pin" "$dir/scripts/check/shellcheck.pin"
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

stub_cache=$work/stub-cache
mkdir -p "$stub_cache/0.11.0"
cat >"$stub_cache/0.11.0/shellcheck" <<'PINNED'
#!/usr/bin/env bash
if [ "$1" = --version ]; then
  echo "version: 0.11.0"
  exit 0
fi
printf '%s\n' "$*" >>"$STUB_LOG"
PINNED
chmod +x "$stub_cache/0.11.0/shellcheck"

repo=$work/repo
new_repo "$repo"
add "$repo" apps/api/deploy/a.sh '#!/usr/bin/env bash'
add "$repo" apps/web/deploy/b.test.sh '#!/usr/bin/env bash'
add "$repo" scripts/duckdns '#!/usr/bin/env bash'
add "$repo" .husky/pre-commit '#!/usr/bin/env sh'
add "$repo" scripts/check/tool '#!/bin/bash'
add "$repo" docs/notes.txt '#!/usr/bin/env bash'
add "$repo" docs/Makefile '# not a script'
add "$repo" docs/untracked.sh '#!/usr/bin/env bash'
add "$repo" docs/runner '#!/usr/bin/env python3'
ln -s a.sh "$repo/apps/api/deploy/link.sh"
git -C "$repo" add -- . ':!docs/untracked.sh'
want="-x -P SCRIPTDIR -P apps/api .husky/pre-commit apps/api/deploy/a.sh apps/web/deploy/b.test.sh scripts/check/shellcheck-install.sh scripts/check/shellcheck.sh scripts/check/tool scripts/duckdns"

for dir in "$repo" "$repo/apps/api" "$work"; do
  log=$work/stub.log
  : >"$log"
  out=$(cd "$dir" && SHELLCHECK_CACHE="$stub_cache" PATH="$stub_dir:$PATH" STUB_LOG="$log" bash "$repo/scripts/check/shellcheck.sh" 2>&1) || { failed "from ${dir#"$work"}: $out"; continue; }
  [ "$(cat "$log")" = "$want" ] || failed "from ${dir#"$work"} shellcheck got: $(cat "$log")"
done

: >"$log"
unread_repo=$work/unreadable
new_repo "$unread_repo"
add "$unread_repo" scripts/check/locked-tool '#!/usr/bin/env bash'
git -C "$unread_repo" add -- .
chmod 000 "$unread_repo/scripts/check/locked-tool"
if head -n 1 "$unread_repo/scripts/check/locked-tool" >/dev/null 2>&1; then
  echo "skip: this user reads a chmod 000 file (root?), so the unreadable case cannot run"
else
  unread_log=$work/unread.log
  : >"$unread_log"
  out=$(cd "$unread_repo" && SHELLCHECK_CACHE="$stub_cache" PATH="$stub_dir:$PATH" STUB_LOG="$unread_log" bash scripts/check/shellcheck.sh 2>&1) && rc=0 || rc=$?
  { [ "$rc" = 2 ] && grep -qF "cannot read scripts/check/locked-tool" <<<"$out" && [ ! -s "$unread_log" ]; } || failed "a tracked extensionless script that cannot be read: exit $rc, output: $out"
fi
chmod 600 "$unread_repo/scripts/check/locked-tool"

out=$(cd "$repo" && CDPATH="$repo" SHELLCHECK_CACHE="$stub_cache" PATH="$stub_dir:$PATH" STUB_LOG="$log" bash scripts/check/shellcheck.sh 2>&1) || failed "with CDPATH set: $out"
[ "$(cat "$log")" = "$want" ] || failed "with CDPATH set shellcheck got: $(cat "$log")"

out=$(cd "$repo" && SHELLCHECK_CACHE="$stub_cache" PATH="$stub_dir:$PATH" STUB_LOG="$log" bash scripts/check/shellcheck.sh extra 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 2 ] && grep -qF "usage: shellcheck.sh" <<<"$out"; } || failed "an argument: exit $rc, output: $out"

missing_repo=$work/missing
new_repo "$missing_repo"
missing_log=$work/missing.log
: >"$missing_log"
out=$(cd "$missing_repo" && SHELLCHECK_CACHE="$work/missing-cache" PATH="$stub_dir:$PATH" STUB_LOG="$missing_log" bash scripts/check/shellcheck.sh 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 3 ] && grep -qF "is not installed at $work/missing-cache/0.11.0/shellcheck" <<<"$out" && grep -qF "bash scripts/check/shellcheck-install.sh" <<<"$out" && [ ! -s "$missing_log" ]; } || failed "no pinned shellcheck, with another on PATH: exit $rc, output: $out"

wrong_cache=$work/wrong-cache
mkdir -p "$wrong_cache/0.11.0"
printf '#!/usr/bin/env bash\necho "ShellCheck - shell script analysis tool"\necho "version: 0.9.0"\n' >"$wrong_cache/0.11.0/shellcheck"
chmod +x "$wrong_cache/0.11.0/shellcheck"
wrong_repo=$work/wrong-version
new_repo "$wrong_repo"
out=$(cd "$wrong_repo" && SHELLCHECK_CACHE="$wrong_cache" PATH="$stub_dir:$PATH" STUB_LOG="$log" bash scripts/check/shellcheck.sh 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 3 ] && grep -qF "version 0.9.0" <<<"$out" && grep -qF "bash scripts/check/shellcheck-install.sh" <<<"$out"; } || failed "a shellcheck 0.9.0 where 0.11.0 is pinned: exit $rc, output: $out"

cstubs=$work/cache-stubs
mkdir -p "$cstubs/0.11.0"
cat >"$cstubs/0.11.0/shellcheck" <<'CSTUB'
#!/usr/bin/env bash
if [ "$1" = --version ]; then
  echo "version: $(basename "$(dirname "$0")")"
  exit 0
fi
printf '%s\n' "$*" >>"$STUB_LOG"
[ -z "${STUB_HOOK:-}" ] || eval "$STUB_HOOK"
rc=0
for f in "$@"; do
  if [ ! -f "$f" ] || ! grep -q FAILME "$f"; then continue; fi
  rc=1
  [ -n "${STUB_QUIET:-}" ] || echo "In $f line 1:"
done
exit ${STUB_EXIT:-$rc}
CSTUB
chmod +x "$cstubs/0.11.0/shellcheck"
mkdir -p "$cstubs/0.11.1"
cp -p "$cstubs/0.11.0/shellcheck" "$cstubs/0.11.1/shellcheck"
crepo=$work/cache-repo
ccache=$work/pass-cache
clog=$work/cache.log
new_repo "$crepo"
add "$crepo" scripts/a.sh '#!/usr/bin/env bash'
printf '%s\n' 'x=1' >"$crepo/scripts/check/lib.sh"
mkdir -p "$crepo/scripts/check/checks"
cat >"$crepo/scripts/check/checks/c.sh" <<'CHECKSH'
#!/usr/bin/env bash
. "$(dirname "$0")/../lib.sh"
CHECKSH
mkdir -p "$crepo/apps/api/checks"
cat >"$crepo/apps/api/checks/p.sh" <<'PROJECTSH'
#!/usr/bin/env bash
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
PROJECTSH
git -C "$crepo" add -- .

cached_run() {
  : >"$clog"
  (cd "$crepo" && CHECK_CACHE_DIR="$ccache" SHELLCHECK_CACHE="$cstubs" STUB_LOG="$clog" bash scripts/check/shellcheck.sh >"$work/cache.out" 2>&1)
}
checked() { grep -qF "$1" "$clog"; }

cached_run || failed "cache: first run: $(cat "$work/cache.out")"
{ checked scripts/a.sh && checked checks/c.sh; } || failed "cache: the first run did not check every file: $(cat "$clog")"
cached_run
! checked scripts/a.sh || failed "cache: a file that passed was checked again"
! checked checks/c.sh || failed "cache: a check that sources only lib.sh was checked again"
! checked checks/p.sh || failed "cache: a project check that sources only lib.sh was checked again"
printf '%s\n' 'echo edited' >>"$crepo/scripts/a.sh"
cached_run
{ checked scripts/a.sh && ! checked checks/c.sh; } || failed "cache: an edited file was not rechecked alone: $(cat "$clog")"
printf '%s\n' 'y=2' >>"$crepo/scripts/check/lib.sh"
cached_run
{ checked checks/c.sh && ! checked scripts/a.sh; } || failed "cache: a changed lib.sh did not recheck the checks that source it: $(cat "$clog")"
printf '%s\n' 'disable=SC2034' >"$crepo/.shellcheckrc"
git -C "$crepo" add -- .shellcheckrc
cached_run
{ checked scripts/a.sh && checked checks/c.sh; } || failed "cache: a new .shellcheckrc did not recheck everything: $(cat "$clog")"
cached_run
! checked scripts/a.sh || failed "cache: a run after the config change was not cached"
printf '%s\n' 'disable=SC2154' >"$crepo/.shellcheckrc"
cached_run
{ checked scripts/a.sh && checked checks/c.sh; } || failed "cache: a changed .shellcheckrc did not recheck everything: $(cat "$clog")"
printf 'shellcheck_version=0.11.1\n' >"$crepo/scripts/check/shellcheck.pin"
cached_run || failed "cache: a new pinned version: $(cat "$work/cache.out")"
{ checked scripts/a.sh && checked checks/c.sh; } || failed "cache: a new pinned version did not recheck everything: $(cat "$clog")"
printf '%s\n' '#!/usr/bin/env bash' '# FAILME' >"$crepo/scripts/bad.sh"
git -C "$crepo" add -- scripts/bad.sh
cached_run && failed "cache: a failing file passed"
cached_run && failed "cache: a failing file passed on the second run"
checked scripts/bad.sh || failed "cache: a file that failed was served from the cache"

rm -rf "$ccache"
cached_run && failed "cache: a failing file passed with a cold cache"
cached_run && failed "cache: a failing file passed after a run that saved the others"
{ checked scripts/bad.sh && ! checked scripts/a.sh && ! checked checks/c.sh; } || failed "cache: one finding threw away the passes of the scripts with none: $(cat "$clog")"
rm -rf "$ccache"
STUB_QUIET=1 cached_run && failed "cache: a failure that names no script passed"
cached_run && failed "cache: a failing file passed after a failure that named no script"
checked scripts/a.sh || failed "cache: a failure that names no script still saved passes"
rm -rf "$ccache"
STUB_EXIT=2 cached_run && failed "cache: an exit 2 of shellcheck passed"
cached_run && failed "cache: a failing file passed after an exit 2"
checked scripts/a.sh || failed "cache: an exit 2 of shellcheck still saved passes"
rm -rf "$ccache"
STUB_HOOK='echo "shellcheck: Uncaught exception"' cached_run && failed "cache: a crash of shellcheck passed"
cached_run && failed "cache: a failing file passed after a crash"
checked scripts/a.sh || failed "cache: a crash of shellcheck still saved passes"
git -C "$crepo" rm -qf -- scripts/bad.sh
cached_run || failed "cache: the tree without the failing file: $(cat "$work/cache.out")"

mkdir -p "$crepo/deep"
cat >"$crepo/deep/main.sh" <<'MAIN'
#!/usr/bin/env bash
. "$(dirname "$0")/one.sh"
MAIN
cat >"$crepo/deep/one.sh" <<'ONE'
#!/usr/bin/env bash
. "$(dirname "$0")/two.sh"
ONE
printf '%s\n' 'two=2' >"$crepo/deep/two.sh"
git -C "$crepo" add -- deep
rechecks() {
  cached_run || failed "cache: $1: $(cat "$work/cache.out")"
  { checked deep/main.sh && ! checked scripts/a.sh; } || failed "cache: $1 did not recheck the script that sources it, and no other: $(cat "$clog")"
  cached_run || failed "cache: the run after $1: $(cat "$work/cache.out")"
  ! checked deep/main.sh || failed "cache: the run after $1 was not cached"
}
rechecks "a new script"
echo 'one=1' >>"$crepo/deep/one.sh"
rechecks "a changed sourced file"
echo 'two=3' >>"$crepo/deep/two.sh"
rechecks "a changed file two levels deep"
rm "$crepo/deep/two.sh"
rechecks "a deleted file two levels deep"
echo 'two=4' >"$crepo/deep/two.sh"
rechecks "a file two levels deep that came back changed"
echo 'one=5' >"$crepo/one.sh"
rechecks "a new untracked file that takes the place of a sourced one"

echo 'two=8' >"$crepo/deep/two.sh"
STUB_HOOK='echo two=9 >deep/two.sh' cached_run || failed "cache: an edit while shellcheck ran: $(cat "$work/cache.out")"
echo 'two=8' >"$crepo/deep/two.sh"
cached_run || failed "cache: the run after that edit: $(cat "$work/cache.out")"
checked deep/main.sh || failed "cache: an edit while shellcheck ran saved a pass for the content from before it"

no_node=$work/no-node
mkdir -p "$no_node"
printf '#!/usr/bin/env bash\nexit 1\n' >"$no_node/node"
chmod +x "$no_node/node"
PATH="$no_node:$PATH" cached_run || failed "cache: no working node: $(cat "$work/cache.out")"
{ checked scripts/a.sh && checked deep/main.sh; } || failed "cache: without keys a script was skipped: $(cat "$clog")"
grep -qF "every script is checked" "$work/cache.out" || failed "cache: a run without keys did not say so: $(cat "$work/cache.out")"

curl_stub=$work/curl-stub
mkdir -p "$curl_stub"
cat >"$curl_stub/curl" <<'CURL'
#!/usr/bin/env bash
while [ $# -gt 0 ]; do
  if [ "$1" = -o ]; then out=$2; fi
  shift
done
printf 'not the release\n' >"$out"
CURL
chmod +x "$curl_stub/curl"
bad_repo=$work/bad-download
new_repo "$bad_repo"
bad_cache=$work/bad-cache
out=$(cd "$bad_repo" && PATH="$curl_stub:$PATH" SHELLCHECK_CACHE="$bad_cache" bash scripts/check/shellcheck-install.sh 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 1 ] && grep -qF "does not match the sha256" <<<"$out" && [ ! -e "$bad_cache/0.11.0/shellcheck" ]; } || failed "a download that does not match the pinned sha256: exit $rc, output: $out"

real_cache=$work/real-cache
if out=$(cd "$repo" && SHELLCHECK_CACHE="$real_cache" bash scripts/check/shellcheck-install.sh 2>&1); then
  grep -qF "installed shellcheck 0.11.0" <<<"$out" || failed "the install did not say what it installed: $out"
  out=$(cd "$repo" && SHELLCHECK_CACHE="$real_cache" bash scripts/check/shellcheck-install.sh 2>&1) || failed "a second install: $out"
  grep -qF "already at" <<<"$out" || failed "a second install did not skip the download: $out"

  real_repo=$work/real
  new_repo "$real_repo"
  cat >"$real_repo/apps/api/deploy/good.sh" <<'GOOD'
#!/usr/bin/env bash
set -euo pipefail
name=${1:-world}
echo "hello $name"
GOOD
  git -C "$real_repo" add -- .
  out=$(cd "$real_repo" && SHELLCHECK_CACHE="$real_cache" bash scripts/check/shellcheck.sh 2>&1) || failed "a clean tree failed: $out"
  grep -qF "no findings" <<<"$out" || failed "a clean tree did not say so: $out"

  cat >"$real_repo/apps/api/deploy/bad.sh" <<'BAD'
#!/usr/bin/env bash
name=$1
echo $name
BAD
  git -C "$real_repo" add -- .
  out=$(cd "$real_repo" && SHELLCHECK_CACHE="$real_cache" bash scripts/check/shellcheck.sh 2>&1) && rc=0 || rc=$?
  { [ "$rc" != 0 ] && grep -qF "SC2086" <<<"$out" && grep -qF "bad.sh" <<<"$out"; } || failed "a script with an unquoted variable: exit $rc, output: $out"

  out=$(cd "$real_repo" && SHELLCHECK_JOBS=3 SHELLCHECK_CACHE="$real_cache" bash scripts/check/shellcheck.sh 2>&1) && rc=0 || rc=$?
  { [ "$rc" != 0 ] && grep -qF "SC2086" <<<"$out" && grep -qF "bad.sh" <<<"$out"; } || failed "a bad script split across three processes must still fail with its finding: exit $rc, output: $out"

  rm "$real_repo/apps/api/deploy/bad.sh"
  cat >"$real_repo/apps/api/deploy/top.sh" <<'TOP'
#!/usr/bin/env bash
. "$(dirname "$0")/mid.sh"
echo "$deep_name"
TOP
  cat >"$real_repo/apps/api/deploy/mid.sh" <<'MID'
#!/usr/bin/env bash
. "$(dirname "$0")/low.sh"
MID
  printf '%s\n' '#!/usr/bin/env bash' 'export deep_name=x' >"$real_repo/apps/api/deploy/low.sh"
  git -C "$real_repo" add -A
  real_run() { (cd "$real_repo" && CHECK_CACHE_DIR="$1" SHELLCHECK_CACHE="$real_cache" bash scripts/check/shellcheck.sh 2>&1); }
  out=$(real_run "$work/real-pass") || failed "a tree whose scripts source each other: $out"
  out=$(real_run "$work/real-pass") || failed "the same tree again: $out"
  grep -qF "all cached" <<<"$out" || failed "an unchanged tree was checked again: $out"
  printf '%s\n' '#!/usr/bin/env bash' 'export other_name=x' >"$real_repo/apps/api/deploy/low.sh"
  warm=$(real_run "$work/real-pass") && failed "a variable lost two files deep was not found with a warm cache"
  cold=$(real_run "$work/real-cold") && failed "a variable lost two files deep was not found with a cold cache"
  { grep -qF "SC2154" <<<"$warm" && [ "$warm" = "$cold" ]; } || failed "the findings with a warm cache differ from a cold one: $warm, against: $cold"
  git -C "$real_repo" rm -qf -- apps/api/deploy/top.sh apps/api/deploy/mid.sh apps/api/deploy/low.sh

  cat >"$real_repo/scripts/note-only" <<'BAD'
#!/usr/bin/env bash
echo $1
BAD
  git -C "$real_repo" add -- .
  out=$(cd "$real_repo" && SHELLCHECK_CACHE="$real_cache" bash scripts/check/shellcheck.sh 2>&1) && rc=0 || rc=$?
  { [ "$rc" != 0 ] && grep -qF "scripts/note-only" <<<"$out"; } || failed "a bad script with no extension: exit $rc, output: $out"
else
  failed "the pinned shellcheck could not be installed, so the real-run cases could not run: $out"
fi

empty_repo=$work/empty
new_repo "$empty_repo"
git -C "$empty_repo" rm -q --cached -- scripts/check/shellcheck.sh 2>/dev/null
out=$(cd "$empty_repo" && SHELLCHECK_CACHE="$stub_cache" STUB_LOG="$log" bash scripts/check/shellcheck.sh 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 2 ] && grep -qF "found no tracked shell scripts" <<<"$out"; } || failed "a tree with no shell scripts: exit $rc, output: $out"

mkdir -p "$work/loose/scripts/check"
cp "$script" "$work/loose/scripts/check/shellcheck.sh"
out=$(cd "$work/loose" && SHELLCHECK_CACHE="$stub_cache" STUB_LOG="$log" bash scripts/check/shellcheck.sh 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 2 ] && grep -qF "no git checkout was found" <<<"$out"; } || failed "a folder outside any checkout: exit $rc, output: $out"

xdg_home=$work/xdg-cache
xdg_bin=$xdg_home/altune/shellcheck/0.11.0/shellcheck
xdg_repo=$work/xdg-first
new_repo "$xdg_repo"
add "$xdg_repo" apps/api/deploy/x.sh '#!/usr/bin/env bash'
git -C "$xdg_repo" add -- .
out=$(cd "$xdg_repo" && env -u SHELLCHECK_CACHE XDG_CACHE_HOME="$xdg_home" bash scripts/check/shellcheck.sh 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 3 ] && grep -qF "is not installed at $xdg_bin" <<<"$out"; } || failed "the default cache is not under XDG_CACHE_HOME: exit $rc, output: $out"

mkdir -p "$(dirname "$xdg_bin")"
cp "$stub_cache/0.11.0/shellcheck" "$xdg_bin"
second_repo=$work/xdg-second
new_repo "$second_repo"
add "$second_repo" apps/api/deploy/y.sh '#!/usr/bin/env bash'
git -C "$second_repo" add -- .
out=$(cd "$second_repo" && env -u SHELLCHECK_CACHE XDG_CACHE_HOME="$xdg_home" STUB_LOG="$log" bash scripts/check/shellcheck.sh 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 0 ] && grep -qF "no findings" <<<"$out"; } || failed "a second checkout did not find the binary in the shared cache: exit $rc, output: $out"

[ "$fail" = 0 ] && echo "shellcheck.test.sh: all cases pass"
exit "$fail"
