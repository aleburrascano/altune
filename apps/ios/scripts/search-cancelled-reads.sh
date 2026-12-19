#!/usr/bin/env bash
set -euo pipefail

usage="usage: search-cancelled-reads.sh [repo-root]   fails when a tracked .swift file in AltuneSearch/Shell decides by itself what a failed or cancelled read leaves on screen: it names .cancelled, builds .failed(...), or catches one failure case. The one rule is in AltuneSearch/Core (Load.after, Load.reports, ResolutionPhase.after, MorePages.after, FailureMessage), so every list keeps what it showed after a cancelled read. Exit 0 at zero violations, 1 on any, 2 when nothing could be checked"
[ $# -le 1 ] || { echo "$usage" >&2; exit 2; }

root=${1:-$(CDPATH='' cd -- "$(dirname "$0")/../../.." >/dev/null 2>&1 && pwd)}
git -C "$root" rev-parse --show-toplevel >/dev/null 2>&1 \
  || { echo "search-cancelled-reads: $root is not a git checkout, so nothing was checked" >&2; exit 2; }
. "$root/apps/ios/scripts/app.pin"

shell_dir=$swift_app_dir/AltuneKit/Sources/AltuneSearch/Shell
pattern='(^|[^A-Za-z0-9_])\.(cancelled|failed)([^A-Za-z0-9_]|$)|catch[[:space:]]+\.'

mapfile -d '' -t files < <(git -C "$root" ls-files -z -- "$shell_dir/*.swift")
[ ${#files[@]} -gt 0 ] \
  || { echo "search-cancelled-reads: git tracks no .swift file under $shell_dir, so there is nothing to check" >&2; exit 2; }

found=0
for file in "${files[@]}"; do
  [ -f "$root/$file" ] || continue
  if hits=$(grep -nE -- "$pattern" "$root/$file"); then
    while IFS= read -r line; do
      echo "search-cancelled-reads: $file:${line}"
      found=$((found + 1))
    done <<<"$hits"
  fi
done

if [ "$found" -gt 0 ]; then
  echo "search-cancelled-reads: $found place(s) in Shell decide a failed or cancelled read; call the Core rule instead" >&2
  exit 1
fi
echo "search-cancelled-reads: every failed or cancelled read in ${#files[@]} Shell files goes through the Core rule"
