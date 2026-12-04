#!/usr/bin/env bash
set -euo pipefail

usage="usage: ruleguard-selftest.sh   prove every ruleguard rule in services/go-api/_rules still fires: each rule function needs testdata/ruleguard/<rule>/probe/ (Go files the rule must flag) and testdata/ruleguard/<rule>/nearmiss/ (Go files it must not) in a testdata folder anywhere under services/go-api, and the strict config runs gocritic over them. Exit 0: every probe is flagged and every near miss is clean. Exit 1: a rule has no fixtures, a probe is not flagged (the rule never fires, for example its m.Import is missing) or a near miss is flagged. Exit 3: golangci-lint could not run (a rules file that does not load fails here too). A file is a probe per Match branch only if each branch has its own probe file; a Report text must be one literal string on one line, with no escaped quote or interpolation. A probe folder file holding only a package clause names the unit its test file is named after and is not a probe"
[ $# = 0 ] || { echo "$usage" >&2; exit 2; }

root=$(git rev-parse --show-toplevel)
module=$root/services/go-api
command -v golangci-lint >/dev/null || { echo "ruleguard-selftest: golangci-lint is not installed. Install it with: bash scripts/runner/go-tools.sh" >&2; exit 3; }
cd "$module"

shopt -s nullglob
rule_files=(_rules/*.rules)
[ ${#rule_files[@]} -gt 0 ] || { echo "ruleguard-selftest: no .rules files in $module/_rules, so there is nothing to test" >&2; exit 3; }

rule_reports=$(awk '
  FNR == 1 { name = "" }
  /^func [A-Za-z0-9_]+\([A-Za-z_][A-Za-z0-9_]* [A-Za-z_][A-Za-z0-9_]*\.Matcher\)/ { name = $2; sub(/\(.*/, "", name); print name "\t"; next }
  /^func / { name = ""; next }
  name != "" {
    line = $0
    while (match(line, /Report\("[^"]*"\)/)) {
      print name "\t" substr(line, RSTART + 8, RLENGTH - 10)
      line = substr(line, RSTART + RLENGTH)
    }
  }
' "${rule_files[@]}")
mapfile -t rules < <(awk -F'\t' '$1 != "" { print $1 }' <<<"$rule_reports" | sort -u)
[ ${#rules[@]} -gt 0 ] || { echo "ruleguard-selftest: no rule function (a top-level func taking a dsl.Matcher) in ${rule_files[*]}" >&2; exit 3; }
mapfile -t signatures < <(grep -ohE '[A-Za-z_][A-Za-z0-9_]*\.Matcher\b' "${rule_files[@]}")
declared=${#signatures[@]}
[ "$declared" = "${#rules[@]}" ] || { echo "ruleguard-selftest: ${rule_files[*]} declare $declared functions taking a Matcher but ${#rules[@]} distinct rules were read from them, so a rule would go untested (a duplicate name or an unusual signature)" >&2; exit 3; }

problems=()
fixture_dirs=()
declare -A probe_files=() nearmiss_files=() messages=()

while IFS=$'\t' read -r rule message; do
  [ -z "$message" ] || messages[$rule]+="$message"$'\n'
done <<<"$rule_reports"

fixture_files() {
  local rule=$1 kind=$2 dir
  while IFS= read -r dir; do
    find "$dir" -maxdepth 1 -type f -name '*.go' | sed 's#^\./##'
  done < <(find . -type d -path "*/testdata/ruleguard/$rule/$kind" -not -path '*/node_modules/*' | sed 's#^\./##' | sort)
}

while IFS= read -r fixture_rule_dir; do
  [ -n "$fixture_rule_dir" ] || continue
  [[ " ${rules[*]} " == *" ${fixture_rule_dir##*/} "* ]] || problems+=("fixtures in $fixture_rule_dir belong to no rule in ${rule_files[*]}: remove them or rename the folder to its rule")
done < <(find . -type d -path '*/testdata/ruleguard/*' -not -path '*/node_modules/*' | sed 's#^\./##' | grep -E '/testdata/ruleguard/[^/]+$' || true)

for rule in "${rules[@]}"; do
  [ -n "${messages[$rule]:-}" ] || problems+=("rule $rule: no Report(\"...\") text on one line, so the self-test cannot tell its findings from another rule's")
  probe_files[$rule]=$(fixture_files "$rule" probe)
  nearmiss_files[$rule]=$(fixture_files "$rule" nearmiss)
  [ -n "${probe_files[$rule]}" ] || problems+=("rule $rule: no probe. Add a Go file the rule must flag under <package>/testdata/ruleguard/$rule/probe/")
  [ -n "${nearmiss_files[$rule]}" ] || problems+=("rule $rule: no near miss. Add a Go file the rule must not flag under <package>/testdata/ruleguard/$rule/nearmiss/")
done

for rule in "${rules[@]}"; do
  while IFS= read -r file; do
    [ -z "$file" ] || fixture_dirs+=("$(dirname "$file")")
  done <<<"${probe_files[$rule]}"$'\n'"${nearmiss_files[$rule]}"
done

findings=
if [ ${#fixture_dirs[@]} -gt 0 ]; then
  cache=$(bash "$root/scripts/runner/golangci-cache.sh" "$root")
  mapfile -t package_args < <(printf '%s\n' "${fixture_dirs[@]}" | sort -u | sed 's#^#./#')
  lint_rc=0
  lint_out=$(GOLANGCI_LINT_CACHE="$cache" golangci-lint run --config .golangci.strict.yml --enable-only gocritic \
    --issues-exit-code 0 --max-issues-per-linter 0 --max-same-issues 0 --show-stats=false \
    --output.text.print-issued-lines=false --output.text.colors=false --allow-parallel-runners "${package_args[@]}" 2>&1) || lint_rc=$?
  if [ "$lint_rc" != 0 ]; then
    printf '%s\n' "$lint_out" >&2
    echo "ruleguard-selftest: golangci-lint failed with exit $lint_rc, so no rule was tested" >&2
    exit 3
  fi
  findings=$(sed -nE 's#^([^ :]+\.go):[0-9]+:[0-9]+: ruleguard: (.*) \(gocritic\)$#\1\t\2#p' <<<"$lint_out")
fi

flagged_by() {
  local file=$1 rule=$2 message
  while IFS=$'\t' read -r path message; do
    [ "$path" = "$file" ] || continue
    grep -qxF -- "$message" <<<"${messages[$rule]}" && return 0
  done <<<"$findings"
  return 1
}

package_clause_only() {
  ! grep -qvE '^(package [A-Za-z0-9_]+)?[[:space:]]*$' "$1"
}

flagged_at_all() {
  local file=$1 path
  while IFS=$'\t' read -r path _; do
    [ "$path" = "$file" ] && return 0
  done <<<"$findings"
  return 1
}

for rule in "${rules[@]}"; do
  real_probes=0
  while IFS= read -r file; do
    [ -n "$file" ] || continue
    ! package_clause_only "$file" || continue
    real_probes=$((real_probes + 1))
    flagged_by "$file" "$rule" || problems+=("rule $rule: probe $file is not flagged by it. The rule stopped matching, or it never loads its types (a missing m.Import)")
  done <<<"${probe_files[$rule]}"
  [ -z "${probe_files[$rule]}" ] || [ "$real_probes" -gt 0 ] || problems+=("rule $rule: its probe folder holds only package clauses, so nothing is a probe")
  while IFS= read -r file; do
    [ -n "$file" ] || continue
    ! flagged_at_all "$file" || problems+=("rule $rule: near miss $file is flagged but must pass")
  done <<<"${nearmiss_files[$rule]}"
done

if [ ${#problems[@]} -gt 0 ]; then
  grep -E 'typecheck|level=(error|warning)' <<<"${lint_out:-}" >&2 || true
  printf 'ruleguard-selftest: %s\n' "${problems[@]}" >&2
  exit 1
fi
echo "ruleguard-selftest: ${#rules[@]} rules, every probe is flagged and every near miss is clean"
