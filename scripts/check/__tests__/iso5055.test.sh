#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/iso5055.mjs
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

new_repo() {
  local repo=$work/$1 dir
  dir=$repo/scripts/check/iso5055
  mkdir -p "$dir" "$repo/apps/api/_rules" "$repo/apps/web" "$repo/apps/ios/scripts" "$repo/tools/ast-grep/rules" "$repo/scripts/check/checks"
  printf '%s\n' \
    'cwe_id,name,measure,languages' \
    '119,Improper Restriction of Operations within the Bounds of a Memory Buffer,reliability,none' \
    '252,Unchecked Return Value,reliability,go;ts;swift' \
    '369,Divide By Zero,reliability,go' \
    '480,"Use of Incorrect Operator, quoted",reliability,ts' \
    '703,Improper Check or Handling of Exceptional Conditions,reliability,go' >"$dir/cwe-5055.csv"
  printf '%s\n' \
    'cwe_id,language,status,tool,rule,basis,source' \
    '252,go,enabled,golangci,errcheck,semantic,https://example.invalid/errcheck' \
    '252,ts,enabled,eslint,no-empty,semantic,https://example.invalid/no-empty' \
    '252,swift,enabled,swiftlint,default:force_try,semantic,https://example.invalid/force_try' \
    '369,go,candidate,golangci,revive:empty-block,semantic,https://example.invalid/empty-block' \
    '480,ts,enabled,biome,suspicious/noDoubleEquals,semantic,https://example.invalid/biome' \
    '480,ts,enabled,ast-grep,no-planted-rule,semantic,tools/ast-grep/rules/planted.yml' \
    '480,ts,enabled,repo-check,secret-scan,semantic,scripts/check/checks/secret-scan.sh' \
    '703,go,enabled,golangci,gosec:G104,metadata,https://example.invalid/gosec' >"$dir/map.csv"
  printf '%s\n' \
    'reliability: mapped 3, unmapped 1, n/a 1' \
    'maintainability: mapped 0, unmapped 0, n/a 0' \
    'security: mapped 0, unmapped 0, n/a 0' \
    'performance_efficiency: mapped 0, unmapped 0, n/a 0' \
    '' \
    '## Gaps' \
    '- CWE-369 divide by zero: write an ast-grep rule.' >"$dir/README.md"
  printf '%s\n' \
    'linters:' \
    '  default: none' \
    '  enable:' \
    '    - errcheck' \
    '    - gosec' \
    '    - revive' \
    '  settings:' \
    '    gosec:' \
    '      includes:' \
    '        - G104' \
    '    revive:' \
    '      rules:' \
    '        - name: flag-parameter' >"$repo/apps/api/.golangci.strict.yml"
  printf '%s\n' "export default [{ rules: { 'no-empty': ['error', { allowEmptyCatch: false }] } }];" >"$repo/apps/web/eslint.config.js"
  printf '%s\n' '{"linter":{"rules":{"preset":"recommended","suspicious":{"noDoubleEquals":"error"}}}}' >"$repo/biome.json"
  printf '%s\n' 'opt_in_rules:' '  - force_unwrapping' 'disabled_rules:' '  - trailing_comma' >"$repo/apps/ios/.swiftlint.yml"
  printf '%s\n' 'swiftlint_version=0.0.0' >"$repo/apps/ios/scripts/swiftlint.pin"
  printf '%s\n' 'ruleDirs:' '  - tools/ast-grep/rules' >"$repo/sgconfig.yml"
  printf '%s\n' 'id: no-planted-rule' 'language: typescript' 'severity: error' >"$repo/tools/ast-grep/rules/planted.yml"
  printf '%s\n' '#!/usr/bin/env bash' 'export tiers="push ci"' >"$repo/scripts/check/checks/secret-scan.sh"
  echo "$repo"
}

run_in() {
  (cd "$1" && SWIFTLINT_CACHE="$work/no-swiftlint" node "$script" "${@:2}" 2>&1)
}

expect() {
  local want=$1 desc=$2 repo=$3 pattern=$4 out code=0
  out=$(run_in "$repo") || code=$?
  [ "$code" = "$want" ] || { fail "$desc: want exit $want, got $code: $out"; return; }
  [ -z "$pattern" ] || grep -qF -- "$pattern" <<<"$out" || fail "$desc: output lacks '$pattern': $out"
}

replace() {
  local file=$1 from=$2 to=$3
  [ -f "$file" ] || { fail "replace: $file is missing"; return; }
  grep -qF -- "$from" "$file" || { fail "replace: '$from' is not in $file"; return; }
  sed -i "s|$from|$to|" "$file"
}

