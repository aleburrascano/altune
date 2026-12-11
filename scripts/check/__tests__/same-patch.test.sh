#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/same-patch.sh
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
repo=$work/repo
git init -q -b main "$repo"
g() { git -C "$repo" -c user.name=t -c user.email=t@t -c commit.gpgsign=false "$@"; }
lines() { seq 1 20 | sed "s/^/$1 /" > "$repo/$2"; }

lines line a.txt
g add a.txt
g commit -q -m base
g branch moved
g branch conflict

g checkout -q -b feature
sed -i 's/^line 3$/line 3 feature/' "$repo/a.txt"
g commit -q -am "feature change"
reviewed=$(g rev-parse HEAD)

g checkout -q moved
lines row b.txt
g add b.txt
g commit -q -m "main moves"
g checkout -q -b rebased feature
g rebase -q moved
rebased=$(g rev-parse HEAD)

g checkout -q conflict
sed -i 's/^line 3$/line 3 main/' "$repo/a.txt"
g commit -q -am "main edits the same line"
g checkout -q -b resolved feature
g rebase -q conflict >/dev/null 2>&1
sed -i "3s/.*/line 3 both/" "$repo/a.txt"
g add a.txt
GIT_EDITOR=true g rebase --continue >/dev/null 2>&1
resolved=$(g rev-parse HEAD)

g checkout -q -b extended rebased
lines more c.txt
g add c.txt
g commit -q -m "after the review"
extended=$(g rev-parse HEAD)

g checkout -q -b spaced moved
sed -i 's/^line 3$/line 3 feature /' "$repo/a.txt"
g commit -q -am "feature change, trailing space"
spaced=$(g rev-parse HEAD)

t() {
  local want=$1 desc=$2 pat=$3
  shift 3
  out=$(cd "$repo" && bash "$script" "$@" 2>&1); got=$?
  [ "$got" = "$want" ] || { echo "FAIL want exit $want got $got: $desc"; awk '{print "    " $0}' <<<"$out"; fail=1; return; }
  grep -qE "$pat" <<<"$out" || { echo "FAIL output lacks /$pat/: $desc"; awk '{print "    " $0}' <<<"$out"; fail=1; }
}

t 0 "a pure rebase" "make the same change" moved "$reviewed" "$rebased"
t 0 "the same commit twice" "make the same change" moved "$rebased" "$rebased"
t 1 "a conflict resolution that changes the diff" "is not the patch of" conflict "$reviewed" "$resolved"
t 1 "a commit added after the rebase" "is not the patch of" moved "$reviewed" "$extended"
t 1 "a whitespace-only difference" "is not the patch of" moved "$reviewed" "$spaced"
t 1 "no change against the base" "has no change" moved moved "$rebased"
t 1 "a base that is not a commit" "not a commit here" nope "$reviewed" "$rebased"
t 1 "a commit that does not exist" "could not diff" moved "$reviewed" 0000000000000000000000000000000000000000
t 2 "no arguments" "usage"

[ "$fail" = 0 ] && echo "same-patch tests ok"
exit $fail
