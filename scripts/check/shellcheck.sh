#!/usr/bin/env bash

set -euo pipefail

usage="usage: shellcheck.sh   run shellcheck on every tracked shell script (a *.sh file, or a file with no extension whose first line is a sh or bash shebang); any finding, at any severity, fails"
[ $# = 0 ] || { echo "$usage" >&2; exit 2; }

deploy_source_root=apps/api
shell_shebang='^#!.*[ /](ba|da|k)?sh([[:space:]]|$)'

root=$(CDPATH='' cd -- "$(dirname "$0")/../.." >/dev/null 2>&1 && git rev-parse --show-toplevel 2>/dev/null) \
  || { echo "shellcheck: no git checkout was found above $(dirname "$0"), so nothing was checked" >&2; exit 2; }
cd "$root"

. "$root/scripts/check/shellcheck.pin"
cache=${SHELLCHECK_CACHE:-${XDG_CACHE_HOME:-$HOME/.cache}/altune/shellcheck}
bin=$cache/$shellcheck_version/shellcheck
if [ ! -x "$bin" ]; then
  path_bin=$(command -v shellcheck || true)
  if [ -n "$path_bin" ] && [ "$("$path_bin" --version 2>/dev/null | awk '/^version:/{print $2}')" = "$shellcheck_version" ]; then
    bin=$path_bin
  fi
fi
install_hint="mise install (or bash scripts/check/shellcheck-install.sh)"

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

pass_dir=
if [ -n "${CHECK_CACHE_DIR:-}" ]; then
  pass_dir=$CHECK_CACHE_DIR/shellcheck-pass-$shellcheck_version
  mkdir -p "$pass_dir" 2>/dev/null || pass_dir=
fi

declare -A file_key=()
to_check=()
if [ -n "$pass_dir" ]; then
  lib_hash=none
  [ ! -f "$root/scripts/check/lib.sh" ] || lib_hash=$(sha256sum "$root/scripts/check/lib.sh" | cut -d' ' -f1)
  config_hash=none
  mapfile -d '' -t config_files < <(git ls-files -z -- '.shellcheckrc' '**/.shellcheckrc')
  [ ${#config_files[@]} -eq 0 ] || config_hash=$(sha256sum "${config_files[@]}" | sha256sum | cut -d' ' -f1)
  declare -A has_source=()
  while IFS= read -r -d '' sf; do
    [ -z "$sf" ] || has_source[$sf]=1
  done < <(grep -ZlE '(^|[^[:alnum:]_])(\.|source)[[:space:]]' "${scripts[@]}" || true)
  mapfile -t raw_hashes < <(sha256sum "${scripts[@]}")
  for i in "${!scripts[@]}"; do
    f=${scripts[$i]}
    h=${raw_hashes[$i]%% *}-${config_hash}
    key=
    if [ -z "${has_source[$f]:-}" ]; then
      key=$h
    elif [[ $f == scripts/check/checks/* ]]; then
      source_lines=$(grep -E '(^|[^[:alnum:]_])(\.|source)[[:space:]]' "$f" || true)
      if [ "$source_lines" = ". \"\$(dirname \"\$0\")/../lib.sh\"" ]; then
        key=${h}-${lib_hash}
      fi
    fi
    if [ -n "$key" ] && [ -f "$pass_dir/$key" ]; then
      continue
    fi
    [ -z "$key" ] || file_key[$f]=$key
    to_check+=("$f")
  done
else
  to_check=("${scripts[@]}")
fi

if [ ${#to_check[@]} -eq 0 ]; then
  echo "shellcheck: ${#scripts[@]} shell scripts, no findings (all cached)"
  exit 0
fi

parts=${SHELLCHECK_JOBS:-$(nproc 2>/dev/null || echo 1)}
case $parts in '' | *[!0-9]* | 0) parts=1 ;; esac
[ "$parts" -le "${#to_check[@]}" ] || parts=${#to_check[@]}
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
pids=()
for ((part = 0; part < parts; part++)); do
  chunk=()
  for ((i = part; i < ${#to_check[@]}; i += parts)); do chunk+=("${to_check[$i]}"); done
  { rc_part=0; "$bin" -x -P SCRIPTDIR -P "$deploy_source_root" "${chunk[@]}" >"$out/$part" 2>&1 || rc_part=$?; echo "$rc_part" >"$out/$part.rc"; } &
  pids+=($!)
done
wait "${pids[@]}" || true
rc=0
for ((part = 0; part < parts; part++)); do
  cat "$out/$part"
  [ "$(cat "$out/$part.rc")" = 0 ] || rc=1
done
[ $rc = 0 ] || exit 1
if [ -n "$pass_dir" ]; then
  for f in "${to_check[@]}"; do
    key=${file_key[$f]:-}
    [ -z "$key" ] || : >"$pass_dir/$key"
  done
fi
echo "shellcheck: ${#scripts[@]} shell scripts, no findings"
