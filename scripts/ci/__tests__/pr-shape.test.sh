#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/pr-shape.sh
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

cat > "$work/forge" <<'STUB'
#!/usr/bin/env bash
case "$1 $2" in
  "pr view") jq -n --arg t "${PR_TITLE:-fix(app): a fine title}" --arg b "$PR_BODY" --arg a "${PR_AUTHOR:-aleburrascano}" '{author:{login:$a},title:$t,body:$b,additions:10,deletions:0,files:[{path:"README.md"}]}' ;;
  "issue view") [ -n "${ISSUE_FAIL:-}" ] && exit 1; jq -n --arg b "$ISSUE_BODY" --arg l "$ISSUE_LABELS" '{body:$b,labels:($l|split(",")|map(select(.!="")|{name:.}))}' ;;
esac
STUB
chmod +x "$work/forge"

withDone=$'## Goal\nx\n\n## Done when\n- [x] it works\n\n## Verify\ny'
openRows=$'## Goal\nx\n\n## Done when\n- [ ] it works\n- [x] tested\n\n## Verify\ny'
noDone=$'## Goal\nx\n\n## Done when\nnothing yet\n\n## Verify\n- not a bullet of done-when'
longBody=$'This PR explains the change thoroughly.\nCloses #7'

show() { printf '    %s\n' "${out//$'\n'/$'\n'    }"; }

t() {
  local want=$1 desc=$2 pat=$3
  out=$(FORGE="$work/forge" bash "$script" 1 2>&1); got=$?
  [ "$got" = "$want" ] || { echo "FAIL want exit $want got $got: $desc"; show; fail=1; return; }
  if [ -n "$pat" ]; then
    grep -qE "$pat" <<<"$out" || { echo "FAIL output lacks /$pat/: $desc"; show; fail=1; }
  fi
}

export ISSUE_BODY=$noDone ISSUE_LABELS="" ISSUE_FAIL="" PR_BODY=$longBody
t 0 "no labels, no bullets" "pr-shape: 0 note"
ISSUE_LABELS="risk"
t 1 "risk without Coverage" "::error::.*Coverage"
ISSUE_LABELS="complexity:deep"
t 1 "complexity:deep without Coverage" "::error::.*Coverage"
PR_BODY=$'This PR explains the change thoroughly.\nCloses #7\n\n## Coverage\nall'
t 0 "Coverage present" "pr-shape: 0 note"
ISSUE_LABELS="band:now"
PR_BODY=$longBody
t 0 "unrelated label" "pr-shape: 0 note"

ISSUE_BODY=$withDone ISSUE_LABELS=""
t 1 "Done-when bullet without DONE-WHEN line" "::error::.*DONE-WHEN"
PR_BODY=$'This PR explains the change thoroughly.\nCloses #7\nDONE-WHEN: it works → a::b'
t 0 "DONE-WHEN line present" "pr-shape: 0 note"
PR_BODY=$longBody ISSUE_BODY=$noDone
t 0 "no Done-when bullet" "pr-shape: 0 note"

ISSUE_LABELS="risk" ISSUE_BODY=$withDone PR_BODY=$'This PR explains the change thoroughly.\nFixes #7'
t 1 "both missing reports an error" "pr-shape: 0 note"

PR_BODY=$'A body long enough to pass the length check.'
t 0 "no Closes link warns and passes" "::warning::.*Closes"
PR_BODY=$longBody ISSUE_FAIL=1
t 1 "issue read failure fails closed for a closing reference" "::error::.*could not read issue #7"
ISSUE_FAIL=""

ISSUE_BODY=$openRows
PR_BODY=$'This PR explains the change thoroughly.\nNeither closes: #7 has other rows.'
t 1 "a mid-sentence closes: #7 fails on open rows" "::error::.*#7.*1 unticked"
PR_BODY=$'This PR explains the change thoroughly.\nRefs #7 and nothing else.'
t 0 "Refs #7 passes on open rows" "::warning::.*No Closes #N"
ISSUE_BODY=$noDone

PR_BODY=$'short\nCloses #7' ISSUE_LABELS="" ISSUE_BODY=$noDone
t 0 "existing short-body warning still passes" "::warning::.*little or no description"

export PR_AUTHOR=lane-bot; ISSUE_BODY=$withDone ISSUE_LABELS="risk" PR_BODY=$longBody
t 0 "a factory PR missing DONE-WHEN and Coverage warns and passes" "::warning::.*DONE-WHEN"
PR_AUTHOR=""

ISSUE_BODY=$noDone ISSUE_LABELS=""
export PR_TITLE="Fix the queue"
t 1 "a title without type(scope) fails" "::error::.*type\(scope\)"
PR_TITLE="fix: no scope"
t 1 "a title without a scope fails" "::error::.*type\(scope\)"
PR_TITLE="refactor(sweep): clear MOCK in Banner.test.tsx"
t 0 "a factory sweep title passes" "pr-shape: 0 note"
PR_TITLE=""

repo=$work/repo
git init -q -b main "$repo"
git -C "$repo" -c user.email=t@t -c user.name=t commit -q --allow-empty -m base
git -C "$repo" checkout -qb topic
printf 'x\n' >"$repo/a.txt"
git -C "$repo" add a.txt
git -C "$repo" -c user.email=t@t -c user.name=t commit -qm change

td() {
  local want=$1 desc=$2 pat=$3 title=${4:-fix(app): a fine title}
  printf '%s\n' "$PR_BODY" >"$work/body.md"
  out=$(cd "$repo" && FORGE="$work/forge" bash "$script" --draft "$title" "$work/body.md" main 2>&1); got=$?
  [ "$got" = "$want" ] || { echo "FAIL draft want exit $want got $got: $desc"; show; fail=1; return; }
  grep -qE "$pat" <<<"$out" || { echo "FAIL draft output lacks /$pat/: $desc"; show; fail=1; }
}

ISSUE_BODY=$withDone ISSUE_LABELS="" PR_BODY=$longBody
td 1 "draft: Done-when bullet without DONE-WHEN line" "::error::.*DONE-WHEN"
PR_BODY=$'This PR explains the change thoroughly.\nCloses #7\nDONE-WHEN: it works → a::b'
td 0 "draft: DONE-WHEN line present" "pr-shape: 0 note\(s\) on the draft"
ISSUE_LABELS="risk" PR_BODY=$longBody ISSUE_BODY=$noDone
td 1 "draft: risk without Coverage" "::error::.*Coverage"
ISSUE_LABELS="" ISSUE_BODY=$noDone
td 1 "draft: a bad title fails" "::error::.*type\(scope\)" "Fix the queue"
td 0 "draft: a clean draft passes" "pr-shape: 0 note"

out=$(cd "$repo" && FORGE="$work/forge" bash "$script" --draft only-one 2>&1); got=$?
[ "$got" = 2 ] || { echo "FAIL draft with missing arguments should exit 2, got $got"; fail=1; }
out=$(cd "$repo" && FORGE="$work/forge" bash "$script" --draft t "$work/missing.md" main 2>&1); got=$?
[ "$got" = 2 ] || { echo "FAIL draft with an unreadable body should exit 2, got $got"; fail=1; }
out=$(FORGE="$work/forge" bash "$script" 2>&1); got=$?
[ "$got" = 2 ] || { echo "FAIL no arguments should exit 2, got $got"; fail=1; }

[ "$fail" = 0 ] && echo "pr-shape tests ok"
exit $fail