repo=$(new_repo clean)
expect 0 "a map that matches its configs passes" "$repo" "iso5055: 8 map rows hold"
expect 0 "the coverage lines print" "$repo" "reliability: mapped 3, unmapped 1, n/a 1"
out=$(run_in "$repo" --report) || fail "--report fails on a clean repo: $out"
[ "$out" = "$(sed -n 1,4p "$repo/scripts/check/iso5055/README.md")" ] || fail "--report differs from the README lines: $out"

repo=$(new_repo disabled-linter)
replace "$repo/apps/api/.golangci.strict.yml" '    - errcheck' '    - govet'
expect 1 "a mapped golangci linter that is not enabled fails" "$repo" "CWE-252 go golangci errcheck) is mapped as enabled, but the rule is disabled or missing"

repo=$(new_repo gosec-rule)
replace "$repo/apps/api/.golangci.strict.yml" '        - G104' '        - G101'
expect 1 "a gosec rule missing from includes fails" "$repo" "gosec:G104"

repo=$(new_repo eslint-off)
replace "$repo/apps/web/eslint.config.js" "'error'" "'off'"
expect 1 "an eslint rule turned off fails" "$repo" "no-empty"

repo=$(new_repo biome-off)
replace "$repo/biome.json" '"noDoubleEquals":"error"' '"noDoubleEquals":"off"'
expect 1 "a biome rule turned off fails" "$repo" "suspicious/noDoubleEquals"

repo=$(new_repo swift-disabled)
replace "$repo/apps/ios/.swiftlint.yml" '  - trailing_comma' '  - force_try'
expect 1 "a built-in swiftlint rule listed under disabled_rules fails" "$repo" "default:force_try"

repo=$(new_repo revive-disabled)
printf '%s\n' '252,go,enabled,golangci,revive:flag-parameter,semantic,https://example.invalid/x' >>"$repo/scripts/check/iso5055/map.csv"
expect 0 "a revive rule listed in the config counts as on" "$repo" "9 map rows hold"
replace "$repo/apps/api/.golangci.strict.yml" '        - name: flag-parameter' '        - name: flag-parameter\n          disabled: true'
expect 1 "a revive rule with disabled: true fails" "$repo" "revive:flag-parameter"

repo=$(new_repo gosec-excluded)
replace "$repo/apps/api/.golangci.strict.yml" '        - G104' '        - G104\n      excludes:\n        - G104'
expect 1 "a gosec rule listed under excludes fails" "$repo" "gosec:G104"

repo=$(new_repo linter-silenced)
printf '%s\n' '  exclusions:' '    rules:' '      - linters:' '          - errcheck' >>"$repo/apps/api/.golangci.strict.yml"
expect 1 "an exclusion with no path or text that silences a mapped linter fails" "$repo" "golangci errcheck"

repo=$(new_repo exclusion-scoped)
printf '%s\n' '  exclusions:' '    rules:' '      - path: scripts/' '        linters:' '          - errcheck' >>"$repo/apps/api/.golangci.strict.yml"
expect 0 "an exclusion scoped to a path is allowed" "$repo" "8 map rows hold"

repo=$(new_repo biome-override)
printf '%s\n' '{"linter":{"rules":{"preset":"recommended","suspicious":{"noDoubleEquals":"error"}}},"overrides":[{"includes":["**"],"linter":{"rules":{"suspicious":{"noDoubleEquals":"off"}}}}]}' >"$repo/biome.json"
expect 1 "a biome override that switches a mapped rule off fails" "$repo" "suspicious/noDoubleEquals"

repo=$(new_repo biome-group-override)
printf '%s\n' '{"linter":{"rules":{"preset":"recommended","suspicious":{"noDoubleEquals":"error"}}},"overrides":[{"includes":["**"],"linter":{"rules":{"suspicious":"off"}}}]}' >"$repo/biome.json"
expect 1 "a biome override that switches the whole group off fails" "$repo" "suspicious/noDoubleEquals"

repo=$(new_repo catch-all-exclusion)
printf '%s\n' '  exclusions:' '    rules:' '      - path: .*' '        linters:' '          - errcheck' >>"$repo/apps/api/.golangci.strict.yml"
expect 1 "an exclusion whose path matches everything fails" "$repo" "golangci errcheck"

repo=$(new_repo eslint-warn)
printf '%s\n' "export default [{ rules: { 'no-empty': 'error' } }, { rules: { 'no-empty': 'warn' } }];" >"$repo/apps/web/eslint.config.js"
expect 1 "an eslint rule that is also set to warn fails" "$repo" "no-empty"

