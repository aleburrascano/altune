#!/usr/bin/env bash
set -euo pipefail

usage="usage: search-ordered-reads.sh [repo-root]   fails when a tracked .swift file in AltuneSearch/Shell calls a server's read (search, suggest, history, unreleased, albumTracks, relatedTracks, artistContent, artistUnreleased, libraryTracks, releaseYear, guestArtists, list) outside its one home: a Loader's fetch closure, a ReadQueue's run { } block, or a function that issues a read ticket, either directly or through private functions only called from there. So every list a page reads lands in the order it was asked. Exit 0 at zero violations, 1 on any, 2 when nothing could be checked"
[ $# -le 1 ] || { echo "$usage" >&2; exit 2; }

root=${1:-$(CDPATH='' cd -- "$(dirname "$0")/../../.." >/dev/null 2>&1 && pwd)}
git -C "$root" rev-parse --show-toplevel >/dev/null 2>&1 \
  || { echo "search-ordered-reads: $root is not a git checkout, so nothing was checked" >&2; exit 2; }
. "$root/apps/ios/scripts/app.pin"

shell_dir=$swift_app_dir/AltuneKit/Sources/AltuneSearch/Shell
mapfile -d '' -t files < <(git -C "$root" ls-files -z -- "$shell_dir/*.swift")
[ ${#files[@]} -gt 0 ] \
  || { echo "search-ordered-reads: git tracks no .swift file under $shell_dir, so there is nothing to check" >&2; exit 2; }

program=$(cat <<'AWK'
FNR == NR {
  if (match($0, /func [A-Za-z_][A-Za-z0-9_]*/)) declared[substr($0, RSTART + 5, RLENGTH - 5)] = 1
  next
}
{
  line = $0
  opens = (line ~ /[A-Za-z]*[Rr]eads[.]run[ ]*[{]/ || line ~ /(^|[^A-Za-z0-9_])Loader[ ]*[(]/)
  here = (rsp > 0) || opens
  isDecl = match(line, /func [A-Za-z_][A-Za-z0-9_]*/)
  if (isDecl) {
    name = substr(line, RSTART + 5, RLENGTH - 5)
    while (fsp > 0 && !fopen[fsp]) fsp--
    fsp++; fname[fsp] = name; fdepth[fsp] = depth; fopen[fsp] = 0
  }
  cur = (fsp > 0) ? fname[fsp] : ""
  if (cur != "" && line ~ /[Tt]ickets[.]issue[(]/) root[cur] = 1
  rest = line
  if (isDecl) sub(/func [A-Za-z_][A-Za-z0-9_]*/, "", rest)
  for (n in declared) {
    if (rest ~ ("(^|[^A-Za-z0-9_.])" n "[(]") || rest ~ ("self[?]?[.]" n "[(]")) {
      nc++; callee[nc] = n; caller[nc] = cur; direct[nc] = here
    }
  }
  if (line ~ /(^|[^A-Za-z0-9_])(search|detail|favorites)[.](search|suggest|history|unreleased|albumTracks|relatedTracks|artistContent|artistUnreleased|libraryTracks|releaseYear|guestArtists|list)[(]/) {
    np++; pline[np] = FNR; ptext[np] = line; pfunc[np] = cur; pdirect[np] = here
  }
  if (opens) { rsp++; rdepth[rsp] = depth; rparen[rsp] = paren; risen[rsp] = 0 }
  o = gsub(/[{]/, "{", line); c = gsub(/[}]/, "}", line)
  po = gsub(/[(]/, "(", line); pc = gsub(/[)]/, ")", line)
  depth += o - c
  paren += po - pc
  if (rsp > 0 && depth > rdepth[rsp]) risen[rsp] = 1
  while (rsp > 0 && risen[rsp] && depth <= rdepth[rsp]) rsp--
  if (rsp > 0 && !risen[rsp] && paren <= rparen[rsp]) rsp--
  if (fsp > 0 && depth > fdepth[fsp]) fopen[fsp] = 1
  while (fsp > 0 && fopen[fsp] && depth <= fdepth[fsp]) fsp--
}
END {
  changed = 1
  while (changed) {
    changed = 0
    for (f in declared) {
      if (f in turn) continue
      if (f in root) { turn[f] = 1; changed = 1; continue }
      total = 0; ok = 1
      for (i = 1; i <= nc; i++) if (callee[i] == f) {
        total++
        if (!direct[i] && !(caller[i] in turn)) ok = 0
      }
      if (total > 0 && ok) { turn[f] = 1; changed = 1 }
    }
  }
  for (i = 1; i <= np; i++) if (!pdirect[i] && !(pfunc[i] in turn)) printf "%d: %s\n", pline[i], ptext[i]
}
AWK
)

found=0
for file in "${files[@]}"; do
  [ -f "$root/$file" ] || continue
  hits=$(awk "$program" "$root/$file" "$root/$file")
  if [ -n "$hits" ]; then
    while IFS= read -r line; do
      echo "search-ordered-reads: $file:${line}"
      found=$((found + 1))
    done <<<"$hits"
  fi
done

if [ "$found" -gt 0 ]; then
  echo "search-ordered-reads: $found server read(s) outside a Loader, a ReadQueue turn or a read ticket; run each through one so the lists land in the order asked" >&2
  exit 1
fi
echo "search-ordered-reads: every server read in ${#files[@]} Shell files runs in its turn"
