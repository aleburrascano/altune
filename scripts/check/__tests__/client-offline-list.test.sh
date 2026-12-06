#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/client-offline-list.sh
fail=0

scratch=$(mktemp -d); trap 'rm -rf "$scratch"' EXIT
readme=$scratch/README.md
tests=$scratch/src
mkdir -p "$tests/features/a/__tests__"
spec=$tests/features/a/__tests__/a.test.ts

OUT=""; CODE=0
run() { OUT=$(bash "$script" "$@" 2>&1); CODE=$?; }
check() {
  [ "$CODE" = "$1" ] || { echo "FAIL want $1 got $CODE: $2"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}
expect_out() {
  grep -qF -- "$1" <<<"$OUT" || { echo "FAIL output should mention '$1'"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}

tick='`'
row() { printf '| %s%s%s%s | %s |' "$tick" "$1" "$tick" "${3:-}" "$2"; }

write_readme() {
  printf '%s\n' '# Rules' '' '## Works offline' '' '| Id | What works |' '| --- | --- |' "$@" '' '## Other' "$(row not-a-row x)" >"$readme"
}
write_spec() {
  printf '%s\n' "import { networkOff } from '@testing/networkOff';" "$@" >"$spec"
}

write_readme "$(row play-pinned 'plays a download')"
write_spec "it('[offline:play-pinned] plays', () => { networkOff(); });"
run "$readme" "$tests"
check 0 "a row with a network-off test passes"

write_readme "$(row play-pinned 'plays a download' '     ')"
run "$readme" "$tests"
check 0 "a row padded to align its table passes"

write_readme "$(row play-pinned 'plays a download')" "$(row unpin 'removes one')"
run "$readme" "$tests"
check 1 "a row without a test fails"
expect_out "the row 'unpin'"

write_readme "$(row play-pinned 'plays a download')"
write_spec "it('[offline:play-pinned] plays', () => { networkOff(); });" "it('[offline:ghost] haunts', () => { networkOff(); });"
run "$readme" "$tests"
check 1 "a test without a row fails"
expect_out "[offline:ghost]"

printf '%s\n' "it('[offline:play-pinned] plays', () => {});" >"$spec"
run "$readme" "$tests"
check 1 "a test file that never imports networkOff fails"
expect_out "never imports networkOff"

write_readme "$(row play-pinned 'plays a download')" "$(row unpin 'removes one')"
write_spec "it('[offline:play-pinned] plays', () => { networkOff(); });" "it('[offline:unpin] removes', () => {});"
run "$readme" "$tests"
check 1 "a test that never calls networkOff fails even when its file does"
expect_out "only 1 networkOff() calls"

write_spec "it('[offline:play-pinned] plays', () => { networkOff(); });"
printf '%s\n' '# Rules' '## Works offline' '## Other' >"$readme"
run "$readme" "$tests"
check 1 "an empty table fails"
expect_out "has no row"

write_readme "$(row play-pinned 'plays a download')"
write_spec "it('plays', () => { networkOff(); });"
run "$readme" "$tests"
check 1 "a row whose test lacks the [offline:id] title fails"

run "$scratch/missing.md" "$tests"
check 2 "a missing readme could not run"

exit $fail
