#!/usr/bin/env bash
set -euo pipefail

usage="usage: search-shell-rules.sh [repo-root]   fails when a tracked .swift file in AltuneSearch/Shell holds a pure rule: a switch, a ternary, an else if, && or ||, a comparison other than against nil, true or false, or a string literal other than \"\". Shell only wires parts and holds state; the rule goes to AltuneSearch/Core with a test. Exit 0 at zero violations, 1 on any, 2 when nothing could be checked"
[ $# -le 1 ] || { echo "$usage" >&2; exit 2; }

root=${1:-$(CDPATH='' cd -- "$(dirname "$0")/../../.." >/dev/null 2>&1 && pwd)}
git -C "$root" rev-parse --show-toplevel >/dev/null 2>&1 \
  || { echo "search-shell-rules: $root is not a git checkout, so nothing was checked" >&2; exit 2; }
. "$root/apps/ios/scripts/app.pin"

shell_dir=$swift_app_dir/AltuneKit/Sources/AltuneSearch/Shell
mapfile -d '' -t files < <(git -C "$root" ls-files -z -- "$shell_dir/*.swift")
[ ${#files[@]} -gt 0 ] \
  || { echo "search-shell-rules: git tracks no .swift file under $shell_dir, so there is nothing to check" >&2; exit 2; }

found=0
for file in "${files[@]}"; do
  [ -f "$root/$file" ] || continue
  hits=$(awk '
    {
      line = $0
      kind = ""
      plain = line
      gsub(/""/, "", plain)
      cmp = line
      gsub(/[A-Z][A-Za-z0-9_]*[ ]*==[ ]*[A-Z][A-Za-z0-9_.]*/, "", cmp)
      gsub(/(==|!=)[ ]*(nil|true|false)([^A-Za-z0-9_]|$)/, " ", cmp)
      gsub(/->/, "", cmp)
      if (line ~ /(^|[^A-Za-z0-9_])switch([^A-Za-z0-9_]|$)/) kind = "switch"
      else if (line ~ / [?] /) kind = "ternary"
      else if (line ~ /else[ ]+if([^A-Za-z0-9_]|$)/) kind = "else if"
      else if (line ~ /&&|[|][|]/) kind = "&& or ||"
      else if (plain ~ /"/) kind = "string literal"
      else if (cmp ~ /==|!=|<=|>=| < | > /) kind = "comparison"
      if (kind != "") printf "%d: %s: %s\n", FNR, kind, line
    }' "$root/$file")
  if [ -n "$hits" ]; then
    while IFS= read -r line; do
      echo "search-shell-rules: $file:${line}"
      found=$((found + 1))
    done <<<"$hits"
  fi
done

if [ "$found" -gt 0 ]; then
  echo "search-shell-rules: $found rule(s) in Shell; move each to AltuneSearch/Core with a test and call it from Shell" >&2
  exit 1
fi
echo "search-shell-rules: no rule in ${#files[@]} Shell files"
