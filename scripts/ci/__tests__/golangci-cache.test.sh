#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/golangci-cache.sh
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

check() {
  local name=$1 ok=$2
  [ "$ok" = 1 ] || { echo "FAIL $name"; fail=1; }
}

mkdir -p "$work/root/services/go-api/_rules/testdata"
printf 'rule one\n' >"$work/root/services/go-api/_rules/a.rules"
first=$(bash "$script" "$work/root")
again=$(bash "$script" "$work/root")
check "the same rules give the same folder" "$([ "$first" = "$again" ] && echo 1 || echo 0)"
check "the folder is inside the checkout's .cache" "$([[ $first == "$work/root/.cache/golangci-lint-"* ]] && echo 1 || echo 0)"

printf 'rule two\n' >"$work/root/services/go-api/_rules/a.rules"
changed=$(bash "$script" "$work/root")
check "a changed rule gives another folder" "$([ "$changed" != "$first" ] && echo 1 || echo 0)"

printf 'package gorules\n' >"$work/root/services/go-api/_rules/b.rules"
added=$(bash "$script" "$work/root")
check "an added rules file gives another folder" "$([ "$added" != "$changed" ] && echo 1 || echo 0)"

mv "$work/root/services/go-api/_rules/b.rules" "$work/root/services/go-api/_rules/c.rules"
renamed=$(bash "$script" "$work/root")
check "a renamed rules file gives another folder" "$([ "$renamed" != "$added" ] && echo 1 || echo 0)"

rm "$work/root/services/go-api/_rules/c.rules"
printf 'package probe\n' >"$work/root/services/go-api/_rules/testdata/p.go"
withdata=$(bash "$script" "$work/root")
check "a fixture under _rules gives another folder" "$([ "$withdata" != "$changed" ] && echo 1 || echo 0)"

mkdir -p "$work/bare"
bare=$(bash "$script" "$work/bare")
check "a checkout without rules still gets a folder" "$([ "$bare" = "$work/bare/.cache/golangci-lint-no-rules" ] && echo 1 || echo 0)"

relative=$(cd "$work" && bash "$script" root)
check "a relative root still gives an absolute folder, which golangci-lint requires" "$([[ $relative == /* ]] && echo 1 || echo 0)"

rc=0
out=$(bash "$script" "$work/missing" 2>&1) || rc=$?
check "a root that is not a folder is an error" "$([ "$rc" = 2 ] && grep -q 'not a folder' <<<"$out" && echo 1 || echo 0)"

rc=0
out=$(bash "$script" a b 2>&1) || rc=$?
check "two arguments are a usage error" "$([ "$rc" = 2 ] && grep -q '^usage:' <<<"$out" && echo 1 || echo 0)"

[ $fail = 0 ] && echo "golangci-cache.test.sh: all cases pass"
exit $fail
