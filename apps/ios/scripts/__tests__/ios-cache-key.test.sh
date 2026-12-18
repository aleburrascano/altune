#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../../../.." || exit 1
workflow=$PWD/.github/workflows/pr-checks.yml
changes=$PWD/scripts/check/changes.sh
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

expand() {
  local re='^(.*)\(([^()]*)\)(.*)$' s=$1
  if [[ $s =~ $re ]]; then
    local pre=${BASH_REMATCH[1]} alts=${BASH_REMATCH[2]} post=${BASH_REMATCH[3]} alt
    local -a parts=()
    local rest=$alts
    while [[ $rest == *'|'* ]]; do
      parts+=("${rest%%|*}")
      rest=${rest#*|}
    done
    parts+=("$rest")
    for alt in "${parts[@]}"; do
      expand "$pre$alt$post"
    done
  else
    printf '%s\n' "$s"
  fi
}

ios_line=$(grep -F "flag ios '" "$changes" || true)
[ -n "$ios_line" ] || { echo "FAIL changes.sh has no iOS path filter"; exit 1; }
pattern=${ios_line#*\'}
pattern=${pattern%%\'*}
body=${pattern#'^('}
body=${body%')'}

listed=()
while IFS= read -r p; do
  p=${p%/}
  p=${p//'\.'/.}
  if [ -z "$p" ]; then fail "changes.sh has an empty alternative in the iOS path filter"; continue; fi
  if grep -qE '[][()*+?{}^$|\\]' <<<"$p"; then
    fail "changes.sh lists $p for the iOS job, which is not a literal path this test can compare"
    continue
  fi
  listed+=("$p")
done < <(expand "$body" | tr '|' '\n' | sort -u)
[ "${#listed[@]}" -gt 0 ] || fail "changes.sh lists no paths for the iOS job"

outside=$(sed -n 's|.*path = "\{0,1\}\.\./\.\./\([^";]*\)"\{0,1\};.*|\1|p' "$PWD/apps/ios/Altune.xcodeproj/project.pbxproj" | sort -u)
[ -n "$outside" ] || fail "project.pbxproj names no folder outside apps/ios, so this test cannot compare them"
while IFS= read -r p; do
  [ -n "$p" ] || continue
  grep -qE "$pattern" <<<"$p/any-file" || fail "project.pbxproj builds from $p, and a change there does not turn on the iOS job in scripts/check/changes.sh"
done <<<"$outside"

key=$(grep -F 'key: ios-build-' "$workflow" || true)
[ -n "$key" ] || fail "pr-checks.yml has no ios-build cache key"
args=${key#*hashFiles(}
args=${args%%)*}
covered=()
while IFS= read -r a; do
  [ -n "$a" ] || continue
  if [[ $a == !* ]]; then continue; fi
  a=${a%'/**'}
  covered+=("$a")
done < <(tr ',' '\n' <<<"$args" | tr -d " '")

missing=$(comm -23 <(printf '%s\n' "${listed[@]}" | sort -u) <(printf '%s\n' "${covered[@]}" | sort -u))
while IFS= read -r p; do
  [ -n "$p" ] || continue
  fail "the ios-build cache key does not hash $p, which scripts/check/changes.sh lists for the iOS job, so a change there can reuse a stale build"
done <<<"$missing"

[ "$failures" = 0 ] || { echo "ios-cache-key tests: $failures failed"; exit 1; }
echo "ios-cache-key tests ok"
