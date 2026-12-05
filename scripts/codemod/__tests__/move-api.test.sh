#!/usr/bin/env bash
set -uo pipefail

script=$(cd "$(dirname "$0")/.." && pwd)/move-api.sh
parent=$(mktemp -d)
trap 'rm -rf "$parent"' EXIT
FAILURES=0

name=go-api
old=services/$name
mod=altune/$name

fail() {
    printf 'FAIL: %s\n      %s\n' "$CASE" "$1"
    FAILURES=$((FAILURES + 1))
}

write() {
    mkdir -p "$(dirname "$1")"
    cat >"$1"
}

commit() {
    git add -A
    git -c user.email=t@example.com -c user.name=t commit -q -m "$1"
}

make_repo() {
    REPO=$(mktemp -d -p "$parent")
    cd "$REPO" || exit 1
    git init -q -b main
    write "$old/go.mod" <<EOF
module $mod

go 1.21
EOF
    write "$old/internal/CLAUDE.md" <<<"@README.md"
    write "$old/internal/README.md" <<<"internal holds every module"
    write "$old/internal/shared/clock/clock.go" <<<$'package clock\n\nfunc Now() int { return 1 }'
    write "$old/internal/search/search.go" <<EOF
package search

import (
	"$mod/internal/shared/clock"
)

// Door reads internal/shared/clock, see $old/internal/search.
func Door() int { return clock.Now() }

const Path = "$mod/internal/search"
EOF
    write "$old/internal/search/search_test.go" <<EOF
package search_test

import (
	"testing"

	"$mod/internal/search"
)

func TestDoor(t *testing.T) { _ = search.Door() }
EOF
    write "$old/cmd/api/main.go" <<EOF
package main

import (
	"$mod/internal/search"
	"$mod/internal/shared/clock"
)

func main() { _ = search.Door() + clock.Now() }
EOF
    write "$old/deploy/release.sh" <<<"cd $old && bash deploy/staging.sh"
    write .github/workflows/ci.yml <<<"working-directory: $old"
    write docs/guide.md <<<"Modules sit in internal/search and internal/shared/clock under $old."
    write docs/design-review/dated.md <<<"the old layout was $old/internal/search"
    commit base
}

run() {
    out=$(bash "$script" "$@" 2>&1)
    RC=$?
}

CASE="a dirty tree fails loudly and changes nothing"
make_repo
echo scratch >untracked.txt
before=$(git status --porcelain | sort | tr '\n' '|')
run
[ "$RC" = 1 ] || fail "expected exit 1, got $RC: $out"
grep -q 'not clean' <<<"$out" || fail "the message should say the tree is not clean: $out"
[ -d "$old" ] && [ ! -e apps ] || fail "a refused run must leave the folders alone"
[ "$(git status --porcelain | sort | tr '\n' '|')" = "$before" ] || fail "a refused run changed the tree"

CASE="a services folder with another tracked folder is refused"
make_repo
write services/other/file.txt <<<"x"
commit other
run
[ "$RC" = 1 ] || fail "expected exit 1, got $RC: $out"
grep -q 'services/ holds more than' <<<"$out" || fail "the message should name services/: $out"
[ -d "$old" ] || fail "a refused run must leave the folders alone"

CASE="a feature whose name matches a folder beside internal is refused"
make_repo
write "$old/internal/cmd/cmd.go" <<<"package cmd"
commit clash
run
[ "$RC" = 1 ] || fail "expected exit 1, got $RC: $out"
grep -q 'cannot move up beside it' <<<"$out" || fail "the message should name the clash: $out"

CASE="a clean tree is moved, rewritten and builds"
make_repo
run
[ "$RC" = 0 ] || fail "expected exit 0, got $RC: $out"
[ -f apps/api/search/search.go ] && [ -f apps/api/shared/clock/clock.go ] || fail "features should sit at apps/api/<feature>"
[ ! -e apps/api/internal ] && [ ! -e services ] || fail "the outer internal/ and services/ should be gone"
[ "$(cat apps/api/CLAUDE.md)" = "@README.md" ] || fail "the module CLAUDE.md should come from internal/"
[ ! -e apps/api/README.md ] || fail "the internal README has no home and should be dropped"
grep -qx 'module altune/api' apps/api/go.mod || fail "go.mod should name altune/api: $(cat apps/api/go.mod)"
grep -q '"altune/api/shared/clock"' apps/api/search/search.go || fail "the import should be rewritten: $(cat apps/api/search/search.go)"
grep -q 'const Path = "altune/api/search"' apps/api/search/search.go || fail "a string literal should be rewritten"
grep -q 'Door reads shared/clock, see apps/api/search' apps/api/search/search.go || fail "a comment should be rewritten: $(cat apps/api/search/search.go)"
grep -q 'cd apps/api && bash' apps/api/deploy/release.sh || fail "a script should be rewritten"
grep -q 'working-directory: apps/api' .github/workflows/ci.yml || fail "a workflow should be rewritten"
grep -q 'sit in search and shared/clock under apps/api' docs/guide.md || fail "a doc should be rewritten: $(cat docs/guide.md)"
grep -q "$old/internal/search" docs/design-review/dated.md || fail "a dated design review must stay as written"
[ -z "$(git diff --name-only)" ] || fail "everything should be staged: $(git diff --name-only)"

CASE="a second run is a no-op"
before=$(git write-tree)
run
[ "$RC" = 0 ] || fail "expected exit 0, got $RC: $out"
grep -q 'already moved' <<<"$out" || fail "the message should say it is already moved: $out"
[ "$(git write-tree)" = "$before" ] && [ -z "$(git diff --name-only)" ] || fail "a second run changed the tree"

CASE="a path added after the move is rewritten by a rerun on a committed tree"
commit moved
write docs/late.md <<<"run bash $old/deploy/release.sh"
commit late
run
[ "$RC" = 0 ] || fail "expected exit 0, got $RC: $out"
grep -q 'bash apps/api/deploy/release.sh' docs/late.md || fail "the late path should be rewritten: $(cat docs/late.md)"

[ "$FAILURES" = 0 ] || { echo "move-api.test.sh: $FAILURES failure(s)"; exit 1; }
echo "move-api.test.sh: all cases passed"
