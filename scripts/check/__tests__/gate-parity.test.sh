#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
gp=$PWD/gate-parity.mjs
fail=0
repo=$(mktemp -d); trap 'rm -rf "$repo"' EXIT
mkdir -p "$repo/.gitea/workflows" "$repo/scripts/check"

cat >"$repo/.gitea/workflows/ci.yml" <<'YML'
on:
  push:
    branches: [main]
jobs:
  build:
    steps:
      - name: checkout
        run: true
      - name: unit tests
        run: true
YML
cat >"$repo/.gitea/workflows/nightly.yml" <<'YML'
on:
  schedule:
    - cron: "0 0 * * *"
jobs:
  sweep:
    steps:
      - name: not on main
        run: true
YML
cat >"$repo/.gitea/workflows/precheck.yml" <<'YML'
on:
  pull_request:
jobs:
  precheck:
    steps:
      - name: precheck
        run: bash scripts/check/integration.sh "gitea/main"
YML
mkdir -p "$repo/scripts/check/checks"
printf '#!/usr/bin/env bash\nexport name="unit tests"\n' >"$repo/scripts/check/checks/unit.sh"
printf '#!/usr/bin/env bash\nexport name="slow tests"\n' >"$repo/scripts/check/checks/slow.sh"
printf '#!/usr/bin/env bash\nexport name="jest tests"\n' >"$repo/scripts/check/checks/jest.sh"

manifest() { printf '%s\n' "$1" >"$repo/scripts/check/gate-parity.json"; }

t() {
  local want=$1 desc=$2 grep_for=${3:-}
  out=$(node "$gp" "$repo" 2>&1); got=$?
  if [ "$got" != "$want" ] || { [ -n "$grep_for" ] && ! grep -qF -- "$grep_for" <<<"$out"; }; then
    echo "FAIL want $want got $got: $desc"; printf '    %s\n' "${out//$'\n'/$'\n'    }"; fail=1
  fi
}

manifest '{"ci.yml#build#checkout":{"allow":"plumbing"},"ci.yml#build#unit tests":{"gate":"unit tests"}}'
t 0 "every main step has a gate or an allow reason"

manifest '{"ci.yml#build#checkout":{"allow":"plumbing"}}'
t 1 "a main step missing from the manifest is named" "gate-parity: ci.yml#build#unit tests has no gate counterpart or allow reason"

manifest '{"ci.yml#build#checkout":{"allow":"  "},"ci.yml#build#unit tests":{"gate":"unit tests"}}'
t 1 "an allow with an empty reason is named" "gate-parity: ci.yml#build#checkout has an allow with an empty reason"

manifest '{"ci.yml#build#checkout":{"allow":"plumbing"},"ci.yml#build#unit tests":{"gate":"lint"}}'
t 1 "a gate precheck does not define is named" 'gate-parity: ci.yml#build#unit tests names gate "lint", which precheck does not define'

manifest '{"ci.yml#build#checkout":{"allow":"plumbing"},"ci.yml#build#unit tests":{"gate":"unit tests"},"ci.yml#build#gone":{"allow":"old"}}'
t 1 "a stale key is named" "gate-parity: ci.yml#build#gone is stale: no main-triggered step matches it"

manifest '{"ci.yml#build#checkout":{"allow":"plumbing"},"ci.yml#build#unit tests":{"gate":"slow tests"}}'
t 0 "a test_check name counts as a gate"

manifest '{"ci.yml#build#checkout":{"allow":"plumbing"},"ci.yml#build#unit tests":{"gate":"jest tests"}}'
t 0 "a jest_check name counts as a gate"

manifest '{"ci.yml#build#checkout":{"allow":"plumbing"},"ci.yml#build#unit tests":{"gate":"integration.sh"}}'
t 0 "a script the gate workflow runs counts as a gate"

mkdir -p "$repo/.github/workflows"
cat >"$repo/.github/workflows/pr-checks.yml" <<'YML'
on:
  push:
    branches: ["pr/**"]
jobs:
  backend-tests:
    steps:
      - name: tests
        run: true
YML

manifest '{"ci.yml#build#checkout":{"allow":"plumbing"},"ci.yml#build#unit tests":{"gate":"pr-checks/backend-tests"}}'
t 0 "a pr-checks job counts as a gate"

manifest '{"ci.yml#build#checkout":{"allow":"plumbing"},"ci.yml#build#unit tests":{"gate":"pr-checks/nope"}}'
t 1 "a pr-checks job that does not exist is named" 'names gate "pr-checks/nope", which precheck does not define'

