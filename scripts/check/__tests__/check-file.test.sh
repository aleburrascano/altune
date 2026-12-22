#!/usr/bin/env bash
cd "$(dirname "$0")/../../.." || exit 1
root=$PWD
fail=0

[ -d "$root/apps/web/node_modules" ] || { echo "check-file.test.sh: apps/web/node_modules is missing, run bash scripts/runner/worktree-deps.sh apps/web"; exit 1; }

scratch=$(mktemp -d "${TMPDIR:-/tmp}/check file.XXXXXX")
trap 'rm -rf "$scratch"' EXIT
export CHECK_FILE_TIME_LOG=$scratch/check-file-times.tsv
clone=$scratch/repo
git clone -q --shared "$root" "$clone" || exit 1
mkdir -p "$clone/scripts/check" "$clone/scripts/runner"
cp "$root/scripts/check/check-file.sh" "$root/scripts/check/check-file.mjs" "$root/scripts/check/mise-run.sh" "$clone/scripts/check/"
cp "$root/mise.toml" "$clone/mise.toml"
cp "$root/scripts/runner/golangci-cache.sh" "$root/scripts/runner/go-tools.sh" "$root/scripts/runner/require-golangci.sh" "$clone/scripts/runner/"
ln -s "$root/apps/web/node_modules" "$clone/apps/web/node_modules"
script=$clone/scripts/check/check-file.sh

commit() { git -C "$clone" add -A && git -C "$clone" -c user.name=test -c user.email=test@example.com commit -q --no-verify -m "$1"; }

OUT=""; CODE=0
run() { OUT=$(bash "$script" "$@" 2>&1); CODE=$?; }
check() {
  [ "$CODE" = "$1" ] || { echo "FAIL want exit $1 got $CODE: $2"; printf '    %s\n' "$OUT"; fail=1; }
}
expect_out() {
  grep -qF -- "$1" <<<"$OUT" || { echo "FAIL $2: output lacks '$1'"; printf '    %s\n' "$OUT"; fail=1; }
}

run; check 2 "no argument is a usage error"
run "$clone/no/such/file.go"; check 2 "a missing file is a usage error"
echo x >"$scratch/outside.go"
run "$scratch/outside.go"; check 2 "a file outside the checkout is refused"
run "$root/README.md"; check 2 "a file in another checkout is refused"
run "$clone/README.md"; check 0 "a file nothing checks passes"
[ -z "$OUT" ] || { echo "FAIL a file nothing checks prints nothing"; fail=1; }
run --tier push "$clone/README.md"; check 2 "an unknown tier is a usage error"
run --tier; check 2 "a tier with no name is a usage error"
run --tier commit "$clone/README.md"; check 0 "the commit tier takes the same paths"
grep -qE $'^[0-9]{10}\tedit\t[0-9]+\\.[0-9]{3}\t0\t1$' "$CHECK_FILE_TIME_LOG" || { echo "FAIL an edit run logs its start, tier, seconds, exit code and file count"; cat "$CHECK_FILE_TIME_LOG"; fail=1; }
grep -qE $'\tcommit\t[0-9]+\\.[0-9]{3}\t0\t1$' "$CHECK_FILE_TIME_LOG" || { echo "FAIL a commit run logs its tier"; cat "$CHECK_FILE_TIME_LOG"; fail=1; }
logged=$(wc -l <"$CHECK_FILE_TIME_LOG")
run "$clone/no/such/file.go"
[ "$(wc -l <"$CHECK_FILE_TIME_LOG")" = "$logged" ] || { echo "FAIL a usage error is not logged as a run"; fail=1; }
CHECK_FILE_TIME_LOG=$clone/README.md/times.tsv run "$clone/README.md"
check 0 "a time log that cannot be written never fails the check"
[ -z "$OUT" ] || { echo "FAIL a time log that cannot be written prints nothing"; printf '    %s\n' "$OUT"; fail=1; }
long_log=$scratch/long-times.tsv
seq 1 20001 >"$long_log"
CHECK_FILE_TIME_LOG=$long_log CHECK_FILE_TIME_LOG_TRIM_EVERY=1 run "$clone/README.md"; check 0 "a run that trims the time log passes"
[ "$(wc -l <"$long_log")" = 10000 ] || { echo "FAIL a time log past 20000 lines is cut to its last 10000, got $(wc -l <"$long_log")"; fail=1; }
tail -n 1 "$long_log" | grep -qE $'\tedit\t' || { echo "FAIL the trim keeps the newest line"; fail=1; }

