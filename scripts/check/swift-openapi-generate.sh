#!/usr/bin/env bash
set -euo pipefail

usage="usage: swift-openapi-generate.sh [--check]   run from anywhere in the repo: generate the Swift API client (types and client) from apps/api/openapi.json with the pinned swift-openapi-generator CLI (apps/ios/Tools/OpenAPIGenerator, run through swift run) and the filter in AltuneAPI's openapi-generator-config.yaml, strips every comment from the output with the nocomments tool, into the committed folder AltuneKit/Sources/AltuneAPI/Generated, replacing it only when the generator succeeded; with --check nothing is written, and the run fails when the committed files differ from a fresh generation, listing the files that differ. Exit 3 when the Swift toolchain is not installed"
check=0
case ${1-} in
  '') ;;
  --check) check=1 ;;
  *) echo "$usage" >&2; exit 2 ;;
esac
[ $# -le 1 ] || { echo "$usage" >&2; exit 2; }

root=$(CDPATH='' cd -- "$(dirname "$0")/../.." >/dev/null 2>&1 && git rev-parse --show-toplevel 2>/dev/null) \
  || { echo "swift-openapi-generate: no git checkout was found above $(dirname "$0"), so nothing was generated" >&2; exit 2; }
cd "$root"
. "$root/scripts/check/swift-app.pin"

tool=$swift_app_dir/Tools/OpenAPIGenerator
api_target=$swift_app_dir/AltuneKit/Sources/AltuneAPI
out=$api_target/Generated
spec=$api_target/openapi.json
config=$api_target/openapi-generator-config.yaml

command -v swift >/dev/null 2>&1 || PATH=${SWIFTLY_BIN_DIR:-${SWIFTLY_HOME_DIR:-$HOME/.local/share/swiftly}/bin}:$PATH
command -v swift >/dev/null 2>&1 \
  || { echo "swift-openapi-generate: swift is not installed (looked on PATH and in swiftly's bin directory), so nothing was generated; install the Swift toolchain with swiftly" >&2; exit 3; }
[ -f "$spec" ] && [ -f "$config" ] \
  || { echo "swift-openapi-generate: $spec and $config must both exist, so there is nothing to generate from" >&2; exit 1; }

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fresh=$work/Generated
log=$work/generate.log

run() {
  if [ -f "$HOME/.claude/bin/heavy.sh" ]; then bash "$HOME/.claude/bin/heavy.sh" "$@"; else "$@"; fi
}

if ! run swift run --package-path "$tool" swift-openapi-generator generate "$spec" --config "$config" --output-directory "$fresh" >"$log" 2>&1; then
  echo "swift-openapi-generate: swift-openapi-generator failed; the last 60 lines of its output:" >&2
  tail -n 60 "$log" >&2
  exit 1
fi
count=$(find "$fresh" -type f -name '*.swift' | wc -l | tr -d ' ')
[ "$count" -gt 0 ] \
  || { echo "swift-openapi-generate: swift-openapi-generator wrote no Swift file from $spec, so the client would be empty" >&2; exit 1; }

nocomments=$(bash "$root/scripts/check/go-tool.sh" nocomments) \
  || { echo "swift-openapi-generate: the nocomments tool could not be built, so the generated files would keep the generator's comments" >&2; exit 1; }
if ! "$nocomments" strip "$fresh" >"$work/strip.log" 2>&1; then
  echo "swift-openapi-generate: nocomments could not strip the generated files; its output:" >&2
  tail -n 60 "$work/strip.log" >&2
  exit 1
fi

if [ "$check" = 1 ]; then
  [ -d "$out" ] \
    || { echo "swift-openapi-generate: $out does not exist; generate the client with: bash scripts/check/swift-openapi-generate.sh" >&2; exit 1; }
  if ! diff -rq "$out" "$fresh" >"$work/diff.txt" 2>&1; then
    echo "swift-openapi-generate: $out differs from a fresh generation of $spec with $config; the files that differ:" >&2
    sed -e "s#$fresh#generated#g" "$work/diff.txt" >&2
    echo "swift-openapi-generate: regenerate and commit them with: bash scripts/check/swift-openapi-generate.sh" >&2
    exit 1
  fi
  echo "swift-openapi-generate: $out matches a fresh generation of $spec ($count files)"
  exit 0
fi

rm -rf "$out"
mkdir -p "$(dirname "$out")"
cp -R "$fresh" "$out"
echo "swift-openapi-generate: wrote $count files to $out from $spec"
