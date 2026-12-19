#!/usr/bin/env bash
set -euo pipefail

usage="usage: search-cancelled-reads.sh [repo-root]   fails when a tracked .swift file in AltuneSearch/Shell decides by itself what a failed or cancelled read leaves on screen: it names .cancelled or .failed on any type (Load.failed(error) too), reads .isCancelled on anything but Task, catches one failure case, names a RequestFailure case or compares a failure's reason, sets state in an onCancel handler (by = or by a mutating call such as removeAll or append), or when Task.isCancelled is true (in an if, bracketed or not, or compared with true or false, or in the else of a guard or if on !Task.isCancelled, on one line or several), names CancellationError, judges a failure by its text through String(describing:) or localizedDescription, or keeps Task.isCancelled in a let or var to test later. Words from Strings and Task.isCancelled pass. The one rule is in AltuneSearch/Core (Load.after, Load.reports, ResolutionPhase.after, MorePages.after, FailureMessage), so every list keeps what it showed after a cancelled read. Exit 0 at zero violations, 1 on any, 2 when nothing could be checked"
[ $# -le 1 ] || { echo "$usage" >&2; exit 2; }

root=${1:-$(CDPATH='' cd -- "$(dirname "$0")/../../.." >/dev/null 2>&1 && pwd)}
git -C "$root" rev-parse --show-toplevel >/dev/null 2>&1 \
  || { echo "search-cancelled-reads: $root is not a git checkout, so nothing was checked" >&2; exit 2; }
. "$root/apps/ios/scripts/app.pin"

shell_dir=$swift_app_dir/AltuneKit/Sources/AltuneSearch/Shell
program=$(cat <<'AWK'
{
  line = $0
  if (cancelling) {
    if (line ~ /(^|[^=!<>])=([^=]|$)/ || line ~ /[.](append|insert|remove|removeAll|removeFirst|removeLast|popLast|popFirst|removeValue|updateValue|formUnion|formIntersection|subtract|sort|reverse|shuffle|merge|swapAt)[ \t]*[({]/) printf "%d:%s\n", FNR, $0
    cancelOpen = line
    cancelClose = line
    cancelDepth += gsub(/[{]/, "{", cancelOpen) - gsub(/[}]/, "}", cancelClose)
    if (cancelDepth <= 0) cancelling = 0
  } else if (line ~ /onCancel:[ \t]*[{]/) {
    cancelText = line
    sub(/^.*onCancel:[ \t]*/, "", cancelText)
    cancelOpen = cancelText
    cancelClose = cancelText
    cancelDepth = gsub(/[{]/, "{", cancelOpen) - gsub(/[}]/, "}", cancelClose)
    if (cancelText ~ /(^|[^=!<>])=([^=]|$)/ || cancelText ~ /[.](append|insert|remove|removeAll|removeFirst|removeLast|popLast|popFirst|removeValue|updateValue|formUnion|formIntersection|subtract|sort|reverse|shuffle|merge|swapAt)[ \t]*[({]/) printf "%d:%s\n", FNR, $0
    if (cancelDepth > 0) cancelling = 1
  }
  if (inside) {
    if (line ~ /(^|[^=!<>])=([^=]|$)/) printf "%d:%s\n", FNR, $0
    if (line ~ /[}]/) inside = 0
  }
  before = depth
  negated = (line ~ /(if|guard)[ \t]+[(]?[ \t]*![ \t]*[(]?[ \t]*Task[.]isCancelled/ || line ~ /(if|guard)[ \t]+[(]?[ \t]*Task[.]isCancelled[ \t]*(==[ \t]*false|!=[ \t]*true)/)
  plain = (!negated && line ~ /(if|guard)[ \t]+[(]?[ \t]*Task[.]isCancelled/)
  elsewise = (pending && before == pendingDepth + 1 && line ~ /^[ \t]*[}][ \t]*else[ \t]*[{]/)
  if (plain || negated || elsewise) {
    body = line
    judged = 1
    if (negated || elsewise) {
      if (body ~ /else[ \t]*[{]/) sub(/^.*else[ \t]*/, "", body)
      else if (line ~ /^[ \t]*guard/) body = "{"
      else { judged = 0; pending = 1; pendingDepth = before }
    }
    if (judged) {
      if (elsewise) pending = 0
      if (body ~ /[{].*[}]/) {
        sub(/^[^{]*[{]/, "", body)
        sub(/[}][^}]*$/, "", body)
        if (body ~ /(^|[^=!<>])=([^=]|$)/) printf "%d:%s\n", FNR, $0
      } else inside = 1
    }
  }
  opened = line
  closed = line
  depth += gsub(/[{]/, "{", opened) - gsub(/[}]/, "}", closed)
  if (pending && !negated && !elsewise && depth <= pendingDepth) pending = 0
  if (line ~ /CancellationError|String[(]describing:|[.]localizedDescription/) printf "%d:%s\n", FNR, $0
  if (line ~ /(let|var)[ \t]+[A-Za-z_][A-Za-z0-9_]*[ \t]*(:[^=]*)?=[ \t]*!?[ \t]*Task[.]isCancelled/) printf "%d:%s\n", FNR, $0
  gsub(/Strings([.][A-Za-z0-9_]+)+/, "", line)
  if (line ~ /RequestFailure[.][a-z]/ || line ~ /[.]reason[ \t]*[!=]=/ || line ~ /[!=]=[ \t]*[A-Za-z_.?]*[.]reason([^A-Za-z0-9_]|$)/) printf "%d:%s\n", FNR, $0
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
