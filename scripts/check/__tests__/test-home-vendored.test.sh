#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/test-home-vendored.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

repo=$work/repo
mkdir -p "$repo/scripts/check"
git -C "$repo" init -q
printf 'const same = 1;\n' >"$repo/scripts/check/test-home.mjs"
cat >"$work/vendor.sh" <<'VENDOR'
#!/usr/bin/env bash
cp "$(dirname "$0")/source.mjs" "$1/scripts/test-home.mjs"
VENDOR
printf 'const same = 1;\n' >"$work/source.mjs"
printf '#!/usr/bin/env bash\ncat\n' >"$repo/scripts/check/mise-run.sh"

out=$(cd "$repo" && bash "$script" "$work/vendor.sh" 2>&1) || fail "a matching copy: $out"

printf '#!/usr/bin/env bash\ntr "\\"" "\\047"\n' >"$repo/scripts/check/mise-run.sh"
printf "const same = 'x';\\n" >"$repo/scripts/check/test-home.mjs"
printf 'const same = "x";\n' >"$work/source.mjs"
out=$(cd "$repo" && bash "$script" "$work/vendor.sh" 2>&1) || fail "a copy that matches once formatted: $out"
printf '#!/usr/bin/env bash\ncat\n' >"$repo/scripts/check/mise-run.sh"
printf 'const same = 1;\n' >"$repo/scripts/check/test-home.mjs"
printf 'const same = 1;\n' >"$work/source.mjs"

printf 'const drifted = 2;\n' >"$work/source.mjs"
out=$(cd "$repo" && bash "$script" "$work/vendor.sh" 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 1 ] && grep -qF 'is stale' <<<"$out"; } || fail "a drifted copy: exit $rc, $out"

printf 'const drifted = 2;\n' >"$repo/scripts/check/test-home.next.mjs"
out=$(cd "$repo" && bash "$script" "$work/vendor.sh" 2>&1) || fail "a next copy that matches passes while the source changes: $out"
printf 'const same = 1;\n' >"$work/source.mjs"
out=$(cd "$repo" && bash "$script" "$work/vendor.sh" 2>&1) || fail "the current copy still passes while a next copy waits: $out"
printf 'const other = 3;\n' >"$work/source.mjs"
out=$(cd "$repo" && bash "$script" "$work/vendor.sh" 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 1 ] && grep -qF 'is stale' <<<"$out"; } || fail "a source matching neither copy is stale: exit $rc, $out"
rm "$repo/scripts/check/test-home.next.mjs"

out=$(cd "$repo" && bash "$script" "$work/missing.sh" 2>&1) && rc=0 || rc=$?
[ "$rc" = 2 ] || fail "a missing vendor script: exit $rc, $out"

out=$(cd "$repo" && bash "$script" 2>&1) && rc=0 || rc=$?
[ "$rc" = 2 ] || fail "no argument: exit $rc, $out"

[ "$failures" = 0 ] || { echo "test-home-vendored tests: $failures failed"; exit 1; }
echo "test-home-vendored tests ok"
