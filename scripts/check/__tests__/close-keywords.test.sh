#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/close-keywords.sh
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
issues=$work/issues
mkdir "$issues"

cat > "$work/forge" <<'STUB'
#!/usr/bin/env bash
[ "$1 $2" = "issue view" ] || exit 1
[ -r "$ISSUES_DIR/$3.md" ] || exit 1
jq -n --rawfile b "$ISSUES_DIR/$3.md" '{body:$b}'
STUB
chmod +x "$work/forge"

cat > "$issues/3717.md" <<'ISSUE'
## Done when
- [ ] one
- [ ] two
- [ ] three
- [ ] four
- [ ] five
- [ ] six
- [x] seven
ISSUE
cat > "$issues/4130.md" <<'ISSUE'
## Done when
- [x] one
- [x] two
ISSUE
cat > "$issues/5000.md" <<'ISSUE'
Prose only, no rows.
ISSUE

export FORGE="$work/forge" ISSUES_DIR="$issues"
title='fix(x): a title'

t() {
  local want=$1 desc=$2 body=$3 pat=$4
  out=$(bash "$script" "$title" <<<"$body" 2>&1); got=$?
  [ "$got" = "$want" ] || { echo "FAIL want exit $want got $got: $desc"; printf '    %s\n' "$out"; fail=1; return; }
  if [ -n "$pat" ]; then
    grep -qE "$pat" <<<"$out" || { echo "FAIL output lacks /$pat/: $desc"; printf '    %s\n' "$out"; fail=1; }
  fi
}

form() {
  local tmpl=$1
  t 1 "open rows fail: $tmpl" "Body. ${tmpl//@N/3717}" "::error::PR closes issue #3717 with '.*#3717', but #3717 still has 6 unticked .*Refs #3717"
  t 0 "ticked issue passes: $tmpl" "Body. ${tmpl//@N/4130}" "has no unticked rows"
}

form 'Closes #@N'
form 'closes #@N'
form 'CLOSES #@N'
form 'closes: #@N'
form 'Closes: #@N'
form 'Fixes #@N'
form 'fixes #@N'
form 'Fixed #@N'
form 'Resolved #@N'
form 'Closed #@N'
form '(closes #@N)'
form 'Neither closes: #@N has other rows'
form 'This also fixes: #@N, and more.'

t 0 "Refs never fails" "Refs #3717 and #4130." ""
t 0 "Refs with a colon never fails" "Refs: #3717" ""
t 0 "a keyword inside a word does not close" "xcloses #3717" ""
t 0 "a double space does not close, as in Gitea" "closes  #3717" ""
t 1 "a keyword after other words is found mid-sentence" "We closes #3717" "::error::.*#3717"
t 0 "a cross-repo reference warns and is not read" "closes: altune/altune#3717" "::warning::.*altune/altune#3717"

body=$'Refs #3717 and #4130. Neither closes: #3717 has other rows.'
t 1 "the PR body from #4158 closes #3717 through 'closes: #3717'" "$body" "::error::.*#3717"

body='Fixes #3717 and also closes #3717 again.'
out=$(bash "$script" "$title" <<<"$body" 2>&1); got=$?
[ "$got" = 1 ] || { echo "FAIL duplicate phrases should still fail, got $got"; fail=1; }
[ "$(grep -c '::error::' <<<"$out")" = 1 ] || { echo "FAIL one issue should give one error, got: $out"; fail=1; }

body='Closes #4130 and closes #3717.'
t 1 "a passing issue beside a failing one still fails and names the failing one" "$body" "::error::.*#3717"
t 1 "two closing words separated by one space both count" "Closes #4130 closes #3717" "::error::.*#3717"
t 1 "a closing word right after another keeps its own issue" "Closes #4130 Fixes #3717" "::error::.*#3717"
t 0 "a ticked issue alone passes" "Closes #4130" "has no unticked rows"
t 0 "an issue with no rows passes" "Closes #5000" "has no unticked rows"

t 0 "no closing reference is silent" "Just a description." ""
out=$(bash "$script" "Closes #3717" <<<"Plain body." 2>&1); got=$?
[ "$got" = 1 ] || { echo "FAIL a closing title should fail, got $got: $out"; fail=1; }

t 1 "an issue that cannot be read fails" "Closes #9999" "::error::close-keywords could not read issue #9999"

out=$(bash "$script" --numbers "Fixes #12" <<<"Closes #7, resolves #12 and refs #99." 2>&1); got=$?
[ "$got" = 0 ] && [ "$out" = $'7\n12' ] || { echo "FAIL --numbers should print the closed numbers once each, got $got: $out"; fail=1; }
out=$(bash "$script" --numbers "Refs #5" <<<"Nothing closes here." 2>&1); got=$?
[ "$got" = 0 ] && [ -z "$out" ] || { echo "FAIL --numbers with no closing reference should print nothing, got $got: $out"; fail=1; }

out=$(bash "$script" 2>&1 </dev/null); got=$?
[ "$got" = 2 ] || { echo "FAIL no arguments should exit 2, got $got"; fail=1; }

[ "$fail" = 0 ] && echo "close-keywords tests ok"
exit $fail
