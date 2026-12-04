#!/usr/bin/env bash
cd "$(dirname "$0")/../.." || exit 1
pd=$PWD/check/pr-ci-dupes.mjs
fail=0
repo=$(mktemp -d); trap 'rm -rf "$repo"' EXIT
mkdir -p "$repo/.gitea/workflows" "$repo/.github/workflows" "$repo/scripts/check"

cat >"$repo/scripts/check/integration.sh" <<'SH'
set -e
INTEGRATION=1 go test -count=1 ./...
SH
cat >"$repo/.github/workflows/pr-checks.yml" <<'YML'
on:
  pull_request:
jobs:
  backend-tests:
    steps:
      - name: tests
        run: go test -shuffle=on ./...
YML

t() {
  local want=$1 desc=$2 grep_for=${3:-}
  out=$(node "$pd" "$repo" 2>&1); got=$?
  if [ "$got" != "$want" ] || { [ -n "$grep_for" ] && ! grep -qF -- "$grep_for" <<<"$out"; }; then
    echo "FAIL want $want got $got: $desc"; printf '    %s\n' "${out//$'\n'/$'\n'    }"; fail=1
  fi
}

cat >"$repo/.gitea/workflows/precheck.yml" <<'YML'
on:
  pull_request:
jobs:
  precheck:
    steps:
      - name: integration
        run: bash scripts/check/integration.sh "gitea/main"
YML
t 1 "go test in a PR script and in pr-checks is named" "pr-ci-dupes: go test ./... runs in precheck.yml#precheck via scripts/check/integration.sh and pr-checks.yml#backend-tests"

cat >"$repo/.gitea/workflows/precheck.yml" <<'YML'
on:
  pull_request:
jobs:
  precheck:
    steps:
      - name: lint
        run: echo lint
YML
t 0 "one place running go test is fine"

cat >"$repo/.gitea/workflows/precheck.yml" <<'YML'
on:
  pull_request:
jobs:
  precheck:
    steps:
      - name: lint
        run: echo lint
YML
cat >"$repo/.gitea/workflows/main-only.yml" <<'YML'
on:
  push:
    branches: [main]
jobs:
  unit:
    steps:
      - name: jest on push
        run: npx jest
YML
cat >"$repo/.github/workflows/pr-checks.yml" <<'YML'
on:
  pull_request:
jobs:
  js:
    steps:
      - name: jest
        run: npx jest
YML
t 0 "a push-only workflow is not a PR place"

cat >"$repo/.gitea/workflows/precheck.yml" <<'YML'
on:
  pull_request:
jobs:
  precheck:
    steps:
      - name: jest
        run: npx jest
YML
t 1 "jest in a PR workflow and pr-checks is named" "pr-ci-dupes: jest runs in precheck.yml#precheck and pr-checks.yml#js"

rm "$repo/.gitea/workflows/precheck.yml" "$repo/.gitea/workflows/main-only.yml"
mkdir -p "$repo/scripts/check/checks"
cat >"$repo/.github/workflows/pr-checks.yml" <<'YML'
on:
  pull_request:
jobs:
  mobile-tests:
    steps:
      - name: jest
        run: bash scripts/check/client-jest.sh out
  precheck:
    steps:
      - name: checks
        run: bash scripts/check/ci-precheck.sh
YML
printf '#!/usr/bin/env bash\nexport name="lint"\nexport tiers="push ci"\nnpx eslint .\n' >"$repo/scripts/check/checks/lint.sh"
t 0 "a ci-tier check that runs no owned suite is fine"

printf '#!/usr/bin/env bash\nexport name="jest again"\nexport tiers="push ci"\ncd client\nnpx jest --ci\n' >"$repo/scripts/check/checks/again.sh"
t 1 "a ci-tier check that runs jest while mobile-tests runs it is named" "pr-ci-dupes: jest runs in pr-checks.yml#mobile-tests and pr-checks.yml#precheck"

printf '#!/usr/bin/env bash\nexport name="jest locally"\nexport tiers="push"\ncd client\nnpx jest --ci\n' >"$repo/scripts/check/checks/again.sh"
t 0 "a push-tier check may run what CI runs in another job"

printf '#!/usr/bin/env bash\nexport name="boundaries"\nexport tiers="ci"\nnpm run --silent fallow:rules\n' >"$repo/scripts/check/checks/again.sh"
cat >"$repo/.github/workflows/pr-checks.yml" <<'YML'
on:
  pull_request:
jobs:
  quality:
    steps:
      - name: fallow
        run: npm run fallow
  precheck:
    steps:
      - name: checks
        run: bash scripts/check/ci-precheck.sh
YML
t 0 "fallow:rules is not the dead-code suite another job owns"

cat >"$repo/.github/workflows/pr-checks.yml" <<'YML'
on:
  pull_request:
jobs:
  backend-tests-shard:
    strategy:
      matrix:
        shard: [1, 2]
    steps:
      - name: go test
        run: bash scripts/check/go-test-shard.sh "$GO_TEST_SHARD"
  backend-tests:
    needs: backend-tests-shard
    steps:
      - name: green
        run: '[ "$RESULT" = success ]'
  mobile-tests-shard:
    steps:
      - name: jest
        run: bash scripts/check/client-jest.sh out
  mobile-tests:
    needs: mobile-tests-shard
    steps:
      - name: merge
        run: bash scripts/check/jest-test-names-merge.sh in out.txt
YML
t 0 "a sharded suite is one job group, and its summary job runs none of it"

cat >"$repo/.github/workflows/pr-checks.yml" <<'YML'
on:
  pull_request:
jobs:
  backend-tests-shard:
    steps:
      - name: go test
        run: bash scripts/check/go-test-shard.sh "$GO_TEST_SHARD"
  other:
    steps:
      - name: go test again
        run: go test -race ./...
YML
t 1 "the shard script and a whole go test run in two jobs is named" "pr-ci-dupes: go test ./... runs in pr-checks.yml#backend-tests-shard and pr-checks.yml#other"

[ $fail = 0 ] && echo "pr-ci-dupes.test.sh: all cases pass"
exit $fail
