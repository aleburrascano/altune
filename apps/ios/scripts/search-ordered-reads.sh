#!/usr/bin/env bash
set -euo pipefail

usage="usage: search-ordered-reads.sh [repo-root]   fails when a tracked .swift file in AltuneSearch/Shell calls a server's read, through any name that holds the server (search, suggest, history, unreleased, albumTracks, relatedTracks, artistContent, artistUnreleased, libraryTracks, releaseYear, guestArtists, list) outside its one home: a Loader's fetch closure, a ReadQueue's run { } block, or a function that issues a read ticket, either directly or through private functions only called from there; or when a file declares more than one ReadQueue, or runs a read on a queue it does not declare, so each list has one line of reads; or when a server write (favourites add or remove, addTrack, retryDownload, record, clearHistory, reportWrongAlbum) runs inside a Task block, so it can land after its mark; or when a function takes its ticket's stamp after a server read, made there or in a function it called first, so the stamp comes after the answer; or when a tracked .swift file in AltuneKit/Sources declares a let or var of type Writing, so a write token outlives its write. The compiler holds the rest: only ReadQueue.swift can build a ReadAsked or a Writing, and every server write takes a Writing. So every list a page reads lands in the order it was asked. Exit 0 at zero violations, 1 on any, 2 when nothing could be checked"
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
  if (match($0, /(let|var)[ ]+[A-Za-z_][A-Za-z0-9_]*[ ]*(=[ ]*ReadQueue[(]|:[ ]*ReadQueue([^A-Za-z0-9_]|$))/)) {
    q = substr($0, RSTART, RLENGTH)
    sub(/^(let|var)[ ]+/, "", q)
    sub(/[ ]*[=:].*$/, "", q)
    if (!(q in queue)) { queues++; queue[q] = 1; qline[queues] = FNR; qtext[queues] = $0 }
  }
  next
}
{
  line = $0
  opens = (line ~ /[A-Za-z]*[Rr]eads[.]run[ ]*[{]/ || line ~ /(^|[^A-Za-z0-9_])Loader[ ]*[(]/)
  if (match(line, /[A-Za-z_][A-Za-z0-9_]*[.]run[ ]*[{(]/)) {
    r = substr(line, RSTART, RLENGTH)
    sub(/[.]run.*$/, "", r)
    if (r ~ /[Rr]eads$/ && !(r in queue)) printf "%d: a read queue this file does not own: %s\n", FNR, line
  }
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
      nc++; callee[nc] = n; caller[nc] = cur; direct[nc] = here; cline[nc] = FNR
    }
  }
  probe = line
  gsub(/self[?]?[.]/, "", probe)
  if (probe ~ /[A-Za-z_][A-Za-z0-9_]*[?]?[.](search|suggest|history|unreleased|albumTracks|relatedTracks|artistContent|artistUnreleased|libraryTracks|releaseYear|guestArtists|list)[(]/) {
    np++; pline[np] = FNR; ptext[np] = line; pfunc[np] = cur; pdirect[np] = here
    if (cur != "") reading[cur] = 1
  }
  if (cur != "" && line ~ /[.]issue[(]asking:/) { ni++; iline[ni] = FNR; ifunc[ni] = cur; itext[ni] = line }
  if (line ~ /(^|[^A-Za-z0-9_])Task([.]detached)?[ ]*([(][^()]*[)])?[ ]*[{]/) { tsp++; tdepth[tsp] = depth }
  if (tsp > 0 && (probe ~ /favorites[?]?[.](add|remove)[(]/ || probe ~ /[.](addTrack|retryDownload|clearHistory|reportWrongAlbum)[(]/ || probe ~ /[.]record[(]query:/)) printf "%d: a server write fired in a Task, so it can land after its mark: %s\n", FNR, line
  if (opens) { rsp++; rdepth[rsp] = depth; rparen[rsp] = paren; risen[rsp] = 0 }
  o = gsub(/[{]/, "{", line); c = gsub(/[}]/, "}", line)
  po = gsub(/[(]/, "(", line); pc = gsub(/[)]/, ")", line)
  depth += o - c
  paren += po - pc
  if (rsp > 0 && depth > rdepth[rsp]) risen[rsp] = 1
  while (tsp > 0 && depth <= tdepth[tsp]) tsp--
  while (rsp > 0 && risen[rsp] && depth <= rdepth[rsp]) rsp--
  if (rsp > 0 && !risen[rsp] && paren <= rparen[rsp]) rsp--
  if (fsp > 0 && depth > fdepth[fsp]) fopen[fsp] = 1
  while (fsp > 0 && fopen[fsp] && depth <= fdepth[fsp]) fsp--
}
END {
  if (queues > 1) for (i = 1; i <= queues; i++) printf "%d: one of %d read queues in one file, so its lists are written from two lines: %s\n", qline[i], queues, qtext[i]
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
  changed = 1
  while (changed) {
    changed = 0
    for (i = 1; i <= nc; i++) if (caller[i] != "" && reading[callee[i]] && !reading[caller[i]]) { reading[caller[i]] = 1; changed = 1 }
  }
  for (k = 1; k <= ni; k++) {
    late = 0
    for (i = 1; i <= np; i++) if (pfunc[i] == ifunc[k] && pline[i] < iline[k]) late = 1
    for (i = 1; i <= nc; i++) if (caller[i] == ifunc[k] && cline[i] < iline[k] && reading[callee[i]]) late = 1
    if (late) printf "%d: a read stamped after its answer: %s\n", iline[k], itext[k]
  }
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

mapfile -d '' -t sources < <(git -C "$root" ls-files -z -- "$swift_app_dir/AltuneKit/Sources/*.swift")
for file in "${sources[@]}"; do
  [ -f "$root/$file" ] || continue
  while IFS=: read -r number text; do
    [ -n "$number" ] || continue
    echo "search-ordered-reads: $file:$number: a write token kept in a let or var, so it outlives its write: $text"
    found=$((found + 1))
  done < <(grep -nE '(let|var)[ ]+[A-Za-z_][A-Za-z0-9_]*[ ]*:[ ]*[[(]?[ ]*Writing([^A-Za-z0-9_]|$)' "$root/$file" || true)
done

if [ "$found" -gt 0 ]; then
  echo "search-ordered-reads: $found server read(s), write(s) or token(s) out of order; run each read through a Loader, a ReadQueue turn or a read ticket stamped first, and each write inside its WriteMarks write, so the lists land in the order asked" >&2
  exit 1
fi
echo "search-ordered-reads: every server read in ${#files[@]} Shell files runs in its turn"
