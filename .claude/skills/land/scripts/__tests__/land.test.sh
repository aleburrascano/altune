#!/usr/bin/env bash
set -uo pipefail

HERE=$(cd "$(dirname "$0")/.." && pwd)
FAILURES=0
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

fail() {
    printf 'FAIL: %s\n' "$1"
    FAILURES=$((FAILURES + 1))
}

expect() {
    if [ "$CODE" = "$1" ] && grep -q -- "$2" <<<"$OUT"; then
        return
    fi
    fail "$3, got $CODE: $OUT"
}

g() { git -C "$WORK/$1" -c user.email=t@t -c user.name=t "${@:2}"; }
commit() { printf '%s\n' "$3" >"$WORK/$1/$2"; g "$1" add "$2"; g "$1" commit -qm "$2: $3"; }
sync() { (cd "$WORK/$1" && bash "$HERE/sync.sh" 2>&1); }
TITLE='fix(land): a fine title'
body() { (cd "$WORK/dev" && bash "$HERE/pr-body.sh" "$WORK/summary.md" "$1" "$WORK/body.md" "$TITLE" 2>&1); }

cat >"$WORK/forge" <<'STUB'
#!/usr/bin/env bash
if [ "$1 $2" = "pr edit" ]; then [ -z "${FORGE_EDIT_FAILS:-}" ] || exit 1; printf '%s\n' "$*" >>"$FORGE_LOG"; exit 0; fi
if [ "$1 $2" = "issue list" ]; then [ -z "${FORGE_LIST_FAILS:-}" ] || exit 1; printf '%s\n' "${MAIN_RED_ISSUES:-[]}"; exit 0; fi
[ "$1 $2" = "issue view" ] || exit 1
jq -n --arg b "${ISSUE_BODY:-}" '{body:$b,labels:[]}'
STUB
chmod +x "$WORK/forge"
export FORGE="$WORK/forge" FORGE_LOG="$WORK/forge.log" LAND_PR_SHAPE="$HERE/../../../../scripts/check/pr-shape.sh"

git init -q --bare -b main "$WORK/remote.git"
git clone -q "$WORK/remote.git" "$WORK/up" 2>/dev/null
commit up shared.txt base
g up push -q origin HEAD:main
git clone -q -o gitea "$WORK/remote.git" "$WORK/dev"

OUT=$(sync dev); CODE=$?
expect 1 "on main" "sync on main should refuse"

g dev checkout -qb feat
commit dev feat.txt one
OUT=$(sync dev); CODE=$?
expect 0 "in sync with gitea/main" "a branch on top of main should be in sync"

printf 'dirty\n' >"$WORK/dev/feat.txt"
OUT=$(sync dev); CODE=$?
expect 1 "uncommitted" "a dirty tree should refuse"
g dev checkout -q -- feat.txt

commit up other.txt moved
g up push -q origin HEAD:main
OUT=$(cd "$WORK/dev" && GIT_COMMITTER_NAME='' bash "$HERE/sync.sh" 2>&1); CODE=$?
expect 1 "failed without a conflict and was aborted" "a rebase that fails for another reason should say so"
[ ! -d "$(g dev rev-parse --git-path rebase-merge)" ] || fail "a failed rebase should be aborted, not left in progress"
OUT=$(sync dev); CODE=$?
expect 0 "rebased onto gitea/main" "a branch behind main should rebase"
g dev merge-base --is-ancestor gitea/main HEAD || fail "after sync the branch should contain gitea/main"

commit up shared.txt upstream
g up push -q origin HEAD:main
commit dev shared.txt mine
OUT=$(sync dev); CODE=$?
expect 1 "conflicts in: shared.txt" "a conflicting rebase should name the file"
OUT=$(sync dev); CODE=$?
expect 1 "rebase is in progress" "sync during a stopped rebase should say to finish or abort it"
g dev rebase --abort
g dev reset -q --hard HEAD~1

head=$(g dev rev-parse HEAD)
fence='```'
printf 'Summary.\n\nCloses #1\n' >"$WORK/summary.md"
printf 'Report.\nHEAD: %s\nVERDICT: approve\n' "${head:0:9}" >"$WORK/good.md"

OUT=$(body "$WORK/good.md"); CODE=$?
expect 1 "push first" "an unpushed head should refuse"

g dev push -q gitea feat

OUT=$(body "$WORK/good.md"); CODE=$?
expect 0 "covers HEAD" "a report of the pushed head should pass"
[ "$(awk 'NF{v=$0} END{print v}' "$WORK/body.md")" = "VERDICT: approve" ] || fail "the body should end on the verdict: $(cat "$WORK/body.md")"
grep -q '^## Review$' "$WORK/body.md" || fail "the body should have a ## Review heading"
grep -q '^Closes #1$' "$WORK/body.md" || fail "the body should keep the summary"

