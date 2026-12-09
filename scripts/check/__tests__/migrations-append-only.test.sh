#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/migrations-append-only.sh
fail=0

scratch=$(mktemp -d); trap 'rm -rf "$scratch"' EXIT
repo=$scratch/repo
mig=apps/api/migrations

OUT=""; CODE=0
run() { OUT=$(cd "$repo" && bash "$script" "$base" 2>&1); CODE=$?; }
check() {
  [ "$CODE" = "$1" ] || { echo "FAIL want $1 got $CODE: $2"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}
expect_out() {
  grep -qF -- "$1" <<<"$OUT" || { echo "FAIL output should mention '$1'"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}
reset_repo() { git -C "$repo" reset -q --hard "$base" && git -C "$repo" clean -qfd; }

git init -q "$repo" && git -C "$repo" config user.email t@t && git -C "$repo" config user.name t
mkdir -p "$repo/$mig"
printf 'CREATE TABLE IF NOT EXISTS a (id bigint PRIMARY KEY);\n' >"$repo/$mig/001_a.sql"
printf 'CREATE TABLE IF NOT EXISTS b (id bigint PRIMARY KEY, note text, more text);\n' >"$repo/$mig/002_b.sql"
printf 'x\n' >"$repo/README.md"
git -C "$repo" add -A && git -C "$repo" commit -qm base
base=$(git -C "$repo" rev-parse HEAD)

run
check 0 "no change passes"

printf 'ALTER TABLE a ADD COLUMN IF NOT EXISTS n text;\n' >"$repo/$mig/003_more.sql"
git -C "$repo" add -A && git -C "$repo" commit -qm add
run
check 0 "adding a migration passes"
reset_repo

printf 'CREATE TABLE IF NOT EXISTS a (id bigint PRIMARY KEY, extra text);\n' >"$repo/$mig/001_a.sql"
git -C "$repo" commit -qam modify
run
check 1 "modifying an applied migration fails"
expect_out "001_a.sql was modified: applied migrations are history; write a new migration"
reset_repo

git -C "$repo" mv "$mig/002_b.sql" "$mig/002_renamed.sql"
git -C "$repo" commit -qm rename
run
check 1 "renaming an applied migration fails"
expect_out "002_b.sql was renamed to $mig/002_renamed.sql"
reset_repo

git -C "$repo" rm -q "$mig/001_a.sql"
git -C "$repo" commit -qm delete
run
check 1 "deleting an applied migration fails"
expect_out "001_a.sql was deleted: applied migrations are history; write a new migration"
reset_repo

printf 'changed\n' >"$repo/README.md"
git -C "$repo" commit -qam readme
run
check 0 "a change outside the migrations folder passes"
reset_repo

printf 'ALTER TABLE a ADD COLUMN IF NOT EXISTS n text;\n' >"$repo/$mig/001_a.sql"
run
check 1 "an uncommitted edit to an applied migration fails"
reset_repo

OUT=$(cd "$repo" && bash "$script" 2>&1); CODE=$?
check 2 "no argument is a usage error"
OUT=$(cd "$repo" && bash "$script" deadbeef 2>&1); CODE=$?
check 2 "an unknown base is a usage error"

exit "$fail"
