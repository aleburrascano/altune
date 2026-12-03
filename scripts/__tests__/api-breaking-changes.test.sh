#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/api-breaking-changes.sh
fail=0

scratch=$(mktemp -d); trap 'rm -rf "$scratch"' EXIT
repo=$scratch/repo
dir=services/go-api

spec_with() {
  printf '{"openapi":"3.1.0","info":{"title":"t","version":"v1"},"paths":{"/v1/x":{"get":{"responses":{"200":{"description":"OK","content":{"application/json":{"schema":{"type":"object","required":["k"],"properties":{"k":{"type":"string","enum":[%s]}}}}}}}}%s}}}\n' "$1" "$2"
}
delete_op=',"delete":{"responses":{"204":{"description":"No Content"}}}'
enum_added_line=$'GET /v1/x added the new `c` enum value to the `k` response property for the response status `200`'
delete_line='DELETE /v1/x API removed without deprecation'

OUT=""; CODE=0
run() { OUT=$(cd "$repo" && bash "$script" main 2>&1); CODE=$?; }
check() {
  [ "$CODE" = "$1" ] || { echo "FAIL want $1 got $CODE: $2"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}
expect_out() {
  grep -qF -- "$1" <<<"$OUT" || { echo "FAIL output should mention '$1'"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}
commit_change() {
  git -C "$repo" add -A
  if [ $# -gt 1 ]; then git -C "$repo" commit -q -m "$1" -m "$2"; else git -C "$repo" commit -q -m "$1"; fi
}
fresh_branch() {
  git -C "$repo" checkout -q main
  git -C "$repo" branch -q -D "$1" 2>/dev/null
  git -C "$repo" checkout -q -b "$1"
}

git init -q -b main "$repo" && git -C "$repo" config user.email t@t && git -C "$repo" config user.name t
mkdir -p "$repo/$dir"
spec_with '"a","b"' "$delete_op" >"$repo/$dir/openapi.json"
commit_change base

fresh_branch no-break
run
check 0 "no break: an unchanged spec passes"
expect_out "ok"
expect_out "0 declared"

fresh_branch undeclared
spec_with '"a","b","c"' "$delete_op" >"$repo/$dir/openapi.json"
commit_change "add an enum value"
run
check 1 "an undeclared break fails, with oasdiff's default level and no levels file, so a response enum value added is an error"
expect_out "FAIL GET /v1/x: added the new \`c\` enum value"
expect_out "API-Break: $enum_added_line"

fresh_branch declared
spec_with '"a","b","c"' "$delete_op" >"$repo/$dir/openapi.json"
commit_change "add an enum value" "API-Break: $enum_added_line"
run
check 0 "a break declared by a trailer on a commit of the branch passes"
expect_out "1 declared"

fresh_branch declared-by-id
spec_with '"a","b","c"' "$delete_op" >"$repo/$dir/openapi.json"
commit_change "add an enum value" "API-Break: response-property-enum-value-added"
run
check 0 "a break declared by its oasdiff id passes"

fresh_branch declared-late
spec_with '"a","b","c"' "$delete_op" >"$repo/$dir/openapi.json"
commit_change "add an enum value"
git -C "$repo" commit -q --allow-empty -m "explain" -m "API-Break: $enum_added_line"
run
check 0 "the trailer may sit on any commit of the branch"

fresh_branch half-declared
spec_with '"a","b","c"' "" >"$repo/$dir/openapi.json"
commit_change "two breaks" "API-Break: $enum_added_line"
run
check 1 "a trailer declares only the break it names"
expect_out "FAIL DELETE /v1/x: API removed without deprecation"
expect_out "API-Break: $delete_line"

fresh_branch both-declared
spec_with '"a","b","c"' "" >"$repo/$dir/openapi.json"
commit_change "two breaks" "$(printf 'API-Break: %s\nAPI-Break: %s' "$enum_added_line" "$delete_line")"
run
check 0 "two trailers declare two breaks"
expect_out "2 declared"

fresh_branch stale-trailer
spec_with '"a","b"' "$delete_op" >"$repo/$dir/openapi.json"
git -C "$repo" commit -q --allow-empty -m "no break here" -m "API-Break: $enum_added_line"
run
check 1 "a trailer that names nothing fails, so trailers cannot go stale"
expect_out "API-Break trailer matches no breaking change: $enum_added_line"
expect_out "fix: remove that trailer"

fresh_branch reworded-trailer
spec_with '"a","b","c"' "$delete_op" >"$repo/$dir/openapi.json"
commit_change "add an enum value" "API-Break: GET /v1/x added the new \`z\` enum value to the \`k\` response property for the response status \`200\`"
run
check 1 "a trailer for another break fails and leaves the real break undeclared"
expect_out "matches no breaking change"
expect_out "FAIL GET /v1/x: added the new \`c\` enum value"

fresh_branch landed
spec_with '"a","b","c"' "$delete_op" >"$repo/$dir/openapi.json"
commit_change "the break lands" "API-Break: $enum_added_line"
git -C "$repo" checkout -q main
git -C "$repo" merge -q --ff-only landed
fresh_branch after-merge
run
check 0 "a trailer already on the base is out of range, so a landed break does not fail the next branch"
expect_out "0 declared"

fresh_branch no-spec
git -C "$repo" rm -q -f "$dir/openapi.json"
commit_change "no spec"
git -C "$repo" checkout -q main
git -C "$repo" merge -q --ff-only no-spec
fresh_branch next
run
check 0 "a base with no spec has nothing to compare"
expect_out "nothing to compare against"

[ $fail = 0 ] && echo "api-breaking-changes tests passed"
exit $fail
