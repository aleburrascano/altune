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
  out=$(cd "${TEST_REPO:-.}" && FORGE="$work/forge" bash "$script" 1 2>&1); got=$?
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

PR_HEAD=$head
set_body $'## Review\n\nBLOCKING: 0\nVERDICT: approve'
t 1 "no HEAD line" "::error::.*no valid HEAD"
set_body $'## Review\n\nHEAD:\nVERDICT: approve'
t 1 "empty HEAD line" "::error::.*no valid HEAD"
set_body $'## Review\n\nHEAD: not-a-sha\nVERDICT: approve'
t 1 "garbled HEAD line" "::error::.*no valid HEAD: <sha> line \(found 'not-a-sha'\)"
set_body $'## Review\n\nHEAD:0123456\nVERDICT: approve'
t 1 "HEAD without a space" "::error::.*no valid HEAD"

TEST_REPO=$work/repo
export TEST_REPO
git init -q -b main "$TEST_REPO"
g() { git -C "$TEST_REPO" -c user.name=t -c user.email=t@t -c commit.gpgsign=false "$@"; }
commit() { printf '%s\n' "$2" > "$TEST_REPO/$1"; g add "$1"; g commit -q -m "$3"; }
seq 1 20 | sed 's/^/line /' > "$TEST_REPO/a.txt"
seq 1 20 | sed 's/^/row /' > "$TEST_REPO/b.txt"
g add a.txt b.txt
g commit -q -m base
g branch gitea-base-pure
g branch gitea-base-conflict

g checkout -q -b feature
sed -i 's/^line 3$/line 3 feature/' "$TEST_REPO/a.txt"
g commit -q -am "feature change"
reviewed=$(g rev-parse HEAD)

g checkout -q gitea-base-pure
commit c.txt "moved" "main moves, unrelated file"
commit d.txt "moved again" "main moves again"
g checkout -q -b rebased feature
g rebase -q gitea-base-pure
rebased=$(g rev-parse HEAD)
[ "$rebased" != "$reviewed" ] || { echo "FAIL setup: the rebase did not change the head"; fail=1; }

g checkout -q gitea-base-conflict
sed -i 's/^line 3$/line 3 main/' "$TEST_REPO/a.txt"
g commit -q -am "main edits the same line"
g checkout -q -b resolved feature
g rebase -q gitea-base-conflict >/dev/null 2>&1
sed -i "3s/.*/line 3 feature and main/" "$TEST_REPO/a.txt"
g add a.txt
GIT_EDITOR=true g rebase --continue >/dev/null 2>&1
resolved=$(g rev-parse HEAD)

g checkout -q -b extended rebased
commit e.txt "one more" "a commit after the review"
extended=$(g rev-parse HEAD)

g checkout -q -b edited rebased
sed -i 's/^row 5$/row 5 edited/' "$TEST_REPO/b.txt"
g commit -q -am "an edit after the rebase"
edited=$(g rev-parse HEAD)

g checkout -q -b spaced gitea-base-pure
sed -i 's/^line 3$/line 3 feature /' "$TEST_REPO/a.txt"
g commit -q -am "feature change, trailing space"
spaced=$(g rev-parse HEAD)

g checkout -q -b split feature~1
sed -i 's/^line 3$/line 3 feat/' "$TEST_REPO/a.txt"
g commit -q -am "first half"
sed -i 's/^line 3 feat$/line 3 feature/' "$TEST_REPO/a.txt"
g commit -q -am "second half"
split=$(g rev-parse HEAD)

g checkout -q gitea-base-pure
g checkout -q --detach
empty=$(g rev-parse HEAD)

export PR_BASE_REF=gitea-base-pure
set_body "$(review "$reviewed")"
PR_HEAD=$rebased
t 0 "a pure rebase" "same-patch: $reviewed and $rebased make the same change"
set_body "$(review "${reviewed:0:7}")"
t 0 "a pure rebase reviewed by short sha" "make the same change"
set_body "$(review "$reviewed")"
PR_HEAD=$split
t 0 "the same patch in two commits" "make the same change"
PR_HEAD=$extended
t 1 "a commit added after the review" "::error::the review covers $reviewed, but the PR head is $extended"
PR_HEAD=$edited
t 1 "an edit after the rebase" "is not the patch of"
PR_HEAD=$spaced
t 1 "a whitespace-only change after the review" "is not the patch of"
PR_HEAD=$empty
t 1 "a head with no change" "has no change against gitea-base-pure"

export PR_BASE_REF=gitea-base-conflict
PR_HEAD=$resolved
t 1 "a conflict resolution that changes the diff" "is not the patch of"
PR_HEAD=$rebased
t 1 "a head from another base is not the reviewed patch" "::error::the review covers $reviewed"

set_body "$(review "$other")"
PR_HEAD=$rebased
t 1 "a reviewed commit that is not in the repository" "not in this repository"
export PR_BASE_REF=gitea-base-pure
set_body "$(review "$reviewed" | awk '{sub(/approve$/, "request changes")} 1')"
t 1 "a rebase whose verdict is request changes" "ends with 'VERDICT: request changes'"
unset TEST_REPO PR_BASE_REF

[ "$fail" = 0 ] && echo "pr-reviewed-head tests ok"
exit $fail