go_dir=$clone/apps/api/zzcheckfileprobe
go_file=$go_dir/probe.go
mkdir -p "$go_dir"
printf 'package zzcheckfileprobe\n\nfunc Before() {\n\n\tprintln("before")\n}\n' >"$go_file"
commit "go probe with an existing finding"
printf '\nfunc Clean() int { return 1 }\n' >>"$go_file"
run "$go_file"; check 0 "a clean Go edit passes next to an existing finding"
run --tier commit "$go_file"; check 0 "a clean Go edit passes the commit tier next to an existing finding"
printf '\nfunc After() {\n\n\tprintln("after")\n}\n' >>"$go_file"
run "$go_file"; check 0 "the edit tier leaves a new format finding in a file that was already unformatted to the commit tier"
run --tier commit "$go_file"; check 1 "a new Go format finding fails the commit tier"
expect_out "gofumpt" "the Go failure names the linter"

tidy_go=$go_dir/tidy.go
printf 'package zzcheckfileprobe\n\nfunc Tidy() int { return 1 }\n' >"$tidy_go"
git -C "$clone" add "$tidy_go" && git -C "$clone" -c user.name=test -c user.email=test@example.com commit -q --no-verify -m "a gofumpt-formatted go file" -- "$tidy_go"
printf '\nfunc Untidy() {\n\n\tprintln("untidy")\n}\n' >>"$tidy_go"
run "$tidy_go"; check 1 "unformatting a formatted Go file fails at the edit"
expect_out "gofumpt" "the edit format failure names gofumpt"
expect_out "golangci-lint fmt" "the edit format failure gives the fix command"
expect_out "@@ " "the edit format failure shows the diff"
! grep -qF "probe.go" <<<"$OUT" || { echo "FAIL the format failure shows only the files that fail"; printf '    %s\n' "$OUT"; fail=1; }
real_lint=$(command -v golangci-lint)
fmt_shim=$scratch/fmt-shim
mkdir -p "$fmt_shim"
write_fmt_shim() {
  cat >"$fmt_shim/golangci-lint" <<EOF
#!/usr/bin/env bash
[ "\$1" = fmt ] && { $1; }
exec "$real_lint" "\$@"
EOF
  chmod +x "$fmt_shim/golangci-lint"
}
write_fmt_shim 'echo "fmt broke" >&2; exit 3'
PATH="$fmt_shim:$PATH" run "$tidy_go"; check 3 "a golangci-lint fmt that crashes is a missing tool, never a pass"
expect_out "fmt broke" "the crash names what golangci-lint said"
write_fmt_shim 'exit 1'
PATH="$fmt_shim:$PATH" run "$tidy_go"; check 3 "a golangci-lint fmt that fails without a diff is a missing tool, never a pass"
git -C "$clone" checkout -q -- "$tidy_go"
PATH="$fmt_shim:$PATH" run "$tidy_go"; check 3 "a golangci-lint fmt that fails on a formatted file is never a pass"

new_go=$go_dir/fresh.go
printf 'package zzcheckfileprobe\n\nfunc Fresh() {\n\n\tprintln("fresh")\n}\n' >"$new_go"
run "$new_go"; check 1 "a new Go file that is not gofumpt-formatted fails at the edit"
expect_out "zzcheckfileprobe/fresh.go: not formatted as gofumpt wants" "the new-file failure names the file"
printf 'package zzcheckfileprobe\n\nfunc Fresh() {\n\tprintln("fresh")\n}\n' >"$new_go"
run "$new_go"; check 0 "a new Go file that is gofumpt-formatted passes"
rm -f "$new_go"