printf 'Report.\nHEAD: 0000000\nVERDICT: approve\n' >"$WORK/stale.md"
OUT=$(body "$WORK/stale.md"); CODE=$?
expect 1 "review the new head" "a report of another head should refuse"

printf 'Report.\nHEAD: %s\nVERDICT: request changes\n' "$head" >"$WORK/red.md"
OUT=$(body "$WORK/red.md"); CODE=$?
expect 1 "not 'VERDICT: approve'" "a report without approve should refuse"

printf '%s\nHEAD: %s\nVERDICT: approve\n%s\n' "$fence" "$head" "$fence" >"$WORK/fenced.md"
OUT=$(body "$WORK/fenced.md"); CODE=$?
expect 1 "code fence" "a fenced report should refuse"

printf 'Report with no head line.\nVERDICT: approve\n' >"$WORK/nohead.md"
OUT=$(body "$WORK/nohead.md"); CODE=$?
expect 1 "no HEAD:" "a report with no HEAD: line should refuse"

printf 'Report.\n## Findings\nHEAD: %s\nVERDICT: approve\n' "$head" >"$WORK/heading.md"
OUT=$(body "$WORK/heading.md"); CODE=$?
expect 1 "'## ' heading" "a report with a ## heading should refuse"

printf 'Summary.\n\n## Review\n\nold\n' >"$WORK/summary.md"
OUT=$(body "$WORK/good.md"); CODE=$?
expect 1 "its own ## Review" "a summary with its own ## Review should refuse"

printf 'Summary of the change and why.\n\nCloses #1\n' >"$WORK/summary.md"
export ISSUE_BODY=$'## Goal\nx\n\n## Done when\n- [ ] it works\n'
rm -f "$WORK/body.md"
OUT=$(body "$WORK/good.md"); CODE=$?
expect 1 "DONE-WHEN" "a draft that closes a Done-when issue without DONE-WHEN lines should refuse"
[ ! -e "$WORK/body.md" ] || fail "a refused draft should leave no body file"

printf 'Summary of the change and why.\n\nCloses #1\nDONE-WHEN: it works → a::b\n' >"$WORK/summary.md"
export ISSUE_BODY=$'## Goal\nx\n\n## Done when\n- [x] it works\n'
OUT=$(body "$WORK/good.md"); CODE=$?
expect 0 "passes pr-shape" "a draft with DONE-WHEN lines should pass"
[ -s "$WORK/body.md" ] || fail "a passing draft should write the body file"
rm -f "$WORK/body.md"

export ISSUE_BODY=$'## Done when\n- [ ] it works\n- [x] tested\n'
printf 'Summary of the change and why.\n\nNeither closes: #1 has other rows.\nDONE-WHEN: it works → a::b\n' >"$WORK/summary.md"
OUT=$(body "$WORK/good.md"); CODE=$?
expect 1 "Refs #1" "a draft that closes an issue with unticked rows should refuse and suggest Refs"
[ ! -e "$WORK/body.md" ] || fail "a draft closing an issue with open rows should leave no body file"
printf 'Summary of the change and why.\n\nRefs #1\nDONE-WHEN: it works → a::b\n' >"$WORK/summary.md"
OUT=$(body "$WORK/good.md"); CODE=$?
expect 0 "passes pr-shape" "a draft that only refs an issue with unticked rows should pass"
rm -f "$WORK/body.md"

TITLE='Fix the queue'
OUT=$(body "$WORK/good.md"); CODE=$?
expect 1 "type(scope)" "a draft with a bad title should refuse"
TITLE='fix(land): a fine title'
unset ISSUE_BODY

OUT=$(LAND_PR_SHAPE="$WORK/missing.sh" body "$WORK/good.md"); CODE=$?
expect 2 "not found" "a missing pr-shape script should say so, not blame the PR"

OUT=$(cd "$WORK/dev" && bash "$HERE/pr-body.sh" only-one 2>&1); CODE=$?
expect 2 "usage" "a wrong argument count should exit 2"

printf 'Summary of the change and why.\n\nCloses #1\n' >"$WORK/summary.md"
export MAIN_RED_ISSUES='[{"number":77,"title":"main red: pr-checks failed on 0123456789ab"},{"number":5,"title":"something else"}]'
rm -f "$WORK/body.md"
OUT=$(body "$WORK/good.md"); CODE=$?
expect 1 "no PR opens until it is fixed" "a PR that does not close the main-red issue should not open while main is red"
grep -q "Closes #77" <<<"$OUT" || fail "the refusal should name the issue to close: $OUT"
[ ! -e "$WORK/body.md" ] || fail "a refused PR should leave no body file"

printf 'Summary of the change and why.\n\nCloses #1\nCloses #5\n' >"$WORK/summary.md"
OUT=$(body "$WORK/good.md"); CODE=$?
expect 1 "no PR opens until it is fixed" "closing an unrelated issue is not the fix"

