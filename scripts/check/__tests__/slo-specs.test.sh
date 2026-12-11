#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/slo-specs.sh
real=$(cd ../.. && pwd)/spec/slo
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

oslo=$(bash "$PWD/go-tool.sh" oslo) || { echo "FAIL could not build the pinned oslo: $oslo"; exit 1; }
export OSLO_BIN=$oslo

global() {
  cat <<'YAML'
# Shared.
apiVersion: openslo/v1
kind: DataSource
metadata:
  name: client-events
spec:
  type: altune-client-events
  connectionDetails:
    table: client_events
---
apiVersion: openslo/v1
kind: AlertNotificationTarget
metadata:
  name: owner-email
spec:
  target: email
---
apiVersion: openslo/v1
kind: AlertCondition
metadata:
  name: budget-burning-fast
YAML
  if [ -n "${2:-}" ]; then
    printf '  annotations:\n    altune.app/min-total: %s\n    altune.app/min-bad: %s\n' "$1" "$2"
  fi
  cat <<'YAML'
spec:
  severity: page
  condition:
    kind: burnrate
    op: gte
    threshold: 14.4
    lookbackWindow: 1h
    alertAfter: 5m
---
apiVersion: openslo/v1
kind: AlertPolicy
metadata:
  name: default
spec:
  alertWhenNoData: true
  alertWhenResolved: false
  alertWhenBreaching: true
  conditions:
    - conditionRef: budget-burning-fast
  notificationTargets:
    - targetRef: owner-email
YAML
}

slo() {
  cat <<YAML
---
apiVersion: openslo/v1
kind: SLO
metadata:
  name: $1
  labels:
    tier: $3
spec:
  service: $2
  budgetingMethod: $7
  timeWindow:
  - duration: $5
    isRolling: $6
  indicator:
    metadata:
      name: $1-sli
    spec:
      ratioMetric:
        counter: true
        good:
          metricSource:
            metricSourceRef: $8
            spec:
              journey: x
        total:
          metricSource:
            metricSourceRef: $8
            spec:
              journey: x
  objectives:
  - displayName: ok
    target: ${10}
YAML
  if [ "$4" = yes ]; then
    printf '  alertPolicies:\n  - alertPolicyRef: %s\n' "$9"
  elif [ "$4" = other ]; then
    printf '  alertPolicies:\n  - alertPolicyRef: default\n  - alertPolicyRef: default\n'
  fi
}

service() {
  printf '# %s.\napiVersion: openslo/v1\nkind: Service\nmetadata:\n  name: %s\nspec:\n  description: x\n' "$1" "$2"
}

fresh() {
  rm -rf "$work/d"
  mkdir -p "$work/d"
  global '"20"' '"3"' >"$work/d/_global.yaml"
}

fresh_floor() {
  fresh
  global "$@" >"$work/d/_global.yaml"
}

good() {
  { service "$1" "$1"
    slo "$1-a" "$1" headline yes 4w true Occurrences client-events default 0.95
    slo "$1-b" "$1" diagnostic no 4w true Occurrences client-events default 0.95
  } >"$work/d/$1.yaml"
}

expect() {
  local want=$1 desc=$2 pattern=$3 out code=0
  out=$(bash "$script" "$work/d" 2>&1) || code=$?
  [ "$code" = "$want" ] || { fail "$desc: want exit $want, got $code: $out"; return; }
  [ -z "$pattern" ] || grep -qF -- "$pattern" <<<"$out" || fail "$desc: output lacks '$pattern': $out"
}

fresh; good feat
expect 0 "a good feature passes both oslo and the rules" "feature files follow the repo rules"

printf '# Notes\n\n@: not yaml\n' >"$work/d/README.md"
expect 0 "a README next to the specs is not handed to oslo" "feature files follow the repo rules"
cp "$work/d/feat.yaml" "$work/d/other.yml"
expect 1 "a .yml spec would get no rule check, so it is refused" "not a .yaml spec file"
rm "$work/d/other.yml"
mkdir "$work/d/sub"
expect 1 "a subdirectory would get no rule check, so it is refused" "not a .yaml spec file"
rmdir "$work/d/sub"
printf 'stray notes\n' >"$work/d/notes.txt"
expect 1 "a stray notes.txt is refused and named, not skipped" "notes.txt: not a .yaml spec file"
rm "$work/d/notes.txt"
rm "$work/d/README.md"

out=$(bash "$script" "$real" 2>&1) || fail "the real spec/slo files must pass: $out"
echo "real files: $(tail -n 1 <<<"$out")"

fresh; good feat
{ service feat feat; slo feat-a feat headline yes 4w true Occurrences client-events default 2; } >"$work/d/feat.yaml"
expect 1 "oslo rejecting a file fails the check" "oslo validate failed"
fresh
{ printf '# feat.\n---\n'; service feat feat | tail -n +2; slo feat-a feat headline yes 4w true Occurrences client-events default 0.95; } >"$work/d/feat.yaml"
expect 1 "a leading --- makes an empty document, which oslo rejects" "unsupported openslo.Version"
fresh
{ good feat; printf -- '---\n' >>"$work/d/feat.yaml"; }
expect 1 "a trailing empty document fails" "holds an empty document"

fresh; { printf '# feat.\n'; slo feat-a feat headline yes 4w true Occurrences client-events default 0.95 | tail -n +2; } >"$work/d/feat.yaml"
expect 1 "a feature file with no Service fails" 'needs exactly one Service named "feat", found 0'
fresh; { service feat other; slo feat-a feat diagnostic no 4w true Occurrences client-events default 0.95; } >"$work/d/feat.yaml"
expect 1 "a Service not named after the file fails" 'needs exactly one Service named "feat", found 1 ("other")'
fresh; { service feat feat; printf -- '---\n'; service feat feat | tail -n +2; } >"$work/d/feat.yaml"
expect 1 "two Services fail" 'found 2'

