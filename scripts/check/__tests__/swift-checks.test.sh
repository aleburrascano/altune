#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
script=$PWD/swift-checks.sh
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

failed() { echo "FAIL $1"; fail=1; }

pinned() { awk -F= -v key="$2" '$1 == key { print $2 }' "$1"; }
swiftlint_version=$(pinned "$PWD/swiftlint.pin" swiftlint_version)
swift_app_dir=$(pinned "$PWD/swift-app.pin" swift_app_dir)
openapi_spec=$(pinned "$PWD/swift-app.pin" openapi_spec)

real_nocomments=$(bash "$PWD/go-tool.sh" nocomments) || { echo "FAIL the nocomments tool did not build"; exit 1; }

stubs=$work/stubs
mkdir -p "$stubs" "$work/home"
cat >"$stubs/swift" <<'STUB'
#!/usr/bin/env bash
printf '%s | %s\n' "$(basename "$PWD")" "$*" >>"$STUB_LOG"
case " $* " in *" $STUB_FAIL "*) exit 1 ;; esac
if [ "$1" = run ]; then
  for arg in "$@"; do
    [ "${prev:-}" = --output-directory ] && { mkdir -p "$arg"; printf '%s\n' "${STUB_GEN:-struct Generated {\} // a generator comment}" >"$arg/Types.swift"; }
    prev=$arg
  done
fi
STUB
chmod +x "$stubs/swift"

lint_cache=$work/lint-cache
mkdir -p "$lint_cache/$swiftlint_version"
cat >"$lint_cache/$swiftlint_version/swiftlint" <<'STUB'
#!/usr/bin/env bash
if [ "$1" = --version ]; then echo "$STUB_LINT_VERSION"; exit 0; fi
printf 'swiftlint %s\n' "$*" >>"$STUB_LOG"
case " $* " in *"Broken.swift"*) exit 2 ;; esac
STUB
chmod +x "$lint_cache/$swiftlint_version/swiftlint"

new_repo() {
  local dir=$1 api_path=${2:-/auth/v1/token}
  local target=$dir/$swift_app_dir/AltuneKit/Sources/AltuneAPI
  mkdir -p "$dir/scripts/check" "$target" "$dir/$(dirname "$openapi_spec")"
  cp "$script" "$PWD/swift-openapi-generate.sh" "$dir/scripts/check/"
  mkdir -p "$target/Generated"
  echo 'struct Generated {}' >"$target/Generated/Types.swift"
  printf '#!/usr/bin/env bash\necho %s\n' "$real_nocomments" >"$dir/scripts/check/go-tool.sh"
  cp "$PWD/swiftlint.pin" "$PWD/swift-app.pin" "$dir/scripts/check/"
  printf '%s\n' '{"paths": {"/auth/v1/token": {}, "/auth/v1/logout": {}}}' >"$dir/$openapi_spec"
  printf '%s\n' 'generate:' '  - types' 'filter:' '  paths:' "    - $api_path" '    - /auth/v1/logout' >"$target/openapi-generator-config.yaml"
  local depth_up
  depth_up=$(realpath --relative-to="$target" "$dir/$openapi_spec")
  ln -s "$depth_up" "$target/openapi.json"
  echo 'struct Kept {}' >"$dir/$swift_app_dir/AltuneKit/Sources/Kept.swift"
  echo 'struct Written {}' >"$dir/$swift_app_dir/AltuneKit/Sources/Written.generated.swift"
  git -C "$dir" init -q
  git -C "$dir" add -- .
  mkdir -p "$dir/$swift_app_dir/AltuneKit/.build/checkouts/dep"
  echo 'struct Vendored {}' >"$dir/$swift_app_dir/AltuneKit/.build/checkouts/dep/Vendored.swift"
}

