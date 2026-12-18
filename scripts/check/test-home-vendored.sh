#!/usr/bin/env bash
set -euo pipefail
usage="usage: test-home-vendored.sh VENDOR_SCRIPT   fails when scripts/check/test-home.mjs differs from the copy VENDOR_SCRIPT (~/.claude/bin/vendor-test-home.sh) writes; a scripts/check/test-home.next.mjs that matches instead passes while a paired ~/.claude change is in flight, and the follow-up altune PR that moves it into place deletes it and this tolerance"
[ $# = 1 ] || { echo "$usage" >&2; exit 2; }
vendor=$1
[ -f "$vendor" ] || { echo "test-home-vendored: $vendor is not a file" >&2; exit 2; }
root=$(git rev-parse --show-toplevel) || { echo "test-home-vendored: not inside a git checkout" >&2; exit 2; }
fresh=$(mktemp -d)
trap 'rm -rf "$fresh"' EXIT
mkdir "$fresh/scripts"
bash "$vendor" "$fresh" || { echo "test-home-vendored: $vendor failed, so the copy could not be compared" >&2; exit 2; }
(cd "$root" && bash scripts/check/mise-run.sh biome format --stdin-file-path=scripts/check/test-home.mjs <"$fresh/scripts/test-home.mjs" >"$fresh/formatted.mjs") \
  || { echo "test-home-vendored: biome could not format the fresh copy" >&2; exit 2; }
next=$root/scripts/check/test-home.next.mjs
if [ -f "$next" ] && cmp -s "$fresh/formatted.mjs" "$next"; then
  echo "test-home-vendored: scripts/check/test-home.next.mjs matches $vendor, so the copy is mid-change"
  exit 0
fi
cmp -s "$fresh/formatted.mjs" "$root/scripts/check/test-home.mjs" \
  || { echo "test-home-vendored: scripts/check/test-home.mjs is stale against $vendor. Regenerate: d=\$(mktemp -d); mkdir \$d/scripts; bash $vendor \$d; bash scripts/check/mise-run.sh biome format --stdin-file-path=scripts/check/test-home.mjs <\$d/scripts/test-home.mjs >scripts/check/test-home.mjs" >&2; exit 1; }
echo "test-home-vendored: scripts/check/test-home.mjs matches $vendor"