tools_dir=$clone/scripts/check/tools
messy_tool=$tools_dir/zzmessy.go
printf 'package tools\nconst  Messy = 1\n' >"$messy_tool"
git -C "$clone" add "$messy_tool" && git -C "$clone" -c user.name=test -c user.email=test@example.com commit -q --no-verify -m "an unformatted file in a module with no strict config" -- "$messy_tool"
printf 'const  Messier = 2\n' >>"$messy_tool"
run "$messy_tool"; check 0 "gofmt leaves a file that was already unformatted to the commit tier, as gofumpt does"
printf 'package tools\nconst  Fresh = 1\n' >"$tools_dir/zzfresh.go"
run "$tools_dir/zzfresh.go"; check 1 "a new unformatted file in a module with no strict config fails gofmt at the edit"
expect_out "scripts/check/tools/zzfresh.go: not formatted as gofmt wants" "the gofmt failure names the file"
expect_out "gofmt -w scripts/check/tools/zzfresh.go" "the gofmt failure gives the fix"
rm -f "$tools_dir/zzfresh.go"
git -C "$clone" checkout -q -- "$messy_tool"

printf 'package zzcheckfileprobe\n\nimport "os"\n\nfunc Before() {\n\n\tprintln("before")\n}\n\nfunc Clean() int { return 1 }\n\nfunc AfterType() { os.Remove("after") }\n' >"$go_file"
run "$go_file"; check 0 "a finding that needs type information is left to the commit tier, so the edit stays under a second"
run --tier commit "$go_file"; check 1 "a new finding that needs type information fails the commit tier"
expect_out "errcheck" "the type-aware failure names the linter"
cache_dirs=$(find "$clone/.cache" -maxdepth 1 -name 'golangci-lint*' -exec basename {} \;)
grep -qE '^golangci-lint-[0-9a-f]{16}$' <<<"$cache_dirs" || { echo "FAIL the Go lint did not use a cache folder keyed by the rules hash: $cache_dirs"; fail=1; }
! grep -qx golangci-lint <<<"$cache_dirs" || { echo "FAIL the Go lint used the cache folder shared by every rules version"; fail=1; }
printf 'package zzcheckfileprobe\n\nfunc Broken() { undefinedCheckfileThing() }\n' >"$go_dir/broken.go"
run "$go_dir/broken.go"; check 0 "Go that does not compile is left to the push stage"
run --tier commit "$go_dir/broken.go"; check 0 "Go that does not compile is left to the push stage at commit too"
cp "$go_file" "$scratch/probe.go.before"
printf '\nfunc After() {\n\n\tprintln("after")\n}\n' >>"$go_file"
run --tier commit "$go_file"; check 1 "a new format finding still fails while the package does not compile"
expect_out "gofumpt" "the fallback run names the linter"
cp "$scratch/probe.go.before" "$go_file"
rm -f "$go_dir/broken.go"
printf 'package zzcheckfileprobe\n\nfunc doWork() int { return 2 }\n' >"$go_dir/vague.go"
git -C "$clone" add "$go_dir/vague.go"
run "$go_dir/vague.go"; check 1 "a new vague name in a tracked or staged file fails"
expect_out "vague identifier" "the name failure says so"
git -C "$clone" rm -qf "$go_dir/vague.go"
printf 'package zzcheckfileprobe\n\n// says what the next line does\nfunc Commented() int { return 3 }\n' >"$go_dir/commented.go"
run "$go_dir/commented.go"; check 1 "a new comment fails"
expect_out "Comments are banned" "the comment failure says so"
rm -f "$go_dir/commented.go"
pin=$(awk -F= '$1 == "golangci_version" { sub(/^v/, "", $2); print $2; exit }' "$root/scripts/runner/go-tools.sh")
stale_bin=$scratch/stale-bin
mkdir -p "$stale_bin"
printf '#!/usr/bin/env bash\necho "golangci-lint has version 2.13.2 built with go1.25.1 from 0000000 on 2025-01-01T00:00:00Z"\n' >"$stale_bin/golangci-lint"
chmod +x "$stale_bin/golangci-lint"
PATH="$stale_bin:$PATH" run "$go_file"; check 3 "an older golangci-lint first on PATH stops the Go check"
expect_out "go-tools.sh pins v$pin" "the stale failure names the pin"
expect_out "bash scripts/runner/go-tools.sh" "the stale failure names the install command"

