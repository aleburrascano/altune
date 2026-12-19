#!/usr/bin/env bash
set -euo pipefail

usage="usage: search-busy-buttons.sh [repo-root]   fails when an ActionButton, JourneyActionButton or IconButton in the search screens or the shared components starts a write or read (its action holds Task {, await or SaveTaps.) and carries no .disabled( in its modifier chain, so a second press while the first runs could send it again. Exit 0 at zero violations, 1 on any, 2 when nothing could be checked"
[ $# -le 1 ] || { echo "$usage" >&2; exit 2; }

root=${1:-$(CDPATH='' cd -- "$(dirname "$0")/../../.." >/dev/null 2>&1 && pwd)}
git -C "$root" rev-parse --show-toplevel >/dev/null 2>&1 \
  || { echo "search-busy-buttons: $root is not a git checkout, so nothing was checked" >&2; exit 2; }
. "$root/apps/ios/scripts/app.pin"

screens=$swift_app_dir/Altune/Screens
mapfile -d '' -t files < <(git -C "$root" ls-files -z -- "$screens/Search/*.swift" "$screens/Components/*.swift")
[ ${#files[@]} -gt 0 ] \
  || { echo "search-busy-buttons: git tracks no .swift file under $screens/Search or $screens/Components, so there is nothing to check" >&2; exit 2; }

program=$(cat <<'AWK'
function finish() {
  if (open && busy && !disabled) printf "%d: %s\n", start, first
  open = 0
}
{
  line = $0
  if (open && chain) {
    if (line ~ /^[ \t]*[.]/) {
      if (line ~ /[.]disabled[(]/) disabled = 1
      next
    }
    finish()
  }
  if (!open && line ~ /(^|[^A-Za-z0-9_])(ActionButton|JourneyActionButton|IconButton)[ ]*[(]/) {
    open = 1; chain = 0; busy = 0; disabled = 0; level = 0; start = FNR; first = line
    sub(/^.*(ActionButton|JourneyActionButton|IconButton)[ ]*/, "", line)
  }
  if (open && !chain) {
    if (line ~ /Task[ ]*[{]|(^|[^A-Za-z0-9_])await[ ]|SaveTaps[.]/) busy = 1
    o = gsub(/[({]/, "&", line); c = gsub(/[)}]/, "&", line)
    level += o - c
    if (level <= 0) chain = 1
  }
}
END { if (open) finish() }
AWK
)

found=0
for file in "${files[@]}"; do
  [ -f "$root/$file" ] || continue
  hits=$(awk "$program" "$root/$file")
  if [ -n "$hits" ]; then
    while IFS= read -r line; do
      echo "search-busy-buttons: $file:${line}"
      found=$((found + 1))
    done <<<"$hits"
  fi
done

if [ "$found" -gt 0 ]; then
  echo "search-busy-buttons: $found button(s) start work with no .disabled(; bind each to the model value that is true while its write and read run" >&2
  exit 1
fi
echo "search-busy-buttons: every working button in ${#files[@]} Swift files is disabled while it runs"
