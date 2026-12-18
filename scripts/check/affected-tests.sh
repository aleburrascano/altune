#!/usr/bin/env bash
set -euo pipefail
usage="usage: affected-tests.sh DIR TEST...   prints the shell tests among TEST that the files changed under DIR since CHECK_AFFECTED_SINCE can affect, one per line. A file uses another when it names it, so a changed file selects every test that names it or names a file that uses it. Every test is printed when CHECK_AFFECTED_SINCE is unset or 'all' (run.sh sets 'all' on main), when the diff cannot be computed, and when a changed file outside DIR, a removed one, or one that leads to no test may reach any of them. Markdown reaches none. The 'selected:' line on stderr says what runs and why; call it only when an input of the check changed"
[ $# -ge 2 ] || { echo "$usage" >&2; exit 2; }
dir=${1%/}
shift
tests=("$@")
root=$(git rev-parse --show-toplevel) || exit 2
cd "$root"
[ -d "$dir" ] || { echo "affected-tests: $dir is not a folder of the checkout, so no test was selected" >&2; exit 2; }
since=${CHECK_AFFECTED_SINCE:-all}

everything() {
  echo "selected: all ${#tests[@]} tests of $dir: $1" >&2
  printf '%s\n' "${tests[@]}"
  exit 0
}

users_of() {
  local -A seen=(["$1"]=1)
  local queue=("$1") file user
  while [ ${#queue[@]} -gt 0 ]; do
    file=${queue[0]}
    queue=("${queue[@]:1}")
    while IFS= read -r user; do
      [ -n "$user" ] && [ -z "${seen[$user]:-}" ] || continue
      seen[$user]=1
      queue+=("$user")
    done < <(git grep -lF -e "$(basename "$file")" -- "$dir" ":(exclude,glob)**/*.md" || true)
  done
  printf '%s\n' "${!seen[@]}"
}

[ "$since" != all ] || everything "${CHECK_AFFECTED_WHY:-no base to compare with}"
changed=$(git -c core.quotePath=false diff --name-only --no-renames --merge-base "$since" --) ||
  everything "git diff against $since failed, so the change is unknown"

reached=
why=()
while IFS= read -r file; do
  case $file in
    '' | *.md) continue ;;
    "$dir"/*) ;;
    "${dir%/*}"/migrations/*) everything "$file changed" ;;
    *) continue ;;
  esac
  [ -f "$file" ] || everything "$file was removed, so nothing shows who used it"
  users=$(users_of "$file")
  grep -qE '\.test\.[a-z]+$' <<<"$users" || everything "$file changed, and no test names it or a file that uses it"
  reached+=$users$'\n'
  why+=("${file#"$dir"/}")
done <<<"$changed"

selected=$(comm -12 <(printf '%s\n' "${tests[@]}" | sort -u) <(sort -u <<<"$reached"))
count=0
[ -z "$selected" ] || count=$(wc -l <<<"$selected")
echo "selected: $count of ${#tests[@]} tests of $dir, those that use a changed file: ${why[*]:-no file but markdown changed}" >&2
[ -z "$selected" ] || echo "$selected"
