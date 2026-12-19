#!/usr/bin/env bash
set -uo pipefail

dir=$(cd "$(dirname "$0")/.." && pwd)
fail=0
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
unset GITHUB_REF CHECK_AFFECTED_WHY

repo=$work/repo
api=$repo/apps/api
mkdir -p "$api/scripts"
cp "$dir/affected-packages.sh" "$dir/log-test-reads.sh" "$api/scripts/"
mod=example.com/api

write() {
  mkdir -p "$(dirname "$repo/$1")"
  printf '%s\n' "${2:-}" >"$repo/$1"
}
g() { git -C "$repo" -c user.email=t@example.com -c user.name=t -c commit.gpgsign=false "$@"; }

write apps/api/go.mod "module $mod"$'\n\ngo 1.24'
write apps/api/base/base.go $'package base\n\nfunc Name() string { return "base" }'
write apps/api/mid/mid.go $'package mid\n\nimport "example.com/api/base"\n\nfunc Name() string { return base.Name() }'
write apps/api/top/top.go $'package top\n\nimport "example.com/api/mid"\n\nfunc Name() string { return mid.Name() }'
write apps/api/intest/intest.go $'package intest'
write apps/api/intest/intest_test.go $'package intest\n\nimport (\n\t"example.com/api/base"\n\t"testing"\n)\n\nfunc TestName(t *testing.T) {\n\tif base.Name() != "base" {\n\t\tt.Fatal(base.Name())\n\t}\n}'
write apps/api/inxtest/inxtest.go $'package inxtest'
write apps/api/inxtest/inxtest_test.go $'package inxtest_test\n\nimport (\n\t"example.com/api/base"\n\t"testing"\n)\n\nfunc TestName(t *testing.T) { _ = base.Name() }'
write apps/api/alone/alone.go $'package alone'
write apps/api/embeds/embeds.go $'package embeds\n\nimport _ "embed"\n\n//go:embed models/one.json\nvar One string'
write apps/api/embeds/models/one.json '{}'
write apps/api/reader/reader.go $'package reader'
write apps/api/reader/reader_test.go $'package reader\n\nimport (\n\t"os"\n\t"testing"\n)\n\nfunc TestReads(t *testing.T) {\n\tif _, err := os.ReadFile("../alone/alone.go"); err != nil {\n\t\tt.Fatal(err)\n\t}\n}'
write apps/api/everyfile/everyfile.go $'package everyfile'
write apps/api/base/testdata/in.json '{}'
write apps/api/top/testdata/own.json '{}'
ln -s ../../base/testdata/in.json "$api/top/testdata/linked.json"
ln -s ../base/testdata "$api/intest/testdata"
mkdir -p "$api/mid/testdata"
ln -s ../../top/testdata/linked.json "$api/mid/testdata/link-to-a-link.json"
ln -s link-to-itself.json "$api/mid/testdata/link-to-itself.json"
write apps/api/_rules/rule.rules ''
write apps/api/deploy/run.sh ''
write apps/api/migrations/001.sql ''
write apps/web/src/a.ts ''
write apps/api/scripts/test-reads $'* ./everyfile\n*.md none\napps/api/deploy/* none\napps/api/alone/*.go ./reader\napps/api/migrations/* importers-of ./mid\napps/api/fixtures/* importers-of ./embeds\nspec/* all-unless-named\nspec/cases/*!*.yaml ./reader\nspec/features/* none\n*.yaml ./top\napps/api/* ./everyfile\napps/api/_rules/* none\napps/api/_rules/read.rules ./reader\nshared/* all'
g init -qb main
g add -A
g commit -qm base

affected() { (cd "$repo" && bash apps/api/scripts/affected-packages.sh "$@" 2>"$work/why") | sed "s|^$mod/||" | tr '\n' ' ' | sed 's/ $//'; }
every="alone base embeds everyfile intest inxtest mid reader top"

expect() {
  local desc=$1 want=$2 got
  shift 2
  got=$(affected "$@")
  [ "$got" = "$want" ] || { echo "FAIL $desc: want '$want', got '$got' ($(cat "$work/why"))"; fail=1; }
}
says() { grep -qF -- "$1" "$work/why" || { echo "FAIL the reason must say '$1': $(cat "$work/why")"; fail=1; }; }

on_branch() {
  g switch -q main
  g switch -qc "$1"
  shift
  "$@"
  g add -A
  g commit -qm change
}

expect "a branch equal to its base affects nothing" "" main
expect "with --tests too" "" --tests main

