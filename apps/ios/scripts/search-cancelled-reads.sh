#!/usr/bin/env bash
set -euo pipefail

usage="usage: search-cancelled-reads.sh [repo-root]   fails when a tracked .swift file in AltuneSearch/Shell decides by itself what a failed or cancelled read leaves on screen: it names .cancelled or .failed on any type (Load.failed(error) too), reads .isCancelled on anything but Task, catches one failure case, or sets state when Task.isCancelled is true. Words from Strings and Task.isCancelled pass. The one rule is in AltuneSearch/Core (Load.after, Load.reports, ResolutionPhase.after, MorePages.after, FailureMessage), so every list keeps what it showed after a cancelled read. Exit 0 at zero violations, 1 on any, 2 when nothing could be checked"
[ $# -le 1 ] || { echo "$usage" >&2; exit 2; }

root=${1:-$(CDPATH='' cd -- "$(dirname "$0")/../../.." >/dev/null 2>&1 && pwd)}
git -C "$root" rev-parse --show-toplevel >/dev/null 2>&1 \
  || { echo "search-cancelled-reads: $root is not a git checkout, so nothing was checked" >&2; exit 2; }
. "$root/apps/ios/scripts/app.pin"

shell_dir=$swift_app_dir/AltuneKit/Sources/AltuneSearch/Shell
program=$(cat <<'AWK'
{
  line = $0
  if (inside) {
    if (line ~ /(^|[^=!<>])=([^=]|$)/) printf "%d:%s\n", FNR, $0
    if (line ~ /[}]/) inside = 0
  }
  if (line ~ /(if|guard)[ \t]+Task[.]isCancelled/) {
    body = line
    if (body ~ /[{].*[}]/) {
      sub(/^[^{]*[{]/, "", body)
      sub(/[}][^}]*$/, "", body)
      if (body ~ /(^|[^=!<>])=([^=]|$)/) printf "%d:%s\n", FNR, $0
    } else inside = 1
  }
  gsub(/Strings([.][A-Za-z0-9_]+)+/, "", line)
  gsub(/Task[.]isCancelled/, "", line)
  if (line ~ /[.](cancelled|failed)([^A-Za-z0-9_]|$)/ || line ~ /[.]isCancelled([^A-Za-z0-9_]|$)/ || line ~ /catch[ \t]+[.]/)
    printf "%d:%s\n", FNR, $0
}
AWK
)

mapfile -d '' -t files < <(git -C "$root" ls-files -z -- "$shell_dir/*.swift")
[ ${#files[@]} -gt 0 ] \
  || { echo "search-cancelled-reads: git tracks no .swift file under $shell_dir, so there is nothing to check" >&2; exit 2; }

found=0
for file in "${files[@]}"; do
  [ -f "$root/$file" ] || continue
  hits=$(awk "$program" "$root/$file")
  if [ -n "$hits" ]; then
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
