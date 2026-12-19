#!/usr/bin/env bash
set -euo pipefail

usage="usage: search-busy-buttons.sh [repo-root]   fails when an ActionButton, JourneyActionButton or IconButton in the search screens or the shared components starts a write or read (its action holds Task {, await or SaveTaps., itself or in the function it names) and carries no .disabled( other than .disabled(false) in its modifier chain, or when an onRetry: closure or function starts work without load, reload, retry or retryLoad, which show loading in place of the button, so a second press while the first runs could send it again. Exit 0 at zero violations, 1 on any, 2 when nothing could be checked"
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
function works(text) {
  return text ~ /Task[ ]*[{]|(^|[^A-Za-z0-9_])await[ ]|SaveTaps[.]/
}
function showsLoading(text) {
  return text ~ /await[ ]+[A-Za-z0-9_.?]*(load|reload|retry|retryLoad)[(][)]/
}
function count(text, chars,    copy) {
  copy = text
  return gsub(chars, "", copy)
}
function judgeRetry(text, at, shown) {
  if (works(text) && !showsLoading(text))
    printf "%d: a retry that shows no loading, so its button stays while it runs: %s\n", at, shown
}
FNR == NR {
  line = $0
  if (match(line, /(let|var)[ ]+[A-Za-z_][A-Za-z0-9_]*[ ]*:[^=]*->/)) {
    name = substr(line, RSTART, RLENGTH)
    sub(/^(let|var)[ ]+/, "", name)
    sub(/[ ]*:.*$/, "", name)
    passed[name] = 1
  }
  if (!grabbing && match(line, /func [A-Za-z_][A-Za-z0-9_]*[(]/)) {
    grabbing = 1
    fname = substr(line, RSTART + 5, RLENGTH - 6)
    body[fname] = ""
    flevel = 0
    risen = 0
  }
  if (grabbing) {
    body[fname] = body[fname] " " line
    flevel += count(line, "[{]") - count(line, "[}]")
    if (flevel > 0) risen = 1
    if (risen && flevel <= 0) grabbing = 0
  }
  next
}
function finish() {
  if (open && busy && !disabled) printf "%d: %s\n", start, first
  open = 0
}
{
  line = $0
  if (retrying) {
    rtext = rtext " " line
    rlevel += count(line, "[{]") - count(line, "[}]")
    if (rlevel <= 0) { judgeRetry(rtext, rstart, rfirst); retrying = 0 }
  } else if (line ~ /onRetry:[ ]*[{]/) {
    rtext = line
    sub(/^.*onRetry:[ ]*/, "", rtext)
    rlevel = count(rtext, "[{]") - count(rtext, "[}]")
    rstart = FNR; rfirst = line
    if (rlevel <= 0) judgeRetry(rtext, rstart, rfirst)
    else retrying = 1
  } else if (match(line, /onRetry:[ ]*[A-Za-z_][A-Za-z0-9_]*/) && line !~ /(let|var)[ ]+onRetry|onRetry:[ ]*@/) {
    name = substr(line, RSTART, RLENGTH)
    sub(/^onRetry:[ ]*/, "", name)
    if (name in body) judgeRetry(body[name], FNR, line)
    else if (!(name in passed)) printf "%d: a retry passed by a name this file does not define: %s\n", FNR, line
  }
  if (open && chain) {
    if (line ~ /^[ \t]*[.]/) {
      if (line ~ /[.]disabled[(]/ && line !~ /[.]disabled[(][ ]*false[ ]*[)]/) disabled = 1
      next
    }
    finish()
  }
  if (!open && line ~ /(^|[^A-Za-z0-9_])(ActionButton|JourneyActionButton|IconButton)[ ]*[(]/) {
    open = 1; chain = 0; busy = 0; disabled = 0; level = 0; start = FNR; first = line
    sub(/^.*(ActionButton|JourneyActionButton|IconButton)[ ]*/, "", line)
  }
  if (open && !chain) {
    if (works(line)) busy = 1
    if (match(line, /perform:[ ]*[A-Za-z_][A-Za-z0-9_]*/)) {
      name = substr(line, RSTART, RLENGTH)
      sub(/^perform:[ ]*/, "", name)
      if (name in body) { if (works(body[name])) busy = 1 }
      else if (!(name in passed)) busy = 1
    }
    level += count(line, "[({]") - count(line, "[)}]")
    if (level <= 0) chain = 1
  }
}
END { if (open) finish() }
AWK
)

found=0
for file in "${files[@]}"; do
  [ -f "$root/$file" ] || continue
  hits=$(awk "$program" "$root/$file" "$root/$file")
  if [ -n "$hits" ]; then
    while IFS= read -r line; do
      echo "search-busy-buttons: $file:${line}"
      found=$((found + 1))
    done <<<"$hits"
  fi
done

if [ "$found" -gt 0 ]; then
  echo "search-busy-buttons: $found button(s) or retries can be pressed again while they run; bind each to the model value that is true while its write and read run, or retry with a call that shows loading" >&2
  exit 1
fi
echo "search-busy-buttons: every working button in ${#files[@]} Swift files is disabled while it runs"
