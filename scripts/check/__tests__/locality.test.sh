#!/usr/bin/env bash
set -uo pipefail

real=$(cd "$(dirname "$0")/../../.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fail=0

repo=$work/repo
mkdir -p "$repo/scripts/check/checks" "$repo/apps/api/checks" "$repo/apps/web/checks" "$repo/apps/api/scripts"
cp "$real/scripts/check/locality.mjs" "$real/scripts/check/check-files.mjs" "$real/scripts/check/check-files.sh" "$repo/scripts/check/"
git init -qb main "$repo"

check() {
  printf '#!/usr/bin/env bash\nexport name="n"\nexport tiers="push"\nexport inputs="%s"\n%s\n' "$2" "${3:-:}" >"$repo/$1"
}

run() { (cd "$repo" && git add -A && node scripts/check/locality.mjs . 2>&1); }

expect() {
  local want=$1 desc=$2 contains=$3 out rc=0
  out=$(run) || rc=$?
  if [ "$rc" != "$want" ] || ! grep -qF -- "$contains" <<<"$out"; then
    echo "FAIL want exit $want and '$contains': $desc (exit $rc): $out"
    fail=1
  fi
}

check apps/api/checks/vet.sh "apps/api scripts/check/lib.sh"
check apps/web/checks/lint.sh "apps/web biome.json"
check scripts/check/checks/spans.sh "apps/api/openapi.json apps/web"
check scripts/check/checks/all.sh "."
check scripts/check/checks/none.sh ""
printf '#!/usr/bin/env bash\necho shared\n' >"$repo/scripts/check/shared.sh"
check scripts/check/checks/uses-shared.sh "." "bash scripts/check/shared.sh"
check apps/api/checks/own-caller.sh "apps/api" "bash apps/api/scripts/own.sh"
printf '#!/usr/bin/env bash\necho own\n' >"$repo/apps/api/scripts/own.sh"
expect 0 "a tree whose checks and scripts sit with what they serve passes" "every check and script lives with what it serves"

check scripts/check/checks/misplaced.sh "apps/api scripts/check/lib.sh mise.toml"
expect 1 "a root check whose inputs sit under one app fails" "scripts/check/checks/misplaced.sh: every input sits under apps/api"
rm "$repo/scripts/check/checks/misplaced.sh"

check apps/web/checks/foreign.sh "apps/api"
expect 1 "a project check with no input under its own project fails" "apps/web/checks/foreign.sh: no input sits under apps/web"
rm "$repo/apps/web/checks/foreign.sh"

printf '#!/usr/bin/env bash\necho only api uses me\n' >"$repo/scripts/check/api-only.sh"
check apps/api/checks/calls-api-only.sh "apps/api" "bash \"\$CHECK_ROOT/scripts/check/api-only.sh\""
expect 1 "a root script that only one app calls fails" "scripts/check/api-only.sh: only apps/api calls it"
check apps/web/checks/calls-api-only-too.sh "apps/web" "bash \"\$CHECK_ROOT/scripts/check/api-only.sh\""
expect 0 "a root script that two apps call stays at the root" "every check and script lives with what it serves"

[ "$fail" = 0 ] && echo "locality.test.sh: the tree passes and a misplaced check, a foreign check and a one-app script fail"
exit "$fail"
