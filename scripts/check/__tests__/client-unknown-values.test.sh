#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/client-unknown-values.sh
fail=0

scratch=$(mktemp -d); trap 'rm -rf "$scratch"' EXIT
spec=$scratch/openapi.json
src=$scratch/src
mkdir -p "$src/shared/catalog/core" "$src/shared/catalog/__tests__"

OUT=""; CODE=0
run() { OUT=$(bash "$script" "$@" 2>&1); CODE=$?; }
check() {
  [ "$CODE" = "$1" ] || { echo "FAIL want $1 got $CODE: $2"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}
expect_out() {
  grep -qF -- "$1" <<<"$OUT" || { echo "FAIL output should mention '$1'"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}

cat >"$spec" <<'EOF'
{"components":{"schemas":{
  "ColorName":{"type":"string","enum":["red","blue"]},
  "ShapeName":{"type":"string","enum":["round"]},
  "Track":{"type":"object","properties":{"id":{"type":"string"}}}
}}}
EOF

cat >"$src/shared/catalog/core/color.ts" <<'EOF'
export type Color = Schemas['ColorName'];
EOF

run "$spec" "$src"
check 1 "a decoded enum with no unknown-value test fails"
expect_out "spec enum ColorName"
expect_out "'unknown ColorName'"

cat >"$src/shared/catalog/__tests__/color.test.ts" <<'EOF'
describe('color', () => {
  it('maps a known value', () => {});
});
EOF
run "$spec" "$src"
check 1 "a test that is not titled for the unknown value does not count"

cat >"$src/shared/catalog/__tests__/color.test.ts" <<'EOF'
describe('color', () => {
  it('falls back for an unknown ColorName', () => {});
});
EOF
run "$spec" "$src"
check 0 "a test titled with 'unknown ColorName' passes, and an enum the client does not decode needs none"

cat >"$src/shared/catalog/__tests__/color.test.ts" <<'EOF'
describe('unknown ColorName', () => {});
EOF
run "$spec" "$src"
check 1 "a describe title is not a test title"

cat >"$src/shared/catalog/__tests__/color.test.ts" <<'EOF'
it.each(['x'])('unknown ColorName %s', () => {});
EOF
run "$spec" "$src"
check 0 "an it.each title counts"

cat >"$src/shared/catalog/__tests__/color.test.ts" <<'EOF'
it.each(['x'])(
  'reads an unknown ColorName (%p)',
  () => {},
);
EOF
run "$spec" "$src"
check 0 "a title on the line after the call counts"

cat >"$src/shared/catalog/__tests__/shape.ts" <<'EOF'
const used = "['ShapeName']";
EOF
run "$spec" "$src"
check 0 "a use of an enum inside __tests__ is not a decode"

cat >"$src/shared/catalog/core/wire.generated.ts" <<'EOF'
export type A = components['schemas']['ShapeName'];
EOF
run "$spec" "$src"
check 0 "the generated file does not count as a decode"

printf 'not json' >"$spec"
run "$spec" "$src"
check 2 "a spec that is not JSON is an error, not a pass"

echo '{"components":{"schemas":{}}}' >"$spec"
run "$spec" "$src"
check 2 "a spec with no enum is an error, not a pass"
expect_out "no enum schema"

run "$scratch/missing.json" "$src"
check 2 "a missing spec is an error"

repo=$(cd .. && pwd)
if [ -d "$repo/apps/expo/src" ]; then
  OUT=$(cd "$repo" && bash "$script" 2>&1); CODE=$?
  check 0 "every enum the real client decodes has an unknown-value test"
fi

exit $fail