cat >"$repo/.github/workflows/pr-checks.yml" <<'YML'
on:
  push:
    branches: ["pr/**", main]
jobs:
  backend-tests:
    steps:
      - name: tests
        run: true
YML

manifest '{"ci.yml#build#checkout":{"allow":"plumbing"},"ci.yml#build#unit tests":{"gate":"pr-checks/backend-tests"}}'
t 0 "a github workflow that also runs on pr/** needs no manifest entry"

cat >"$repo/.github/workflows/main-only.yml" <<'YML'
on:
  push:
    branches: [main]
jobs:
  ship:
    steps:
      - name: deploy
        run: true
YML

t 1 "a github workflow that runs only on main needs an entry" "main-only.yml#ship#deploy has no gate counterpart or allow reason"

rm "$repo/.github/workflows/main-only.yml"
manifest '{"ci.yml#build#checkout":{"allow":"plumbing"},"ci.yml#build#unit tests":{"gate":"pr-checks/changes"}}'
cat >"$repo/.github/workflows/pr-checks.yml" <<'YML'
on:
  push:
    branches: ["pr/**", main]
jobs:
  changes:
    steps:
      - run: bash scripts/check/changes.sh "$base"
  backend-tests-shard:
    steps:
      - name: go test, this shard's packages
        run: |
          set -e
          bash apps/api/scripts/test-shard.sh "$GO_TEST_SHARD"
  mobile-quality:
    steps:
      - working-directory: apps/expo
        run: npm run react-doctor
YML
t 1 "a CI job that runs go tests no local tier runs is named" "gate-parity: pr-checks job backend-tests-shard runs go tests, and no local tier (commit, push or ci) runs it"
t 1 "a CI job that runs react-doctor no local tier runs is named" "gate-parity: pr-checks job mobile-quality runs react-doctor, and no local tier"

checks=$repo/scripts/check/checks
cat >"$checks/go-tests-related.sh" <<'SH'
#!/usr/bin/env bash
export name="go tests of the change"
export tiers="push"
bash apps/api/scripts/test-shard.sh --related "$CHECK_BASE"
SH
printf '#!/usr/bin/env bash\nexport name="quality"\nexport tiers=""\nnpm run --silent react-doctor\n' >"$checks/quality.sh"
t 1 "a check with no tier does not count as a local tier" "gate-parity: pr-checks job mobile-quality runs react-doctor, and no local tier"
out=$(node "$gp" "$repo" 2>&1); grep -qF "backend-tests-shard runs go tests" <<<"$out" && { echo "FAIL a push check that runs go-test-shard.sh answers the go tests job: $out"; fail=1; }

printf '#!/usr/bin/env bash\nexport name="quality"\nexport tiers="commit push ci"\nnpm run --silent react-doctor\n' >"$checks/quality.sh"
t 0 "a check in any local tier that runs the same suite answers the job"

cat >>"$repo/.github/workflows/pr-checks.yml" <<'YML'
  lint-new:
    steps:
      - run: bash scripts/check/new-gate.sh
YML
t 1 "a CI script that is neither a judged suite nor setup is named" "gate-parity: pr-checks job lint-new runs scripts/check/new-gate.sh, which is neither a judged suite"

cat >>"$repo/.github/workflows/pr-checks.yml" <<'YML'
  chained:
    steps:
      - run: bash apps/api/scripts/test-shard.sh 1/2 && bash scripts/check/second-gate.sh
  inline-lint:
    steps:
      - run: actionlint .github/workflows/*.yml
YML
out=$(node "$gp" "$repo" 2>&1)
grep -qF "pr-checks job chained runs scripts/check/second-gate.sh" <<<"$out" || { echo "FAIL a new script chained after a judged one is named: $out"; fail=1; }
grep -qF "pr-checks job inline-lint runs workflow lint" <<<"$out" || { echo "FAIL an inline actionlint call is judged as workflow lint: $out"; fail=1; }

out=$(node "$gp" --table "$repo" 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 0 ] && grep -qE '^  push +go-tests-related +backend-tests-shard' <<<"$out" && grep -qE '^  backend-tests-shard +go tests +go-tests-related \[push\]$' <<<"$out"; } || { echo "FAIL --table lists each check with its CI job and each CI job with its local checks: exit $rc, $out"; fail=1; }

[ $fail = 0 ] && echo "gate-parity.test.sh: all cases pass"
exit $fail
