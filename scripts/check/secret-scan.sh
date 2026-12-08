#!/usr/bin/env bash
set -euo pipefail
usage="usage: secret-scan.sh BASE_REF | --pending   run in the repo; fails when a commit in BASE_REF..HEAD (or the uncommitted changes against HEAD) adds something gitleaks reads as a secret, and prints only the rule, file, line and commit, never the value"
[ $# = 1 ] || { echo "$usage" >&2; exit 2; }
here=$(cd "$(dirname "$0")" && pwd)
root=$(git rev-parse --show-toplevel)
gitleaks=${GITLEAKS_BIN:-$(bash "$here/go-tool.sh" gitleaks)} || { echo "secret-scan: could not get gitleaks, so nothing was checked" >&2; exit 2; }
if [ "$1" = --pending ]; then
  scopes=("--pre-commit --staged" "--pre-commit")
  label="the uncommitted changes"
else
  base=$1
  git rev-parse --verify --quiet "$base^{commit}" >/dev/null || { echo "secret-scan: $base is not a commit here, so nothing was checked" >&2; exit 2; }
  scopes=("--log-opts=$base..HEAD")
  label="$base..HEAD"
fi
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
pids=()
n=0
for scope in "${scopes[@]}"; do
  n=$((n + 1))
  read -r -a scope_args <<<"$scope"
  "$gitleaks" git "$root" "${scope_args[@]}" --config "$root/.gitleaks.toml" --redact=100 --no-banner --log-level error --exit-code 0 --report-format json --report-path "$work/$n.json" >/dev/null &
  pids+=($!)
done
for pid in "${pids[@]}"; do
  if ! wait "$pid"; then
    echo "secret-scan: $gitleaks failed, so nothing was checked" >&2
    exit 2
  fi
done
report=$work/all.json
jq -s 'add' "$work"/[0-9]*.json >"$report"
count=$(jq length "$report")
if [ "$count" != 0 ]; then
  echo "secret-scan: $count possible secret(s) added in $label (values hidden):" >&2
  jq -r '.[] | "  \(.RuleID)  \(.File):\(.StartLine)" + (if (.Commit // "") == "" then "" else "  commit \(.Commit[0:10])" end)' "$report" >&2
  echo "secret-scan: remove the secret (rotate it if it was ever committed or pushed); if it is a public key or a fake fixture, add its path to .gitleaks.toml with the reason" >&2
  exit 1
fi
echo "secret-scan: no secrets added in $label"