OUT=""; CODE=0
run_step() {
  local dir=$1; shift
  : >"$work/log"
  OUT=$(cd "$dir" && HOME=$work/home PATH="$stubs:/usr/bin:/bin" SWIFTLINT_CACHE=$lint_cache STUB_LINT_VERSION=$swiftlint_version STUB_LOG="$work/log" STUB_FAIL="${STUB_FAIL:-none}" bash scripts/check/swift-checks.sh "$@" 2>&1); CODE=$?
}
run_gen() {
  : >"$work/log"
  OUT=$(cd "$1" && HOME=$work/home PATH="$stubs:/usr/bin:/bin" STUB_LOG="$work/log" STUB_FAIL="${STUB_FAIL:-none}" bash scripts/check/swift-openapi-generate.sh 2>&1); CODE=$?
}
expect() { [ "$CODE" = "$1" ] || { failed "want exit $1 got $CODE: $2"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; }; }
expect_out() { grep -qF -- "$1" <<<"$OUT" || failed "output should mention '$1': $OUT"; }
expect_log() { grep -qF -- "$1" "$work/log" || failed "the log should hold '$1': $(cat "$work/log")"; }
expect_no_log() { ! grep -qF -- "$1" "$work/log" || failed "the log should not hold '$1': $(cat "$work/log")"; }

repo=$work/repo
new_repo "$repo"

run_step "$repo" build
expect 0 "build passes when swift passes"
expect_log "AltuneKit | build --cache-path"
expect_log "-warnings-as-errors"
expect_log "AltuneKit | test --cache-path"

STUB_FAIL='build' run_step "$repo" build
expect 1 "a failing swift build fails the step"
expect_no_log "AltuneKit | test"

STUB_FAIL='test' run_step "$repo" build
expect 1 "a failing swift test fails the step"

run_step "$repo" format
expect 0 "format passes when swift format passes"
expect_log "format lint --strict"
expect_log "$swift_app_dir/AltuneKit/Sources/Kept.swift"
expect_no_log "Vendored.swift"
expect_no_log "AltuneAPI/Generated"
expect_log "Written.generated.swift"
expect_log "--configuration $swift_app_dir/.swift-format"

STUB_FAIL='format' run_step "$repo" format
expect 1 "a swift format finding fails the step"

run_step "$repo" lint
expect 0 "lint passes when SwiftLint passes"
expect_log "lint --strict --quiet --config $swift_app_dir/.swiftlint.yml"
expect_log "$swift_app_dir/AltuneKit/Sources/Kept.swift"
expect_no_log "Vendored.swift"

echo 'struct Broken {}' >"$repo/$swift_app_dir/AltuneKit/Sources/Broken.swift"
git -C "$repo" add -- .
run_step "$repo" lint
expect 2 "a SwiftLint finding fails the step with its own exit code"

run_step "$repo" api
expect 0 "api passes when the link and the filter hold"
expect_log "run --package-path $swift_app_dir/Tools/OpenAPIGenerator swift-openapi-generator generate $swift_app_dir/AltuneKit/Sources/AltuneAPI/openapi.json --config $swift_app_dir/AltuneKit/Sources/AltuneAPI/openapi-generator-config.yaml --output-directory"
expect_out "matches a fresh generation"

lint_bad=$work/lint-bad
mkdir -p "$lint_bad/$swiftlint_version"
printf '%s\n' '#!/usr/bin/env bash' 'echo 0.0.1' >"$lint_bad/$swiftlint_version/swiftlint"
chmod +x "$lint_bad/$swiftlint_version/swiftlint"
OUT=$(cd "$repo" && HOME=$work/home PATH="$stubs:/usr/bin:/bin" SWIFTLINT_CACHE=$lint_bad STUB_LOG="$work/log" bash scripts/check/swift-checks.sh lint 2>&1); CODE=$?
expect 3 "a SwiftLint of another version is not run"
expect_out "does not report SwiftLint $swiftlint_version"

OUT=$(cd "$repo" && HOME=$work/home PATH="$stubs:/usr/bin:/bin" SWIFTLINT_CACHE=$work/none STUB_LOG="$work/log" bash scripts/check/swift-checks.sh lint 2>&1); CODE=$?
expect 3 "a missing SwiftLint exits 3"
expect_out "swiftlint-install.sh"

copy_repo=$work/copy
new_repo "$copy_repo"
target=$copy_repo/$swift_app_dir/AltuneKit/Sources/AltuneAPI
rm "$target/openapi.json"
cp "$copy_repo/$openapi_spec" "$target/openapi.json"
run_step "$copy_repo" api
expect 1 "a copied spec fails the api step"
expect_out "must be a link"

