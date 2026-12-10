#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/client-dynamic-layout.sh
fail=0

scratch=$(mktemp -d); trap 'rm -rf "$scratch"' EXIT
spec=$scratch/openapi.json
readme=$scratch/README.md

OUT=""; CODE=0
run() { OUT=$(bash "$script" "$@" 2>&1); CODE=$?; }
check() {
  [ "$CODE" = "$1" ] || { echo "FAIL want $1 got $CODE: $2"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}
expect_out() {
  grep -qF -- "$1" <<<"$OUT" || { echo "FAIL output should mention '$1'"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}

cat >"$readme" <<'EOF'
text

Dynamic: the fields below stay.

| Field | Why |
| ----- | --- |

## Device-only work

| Id | What |
| -- | ---- |
| `Other.view` | a later table that is not the Dynamic one |
EOF

cat >"$spec" <<'EOF'
{"components":{"schemas":{
  "Track":{"type":"object","properties":{"id":{"type":"string"},"title":{"type":"string"}}},
  "Page":{"type":"object","properties":{"items":{"type":"array"}}}
}}}
EOF
run "$spec" "$readme"
check 0 "a spec with only data fields passes"

cat >"$spec" <<'EOF'
{"components":{"schemas":{
  "Home":{"type":"object","properties":{"id":{"type":"string"},"layout":{"type":"object"}}}
}}}
EOF
run "$spec" "$readme"
check 1 "a schema with a layout field fails"
expect_out "layout field Home.layout"
expect_out "Dynamic table"

cat >"$spec" <<'EOF'
{"components":{"schemas":{
  "Other":{"type":"object","properties":{"view":{"type":"object"}}}
}}}
EOF
run "$spec" "$readme"
check 1 "a row under a later heading is not in the Dynamic table"
expect_out "Other.view"

cat >"$spec" <<'EOF'
{"paths":{"/v1/home":{"get":{"responses":{"200":{"content":{"application/json":{"schema":{
  "type":"object","properties":{"blocks":{"type":"array"}}}}}}}}}}}
EOF
run "$spec" "$readme"
check 1 "an inline response schema with a layout field fails"
expect_out "blocks"

cat >"$spec" <<'EOF'
{"components":{"schemas":{
  "Home":{"type":"object","properties":{"layout":{"type":"object"}}}
}}}
EOF
cat >"$readme" <<'EOF'
Dynamic: the fields below stay.

| Field | Why |
| ----- | --- |
| `Home.layout` | the home screen is server driven |

## Device-only work
EOF
run "$spec" "$readme"
check 0 "a field listed in the Dynamic table passes"

cat >"$spec" <<'EOF'
{"components":{"schemas":{
  "Home":{"type":"object","properties":{"layout":{"type":"object"}}},
  "Other":{"type":"object","properties":{"view":{"type":"object"}}}
}}}
EOF
run "$spec" "$readme"
check 1 "listing one field does not excuse another"
expect_out "Other.view"

printf 'not json' >"$spec"
run "$spec" "$readme"
check 2 "a spec that is not JSON is an error, not a pass"

run "$scratch/missing.json" "$readme"
check 2 "a missing spec is an error, not a pass"
expect_out "no such file"

repo=$(cd .. && pwd)
if [ -f "$repo/apps/api/openapi.json" ]; then
  OUT=$(cd "$repo" && bash "$script" 2>&1); CODE=$?
  check 0 "the real spec has no layout fields"
fi

exit $fail
