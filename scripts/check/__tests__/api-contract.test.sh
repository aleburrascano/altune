#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/api-contract.sh
fail=0

scratch=$(mktemp -d); trap 'rm -rf "$scratch"' EXIT

spec_with() {
  printf '{"openapi":"3.1.0","info":{"title":"t","version":"v1"},"paths":{"/v1/x":{"get":{"parameters":[%s],"responses":{%s}}}}}\n' "$1" "$2"
}
ok_param='{"name":"limit","in":"query","schema":{"type":"integer","minimum":0,"maximum":50}}'
ok_responses='"200":{"description":"OK"},"503":{"description":"Service Unavailable"}'

OUT=""; CODE=0
run() { OUT=$(bash "$script" "$1" 2>&1); CODE=$?; }
check() {
  [ "$CODE" = "$1" ] || { echo "FAIL want $1 got $CODE: $2"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}
expect_out() {
  grep -qF -- "$1" <<<"$OUT" || { echo "FAIL output should mention '$1'"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}

spec_with "$ok_param" "$ok_responses" >"$scratch/ok.json"
run "$scratch/ok.json"
check 0 "a spec with a 503 and a bounded numeric parameter passes"
expect_out "ok"

spec_with "$ok_param" '"200":{"description":"OK"}' >"$scratch/no503.json"
run "$scratch/no503.json"
check 1 "an operation with no 503 fails"
expect_out "GET /v1/x: declares no 503 response"

spec_with '{"name":"limit","in":"query","schema":{"type":"integer","maximum":50}}' "$ok_responses" >"$scratch/nomin.json"
run "$scratch/nomin.json"
check 1 "a numeric query parameter with no minimum fails"
expect_out "GET /v1/x: query parameter limit declares no minimum"

spec_with '{"name":"limit","in":"query","schema":{"type":"number","minimum":0}}' "$ok_responses" >"$scratch/nomax.json"
run "$scratch/nomax.json"
check 1 "a number query parameter with no maximum fails"
expect_out "query parameter limit declares no maximum"

spec_with '{"name":"limit","in":"query","schema":{"type":"integer"}}' "$ok_responses" >"$scratch/nobounds.json"
run "$scratch/nobounds.json"
check 1 "a numeric query parameter with neither bound fails"
expect_out "declares no minimum and maximum"

spec_with '{"name":"q","in":"query","schema":{"type":"string"}},{"name":"id","in":"path","schema":{"type":"integer"}}' "$ok_responses" >"$scratch/other.json"
run "$scratch/other.json"
check 0 "a string query parameter and a path parameter need no bounds"

printf '{"paths":{}}\n' >"$scratch/empty.json"
run "$scratch/empty.json"
check 2 "a spec with no paths is an error, not a pass"

run "$scratch/missing.json"
check 2 "a missing spec is an error"

run "$PWD/../../apps/api/openapi.json"
check 0 "the committed spec passes"

exit $fail
