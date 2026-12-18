#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/affected-only.mjs
fail=0
unset tiers inputs header body trigger job_if
repo=$(mktemp -d)
trap 'rm -rf "$repo"' EXIT
mkdir -p "$repo/.github/workflows" "$repo/scripts/check/checks" "$repo/apps/web/checks"

workflow() {
  cat >"$repo/.github/workflows/pr-checks.yml" <<YML
on:
  push:
    branches: ["pr/**", "main"]
${trigger:-}
jobs:
  changes:
    steps: []
  precheck:
    steps: []
  web-tests:
    needs: changes
    ${job_if-if: needs.changes.outputs.web == 'true'}
    steps: []
YML
}

check() {
  {
    echo '#!/usr/bin/env bash'
    echo 'export name="web test"'
    echo "export tiers=\"${tiers:-ci}\""
    echo "export inputs=\"${inputs-apps/web}\""
    [ -z "${header:-}" ] || echo "$header"
    echo "${body:-npm test}"
  } >"$repo/apps/web/checks/test.sh"
}
echo "apps/web/test 33" >"$repo/scripts/check/timings"

t() {
  local want=$1 desc=$2 contains=$3 out rc=0
  out=$(node "$script" "$repo" 2>&1) || rc=$?
  { [ "$rc" = "$want" ] && grep -qF -- "$contains" <<<"$out"; } ||
    { echo "FAIL $desc: exit $rc (want $want), output: $out"; fail=1; }
}

workflow
inputs="apps/web/src" check
t 0 "a slow check with inputs inside one app passes" ""
check
t 1 "a slow check that reruns on any change in its app fails" "check apps/web/test takes 33s and reruns on any change under apps/web"
inputs=. check
t 1 "a slow check that reruns on any change in the repo fails" "any change under ."
header='export whole="one program"' check
t 0 "a reason to run whole passes" ""
header='export whole=" "' check
t 1 "an empty reason fails" "takes 33s"
header='export narrowed="1"' body='bash scripts/check/vitest-affected.sh apps/web' check
t 0 "a check that selects what is affected passes" ""
header='export narrowed="1"' check
t 1 "a check that only says it is narrowed fails" "calls no selector"
body="packages=\$(affected_go_packages)"inputs=apps/web/src check
t 1 "a check that selects without saying so fails, because its pass would be cached as whole" "would serve its partial pass as a whole one"
inputs='' check
t 1 "a check with no inputs fails" "has no inputs"
tiers=push check
t 0 "a check outside the ci tier is not a place" ""
echo "apps/web/test 4" >"$repo/scripts/check/timings"
check
t 0 "a quick check may rerun on any change in its app" ""

job_if='' workflow
t 1 "a job with no flag fails" "job web-tests runs on every pull request"
trigger='    paths: ["apps/**"]' workflow
t 1 "a path filter on main fails" "a path filter keeps some merges"
workflow
sed -i 's/, "main"//' "$repo/.github/workflows/pr-checks.yml"
t 1 "a workflow that skips main fails" "does not run on a push to main"

workflow
first=$(node "$script" --list "$repo")
[ "$(tail -n 1 <<<"$first")" = "affected-only: 5 places" ] || { echo "FAIL the list counts main, three jobs and one check: $first"; fail=1; }
[ "$first" = "$(node "$script" --list "$repo")" ] || { echo "FAIL the list is the same when it runs again"; fail=1; }

[ "$fail" = 0 ] && echo "affected-only tests ok"
exit "$fail"