on_branch leaf write apps/api/base/base.go $'package base\n\nfunc Name() string { return "changed" }'
expect "a changed package selects every importer, transitively, through tests and external tests" "base intest inxtest mid top" main
says "selected: 5 of 9 Go packages since main. Changed: ./base, with every package that imports them."
expect "--tests adds the packages whose tests read the file" "base everyfile intest inxtest mid top" --tests main
says "Their tests read a changed file: ./everyfile."

on_branch test-import write apps/api/mid/mid_test.go $'package mid\n\nimport _ "example.com/api/embeds"'
g branch -q with-mid-test
write apps/api/fixtures/one.txt words
g add -A
expect "importers-of selects a package whose tests import the reader, not what imports that package" "embeds everyfile mid" --tests with-mid-test
write apps/api/embeds/embeds.go $'package embeds'
expect "a code change there still passes on through the tests" "embeds everyfile mid top" --tests with-mid-test
g reset -q --hard
expect "everything is selected for 'all'" "$every" all
got=$(GITHUB_REF=refs/heads/main affected main)
[ "$got" = "$every" ] || { echo "FAIL main must select every package: $got"; fail=1; }
says "main runs everything"
expect "a base that does not exist selects every package" "$every" no-such-ref
says "git diff against no-such-ref failed"

on_branch top-only write apps/api/top/top.go $'package top'
expect "a change nobody imports selects that package alone" "top" main

on_branch alone write apps/api/alone/alone.go $'package alone\n\nconst A = 1'
expect "an unrelated module selects none of the others" "alone" main
expect "a file another package's test opens selects that package" "alone everyfile reader" --tests main

on_branch embedded write apps/api/embeds/models/one.json '{"a":1}'
expect "an embedded file selects the package that embeds it" "embeds" main
expect "an embedded file needs no line in test-reads" "embeds everyfile" --tests main

on_branch docs write apps/api/README.md words
expect "a change no test can use selects only the readers of every file" "everyfile" --tests main

on_branch deploy write apps/api/deploy/run.sh 'echo 1'
expect "a deploy script affects no package" "" main
expect "a deploy script selects only the readers of every file" "everyfile" --tests main

on_branch web write apps/web/src/a.ts 'export {}'
expect "a file outside the api affects no package" "" main

everywhere() {
  local path=$1 reason=$2
  on_branch "everywhere-$(tr '/.' '--' <<<"$path")" write "$path" changed
  expect "$path selects every package for the tests" "$every" --tests main
  says "$reason"
}
unplaced="neither the imports nor test-reads say which tests use it"
everywhere apps/api/seeds/001.sql "$unplaced"
everywhere apps/api/settings.yaml "$unplaced"
everywhere apps/api/seeds/testdata/in.json "$unplaced"
everywhere apps/api/alone/testdata/probe.go "$unplaced"
everywhere spec/new-area/one.json "$unplaced"
everywhere spec/cases/one.yaml "$unplaced"
everywhere shared/one.json "test-reads says any test may use it"
everywhere apps/api/go.sum "apps/api/go.sum changed"
everywhere apps/api/.golangci.yml "$unplaced"
on_branch rules write apps/api/_rules/rule.rules changed
expect "the linter rules select every package for the linters" "$every" main
says "it decides what the linters report"
expect "the linter rules select no test that does not read them" "everyfile" --tests main
on_branch read-rules write apps/api/_rules/read.rules changed
expect "a linter rule that a test reads selects that test" "everyfile reader" --tests main
expect "and every package for the linters" "$every" main

on_branch data write apps/api/top/testdata/deep/in.json '{"a":1}'
expect "a testdata file selects the package that owns the folder" "everyfile top" --tests main
on_branch data-of-an-imported-package write apps/api/mid/testdata/in.json '{"a":1}'
expect "and no importer of that package" "everyfile mid" --tests main
on_branch data-page write apps/api/top/testdata/page.md words
expect "a page in testdata is data too" "everyfile top" --tests main
on_branch linked write apps/api/base/testdata/in.json '{"a":1}'
expect "the target of a link selects the readers of the link, of a file or of its folder, and of a link to the link" "base everyfile intest mid top" --tests main
on_branch linked-folder write apps/api/base/testdata/new.json '{"a":1}'
expect "a new file in a linked folder selects the readers of the folder's link" "base everyfile intest" --tests main
on_branch link-to-nothing rm -r "$repo/apps/api/base/testdata"
expect "a link whose folder is gone selects every package" "$every" --tests main
says "leads to a folder that is gone"
on_branch named write spec/cases/one.json '{}'
expect "a named shared file selects its readers alone" "everyfile reader" --tests main
on_branch unread write spec/features/one.json '{}'
expect "a shared file that no test reads selects no reader of its own" "everyfile" --tests main
on_branch migration write apps/api/migrations/002.sql 'SELECT 1'
expect "importers-of selects the package that reads the file and every importer" "everyfile mid top" --tests main
says "Read by ./mid, so with every package whose tests hold it."
expect "importers-of is for the tests alone" "" main

