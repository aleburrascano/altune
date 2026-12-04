#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
script=$PWD/shellcheck.sh
install=$PWD/shellcheck-install.sh
pin=$PWD/shellcheck.pin
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
export SHELLCHECK_JOBS=1

failed() { echo "FAIL $1"; fail=1; }

new_repo() {
  local dir=$1
  mkdir -p "$dir/scripts/check" "$dir/services/go-api/deploy" "$dir/client/deploy" "$dir/.husky" "$dir/docs"
  cp "$script" "$dir/scripts/check/shellcheck.sh"
  cp "$install" "$dir/scripts/check/shellcheck-install.sh"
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
add "$repo" services/go-api/deploy/a.sh '#!/usr/bin/env bash'
add "$repo" client/deploy/b.test.sh '#!/usr/bin/env bash'
add "$repo" scripts/duckdns '#!/usr/bin/env bash'
add "$repo" .husky/pre-commit '#!/usr/bin/env sh'
add "$repo" scripts/check/tool '#!/bin/bash'
add "$repo" docs/notes.txt '#!/usr/bin/env bash'
add "$repo" docs/Makefile '# not a script'
add "$repo" docs/untracked.sh '#!/usr/bin/env bash'
add "$repo" docs/runner '#!/usr/bin/env python3'
ln -s a.sh "$repo/services/go-api/deploy/link.sh"
git -C "$repo" add -- . ':!docs/untracked.sh'
want="-x -P SCRIPTDIR -P services/go-api .husky/pre-commit client/deploy/b.test.sh scripts/check/shellcheck-install.sh scripts/check/shellcheck.sh scripts/check/tool scripts/duckdns services/go-api/deploy/a.sh"

for dir in "$repo" "$repo/services/go-api" "$work"; do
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
  cat >"$real_repo/services/go-api/deploy/good.sh" <<'GOOD'
#!/usr/bin/env bash
set -euo pipefail
name=${1:-world}
echo "hello $name"
GOOD
  git -C "$real_repo" add -- .
  out=$(cd "$real_repo" && SHELLCHECK_CACHE="$real_cache" bash scripts/check/shellcheck.sh 2>&1) || failed "a clean tree failed: $out"
  grep -qF "no findings" <<<"$out" || failed "a clean tree did not say so: $out"

  cat >"$real_repo/services/go-api/deploy/bad.sh" <<'BAD'
#!/usr/bin/env bash
name=$1
echo $name
BAD
  git -C "$real_repo" add -- .
  out=$(cd "$real_repo" && SHELLCHECK_CACHE="$real_cache" bash scripts/check/shellcheck.sh 2>&1) && rc=0 || rc=$?
  { [ "$rc" != 0 ] && grep -qF "SC2086" <<<"$out" && grep -qF "bad.sh" <<<"$out"; } || failed "a script with an unquoted variable: exit $rc, output: $out"

  out=$(cd "$real_repo" && SHELLCHECK_JOBS=3 SHELLCHECK_CACHE="$real_cache" bash scripts/check/shellcheck.sh 2>&1) && rc=0 || rc=$?
  { [ "$rc" != 0 ] && grep -qF "SC2086" <<<"$out" && grep -qF "bad.sh" <<<"$out"; } || failed "a bad script split across three processes must still fail with its finding: exit $rc, output: $out"

  rm "$real_repo/services/go-api/deploy/bad.sh"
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
add "$xdg_repo" services/go-api/deploy/x.sh '#!/usr/bin/env bash'
git -C "$xdg_repo" add -- .
out=$(cd "$xdg_repo" && env -u SHELLCHECK_CACHE XDG_CACHE_HOME="$xdg_home" bash scripts/check/shellcheck.sh 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 3 ] && grep -qF "is not installed at $xdg_bin" <<<"$out"; } || failed "the default cache is not under XDG_CACHE_HOME: exit $rc, output: $out"

mkdir -p "$(dirname "$xdg_bin")"
cp "$stub_cache/0.11.0/shellcheck" "$xdg_bin"
second_repo=$work/xdg-second
new_repo "$second_repo"
add "$second_repo" services/go-api/deploy/y.sh '#!/usr/bin/env bash'
git -C "$second_repo" add -- .
out=$(cd "$second_repo" && env -u SHELLCHECK_CACHE XDG_CACHE_HOME="$xdg_home" STUB_LOG="$log" bash scripts/check/shellcheck.sh 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 0 ] && grep -qF "no findings" <<<"$out"; } || failed "a second checkout did not find the binary in the shared cache: exit $rc, output: $out"

[ "$fail" = 0 ] && echo "shellcheck.test.sh: all cases pass"
exit "$fail"
