#!/usr/bin/env bash
cd "$(dirname "$0")/../../../.." || exit 1
root=$PWD
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

mkdir -p "$work/bin"
cat >"$work/bin/npx" <<'STUB'
#!/usr/bin/env bash
printf '%s\n' "$*" >"$STUB_ARGS"
for a in "$@"; do case $a in --outputFile=*) file=${a#--outputFile=} ;; esac; done
case "${STUB_JEST:-pass}" in
  pass) printf '{"testResults":[{"name":"/x/apps/expo/src/a/__tests__/a.test.ts","assertionResults":[{"fullName":"a works","status":"passed"}]}]}' >"$file"; exit 0 ;;
  red) printf '{"testResults":[{"name":"/x/apps/expo/src/a/__tests__/a.test.ts","assertionResults":[{"fullName":"a works","status":"failed"}]}]}' >"$file"; exit 1 ;;
  crash) exit 7 ;;
  silent) exit 0 ;;
esac
STUB
chmod +x "$work/bin/npx"

run() { PATH="$work/bin:$PATH" STUB_ARGS="$work/args.txt" bash "$root/apps/expo/scripts/jest.sh" "$@" 2>&1; }
t() {
  local want=$1 name=$2 contains=$3; shift 3
  local out rc=0
  out=$(run "$@") || rc=$?
  if [ "$rc" != "$want" ] || ! grep -qF -- "$contains" <<<"$out"; then
    echo "FAIL $name: exit $rc (want $want), output: $out"
    fail=1
  fi
}

STUB_JEST=pass t 0 "a green run writes the names" "1 tests listed" "$work/out1"
grep -qF -- "--ci --testTimeout=30000 --json --outputFile=$work/out1/jest.json" "$work/args.txt" || { echo "FAIL jest got the CI flags and a json report: $(cat "$work/args.txt")"; fail=1; }
[ "$(cat "$work/out1/jest-test-names.txt")" = "src/a/__tests__/a.test.ts :: a works" ] || { echo "FAIL names file content"; fail=1; }

STUB_JEST=red t 1 "a red run still writes the names and keeps jest's exit code" "1 tests listed" "$work/out2"
[ -s "$work/out2/jest-test-names.txt" ] || { echo "FAIL a red run must still leave the names"; fail=1; }

STUB_JEST=crash t 7 "a jest that wrote no report fails with its own code" "wrote no report" "$work/out3"
STUB_JEST=silent t 1 "a jest that exits 0 with no report is still a failure" "wrote no report" "$work/out4"
t 2 "no argument prints usage" "usage:"

JEST_SHARD=2/4 t 0 "a shard run lists its tests" "1 tests listed" "$work/out5"
grep -qF -- "--ci --testTimeout=30000 --shard=2/4 --json" "$work/args.txt" || { echo "FAIL jest got its shard: $(cat "$work/args.txt")"; fail=1; }
JEST_SHARD=two t 2 "a shard that is not I/N is refused" "is not I/N" "$work/out6"

exit $fail
