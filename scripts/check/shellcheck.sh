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

list_keys() { printf '%s\0' "$@" | node "$root/scripts/check/shellcheck-keys.mjs" "$deploy_source_root"; }

pass_dir=
keys=()
if [ -n "${CHECK_CACHE_DIR:-}" ]; then
  pass_dir=$CHECK_CACHE_DIR/shellcheck-pass-$shellcheck_version
  mkdir -p "$pass_dir" 2>/dev/null || pass_dir=
fi
if [ -n "$pass_dir" ]; then
  mapfile -t keys < <(list_keys "${scripts[@]}")
  if [ ${#keys[@]} -ne ${#scripts[@]} ]; then
    echo "shellcheck: scripts/check/shellcheck-keys.mjs did not list what each script reads, so every script is checked and no pass is saved"
    pass_dir=
  fi
fi

declare -A key_before=()
to_check=()
for i in "${!scripts[@]}"; do
  key=${keys[$i]:--}
  if [ -n "$pass_dir" ] && [ "$key" != - ]; then
    [ ! -f "$pass_dir/$key" ] || continue
    key_before[${scripts[$i]}]=$key
  fi
  to_check+=("${scripts[$i]}")
done

save_passes() {
  local file i=0 keys_after=()
  [ -n "$pass_dir" ] && [ $# -gt 0 ] || return 0
  mapfile -t keys_after < <(list_keys "$@")
  for file in "$@"; do
    if [ -n "${key_before[$file]:-}" ] && [ "${keys_after[$i]:-}" = "${key_before[$file]}" ]; then
      : >"$pass_dir/${key_before[$file]}"
    fi
    i=$((i + 1))
  done
}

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
clean=()
for ((part = 0; part < parts; part++)); do
  cat "$out/$part"
  part_rc=$(cat "$out/$part.rc")
  [ "$part_rc" = 0 ] || rc=1
  if [ "$part_rc" -gt 1 ] || grep -qiF 'uncaught exception' "$out/$part"; then continue; fi
  unnamed=()
  named=0
  for ((i = part; i < ${#to_check[@]}; i += parts)); do
    if [ "$part_rc" = 1 ] && grep -qF -- "${to_check[$i]}" "$out/$part"; then named=1; else unnamed+=("${to_check[$i]}"); fi
  done
  [ "$part_rc" != "$named" ] || clean+=("${unnamed[@]}")
done
save_passes "${clean[@]}"
[ $rc = 0 ] || exit 1
echo "shellcheck: ${#scripts[@]} shell scripts, no findings"
