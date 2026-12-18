#!/usr/bin/env bash
set -euo pipefail
usage="usage: changes.sh [BASE_REF]   prints backend=, overseer= and ios=, each true or false, and appends them to GITHUB_OUTPUT: true when a file changed since the merge base with BASE_REF can reach that job of .github/workflows/pr-checks.yml. Each flag names its first reason on stderr. On main (GITHUB_REF=refs/heads/main), and when the change cannot be computed, every flag is true. A change to pr-checks.yml reaches a job only through what stands outside jobs:, the changes job, or the job's own block"
[ $# -le 1 ] || { echo "$usage" >&2; exit 2; }
workflow=.github/workflows/pr-checks.yml
shared_job=changes

everything=
base=
changed=
if [ "${GITHUB_REF:-}" = refs/heads/main ]; then
  everything="main runs everything"
elif [ -z "${1:-}" ]; then
  everything="no base to compare with, so everything runs"
elif ! base=$(git merge-base "$1" HEAD 2>/dev/null); then
  everything="no merge base with $1, so everything runs"
elif ! changed=$(git -c core.quotePath=false diff --name-only --no-renames "$base" HEAD); then
  everything="the diff against $base failed, so everything runs"
fi

job_blocks() {
  awk -v wanted=" $* " '
    /^jobs:/ { in_jobs = 1; print; next }
    !in_jobs || /^[^ #]/ { in_jobs = 0; print; next }
    /^  [A-Za-z0-9_-]+:/ {
      job = $1
      sub(/:.*/, "", job)
      keep = index(wanted, " " job " ") > 0
      if (keep) found++
    }
    keep { print }
    END { if (found != split(wanted, names, " ")) exit 1 }
  '
}

workflow_reaches() {
  local before after
  grep -qxF "$workflow" <<<"$changed" || return 1
  before=$(git show "$base:$workflow" 2>/dev/null | job_blocks "$shared_job" "$@") || return 0
  after=$(git show "HEAD:$workflow" 2>/dev/null | job_blocks "$shared_job" "$@") || return 0
  [ "$before" != "$after" ]
}

flag() {
  local name=$1 reaches=$2 cannot_reach=$3 value=false why="no changed file reaches it" hits
  shift 3
  if [ -n "$everything" ]; then
    value=true
    why=$everything
  elif workflow_reaches "$@"; then
    value=true
    why="$workflow changed outside the other jobs"
  else
    hits=$(grep -E "$reaches" <<<"$changed" || true)
    [ -z "$cannot_reach" ] || hits=$(grep -vE "$cannot_reach" <<<"$hits" || true)
    if [ -n "$hits" ]; then
      value=true
      why="${hits%%$'\n'*} changed"
    fi
  fi
  echo "changes: $name=$value: $why" >&2
  echo "$name=$value"
}

ios_cannot_reach='^apps/ios/((CLAUDE|README)\.md|review-checks\.json|\.gitignore|\.swift-format|\.swiftlint\.yml|checks/|Tools/|AltuneKit/Tests/|AltuneKit/Sources/[^/]+/(CLAUDE|README)\.md|scripts/(__tests__/|README\.md|checks\.sh|openapi-generate\.sh|raw-button\.sh|swiftlint))'
{
  flag backend '^(apps/api/|spec/|docs/(features|providers/schema)/|apps/dashboard/src/test/fixtures/|scripts/ops/uptime/|scripts/check/changes\.sh|scripts/runner/)' '' backend-tests-shard backend-tests
  flag overseer '^(apps/dashboard/|apps/api/overseer/|apps/api/cmd/overseer/|scripts/check/changes\.sh|scripts/runner/(checkout|cleanup|node-deps|postgres)\.sh)' ''
  flag ios '^(apps/ios/|packages/design-tokens/(fonts|generated/swift)/|spec/cases/|apps/api/openapi\.json|scripts/check/changes\.sh)' "$ios_cannot_reach" ios-simulator
} | tee -a "${GITHUB_OUTPUT:-/dev/null}"