ts_dir=$clone/apps/web/src/shared
lint_file=$ts_dir/zzCheckfileLint.ts
format_file=$ts_dir/zzCheckfileFormat.ts
printf 'const unusedBefore = 1;\nexport const kept = 1;\n' >"$lint_file"
printf 'export const   spaced = 1;\n' >"$format_file"
commit "ts probes with an existing eslint error and existing bad formatting"
printf 'export const added = 2;\n' >>"$lint_file"
run --tier commit "$lint_file"; check 0 "a clean TS edit passes next to an existing eslint error"
printf 'const unusedAfter = 3;\n' >>"$lint_file"
run "$lint_file"; check 0 "eslint is left to the commit tier, so the edit stays under a second"
run --tier commit "$lint_file"; check 1 "a new eslint error fails the commit tier"
expect_out "unusedAfter" "the eslint failure names the variable"
printf 'export const alsoAdded = 2;\n' >>"$format_file"
run "$format_file"; check 0 "an edit to a file that was already unformatted passes"

clean_file=$ts_dir/zzCheckfileClean.ts
printf 'export const tidy = 1;\n' >"$clean_file"
commit "a formatted ts file"
printf 'export const   messy = 2;\n' >>"$clean_file"
run "$clean_file"; check 1 "unformatting a formatted file fails"
expect_out "not Biome-formatted" "the biome format failure says so"

mkdir -p "$ts_dir/generated"
generated_file=$ts_dir/generated/zzCheckfile.generated.ts
printf 'export const tidy = 1;\n' >"$generated_file"
commit "a formatted generated ts file"
printf 'export const   messy = 2;\n' >>"$generated_file"
run "$generated_file"; check 1 "unformatting a generated file fails"
expect_out "is generated" "a generated file's failure says to regenerate"
! grep -qF "biome format --write" <<<"$OUT" || { echo "FAIL a generated file is never told to be formatted by hand"; printf '    %s\n' "$OUT"; fail=1; }

printf '// says what the next line does\nexport const remarked = 1;\n' >"$ts_dir/zzCheckfileRemark.ts"
run "$ts_dir/zzCheckfileRemark.ts"; check 1 "a new comment in a TS file fails the ast-grep rule"
expect_out "Comments are banned" "the ast-grep failure says so"
rm -f "$ts_dir/zzCheckfileRemark.ts"

swift_file=$clone/apps/ios/Altune/zzCheckfileFlags.swift
printf 'final class Adder {\n    private var failure: String?\n    private var isAdding = false\n}\n' >"$swift_file"
run "$swift_file"; check 1 "a busy flag beside a failure in a Swift file fails the ast-grep rule"
expect_out "ActionState" "the failure names the type to use"
printf 'final class Adder {\n    private var adding = ActionState<String>.idle\n}\n' >"$swift_file"
run "$swift_file"; check 0 "a Swift file with one state type passes"
rm -f "$swift_file"

dash_file=$clone/apps/dashboard/src/zzCheckfileAny.ts
printf 'export const anything: any = 1;\n' >"$dash_file"
run "$dash_file"; check 1 "a lint finding in a dashboard file fails biome lint"
expect_out "noExplicitAny" "the biome lint failure names the rule"
rm -f "$dash_file"