elsewhere_repo=$work/elsewhere
new_repo "$elsewhere_repo"
target=$elsewhere_repo/$swift_app_dir/AltuneKit/Sources/AltuneAPI
echo '{}' >"$elsewhere_repo/other.json"
rm "$target/openapi.json"
ln -s "$(realpath --relative-to="$target" "$elsewhere_repo/other.json")" "$target/openapi.json"
run_step "$elsewhere_repo" api
expect 1 "a link to another file fails the api step"
expect_out "not at $openapi_spec"

renamed_repo=$work/renamed
new_repo "$renamed_repo" /auth/v1/token-renamed
run_step "$renamed_repo" api
expect 1 "a filtered path the spec no longer has fails the api step"
expect_out "/auth/v1/token-renamed is generated by the Swift client but no longer exists"
expect_no_log "swift-openapi-generator"

STUB_FAIL='generate' run_step "$repo" api
expect 1 "a spec the generator cannot generate from fails the api step"
expect_out "swift-openapi-generator failed"

STUB_GEN='struct Drifted {}' run_step "$repo" api
expect 1 "a committed client that differs from a fresh generation fails the api step"
expect_out "differs from a fresh generation"
expect_out "Types.swift"
expect_out "bash scripts/check/swift-openapi-generate.sh"

drift_repo=$work/drift
new_repo "$drift_repo"
rm -r "$drift_repo/$swift_app_dir/AltuneKit/Sources/AltuneAPI/Generated"
run_step "$drift_repo" api
expect 1 "a missing committed client fails the api step"
expect_out "does not exist"

extra_repo=$work/extra
new_repo "$extra_repo"
echo '// left behind' >"$extra_repo/$swift_app_dir/AltuneKit/Sources/AltuneAPI/Generated/Left.swift"
run_step "$extra_repo" api
expect 1 "a committed file the generator no longer writes fails the api step"
expect_out "Only in"

write_repo=$work/write
new_repo "$write_repo"
echo '// stale' >"$write_repo/$swift_app_dir/AltuneKit/Sources/AltuneAPI/Generated/Old.swift"
run_gen "$write_repo"
expect 0 "generate writes the client"
expect_out "wrote 1 files"
[ ! -e "$write_repo/$swift_app_dir/AltuneKit/Sources/AltuneAPI/Generated/Old.swift" ] || failed "generate replaces the folder, so a file the generator no longer writes is gone"
! grep -qF '//' "$write_repo/$swift_app_dir/AltuneKit/Sources/AltuneAPI/Generated/Types.swift" || failed "generate strips the generator's comments from the committed client"
run_step "$write_repo" api
expect 0 "a freshly generated client passes the api step"

STUB_FAIL='generate' run_gen "$write_repo"
expect 1 "a failing generator fails generate"
[ -f "$write_repo/$swift_app_dir/AltuneKit/Sources/AltuneAPI/Generated/Types.swift" ] || failed "a failed generation leaves the committed client alone"

OUT=$(cd "$repo" && HOME=$work/home SWIFTLY_BIN_DIR=$work/none PATH="/usr/bin:/bin" bash scripts/check/swift-checks.sh build 2>&1); CODE=$?
expect 3 "a missing toolchain exits 3"
expect_out "swift is not installed"

empty_repo=$work/empty
new_repo "$empty_repo"
git -C "$empty_repo" rm -q --cached -r -- "$swift_app_dir/AltuneKit/Sources/Kept.swift" "$swift_app_dir/AltuneKit/Sources/Written.generated.swift"
run_step "$empty_repo" format
expect 1 "no tracked Swift file fails loudly"
expect_out "tracks no .swift file"

run_step "$repo" nonsense
expect 2 "an unknown step prints the usage"
expect_out "usage:"

for step in build format lint api; do
  check=$PWD/checks/swift-$step.sh
  [ -f "$check" ] || { failed "checks/swift-$step.sh does not exist"; continue; }
  case $step in build | api) tiers='ci' ;; *) tiers='push ci' ;; esac
  grep -qxF "export tiers=\"$tiers\"" "$check" || failed "checks/swift-$step.sh must run in the tiers $tiers"
  grep -qF "bash scripts/check/swift-checks.sh $step" "$check" || failed "checks/swift-$step.sh must run the $step step"
  grep -qF "$swift_app_dir" "$check" || failed "checks/swift-$step.sh must list $swift_app_dir among its inputs"
done

[ $fail = 0 ] && echo "swift-checks.test.sh: all cases pass"
exit $fail
