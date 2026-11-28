#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/api-breaking-changes.sh
levels_file=$PWD/../services/go-api/oasdiff-levels.txt
fail=0

scratch=$(mktemp -d); trap 'rm -rf "$scratch"' EXIT
repo=$scratch/repo
dir=services/go-api

spec_with() {
  printf '{"openapi":"3.1.0","info":{"title":"t","version":"v1"},"paths":{"/v1/x":{"get":{"responses":{"200":{"description":"OK","content":{"application/json":{"schema":{"type":"object","required":["k"],"properties":{"k":{"type":"string","enum":[%s]}}}}}}}}%s}}}\n' "$1" "$2"
}
delete_op=',"delete":{"responses":{"204":{"description":"No Content"}}}'
enum_added_line='GET /v1/x added the new `c` enum value to the `k` response property for the response status `200`'

OUT=""; CODE=0
run() { OUT=$(cd "$repo" && bash "$script" main 2>&1); CODE=$?; }
check() {
  [ "$CODE" = "$1" ] || { echo "FAIL want $1 got $CODE: $2"; sed 's/^/    /' <<<"$OUT"; fail=1; }
}
expect_out() {
  grep -qF -- "$1" <<<"$OUT" || { echo "FAIL output should mention '$1'"; sed 's/^/    /' <<<"$OUT"; fail=1; }
}

git init -q -b main "$repo" && git -C "$repo" config user.email t@t && git -C "$repo" config user.name t
mkdir -p "$repo/$dir"
cp "$levels_file" "$repo/$dir/oasdiff-levels.txt"
: >"$repo/$dir/oasdiff-allow.txt"
spec_with '"a","b"' "$delete_op" >"$repo/$dir/openapi.json"
git -C "$repo" add -A && git -C "$repo" commit -qm base

run
check 0 "an unchanged spec passes"
expect_out "ok"

spec_with '"a","b","c"' "" >"$repo/$dir/openapi.json"
run
check 1 "a removed operation and a response enum value added are breaking"
expect_out "FAIL GET /v1/x: added the new \`c\` enum value"
expect_out "FAIL DELETE /v1/x: API removed without deprecation"
expect_out "add this exact line to services/go-api/oasdiff-allow.txt"

spec_with '"a","b","c"' "$delete_op" >"$repo/$dir/openapi.json"
run
check 1 "a response enum value added alone fails, the level raised by the levels file"
expect_out "FAIL GET /v1/x"

printf '%s\n' "$enum_added_line" >"$repo/$dir/oasdiff-allow.txt"
run
check 0 "an allowed break passes"
expect_out "1 allowed"

spec_with '"a","b"' "$delete_op" >"$repo/$dir/openapi.json"
run
check 1 "an allow line the output no longer needs fails"
expect_out "oasdiff-allow.txt line 1 matches no breaking change"
expect_out "fix: delete that line"

spec_with '"a","b","c"' "$delete_op" >"$repo/$dir/openapi.json"
printf '%s\n' "$enum_added_line" >"$repo/$dir/oasdiff-allow.txt"
git -C "$repo" checkout -q -b landed
git -C "$repo" add -A && git -C "$repo" commit -qm "the break and its allow line land"
OUT=$(cd "$repo" && bash "$script" landed 2>&1); CODE=$?
check 0 "an allow line already on the base that matches nothing is a note, so a landed break does not fail other branches"
expect_out "is already on landed and matches no breaking change"
printf '%s\nGET /v1/x some other break\n' "$enum_added_line" >"$repo/$dir/oasdiff-allow.txt"
OUT=$(cd "$repo" && bash "$script" landed 2>&1); CODE=$?
check 1 "a new allow line that matches nothing still fails when the base holds other lines"
expect_out "oasdiff-allow.txt line 2 matches no breaking change"

: >"$repo/$dir/oasdiff-allow.txt"
git -C "$repo" checkout -q -b empty
git -C "$repo" rm -q -r --cached "$dir/openapi.json" >/dev/null
git -C "$repo" commit -qm "no spec"
OUT=$(cd "$repo" && bash "$script" empty 2>&1); CODE=$?
check 0 "a base with no spec has nothing to compare"
expect_out "nothing to compare against"

[ $fail = 0 ] && echo "api-breaking-changes tests passed"
exit $fail
