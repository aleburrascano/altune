#!/usr/bin/env bash

set -euo pipefail

usage="usage: shellcheck.sh   run shellcheck on every tracked shell script (a *.sh file, or a file with no extension whose first line is a sh or bash shebang); any finding, at any severity, fails"
[ $# = 0 ] || { echo "$usage" >&2; exit 2; }

deploy_source_root=services/go-api
shell_shebang='^#!.*[ /](ba|da|k)?sh([[:space:]]|$)'

root=$(CDPATH='' cd -- "$(dirname "$0")/../.." >/dev/null 2>&1 && git rev-parse --show-toplevel 2>/dev/null) \
  || { echo "shellcheck: no git checkout was found above $(dirname "$0"), so nothing was checked" >&2; exit 2; }
cd "$root"

command -v shellcheck >/dev/null 2>&1 \
  || { echo "shellcheck: shellcheck is not installed or not on PATH (apt install shellcheck), so nothing was checked" >&2; exit 3; }

scripts=()
while IFS= read -r -d '' file; do
  [ -f "$file" ] || continue
  [ ! -L "$file" ] || continue
  case ${file##*/} in
    *.sh) ;;
    *.*) continue ;;
    *)
      first_line=''
      IFS= read -r first_line <"$file" 2>/dev/null || true
      [[ $first_line =~ $shell_shebang ]] || continue
      ;;
  esac
  scripts+=("$file")
done < <(git ls-files -z)

[ ${#scripts[@]} -gt 0 ] || { echo "shellcheck: found no tracked shell scripts in $root, so nothing was checked" >&2; exit 2; }

shellcheck -x -P SCRIPTDIR -P "$deploy_source_root" "${scripts[@]}"
echo "shellcheck: ${#scripts[@]} shell scripts, no findings"
