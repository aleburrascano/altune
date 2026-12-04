#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/pr-reviewed-head.sh
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

cat > "$work/forge" <<'STUB'
#!/usr/bin/env bash
[ -n "${FORGE_FAIL:-}" ] && exit 1
case "$1 $2" in
  "pr view") jq -n --arg b "$PR_BODY" --arg h "${PR_HEAD-}" '{body:$b,headRefOid:$h}' ;;
esac
STUB
chmod +x "$work/forge"

head=0123456789abcdef0123456789abcdef01234567
other=fedcba9876543210fedcba9876543210fedcba98
review() { printf '## Review\n\nHEAD: %s\nBLOCKING: 0\nNOTES: 0\nVERDICT: approve\n' "$1"; }
set_body() { PR_BODY=$1; export PR_BODY; }

t() {
  local want=$1 desc=$2 pat=$3
  out=$(FORGE="$work/forge" bash "$script" 1 2>&1); got=$?
  [ "$got" = "$want" ] || { echo "FAIL want exit $want got $got: $desc"; awk '{print "    " $0}' <<<"$out"; fail=1; return; }
  if [ -n "$pat" ]; then
    grep -qE "$pat" <<<"$out" || { echo "FAIL output lacks /$pat/: $desc"; awk '{print "    " $0}' <<<"$out"; fail=1; }
  fi
}

export PR_HEAD=$head
set_body "$(review "$head")"
t 0 "head matches" "pr-reviewed-head: the review covers PR #1's head $head"

set_body "$(review "$other")"
t 1 "head differs" "::error::the review covers $other, but the PR head is $head: run the review skill on the new head and update the PR body\."

set_body $'## Goal\nno review here\n\n## Verify\nnone'
t 1 "no Review section" "::error::.*no ## Review section"

set_body "$(review "$head" | awk '{sub(/approve$/, "request changes")} 1')"
t 1 "verdict is request changes" "::error::.*ends with 'VERDICT: request changes'"

set_body "$(review "${head:0:7}")"
t 0 "a short sha that matches" "pr-reviewed-head: the review covers"

set_body "$(review "${head:0:6}")"
t 1 "a sha shorter than 7 characters" "::error::.*no valid HEAD"

set_body "$(printf '## Review\n\nHEAD: %s\nHEAD: %s\nVERDICT: approve\n' "$head" "$other")"
t 1 "the last HEAD line decides" "::error::the review covers $other"

set_body "$(printf '## Review\r\n\r\nHEAD: %s\r\nVERDICT: approve\r\n' "$head")"
t 0 "CRLF line endings" "pr-reviewed-head: the review covers"

set_body "$(review "$head")"
export FORGE_FAIL=1
t 1 "forge cannot read the PR" "::error::.*could not read PR #1"
unset FORGE_FAIL

PR_HEAD=
export PR_HEAD
t 1 "forge gives no head commit" "::error::.*no head commit"

[ "$fail" = 0 ] && echo "pr-reviewed-head tests ok"
exit $fail