on_branch removed rm -r "$repo/apps/api/alone"
expect "a removed package selects every package left" "base embeds everyfile intest inxtest mid reader top" main
says "its folder is not a package now"

on_branch uncommitted write apps/api/README.md words
printf 'package top\n' >"$api/top/top.go"
expect "an edit that is not committed counts" "top" main
g checkout -q -- .

g switch -q main
reads=$work/reads
(cd "$api" && TEST_READS_DIR=$reads go test -count=1 -exec "$api/scripts/log-test-reads.sh" ./... >"$work/go.log" 2>&1) || { echo "FAIL the fixture's tests must pass: $(cat "$work/go.log")"; fail=1; }
out=$(cd "$repo" && bash apps/api/scripts/affected-packages.sh --verify "$reads" 2>&1) || { echo "FAIL a read that test-reads names must verify: $out"; fail=1; }
grep -q "selects the package that opened it" <<<"$out" || { echo "FAIL --verify says what it proved: $out"; fail=1; }

write apps/api/scripts/test-reads $'* ./everyfile\n*.md none'
out=$(cd "$repo" && bash apps/api/scripts/affected-packages.sh --verify "$reads" 2>&1) && { echo "FAIL a read that nothing names must fail: $out"; fail=1; }
grep -qF "$mod/reader opened apps/api/alone/alone.go" <<<"$out" || { echo "FAIL --verify names the test and the file: $out"; fail=1; }

write apps/api/scripts/test-reads '* ./gone'
out=$(cd "$repo" && bash apps/api/scripts/affected-packages.sh main 2>&1)
{ [ $? = 3 ] && grep -q "names ./gone, which is not a package" <<<"$out"; } || { echo "FAIL a stale package in test-reads is refused: $out"; fail=1; }

verify_log() {
  local package=$1 log=$work/log-$2 rows=$3
  mkdir -p "$log$api/$package"
  printf '%s' "$rows" >"$log$api/$package/reads"
  (cd "$repo" && bash apps/api/scripts/affected-packages.sh --verify "$log" 2>&1)
}
write apps/api/scripts/test-reads '* importers-of ./gone'
out=$(cd "$repo" && bash apps/api/scripts/affected-packages.sh main 2>&1)
{ [ $? = 3 ] && grep -q "names ./gone, which is not a package" <<<"$out"; } || { echo "FAIL a stale package behind importers-of is refused: $out"; fail=1; }

write apps/api/scripts/test-reads $'* ./everyfile\n*.md none'
write apps/api/top/inner/inner.go $'package inner'
g add -A
out=$(verify_log reader walk $'open ../top\nopen ../top/inner\n') && { echo "FAIL a walked folder must select its reader for a package added there: $out"; fail=1; }
grep -qF "$mod/reader opened apps/api/top/a_package_added_later/new.go" <<<"$out" || { echo "FAIL --verify names the folder a new package could land in: $out"; fail=1; }
write apps/api/scripts/test-reads $'* ./everyfile\n*.md none\napps/api/top/*.go ./reader'
out=$(verify_log reader named $'open ../top\nopen ../top/inner\n') || { echo "FAIL a walked folder that test-reads names must verify: $out"; fail=1; }
out=$(verify_log alone none $'getenv HOME\n') || { echo "FAIL a test that opened no tracked file must verify: $out"; fail=1; }
grep -qF "opened no tracked file" <<<"$out" || { echo "FAIL --verify says that no file was opened: $out"; fail=1; }