batch_a=$clone/apps/api/zzbatcha/a.go
batch_b=$clone/apps/api/zzbatchb/b.go
mkdir -p "${batch_a%/*}" "${batch_b%/*}"
printf 'package zzbatcha\n\nfunc A() int { return 1 }\n' >"$batch_a"
printf 'package zzbatchb\n\nfunc B() int { return 1 }\n' >"$batch_b"
commit "two go packages to check together"
printf '\nfunc A2() int { return 2 }\n' >>"$batch_a"
printf '\nfunc B2() int { return 2 }\n' >>"$batch_b"
run "$batch_a" "$batch_b" "$format_file"; check 0 "several clean files of two packages and a TS file pass in one call"
[ -z "$OUT" ] || { echo "FAIL several clean files print nothing"; printf '    %s\n' "$OUT"; fail=1; }
printf '%s\n' "$batch_a" "$batch_b" >"$scratch/clean.list"
run --files-from "$scratch/clean.list"; check 0 "a list file of clean files passes"
printf '\nfunc After() {\n\n\tprintln("after")\n}\n' >>"$batch_b"
run "$batch_a" "$batch_b"; check 1 "a finding in one of two Go files fails"
expect_out "zzbatchb/b.go" "the failure names the file with the finding"
expect_header() {
  grep -qE "^check-file: ([^ ]+, )*$1(, [^ ]+)* fails " <<<"$OUT" || { echo "FAIL $2: no 'check-file: <files> fails' line names $1"; printf '    %s\n' "$OUT"; fail=1; }
}
expect_header 'apps/api/zzbatchb/b\.go' "the failure header names the file with the finding"
! grep -q 'bad array subscript' <<<"$OUT" || { echo "FAIL the failure output has a shell error"; printf '    %s\n' "$OUT"; fail=1; }
expect_out "gofumpt" "the batch failure names the linter"
! grep -qE '^check-file: .*zzbatcha/a\.go.* fails' <<<"$OUT" || { echo "FAIL the failure names the clean file too"; printf '    %s\n' "$OUT"; fail=1; }
run "$batch_b" "$batch_a"; check 1 "the order of the files does not matter"
expect_out "zzbatchb/b.go" "the failure names the file with the finding in either order"
run --files-from "$scratch/clean.list"; check 1 "a list file reports a finding"
expect_out "zzbatchb/b.go" "the list file failure names the file"
run "$batch_a" "$clone/no/such/file.go" "$batch_b"; check 2 "a missing file among several is a usage error"
expect_out "no/such/file.go: no such file" "the missing file is named"
printf 'const unusedBatch = 4;\n' >>"$lint_file"
run --tier commit "$batch_a" "$lint_file" "$format_file"; check 1 "a finding in one of a Go file and two TS files fails"
expect_out "zzCheckfileLint.ts" "the TS failure names the file with the finding"
! grep -qE '^check-file: .*zzCheckfileFormat\.ts.* fails' <<<"$OUT" || { echo "FAIL the failure names the TS file that passes"; printf '    %s\n' "$OUT"; fail=1; }
printf 'package zzbatcha\n\nfunc doWork() int { return 2 }\n' >"${batch_a%/*}/vague.go"
printf 'package zzbatcha\n\n// says what the next line does\nfunc Commented() int { return 3 }\n' >"${batch_a%/*}/commented.go"
git -C "$clone" add "${batch_a%/*}/vague.go" "${batch_a%/*}/commented.go"
run "$batch_a" "${batch_a%/*}/vague.go" "${batch_a%/*}/commented.go"; check 1 "a vague name and a comment among several files fail"
expect_out "vague.go" "the vague-name failure names its file"
expect_out "commented.go" "the comment failure names its file"
expect_out "vague identifier" "the name failure says so"
git -C "$clone" rm -qf "${batch_a%/*}/vague.go" "${batch_a%/*}/commented.go"
git -C "$clone" add "$batch_a" "$batch_b"
mkdir -p "$clone/scripts/check/checks"
cp "$root/scripts/check/checks/staged-files.sh" "$clone/scripts/check/checks/"
cp "$root/scripts/check/lib.sh" "$clone/scripts/check/"
OUT=$(cd "$clone" && CHECK_ROOT=$clone bash scripts/check/checks/staged-files.sh 2>&1); CODE=$?
check 1 "the staged files with one finding fail the commit check"
expect_out "zzbatchb/b.go" "the commit check names the staged file with the finding"
typed_go=$go_dir/typed.go
printf 'package zzcheckfileprobe\n\nimport "os"\n\nfunc RemoveUnchecked() { os.Remove("typed") }\n' >"$typed_go"
run "$typed_go" "$lint_file"; check 0 "the edit tier passes a type-aware Go finding and an eslint finding"
git -C "$clone" add "$typed_go" "$lint_file"
OUT=$(cd "$clone" && CHECK_ROOT=$clone bash scripts/check/checks/staged-files.sh 2>&1); CODE=$?
check 1 "the commit check fails the findings the edit tier leaves to it"
expect_out "errcheck" "the commit check runs the type-aware Go linters the edit tier drops"
expect_out "unusedBatch" "the commit check runs the eslint the edit tier drops"
git -C "$clone" reset -q
rm -f "$typed_go"
git -C "$clone" checkout -q -- "$batch_a" "$batch_b" "$lint_file"
OUT=$(cd "$clone" && CHECK_ROOT=$clone bash scripts/check/checks/staged-files.sh 2>&1); CODE=$?
check 0 "nothing staged passes the commit check"

rm "$clone/apps/web/node_modules"
run "$clean_file"; check 3 "missing node_modules is reported as a missing tool"
expect_out "worktree-deps.sh" "the missing-tool message says how to install"

[ $fail = 0 ] && echo "check-file.test.sh: all cases pass"
exit $fail