repo=$(new_repo eslint-prefixed)
printf '%s\n' "export default [{ rules: { 'plugin/no-empty': 'error' } }];" >"$repo/apps/web/eslint.config.js"
expect 1 "an eslint rule of a plugin with the same tail does not satisfy a core rule" "$repo" "no-empty"

repo=$(new_repo ast-grep-warning)
replace "$repo/tools/ast-grep/rules/planted.yml" 'severity: error' 'severity: warning'
expect 1 "an ast-grep rule that is not an error fails" "$repo" "no-planted-rule"

repo=$(new_repo repo-check-off)
replace "$repo/scripts/check/checks/secret-scan.sh" 'push ci' 'push'
expect 1 "a repo check that no longer runs in ci fails" "$repo" "secret-scan"

repo=$(new_repo candidate-on)
replace "$repo/apps/api/.golangci.strict.yml" '        - name: flag-parameter' '        - name: empty-block'
expect 1 "a candidate rule that is now on fails, so the row must be promoted" "$repo" "mark the row enabled"

repo=$(new_repo header)
replace "$repo/scripts/check/iso5055/map.csv" 'cwe_id,language,status' 'cwe_id,lang,status'
expect 1 "a broken map header fails" "$repo" "the header must be exactly"

repo=$(new_repo columns)
printf '%s\n' '252,go,enabled' >>"$repo/scripts/check/iso5055/map.csv"
expect 1 "a map row with too few columns fails" "$repo" "has 3 columns, want 7"

repo=$(new_repo unknown-cwe)
printf '%s\n' '999,go,enabled,golangci,errcheck,semantic,https://example.invalid/x' >>"$repo/scripts/check/iso5055/map.csv"
expect 1 "a map row for a CWE not in the list fails" "$repo" "CWE-999 is not in cwe-5055.csv"

repo=$(new_repo inapplicable)
printf '%s\n' '119,go,enabled,golangci,errcheck,semantic,https://example.invalid/x' >>"$repo/scripts/check/iso5055/map.csv"
expect 1 "a map row for a language the CWE does not apply to fails" "$repo" "not an applicable language"

repo=$(new_repo duplicate)
printf '%s\n' '252,go,enabled,golangci,errcheck,semantic,https://example.invalid/x' >>"$repo/scripts/check/iso5055/map.csv"
expect 1 "a duplicated map row fails" "$repo" "is listed twice"

repo=$(new_repo bad-source)
replace "$repo/scripts/check/iso5055/map.csv" 'https://example.invalid/errcheck' 'nowhere'
expect 1 "a source that is neither a URL nor a repo path fails" "$repo" "source must be an https URL"

repo=$(new_repo bad-measure)
replace "$repo/scripts/check/iso5055/cwe-5055.csv" ',reliability,go;ts;swift' ',speed,go;ts;swift'
expect 1 "a CWE row with an unknown measure fails" "$repo" "measure must be one of"

repo=$(new_repo bad-language)
replace "$repo/scripts/check/iso5055/cwe-5055.csv" 'go;ts;swift' 'go;rust'
expect 1 "a CWE row with an unknown language fails" "$repo" "languages must be none or"

repo=$(new_repo stale-readme)
replace "$repo/scripts/check/iso5055/README.md" 'reliability: mapped 3' 'reliability: mapped 4'
expect 1 "a README coverage line that differs from the map fails" "$repo" "is missing or stale"

repo=$(new_repo gap-missing)
replace "$repo/scripts/check/iso5055/README.md" 'CWE-369' 'CWE-368'
expect 1 "an unmapped CWE the README Gaps section does not name fails" "$repo" "does not name unmapped CWE-369"

repo=$(new_repo gap-mapped)
printf '%s\n' '- CWE-252 is covered already.' >>"$repo/scripts/check/iso5055/README.md"
expect 1 "a mapped CWE named under Gaps fails" "$repo" "names CWE-252, which is mapped or n/a"

repo=$(new_repo missing-file)
rm "$repo/scripts/check/iso5055/map.csv"
expect 2 "a missing data file is a usage error, not a pass" "$repo" "cannot read scripts/check/iso5055/map.csv"

repo=$(new_repo usage)
code=0
out=$(cd "$repo" && node "$script" --bogus 2>&1) || code=$?
if [ "$code" != 2 ] || ! grep -qF "usage: iso5055.mjs" <<<"$out"; then
  fail "an unknown flag exits 2 with the usage: $code $out"
fi

[ "$failures" = 0 ] && echo "iso5055.test.sh: all cases pass"
exit "$failures"