write apps/api/scripts/test-reads $'* ./everyfile\napps/api/migrations/001.sql ./reader\napps/api/migrations/* none'
out=$(verify_log reader file-in-folder $'open ../migrations/001.sql\n') || { echo "FAIL a file that test-reads names must verify: $out"; fail=1; }
out=$(verify_log reader listed-folder $'open ../migrations\nopen ../migrations/001.sql\n') && { echo "FAIL a file added to a folder a test lists must select that test: $out"; fail=1; }
grep -qF "$mod/reader opened apps/api/migrations/a_file_added_later.sql" <<<"$out" || { echo "FAIL --verify names the file that could be added: $out"; fail=1; }
write apps/api/scripts/test-reads $'* ./everyfile\napps/api/migrations/* importers-of ./mid'
out=$(verify_log top through $'open ../migrations\nopen ../migrations/001.sql\n') || { echo "FAIL an importer of the package that reads the file must verify: $out"; fail=1; }
out=$(verify_log alone not-through $'open ../migrations/001.sql\n') && { echo "FAIL a reader outside importers-of must fail: $out"; fail=1; }
write apps/api/scripts/test-reads $'* ./everyfile\n*.sql none'
out=$(verify_log base owner $'open testdata/in.json\n') || { echo "FAIL a package that reads its own testdata must verify: $out"; fail=1; }
out=$(verify_log top through-a-link $'open testdata/linked.json\n') || { echo "FAIL a package that reads its own link must verify: $out"; fail=1; }
grep -qF "(2 reads)" <<<"$out" || { echo "FAIL --verify judges the target of a link as well as the link: $out"; fail=1; }
out=$(verify_log mid through-two-links $'open testdata/link-to-a-link.json\n') || { echo "FAIL a package that reads its own link to a link must verify: $out"; fail=1; }
grep -qF "(3 reads)" <<<"$out" || { echo "FAIL --verify judges every target behind a link to a link: $out"; fail=1; }
out=$(verify_log alone through-a-foreign-link $'open ../intest/testdata/in.json\n') && { echo "FAIL a reader of another package's link must be named: $out"; fail=1; }
grep -qF "$mod/alone opened apps/api/base/testdata/in.json" <<<"$out" || { echo "FAIL --verify names the target of the link: $out"; fail=1; }
out=$(verify_log alone borrower $'open ../base/testdata/in.json\n') && { echo "FAIL a reader of another package's testdata must be named: $out"; fail=1; }
grep -qF "$mod/alone opened apps/api/base/testdata/in.json" <<<"$out" || { echo "FAIL --verify names the reader of another package's testdata: $out"; fail=1; }
g rm -qf apps/api/top/testdata/linked.json apps/api/intest/testdata apps/api/mid/testdata/link-to-a-link.json apps/api/mid/testdata/link-to-itself.json
out=$(verify_log alone no-link-in-git $'open ../base/testdata/in.json\n') && { echo "FAIL a read that nothing names must fail in a repo without a link too: $out"; fail=1; }
grep -qF "$mod/alone opened apps/api/base/testdata/in.json" <<<"$out" || { echo "FAIL --verify names that read: $out"; fail=1; }

mkdir -p "$work/other/somewhere/apps/api/alone"
printf 'open a.go\n' >"$work/other/somewhere/apps/api/alone/reads"
out=$(cd "$repo" && bash apps/api/scripts/affected-packages.sh --verify "$work/other" 2>&1) && { echo "FAIL logs of another checkout must not verify: $out"; fail=1; }
grep -qF "in another checkout" <<<"$out" || { echo "FAIL --verify says the log is of another checkout: $out"; fail=1; }

write apps/api/alone/alone_test.go $'package alone\n\nvar command = []string{"go", "list", "-deps"}'
g add -A
out=$(verify_log alone lister $'getenv HOME\n') && { echo "FAIL a test that runs go list and is not named must fail: $out"; fail=1; }
grep -qF "apps/api/alone/alone_test.go runs the go command" <<<"$out" || { echo "FAIL --verify names the test that runs go list: $out"; fail=1; }
write apps/api/alone/alone_test.go $'package alone'
write apps/api/alone/alone.go $'package alone\n\nvar command = []string{"go", "run", "./tool"}'
g add -A
out=$(verify_log alone runner $'getenv HOME\n') && { echo "FAIL a package that runs a tool through go run and is not named must fail: $out"; fail=1; }
grep -qF "apps/api/alone/alone.go runs the go command" <<<"$out" || { echo "FAIL --verify names the file that runs go run: $out"; fail=1; }
write apps/api/scripts/test-reads $'* ./everyfile\n*.md none\napps/api/*.go ./alone'
out=$(verify_log alone lister-named $'getenv HOME\n') || { echo "FAIL a test that runs go list and is named must verify: $out"; fail=1; }

out=$(cd "$repo" && bash apps/api/scripts/affected-packages.sh --verify "$work/empty" 2>&1) && { echo "FAIL --verify with no reads must fail: $out"; fail=1; }
out=$(cd "$repo" && bash apps/api/scripts/affected-packages.sh 2>&1)
{ [ $? = 2 ] && grep -q "usage: affected-packages.sh" <<<"$out"; } || { echo "FAIL no argument prints the usage: $out"; fail=1; }

[ "$fail" = 0 ] && echo "affected-packages tests ok"
exit "$fail"
