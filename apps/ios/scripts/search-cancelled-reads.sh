#!/usr/bin/env bash
set -euo pipefail

usage="usage: search-cancelled-reads.sh [repo-root]   fails when a tracked .swift file in AltuneSearch/Shell decides by itself what a failed or cancelled read leaves on screen: it names .cancelled or .failed on any type (Load.failed(error) too), reads .isCancelled on anything but Task, catches one failure case, names a RequestFailure case or compares a failure's reason, has an onCancel handler that is not a brace on the same line (a named function fails) or does anything but let its waiter go (Task { @MainActor [weak self] in self?.leave(place) }) or cancel() its task, has a branch taken when Task.isCancelled is true (in an if, bracketed or not, or compared with true or false, or in the else of a guard or if on !Task.isCancelled, on one line or several) that holds anything but return or leave(place), names CancellationError, judges a failure by its text through String(describing:) or localizedDescription, or keeps Task.isCancelled in a let or var to test later. Words from Strings and Task.isCancelled pass. Each statement is read whole, joined onto its first line while a ( or [ is open, however swift-format wraps it; a closure argument over several lines keeps one statement per line, so each if or guard in it is judged too. The one rule is in AltuneSearch/Core (Load.after, Load.reports, ResolutionPhase.after, MorePages.after, FailureMessage), so every list keeps what it showed after a cancelled read. Exit 0 at zero violations, 1 on any, 2 when nothing could be checked"
[ $# -le 1 ] || { echo "$usage" >&2; exit 2; }

root=${1:-$(CDPATH='' cd -- "$(dirname "$0")/../../.." >/dev/null 2>&1 && pwd)}
git -C "$root" rev-parse --show-toplevel >/dev/null 2>&1 \
  || { echo "search-cancelled-reads: $root is not a git checkout, so nothing was checked" >&2; exit 2; }
. "$root/apps/ios/scripts/app.pin"
. "$(dirname "$0")/lib/swift-statements.sh"

shell_dir=$swift_app_dir/AltuneKit/Sources/AltuneSearch/Shell
program=$(cat <<'AWK'
function upToClose(text, depth,    i, c) {
  for (i = 1; i <= length(text); i++) {
    c = substr(text, i, 1)
    if (c == "{") depth++
    if (c == "}") depth--
    if (depth == 0) return substr(text, 1, i - 1)
  }
  return text
}
function allowedBranch(text,    parts, n, i, part) {
  n = split(text, parts, ";")
  for (i = 1; i <= n; i++) {
    part = parts[i]
    gsub(/^[ \t]+|[ \t]+$/, "", part)
    if (part != "" && part != "return" && part !~ /^leave[(][A-Za-z_][A-Za-z0-9_]*[)]$/) return 0
  }
  return 1
}
function allowedCancel(text) {
  gsub(/^[ \t]+|[ \t]+$/, "", text)
  return text == "" || text ~ /^Task[ ]*[{][ ]*@MainActor[ ]+[[]weak self[]][ ]+in[ ]+self[?][.]leave[(][A-Za-z_][A-Za-z0-9_]*[)][ ]*[}]$/ || text == "cancel()"
}
{
  line = $0
  if (cancelling) {
    cancelText = upToClose(line, cancelDepth)
    if (cancelText != line) cancelling = 0
    else {
      cancelOpen = line
      cancelClose = line
      cancelDepth += gsub(/[{]/, "{", cancelOpen) - gsub(/[}]/, "}", cancelClose)
    }
    if (!allowedCancel(cancelText)) printf "%d:%s\n", FNR, $0
  } else if (line ~ /onCancel:[ \t]*[{]/) {
    cancelText = line
    sub(/^.*onCancel:[ \t]*[{]/, "", cancelText)
    cancelBody = upToClose(cancelText, 1)
    if (cancelBody == cancelText) {
      cancelling = 1
      cancelOpen = cancelText
      cancelClose = cancelText
      cancelDepth = 1 + gsub(/[{]/, "{", cancelOpen) - gsub(/[}]/, "}", cancelClose)
    }
    if (!allowedCancel(cancelBody)) printf "%d:%s\n", FNR, $0
  } else if (line ~ /(^|[^A-Za-z0-9_])onCancel[ \t]*:/) {
    printf "%d:%s\n", FNR, $0
  }
  if (inside) {
    branch = line
    if (branch ~ /[}]/) { sub(/[}].*$/, "", branch); inside = 0 }
    if (!allowedBranch(branch)) printf "%d:%s\n", FNR, $0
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
        if (!allowedBranch(body)) printf "%d:%s\n", FNR, $0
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
  hits=$(swift_statements "$root/$file" | awk "$program")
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
