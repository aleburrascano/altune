#!/usr/bin/env bash
set -uo pipefail
script=$(cd "$(dirname "$0")/.." && pwd)/log-test-reads.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fail=0

mkdir -p "$work/mod/one"
printf 'module example.com/reads\n\ngo 1.24\n' >"$work/mod/go.mod"
printf 'package one\n\nimport (\n\t"os"\n\t"testing"\n)\n\nfunc TestReads(t *testing.T) {\n\tif _, err := os.ReadFile("../go.mod"); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n\nfunc TestFails(t *testing.T) {\n\tif os.Getenv("MUST_FAIL") != "" {\n\t\tt.Fatal("told to")\n\t}\n}\n' >"$work/mod/one/one_test.go"

run() { (cd "$work/mod" && TEST_READS_DIR=$work/reads go test -count=1 -exec "$script" ./... 2>&1); }

out=$(run) || { echo "FAIL a green test stays green: $out"; fail=1; }
grep -qx 'open ../go.mod' "$work/reads$work/mod/one/reads" || { echo "FAIL the file the test opened is in its package's log: $(cat "$work/reads$work/mod/one/reads" 2>&1)"; fail=1; }
out=$(MUST_FAIL=1 run) && { echo "FAIL a red test stays red: $out"; fail=1; }

out=$(env -u TEST_READS_DIR bash "$script" true 2>&1)
{ [ $? = 2 ] && grep -q "usage: go test -exec" <<<"$out"; } || { echo "FAIL no folder prints the usage: $out"; fail=1; }

[ "$fail" = 0 ] && echo "log-test-reads tests ok"
exit "$fail"
