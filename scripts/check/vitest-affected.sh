#!/usr/bin/env bash
set -euo pipefail
usage="usage: vitest-affected.sh APP_DIR [VITEST_ARG...]   runs the vitest tests of APP_DIR (apps/web) that the files changed since CHECK_AFFECTED_SINCE can affect: the tests whose imports reach a changed file (vitest related), and every test that reads files from disk, which imports cannot show. All tests run when CHECK_AFFECTED_SINCE is unset or 'all' (run.sh sets 'all' on main), when the diff cannot be computed, and when a changed file reaches tests without an import: one outside src/ and testing/, a setup file, a generated file, a removed file, spec/, the API spec or the fonts. The 'selected:' lines say what runs and why"
[ $# -ge 1 ] && [ "${1#-}" = "$1" ] || { echo "$usage" >&2; exit 2; }
app=${1%/}
shift
vitest_args=("$@")
root=$(git rev-parse --show-toplevel) || exit 2
cd "$root"
[ -f "$app/package.json" ] || { echo "vitest-affected: $app has no package.json, so nothing was tested" >&2; exit 2; }
since=${CHECK_AFFECTED_SINCE:-all}

run_vitest() {
  cd "$app"
  if [ -f "$HOME/.claude/bin/heavy.sh" ]; then
    exec bash "$HOME/.claude/bin/heavy.sh" npx vitest "$@" ${vitest_args[@]+"${vitest_args[@]}"}
  fi
  exec npx vitest "$@" ${vitest_args[@]+"${vitest_args[@]}"}
}

everything() {
  echo "selected: every test of $app: $1" >&2
  run_vitest run
}

[ "$since" != all ] || everything "${CHECK_AFFECTED_WHY:-no base to compare with}"
changed=$(git -c core.quotePath=false diff --name-only --no-renames --merge-base "$since" --) ||
  everything "git diff against $since failed, so the change is unknown"

files=()
while IFS= read -r file; do
  case $file in
    '') continue ;;
    spec/* | apps/api/openapi.json | packages/design-tokens/fonts/*) everything "$file changed" ;;
    "$app"/*.md | "$app"/eslint/* | "$app"/eslint.config* | "$app"/fallow/* | "$app"/.fallowrc.json | "$app"/review-checks.json) continue ;;
    "$app"/src/generated/* | "$app"/*/setup.ts) everything "$file changed, and it reaches tests that do not import it" ;;
    "$app"/src/* | "$app"/testing/*)
      [ -f "$file" ] || everything "$file was removed, so the imports cannot show who used it"
      files+=("${file#"$app"/}")
      ;;
    "$app"/*) everything "$file changed, and the imports cannot show which tests it reaches" ;;
  esac
done <<<"$changed"

if [ ${#files[@]} = 0 ]; then
  echo "selected: no test of $app: no file its tests can reach changed since $since" >&2
  exit 0
fi

disk_readers=$(git grep -lE "node:(fs|child_process)|import\.meta\.glob" -- "$app/src" "$app/testing" "$app/scripts") || [ $? = 1 ] ||
  everything "git grep failed, so the tests that read files from disk are unknown"
readers=()
while IFS= read -r file; do
  [ -z "$file" ] || readers+=("${file#"$app"/}")
done <<<"$disk_readers"
echo "selected: the tests of $app that import one of ${#files[@]} changed files: ${files[*]}" >&2
[ ${#readers[@]} = 0 ] || echo "selected: and the tests that use a file reading from disk: ${readers[*]}" >&2
run_vitest related --run "${files[@]}" ${readers[@]+"${readers[@]}"}