fresh; { service feat feat; slo other-a feat diagnostic no 4w true Occurrences client-events default 0.95; } >"$work/d/feat.yaml"
expect 1 "an SLO name outside the feature prefix fails" 'metadata.name must start with "feat-"'
fresh; { service feat feat; slo feat-a other diagnostic no 4w true Occurrences client-events default 0.95; } >"$work/d/feat.yaml"
expect 1 "an SLO whose spec.service is another feature fails" 'spec.service is "other", want "feat"'

fresh; { service feat feat; slo feat-a feat gold no 4w true Occurrences client-events default 0.95; } >"$work/d/feat.yaml"
expect 1 "an unknown tier fails" 'metadata.labels.tier is "gold"'

fresh
{ service feat feat; for i in 1 2 3 4 5 6; do slo "feat-h$i" feat headline yes 4w true Occurrences client-events default 0.95; done; } >"$work/d/feat.yaml"
expect 1 "six headline SLOs fail" "has 6 headline SLOs, at most 5 are allowed"
fresh
{ service feat feat; for i in 1 2 3 4 5; do slo "feat-h$i" feat headline yes 4w true Occurrences client-events default 0.95; done; } >"$work/d/feat.yaml"
expect 0 "five headline SLOs pass" ""

fresh; { service feat feat; slo feat-a feat headline no 4w true Occurrences client-events default 0.95; } >"$work/d/feat.yaml"
expect 1 "a headline SLO with no alert policy fails" "a headline SLO must have alertPolicies"
fresh; { service feat feat; slo feat-a feat headline other 4w true Occurrences client-events default 0.95; } >"$work/d/feat.yaml"
expect 1 "a headline SLO with two alert policies fails" "a headline SLO must have alertPolicies"
fresh; { service feat feat; slo feat-a feat diagnostic yes 4w true Occurrences client-events default 0.95; } >"$work/d/feat.yaml"
expect 1 "a diagnostic SLO with an alert policy fails" "diagnostic SLOs must have no alertPolicies"
fresh; { service feat feat; slo feat-a feat aspirational yes 4w true Occurrences client-events default 0.95; } >"$work/d/feat.yaml"
expect 1 "an aspirational SLO with an alert policy fails" "aspirational SLOs must have no alertPolicies"

fresh; { service feat feat; slo feat-a feat diagnostic no 1w true Occurrences client-events default 0.95; } >"$work/d/feat.yaml"
expect 1 "a 1w window fails" "spec.timeWindow must be a single window of duration 4w with isRolling true"
fresh; { service feat feat; slo feat-a feat diagnostic no 4w false Occurrences client-events default 0.95; } >"$work/d/feat.yaml"
expect 1 "a calendar-aligned window fails" "spec.timeWindow must be a single window of duration 4w with isRolling true"
fresh; { service feat feat; slo feat-a feat diagnostic no 4w true Timeslices client-events default 0.95; } >"$work/d/feat.yaml"
expect 1 "Timeslices budgeting fails" 'spec.budgetingMethod is "Timeslices", want "Occurrences"'

fresh; { service feat feat; slo feat-a feat diagnostic no 4w true Occurrences nowhere default 0.95; } >"$work/d/feat.yaml"
expect 1 "a metricSourceRef missing from _global.yaml fails" 'metricSourceRef "nowhere" is not a DataSource in _global.yaml'
fresh; { service feat feat; slo feat-a feat headline yes 4w true Occurrences client-events nowhere 0.95; } >"$work/d/feat.yaml"
expect 1 "an alertPolicyRef missing from _global.yaml fails" 'alertPolicyRef "nowhere" is not a AlertPolicy in _global.yaml'

fresh_floor; good feat
expect 1 "an alert condition with no evidence floor fails" 'altune.app/min-total" must be a positive whole number'
fresh_floor 20 3; good feat
expect 1 "an evidence floor written as a number, not a string, fails" 'altune.app/min-total" must be a positive whole number written as a string'
fresh_floor '"0"' '"3"'; good feat
expect 1 "a zero min-total fails" 'altune.app/min-total" must be a positive whole number'
fresh_floor '"20"' '"x"'; good feat
expect 1 "a non-numeric min-bad fails" 'altune.app/min-bad" must be a positive whole number'
fresh_floor '"3"' '"20"'; good feat
expect 1 "a min-bad above min-total fails" "must not exceed altune.app/min-total"
fresh_floor '"20"' '"20"'; good feat
expect 0 "a min-bad equal to min-total passes" ""

fresh
expect 2 "a directory with no feature file could not be checked" "holds no feature file"
good feat
rm "$work/d/_global.yaml"
expect 2 "a directory with no _global.yaml could not be checked" "_global.yaml is missing"
out=$(bash "$script" "$work/none" 2>&1) && code=0 || code=$?
[ "$code" = 2 ] || fail "a missing directory exits 2, got $code: $out"
out=$(bash "$script" a b 2>&1) && code=0 || code=$?
{ [ "$code" = 2 ] && grep -qF "usage: slo-specs.sh" <<<"$out"; } || fail "two arguments print the usage and exit 2 (exit $code): $out"

[ "$failures" = 0 ] || { echo "slo-specs tests: $failures failed"; exit 1; }
echo "slo-specs tests ok"