printf 'Summary of the change and why.\n\nCloses #1\nFixes #770\n' >"$WORK/summary.md"
OUT=$(body "$WORK/good.md"); CODE=$?
expect 1 "no PR opens until it is fixed" "a longer issue number that starts like the red one is not the fix"

printf 'Summary of the change and why.\n\nCloses #77\n' >"$WORK/summary.md"
OUT=$(body "$WORK/good.md"); CODE=$?
expect 0 "this PR closes it, so it is the fix" "a PR that closes the main-red issue may open"

printf 'Summary of the change and why.\n\nCloses #1\n' >"$WORK/summary.md"
OUT=$(cd "$WORK/dev" && bash "$HERE/pr-body.sh" --before-push "$WORK/summary.md" "$WORK/good.md" "$WORK/body.md" "$TITLE" 2>&1); CODE=$?
expect 0 "passes pr-shape" "updating a PR that is already open is not blocked by a red main"

OUT=$(FORGE_LIST_FAILS=1 body "$WORK/good.md"); CODE=$?
expect 3 "whether main is red is unknown" "an unreadable issue list should refuse, not guess"
unset MAIN_RED_ISSUES
rm -f "$WORK/body.md"

update() { (cd "$WORK/dev" && bash "$HERE/update.sh" 7 "$WORK/summary.md" "$1" "$WORK/body.md" "$TITLE" 2>&1); }
remote_feat() { git -C "$WORK/remote.git" rev-parse feat; }
printf 'Summary of the change and why.\n\nCloses #1\n' >"$WORK/summary.md"
commit dev feat.txt two
head=$(g dev rev-parse HEAD)
printf 'Report.\nHEAD: %s\nVERDICT: approve\n' "${head:0:9}" >"$WORK/good.md"
before=$(remote_feat)
: >"$WORK/forge.log"

OUT=$(update "$WORK/stale.md"); CODE=$?
expect 1 "review the new head" "update with a report of another head should refuse"
[ "$(remote_feat)" = "$before" ] || fail "update should not push a head its report does not cover"
[ ! -s "$WORK/forge.log" ] || fail "update should not edit the PR when it refuses"

OUT=$(update "$WORK/red.md"); CODE=$?
expect 1 "not 'VERDICT: approve'" "update without approve should refuse before pushing"
[ "$(remote_feat)" = "$before" ] || fail "update should not push an unapproved head"

printf 'Summary.\n\n## Review\n\nold\n' >"$WORK/summary.md"
OUT=$(update "$WORK/good.md"); CODE=$?
expect 1 "its own ## Review" "update with a bad summary should refuse before pushing"
[ "$(remote_feat)" = "$before" ] || fail "update should not push when the body would fail its checks"
[ ! -s "$WORK/forge.log" ] || fail "update should not edit the PR when the body fails its checks"
printf 'Summary of the change and why.\n\nCloses #1\n' >"$WORK/summary.md"

OUT=$(FORGE_EDIT_FAILS=1 update "$WORK/good.md"); CODE=$?
expect 1 "run this script again" "update whose PR edit fails should say a rerun fixes it"
[ "$(remote_feat)" = "$head" ] || fail "update should have pushed before the failed edit"

OUT=$(update "$WORK/good.md"); CODE=$?
expect 0 "PR #7 now carries the review" "update with a report of HEAD should push and edit the PR"
[ "$(remote_feat)" = "$head" ] || fail "update should push HEAD, remote has $(remote_feat)"
grep -q "^pr edit 7 --title $TITLE --body-file $WORK/body.md$" "$WORK/forge.log" || fail "update should edit PR 7 with the body: $(cat "$WORK/forge.log")"

OUT=$(cd "$WORK/dev" && bash "$HERE/update.sh" x a b c d 2>&1); CODE=$?
expect 2 "usage" "update with a non-numeric PR should exit 2"

check_report() { (cd "$WORK/dev" && bash "$HERE/check-report.sh" "$1" 2>&1); }
OUT=$(check_report "$WORK/good.md"); CODE=$?
expect 0 "" "a report of HEAD should pass check-report"

commit up moved-on.txt main-moved
g up push -q origin HEAD:main
g dev fetch -q gitea
g dev rebase -q gitea/main
[ "$(g dev rev-parse HEAD)" != "$head" ] || fail "the rebase onto a moved main should change HEAD"
OUT=$(check_report "$WORK/good.md"); CODE=$?
expect 0 "" "a report of the pre-rebase head should pass when the rebase kept the patch"

commit dev feat.txt three
OUT=$(check_report "$WORK/good.md"); CODE=$?
expect 1 "review the new head" "a commit added after the rebase should need a new review"

[ "$FAILURES" = 0 ] || { echo "land: $FAILURES failure(s)"; exit 1; }
echo "land: all checks passed"
