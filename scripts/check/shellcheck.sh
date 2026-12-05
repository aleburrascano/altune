#!/usr/bin/env bash

set -euo pipefail

usage="usage: shellcheck.sh   run shellcheck on every tracked shell script (a *.sh file, or a file with no extension whose first line is a sh or bash shebang); any finding, at any severity, fails"
[ $# = 0 ] || { echo "$usage" >&2; exit 2; }

deploy_source_root=services/go-api
shell_shebang='^#!.*[ /](ba|da|k)?sh([[:space:]]|$)'

root=$(CDPATH='' cd -- "$(dirname "$0")/../.." >/dev/null 2>&1 && git rev-parse --show-toplevel 2>/dev/null) \
  || { echo "shellcheck: no git checkout was found above $(dirname "$0"), so nothing was checked" >&2; exit 2; }
cd "$root"

. "$root/scripts/check/shellcheck.pin"
cache=${SHELLCHECK_CACHE:-${XDG_CACHE_HOME:-$HOME/.cache}/altune/shellcheck}
bin=$cache/$shellcheck_version/shellcheck
install_hint="bash scripts/check/shellcheck-install.sh"

[ -x "$bin" ] \
  || { echo "shellcheck: shellcheck $shellcheck_version is not installed at $bin, so nothing was checked; install it with: $install_hint" >&2; exit 3; }
found=$("$bin" --version 2>/dev/null | awk '/^version:/{print $2}') || found=''
[ "$found" = "$shellcheck_version" ] \
  || { echo "shellcheck: $bin reports version ${found:-none}, but $shellcheck_version is pinned, so nothing was checked; install the pinned version with: $install_hint" >&2; exit 3; }

scripts=()
while IFS= read -r -d '' file; do
  [ -f "$file" ] || continue
  [ ! -L "$file" ] || continue
  case ${file##*/} in
    *.sh) ;;
    *.*) continue ;;
    *)
      first_line=''
      first_line=$(head -n 1 "$file") || { echo "shellcheck: cannot read $file, so it was not checked" >&2; exit 2; }
      [[ $first_line =~ $shell_shebang ]] || continue
      ;;
  esac
  scripts+=("$file")
done < <(git ls-files -z)

[ ${#scripts[@]} -gt 0 ] || { echo "shellcheck: found no tracked shell scripts in $root, so nothing was checked" >&2; exit 2; }

parts=${SHELLCHECK_JOBS:-$(nproc 2>/dev/null || echo 1)}
case $parts in '' | *[!0-9]* | 0) parts=1 ;; esac
[ "$parts" -le "${#scripts[@]}" ] || parts=${#scripts[@]}
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
pids=()
for ((part = 0; part < parts; part++)); do
  chunk=()
  for ((i = part; i < ${#scripts[@]}; i += parts)); do chunk+=("${scripts[$i]}"); done
  { "$bin" -x -P SCRIPTDIR -P "$deploy_source_root" "${chunk[@]}" >"$out/$part" 2>&1; echo $? >"$out/$part.rc"; } &
  pids+=($!)
done
wait "${pids[@]}" || true
rc=0
for ((part = 0; part < parts; part++)); do
  cat "$out/$part"
  [ "$(cat "$out/$part.rc")" = 0 ] || rc=1
done
[ $rc = 0 ] || exit 1
echo "shellcheck: ${#scripts[@]} shell scripts, no findings"
