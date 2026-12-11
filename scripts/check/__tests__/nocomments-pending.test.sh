#!/usr/bin/env bash
cd "$(dirname "$0")/../../.." || exit 1
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

real=$(bash scripts/check/go-tool.sh nocomments) || { echo "FAIL could not build the nocomments tool"; exit 1; }

repo=$work/repo
git init -q -b main "$repo"
mkdir -p "$repo/scripts/check/checks" "$repo/apps/api"
cp scripts/check/lib.sh "$repo/scripts/check/lib.sh"
cp scripts/check/checks/nocomments-pending.sh "$repo/scripts/check/checks/nocomments-pending.sh"
printf '#!/usr/bin/env bash\necho %s\n' "$real" > "$repo/scripts/check/go-tool.sh"
g() { git -C "$repo" -c user.name=t -c user.email=t@t -c commit.gpgsign=false "$@"; }
put() { printf '%s\n' "${@:2}" > "$repo/$1"; }

put apps/api/.keep keep
put m.sh '#!/usr/bin/env bash' '# a comment already on main' 'echo main'
g add -A
g commit -q -m main
g update-ref refs/remotes/gitea/main HEAD

g checkout -q -b feature
put a.sh '#!/usr/bin/env bash' '# a comment from an earlier commit' 'echo a'
g add -A
g commit -q -m "earlier commit"
put b.txt unrelated
g add -A
g commit -q -m "unrelated change"

run_check() {
  (cd "$repo" && CHECK_ROOT=$repo CHECK_BASE=$(git rev-parse HEAD) bash scripts/check/checks/nocomments-pending.sh 2>&1)
}

t() {
  local want=$1 desc=$2 pat=$3
  out=$(run_check); got=$?
  [ "$got" = "$want" ] || { echo "FAIL want exit $want got $got: $desc"; awk '{print "    " $0}' <<<"$out"; fail=1; return; }
  if [ -n "$pat" ]; then
    grep -qE "$pat" <<<"$out" || { echo "FAIL output lacks /$pat/: $desc"; awk '{print "    " $0}' <<<"$out"; fail=1; }
  fi
}

(cd "$repo/apps/api" && "$real" diff HEAD >/dev/null 2>&1); head_only=$?
[ "$head_only" = 0 ] || { echo "FAIL setup: a diff against HEAD should miss the earlier commit's comment, got exit $head_only"; fail=1; }

t 1 "a comment from an earlier commit of the branch" "a\.sh:2"

put a.sh '#!/usr/bin/env bash' 'echo a'
g add -A
g commit -q -m "drop the comment"
t 0 "the comment is gone" "comment violations: 0"

put c.sh '#!/usr/bin/env bash' '# staged and not yet committed' 'echo c'
g add c.sh
t 1 "a staged comment" "c\.sh:2"
g rm -q -f --cached c.sh
rm -f "$repo/c.sh"

t 0 "a comment that is already on main is not the branch's" "comment violations: 0"

g update-ref -d refs/remotes/gitea/main
put a.sh '#!/usr/bin/env bash' '# comment again' 'echo a'
g add -A
g commit -q -m "comment again"
g update-ref refs/remotes/origin/main "$(g rev-parse main)"
t 1 "origin/main stands in when gitea/main is absent" "a\.sh:2"

g update-ref -d refs/remotes/origin/main
t 0 "no main ref: only the changes since HEAD are checked" "comment violations: 0"

[ "$fail" = 0 ] && echo "nocomments-pending tests ok"
exit $fail
