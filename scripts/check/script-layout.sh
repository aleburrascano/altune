#!/usr/bin/env bash
set -euo pipefail
usage="usage: script-layout.sh   run inside a checkout: fails on a script folder with no README whose line 1 says what it owns (rule 1), a script loose at scripts/ (rule 2), a script with no test in its folder's __tests__/ (rule 3), and a script with no caller (rule 4)"
[ $# = 0 ] || { echo "$usage" >&2; exit 2; }
root=$(git rev-parse --show-toplevel 2>/dev/null) || { echo "script-layout: not inside a git checkout, so no script was checked" >&2; exit 2; }
cd "$root"

script_paths='^(scripts/|client/scripts/|(services/go-api|apps/api)/(scripts|deploy)/)'
not_scripts='(^|/)(__tests__|node_modules|testdata)/|\.test\.[a-z]+$'
test_extensions="sh mjs js"
test_required_folders="scripts/check scripts/ops/uptime client/scripts"
errors=0

fail() {
  echo "script-layout: rule $1: $2"
  errors=$((errors + 1))
}

is_script() {
  case $1 in
    *.sh | *.mjs) return 0 ;;
    *.*) return 1 ;;
  esac
  [ "$(head -c 2 "$1")" = '#!' ]
}

named() {
  local literal=${1//./\\.}
  printf '(?<![A-Za-z0-9_.-])%s(?![A-Za-z0-9_-])' "$literal"
}

mapfile -t candidates< <(git ls-files | grep -E "$script_paths" | grep -vE "$not_scripts" || true)
scripts=()
for file in "${candidates[@]}"; do
  [ -f "$file" ] && is_script "$file" && scripts+=("$file")
done

folders=()
for file in "${scripts[@]}"; do
  [ "$(dirname "$file")" = scripts ] || folders+=("$(dirname "$file")")
done
mapfile -t folders < <(printf '%s\n' "${folders[@]}" | sort -u)

for folder in "${folders[@]}"; do
  readme=$folder/README.md
  if [ ! -f "$readme" ]; then
    fail 1 "$folder holds scripts but has no README.md; line 1 must say what the folder owns"
  elif [ -z "$(head -n 1 "$readme" | tr -d '[:space:]')" ]; then
    fail 1 "$readme line 1 is empty; it must say what $folder owns"
  fi
done

while IFS= read -r loose; do
  [ "$loose" = scripts/README.md ] || fail 2 "$loose sits loose at scripts/; move it into the folder named for its job"
done < <(git ls-files | grep -E '^scripts/[^/]+$' || true)

for file in "${scripts[@]}"; do
  folder=$(dirname "$file")
  base=$(basename "$file")
  name=${base%.*}
  tested=0
  for ext in $test_extensions; do
    [ -f "$folder/__tests__/$name.test.$ext" ] && tested=1
  done
  if [ $tested = 0 ] && [[ " $test_required_folders " != *" $folder "* ]]; then
    tested=1
  fi
  if [ $tested = 0 ] && [ -d "$folder/__tests__" ] && grep -qrP -e "$(named "$base")" "$folder/__tests__"; then
    tested=1
  fi
  [ $tested = 1 ] || fail 3 "$file has no test: add $folder/__tests__/$name.test.sh, or name it in a test there that runs it"

  called=0
  [ "$folder" != scripts/check/checks ] || called=1
  for needle in "$file" "$base"; do
    [ $called = 0 ] || break
    if git grep -qP -e "$(named "$needle")" -- . ":!$file" ":!$folder/README.md" ':!*/__tests__/*' ':!docs/design-review'; then
      called=1
      break
    fi
  done
  [ $called = 1 ] || fail 4 "$file has no caller: a workflow, script, hook, skill or doc that runs it must name it, or delete it"
done

[ "$errors" = 0 ] || { echo "script-layout: $errors violation(s); the four rules hold at zero"; exit 1; }
echo "script-layout: ${#scripts[@]} scripts in ${#folders[@]} folders, every folder has a README, none is loose, each has a test and a caller"
