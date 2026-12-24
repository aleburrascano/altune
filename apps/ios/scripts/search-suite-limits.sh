#!/usr/bin/env bash
set -euo pipefail

usage="usage: search-suite-limits.sh [repo-root]   fails when an @Suite attribute in a tracked .swift file under AltuneKit/Tests/AltuneSearchTests has no .timeLimit( inside its own parentheses, wherever its title and traits are laid out, or when a type declared at the start of a line holds @Test members with no @Suite on it, or an extension holds @Test members for a type no @Suite there declares. Without a limit a test that never ends holds the whole run until it is killed, and the run reports nothing. Brackets inside a one-line string are not counted; a title written as a multi-line string literal is not read, and swift-format never writes one there. Exit 0 at zero violations, 1 on any, 2 when nothing could be checked"
[ $# -le 1 ] || { echo "$usage" >&2; exit 2; }

root=${1:-$(CDPATH='' cd -- "$(dirname "$0")/../../.." >/dev/null 2>&1 && pwd)}
git -C "$root" rev-parse --show-toplevel >/dev/null 2>&1 \
  || { echo "search-suite-limits: $root is not a git checkout, so nothing was checked" >&2; exit 2; }
. "$root/apps/ios/scripts/app.pin"

tests=$swift_app_dir/AltuneKit/Tests/AltuneSearchTests
mapfile -d '' -t tracked < <(git -C "$root" ls-files -z -- "$tests/*.swift")
files=()
for file in "${tracked[@]}"; do
  [ -f "$root/$file" ] && files+=("$root/$file")
done
[ ${#files[@]} -gt 0 ] \
  || { echo "search-suite-limits: git tracks no .swift file under $tests, so there is nothing to check" >&2; exit 2; }

program=$(cat <<'AWK'
function depth(text,    copy, opens) {
  copy = text
  gsub(/"([^"\\]|\\.)*"/, "\"\"", copy)
  opens = gsub(/[(]/, "", copy)
  return opens - gsub(/[)]/, "", copy)
}
function where(line,    path) {
  path = FILENAME
  sub("^" prefix, "", path)
  return path ":" line
}
function judgeSuite() {
  collecting = 0
  suites++
  if (suiteText !~ /[.]timeLimit[(]/) printf "%s: an @Suite with no .timeLimit(\n", where(suiteLine)
}
FNR == 1 { if (collecting) judgeSuite(); typeName = ""; pending = 0 }
collecting {
  suiteText = suiteText " " $0
  level += depth($0)
  if (level <= 0) judgeSuite()
  next
}
/^@Suite/ {
  pending = 1
  suiteLine = FNR
  suiteText = $0
  if ($0 ~ /^@Suite[(]/) {
    level = depth($0)
    if (level > 0) { collecting = 1; next }
  }
  judgeSuite()
  next
}
/^@/ { next }
/^((public|private|fileprivate|internal|package) )?(final )?(struct|class|actor|enum) [A-Za-z_][A-Za-z0-9_]*/ {
  typeName = $0
  sub(/^((public|private|fileprivate|internal|package) )?(final )?(struct|class|actor|enum) /, "", typeName)
  sub(/[^A-Za-z0-9_].*$/, "", typeName)
  isExtension = 0
  isSuite = pending
  if (pending) declared[typeName] = 1
  typeLine = FNR
  told = 0
  pending = 0
  next
}
/^extension [A-Za-z_][A-Za-z0-9_]*/ {
  typeName = $0
  sub(/^extension /, "", typeName)
  sub(/[^A-Za-z0-9_].*$/, "", typeName)
  isExtension = 1
  typeLine = FNR
  told = 0
  pending = 0
  next
}
/^[}]/ { typeName = ""; next }
/^[^ \t]/ { pending = 0 }
typeName != "" && !told && /^[ \t]+@Test/ {
  told = 1
  if (isExtension) extensions[++extensionCount] = where(typeLine) "\t" typeName
  else if (!isSuite) printf "%s: %s holds @Test members and has no @Suite\n", where(typeLine), typeName
}
END {
  if (collecting) judgeSuite()
  for (i = 1; i <= extensionCount; i++) {
    split(extensions[i], parts, "\t")
    if (!(parts[2] in declared))
      printf "%s: an extension holds @Test members for %s, which no @Suite declares\n", parts[1], parts[2]
  }
  printf "suites %d\n", suites
}
AWK
)

out=$(awk -v prefix="$root/" "$program" "${files[@]}")
suites=$(sed -n 's/^suites //p' <<<"$out")
hits=$(grep -v '^suites ' <<<"$out" || true)
[ "${suites:-0}" -gt 0 ] \
  || { echo "search-suite-limits: no @Suite in ${#files[@]} Swift files under $tests, so nothing was checked" >&2; exit 2; }

if [ -n "$hits" ]; then
  while IFS= read -r line; do
    echo "search-suite-limits: $line"
  done <<<"$hits"
  echo "search-suite-limits: $(grep -c . <<<"$hits") suite(s) can hold the run forever; give each @Suite .timeLimit(.minutes(1)) and each type with @Test members an @Suite" >&2
  exit 1
fi
echo "search-suite-limits: every one of $suites suites in ${#files[@]} Swift files has a time limit"
