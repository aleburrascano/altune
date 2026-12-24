#!/usr/bin/env bash
set -euo pipefail

usage="usage: search-shell-rules.sh [repo-root]   fails when a tracked .swift file in AltuneSearch/Shell holds a pure rule: a switch, a ternary, an else if, && or ||, a condition that joins two checks with a comma, or joins a test to a let self capture (guard let self, isAcquiring), a case pattern that binds nothing or matches a nested value, isEmpty, count or a first or last nil test in a condition, ?? that falls back to anything but a literal or a bare case, arithmetic other than += 1 and -= 1, a where clause, filter, sorted, reduce, drop, prefix, split, partition or removeAll with a closure, or a first, contains or index search, a closure passed to map, compactMap, flatMap or forEach, a property set to the bound value itself of an if let, on one line or several, a list of cases written out, an if whose body only returns, a property set in a one-line if (other than when !Task.isCancelled), a mutating call in a one-line if on a negation or a nil test, a property set, or mutated by set, insert, remove, removeAll, append, formUnion, subtract, removeValue or updateValue, in a multi-line if on a negation, == false, != true or != nil, a closure literal handed to any member call, trailing, in brackets or by a label such as by: or where:, or a key path, \\.x or \\Type.x, handed to any member call but map or flatMap, but the wiring calls run, read, write, saveAll, addTask, start (a poll) and loader (a detail page's Loader) (so any selection or test over a collection), Dictionary(grouping:) or count(where:), firstIndex, lastIndex, min() or max(), a comparison other than against nil, true or false, or a string literal other than \"\"; a guard is judged as one statement however its condition and else are laid out. Each statement is read whole, joined onto its first line while a ( or [ is open, however swift-format wraps it; a closure argument over several lines keeps one statement per line, so each if or guard in it is judged too. It cannot see a restore in the else of a positive if or in a guard's else, a restore by any other mutating method under == false, a restore under an if on a Bool named for failure, a search written by hand as a loop with if and break, a closure handed to a free function, a lookup table keyed by cases such as [.artist: 0], a first or last bound by guard let, a cap by a literal prefix(3), a string test by method such as hasPrefix in a condition, an in-place sort(), or a property set to a member of an if let's value, such as added.id, or to an inner if let's value, or a property set to a value a guard let bound; review catches those. Shell only wires parts and holds state; the rule goes to AltuneSearch/Core with a test. Exit 0 at zero violations, 1 on any, 2 when nothing could be checked"
[ $# -le 1 ] || { echo "$usage" >&2; exit 2; }

root=${1:-$(CDPATH='' cd -- "$(dirname "$0")/../../.." >/dev/null 2>&1 && pwd)}
git -C "$root" rev-parse --show-toplevel >/dev/null 2>&1 \
  || { echo "search-shell-rules: $root is not a git checkout, so nothing was checked" >&2; exit 2; }
. "$root/apps/ios/scripts/app.pin"
. "$(dirname "$0")/lib/swift-statements.sh"

shell_dir=$swift_app_dir/AltuneKit/Sources/AltuneSearch/Shell
mapfile -d '' -t files < <(git -C "$root" ls-files -z -- "$shell_dir/*.swift")
[ ${#files[@]} -gt 0 ] \
  || { echo "search-shell-rules: git tracks no .swift file under $shell_dir, so there is nothing to check" >&2; exit 2; }

line_program=$(cat <<'AWK'
function judge(line, here,    kind, plain, cmp, math, coalesce, exits, bound, at) {
  kind = ""
  plain = line
  gsub(/""/, "", plain)
  cmp = line
  gsub(/[A-Z][A-Za-z0-9_]*[ ]*==[ ]*[A-Z][A-Za-z0-9_.]*/, "", cmp)
  gsub(/(==|!=)[ ]*(nil|true|false)([^A-Za-z0-9_]|$)/, " ", cmp)
  gsub(/->/, "", cmp)
  math = line
  gsub(/->/, "", math)
  gsub(/[-+]= 1([^0-9]|$)/, " ", math)
  coalesce = line
  gsub(/[?][?][ ]*(\[\]|""|0|false|true|nil|\(\)|[.][a-z][A-Za-z0-9_]*)[ ]*([]),}]|$)/, " ", coalesce)
  exits = (line ~ /^[ \t]*guard[ \t]/ && line !~ /^[ \t]*guard[ \t]+(let|var|case)[ \t]/) || (line ~ /^[ \t]*if[ \t]/ && line !~ /^[ \t]*if[ \t]+(let|var|case)[ \t]/ && line ~ /[{][ \t]*return([ \t]|[}]|$)/)
  bound = ""
  if (match(line, /if let [A-Za-z_][A-Za-z0-9_]* = /)) {
    bound = substr(line, RSTART + 7, RLENGTH - 10)
    if (line !~ ("[{][ ]*[A-Za-z_.]+[ ]*=[ ]*" bound "[ ]*[}]")) bound = ""
  }
  if (line ~ /(^|[^A-Za-z0-9_])switch([^A-Za-z0-9_]|$)/) kind = "switch"
  else if (line ~ / [?] /) kind = "ternary"
  else if (line ~ /else[ ]+if([^A-Za-z0-9_]|$)/) kind = "else if"
  else if (line ~ /&&|[|][|]/) kind = "&& or ||"
  else if (plain ~ /"/) kind = "string literal"
  else if (cmp ~ /==|!=|<=|>=| < | > /) kind = "comparison"
  else if (coalesce ~ /[?][?]/) kind = "?? that falls back to a value, not a literal"
  else if (math ~ /[A-Za-z0-9_)\]] [-+*\/%] [A-Za-z0-9_(\[.]|[-+*\/%]= /) kind = "arithmetic"
  else if (line ~ /(^|[^A-Za-z0-9_.])(min|max)[(]/) kind = "arithmetic"
  else if (line ~ /[.](union|subtracting|intersection|symmetricDifference|formUnion|subtract|formIntersection|formSymmetricDifference|isSubset|isStrictSubset|isSuperset|isStrictSuperset|isDisjoint)[(]/) kind = "set algebra"
  else if (line ~ /[.]isEmpty([^A-Za-z0-9_]|$)/) kind = "a collection test"
  else if (line ~ /[.](first|last)[ ]*(==|!=)[ ]*nil([^A-Za-z0-9_]|$)/) kind = "a collection test"
  else if (line ~ /^[ \t]*(\}[ \t]*)?(for|catch|case|while)([ \t]|$)/ && line ~ /[ \t]where[ \t]/) kind = "where clause"
  else if (line ~ /[.](filter|sorted|reduce|allSatisfy)[ ]*[({]|[.](first|last|contains|firstIndex|lastIndex)[(]where|[.]contains[(]|[.](firstIndex|lastIndex)[(]|[.](min|max)[(][)]|[.](first|last|firstIndex|lastIndex|min|max)[ ]*[{][ ]*([$][0-9]|[A-Za-z_][A-Za-z0-9_, ]*[ ]in([ ]|$))|[.](drop|prefix)[(]while|[.](drop|prefix|split|partition|removeAll|trimmingPrefix)[ ]*[{]|[.](removeAll|split|trimmingPrefix)[(]where|[.](min|max)[(]by/) kind = "a selection over a collection"
  else if (line ~ /[.](map|compactMap|flatMap|forEach)[ ]*[{]/) kind = "a closure over a collection"
  else if (line ~ /(^|[^A-Za-z0-9_])Dictionary[ ]*[(][ ]*grouping:|(^|[^A-Za-z0-9_])count[ ]*[(][ ]*where:/) kind = "a grouping or count rule"
  else if (trailing(line) != "") kind = "a closure handed to " trailing(line) ", not one of the wiring calls run, read, write, saveAll, addTask, start or loader"
  else if (bound != "") kind = "precedence by if let"
  else if (checkGuard && (exits || (line ~ /^[ \t]*guard[ \t]/ && line !~ /^[ \t]*guard[ \t]+let[ \t]+self[ \t]/))) kind = "a start decision split across guards"
  else if (line ~ /^[ \t]*(guard|if)[ \t]/ && line ~ /[{][ \t]*return[ \t]+(true|false)[ \t]*[}]/) kind = "a Bool decided by an early return"
  else if (line ~ /[[][ \t]*[.][a-z][A-Za-z0-9_]*[ \t]*[],]/) kind = "a rule as a list of cases"
  else if (line ~ /^[ \t]*if[ \t]/ && line !~ /^[ \t]*if[ \t]+(let|var|case)[ \t]/ && line ~ /[{][ \t]*return([ \t][^}]*)?[}][ \t]*$/ && line !~ /return[ \t]+(true|false)[ \t]*[}]/) kind = "an early exit written as an if"
  else if (line ~ /^[ \t]*if[ \t]/ && line !~ /^[ \t]*if[ \t]+(let|var|case)[ \t]/ && line !~ /^[ \t]*if[ \t]+![ \t]*Task[.]isCancelled[ \t]*[{]/ && line ~ /[{][^}]*[^=!<>]=[^=][^}]*[}]/) kind = "state set by an if"
  else if (line ~ /^[ \t]*if[ \t]+(![ \t]*[A-Za-z_(]|[^{]*(==|!=)[ \t]*nil)/ && line !~ /^[ \t]*if[ \t]+(let|var|case)[ \t]/ && line !~ /Task[.]isCancelled/ && line ~ /[{][^}]*[.](set|insert|remove|removeAll|append|formUnion|subtract|removeValue|updateValue)[(][^}]*[}]/) kind = "state set by an if"
  at = here
  if (kind == "a start decision split across guards") at = guardLine
  if (kind != "") printf "%d: %s: %s\n", at, kind, line
  if (line ~ /^[ \t]*$/) return
  checkGuard = exits && line ~ /[}][ \t]*$/
  if (checkGuard) guardLine = here
}
function trailing(line,    text, name, rest, depth, i, c, control, handed, keyed, before) {
  control = line ~ /^[ \t]*([}][ \t]*)?(if|while|guard|for|else|switch|case|repeat|do|catch)([ \t]|[{]|$)/
  text = line
  gsub(/"[^"]*"/, "\"\"", text)
  while (match(text, /[.][A-Za-z_][A-Za-z0-9_]*/)) {
    name = substr(text, RSTART + 1, RLENGTH - 1)
    rest = substr(text, RSTART + RLENGTH)
    text = rest
    sub(/^[ \t]+/, "", rest)
    handed = 0
    keyed = 0
    if (substr(rest, 1, 1) == "(") {
      depth = 0
      for (i = 1; i <= length(rest); i++) {
        c = substr(rest, i, 1)
        if (c == "(") depth++
        if (c == ")") depth--
        if (c == "{") handed = 1
        if (c == "\\" && substr(rest, i + 1, 1) ~ /[.A-Z]/ && depth == 1) {
          before = substr(rest, 1, i - 1)
          sub(/[ \t]+$/, "", before)
          if (before ~ /([(,]|[A-Za-z_][A-Za-z0-9_]*:)$/) keyed = 1
        }
        if (depth == 0) break
      }
      if (handed && name !~ /^(run|read|write|saveAll|addTask|start|loader)$/) return name
      if (keyed && name !~ /^(run|read|write|saveAll|addTask|start|loader|map|flatMap)$/) return name
      if (depth != 0) return ""
      rest = substr(rest, i + 1)
      sub(/^[ \t]+/, "", rest)
    }
    if (!control && substr(rest, 1, 1) == "{" && name !~ /^(run|read|write|saveAll|addTask|start|loader)$/) return name
  }
  return ""
}
function braces(text,    o, c) {
  o = gsub(/[{]/, "{", text)
  c = gsub(/[}]/, "}", text)
  return o - c
}
{
  if (joining) {
    joined = joined " " $0
    sub(/^[ \t]+/, "", joined)
    if (joined ~ /(^|[ \t])else[ \t]*[{]/ && braces(joined) <= 0) {
      joining = 0
      judge(guardText " " joined, joinStart)
    }
    next
  }
  if ($0 ~ /^[ \t]*guard([ \t]|$)/ && !($0 ~ /[ \t]else[ \t]*[{]/ && braces($0) <= 0)) {
    joining = 1
    joinStart = FNR
    guardText = $0
    joined = ""
    next
  }
  if (negIf) {
    if (!negFlagged && ($0 ~ /(^|[^=!<>])=([^=]|$)/ || $0 ~ /[.](set|insert|remove|removeAll|append|formUnion|subtract|removeValue|updateValue)[(]/)) {
      printf "%d: state set by an if: %s\n", negStart, negText
      negFlagged = 1
    }
    negDepth += braces($0)
    if (negDepth <= 0) negIf = 0
  } else if (($0 ~ /^[ \t]*if[ \t]+![ \t]*[A-Za-z_(]/ || $0 ~ /^[ \t]*if[ \t][^{]*(==[ \t]*false|!=[ \t]*true|!=[ \t]*nil)[ \t]*[{]/) && $0 !~ /Task[.]isCancelled/ && $0 !~ /(let|var|case)[ \t]/ && braces($0) > 0) {
    negIf = 1; negFlagged = 0; negStart = FNR; negText = $0; negDepth = braces($0)
  }
  if (letIf) {
    if (!letFlagged && $0 ~ ("^[ \t]*(self[.])?[A-Za-z_][A-Za-z0-9_.]*[ \t]*=[ \t]*" letBound "[ \t]*$")) {
      printf "%d: precedence by if let: %s\n", letStart, letText
      letFlagged = 1
    }
    letDepth += braces($0)
    if (letDepth <= 0) letIf = 0
  } else if ($0 ~ /^[ \t]*if[ \t]+let[ \t]+[A-Za-z_][A-Za-z0-9_]*([ \t]*=[^{]*)?[ \t]*[{][ \t]*$/) {
    letBound = $0
    sub(/^[ \t]*if[ \t]+let[ \t]+/, "", letBound)
    sub(/[^A-Za-z0-9_].*$/, "", letBound)
    letIf = 1; letFlagged = 0; letStart = FNR; letText = $0; letDepth = braces($0)
  }
  judge($0, FNR)
}
END { if (joining) judge(guardText " " joined, joinStart) }
AWK
)

condition_program=$(cat <<'AWK'
function trim(text) {
  sub(/^[ \t]+/, "", text)
  sub(/[ \t]+$/, "", text)
  return text
}
function judge(part,    pattern, binds, members) {
  part = trim(part)
  if (part ~ /^case[ \t]/) {
    pattern = part
    sub(/[ \t]=[ \t].*$/, "", pattern)
    binds = pattern ~ /(^|[^A-Za-z0-9_])(let|var)[ \t]/
    gsub(/(let|var)[ \t]+[A-Za-z_][A-Za-z0-9_]*/, "", pattern)
    members = gsub(/[.][A-Za-z_]/, "", pattern)
    if (!binds || members > 1) caseRule = 1
    return
  }
  if (part ~ /^(let|var)[ \t]+self([ \t]*=[ \t]*self)?$/) { bindings++; return }
  if (part ~ /^(let|var)[ \t]/) return
  if (part ~ /isEmpty|[.]count([^A-Za-z0-9_]|$)/) collection = 1
  checks++
}
function finish(    i, c, depth, part) {
  text = trim(text)
  sub(/[ \t]else$/, "", text)
  checks = 0
  bindings = 0
  caseRule = 0
  collection = 0
  depth = 0
  part = ""
  for (i = 1; i <= length(text); i++) {
    c = substr(text, i, 1)
    if (c == "(" || c == "[" || c == "{") depth++
    if (c == ")" || c == "]" || c == "}") depth--
    if (c == "," && depth == 0) {
      judge(part)
      part = ""
    } else {
      part = part c
    }
  }
  judge(part)
  if (caseRule) printf "%d: case pattern that decides: %s\n", start, first
  else if (checks > 1 || (bindings > 0 && checks > 0)) printf "%d: comma-joined condition: %s\n", start, first
  else if (collection) printf "%d: collection test in a condition: %s\n", start, first
  collecting = 0
}
{
  line = $0
  if (!collecting) {
    if (line !~ /^[ \t]*(\}[ \t]*else[ \t]+)?(if|guard|while)([ \t]|$)/) next
    if (line ~ /^[ \t]*while[ \t]+[A-Za-z_][A-Za-z0-9_]*:/) next
    collecting = 1
    start = FNR
    first = line
    text = ""
    depth = 0
    sub(/^[ \t]*(\}[ \t]*else[ \t]+)?(if|guard|while)/, "", line)
  }
  for (i = 1; i <= length(line); i++) {
    c = substr(line, i, 1)
    if (c == "{" && depth == 0) {
      finish()
      next
    }
    if (c == "(" || c == "[" || c == "{") depth++
    if (c == ")" || c == "]" || c == "}") depth--
    text = text c
  }
  text = text " "
}
AWK
)

found=0
for file in "${files[@]}"; do
  [ -f "$root/$file" ] || continue
  hits=$(swift_statements "$root/$file" | awk "$line_program")
  conditions=$(swift_statements "$root/$file" | awk "$condition_program")
  hits=$(printf '%s\n%s\n' "$hits" "$conditions" | sed '/^$/d')
  if [ -n "$hits" ]; then
    while IFS= read -r line; do
      echo "search-shell-rules: $file:${line}"
      found=$((found + 1))
    done <<<"$hits"
  fi
done

if [ "$found" -gt 0 ]; then
  echo "search-shell-rules: $found rule(s) in Shell; move each to AltuneSearch/Core with a test and call it from Shell" >&2
  exit 1
fi
echo "search-shell-rules: no rule in ${#files[@]} Shell files"
