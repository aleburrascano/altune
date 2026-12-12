#!/usr/bin/env bash
cd "$(dirname "$0")/../../../.." || exit 1
root=$PWD
check=$root/apps/api/checks/migration-safety.sh
fail=0

scratch=$(mktemp -d); trap 'rm -rf "$scratch"' EXIT
repo=$scratch/repo
mig=apps/api/migrations

OUT=""; CODE=0
run() { OUT=$(CHECK_ROOT=$repo CHECK_BASE=$base bash "$check" 2>&1); CODE=$?; }
check() {
  [ "$CODE" = "$1" ] || { echo "FAIL want $1 got $CODE: $2"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}
expect_out() {
  grep -qF -- "$1" <<<"$OUT" || { echo "FAIL output should mention '$1'"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}
add() { printf '%s\n' "$2" >"$repo/$mig/$1"; git -C "$repo" add -A && git -C "$repo" commit -qm "add $1"; }
reset_repo() { git -C "$repo" reset -q --hard "$base" && git -C "$repo" clean -qfd; }

git init -q "$repo" && git -C "$repo" config user.email t@t && git -C "$repo" config user.name t
mkdir -p "$repo/$mig" "$repo/scripts/check" "$repo/apps/api/scripts"
cp "$root/scripts/check/lib.sh" "$root/scripts/check/mise-run.sh" "$repo/scripts/check/"
cp "$root/apps/api/scripts/migration-banned.sh" "$repo/apps/api/scripts/"
cp "$root/mise.toml" "$repo/mise.toml"
cp "$root/apps/api/.squawk.toml" "$repo/apps/api/.squawk.toml"
printf "SET LOCAL lock_timeout = '5s';\nSET LOCAL statement_timeout = '60s';\nCREATE TABLE IF NOT EXISTS a (id integer PRIMARY KEY, n integer);\nCREATE INDEX idx_a_n ON a (n);\n" >"$repo/$mig/001_old.sql"
git -C "$repo" add -A && git -C "$repo" commit -qm base
base=$(git -C "$repo" rev-parse HEAD)

run
check 0 "an applied migration that breaks rules is not checked when nothing was added"

add 002_clean.sql "SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '60s';
ALTER TABLE a ADD COLUMN IF NOT EXISTS note text;"
run
check 0 "an added clean migration passes"
reset_repo

add 002_index.sql "SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '60s';
CREATE INDEX IF NOT EXISTS idx_a_note ON a (n);"
run
check 1 "an added CREATE INDEX without CONCURRENTLY on an existing table fails"
expect_out "require-concurrent-index-creation"
reset_repo

add 002_int.sql "SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '60s';
ALTER TABLE a ADD COLUMN IF NOT EXISTS count integer;"
run
check 1 "an added integer column fails prefer-bigint-over-int"
expect_out "prefer-bigint-over-int"
reset_repo

add 002_timeouts.sql "ALTER TABLE a ADD COLUMN IF NOT EXISTS note text;"
run
check 1 "an added migration without lock and statement timeouts fails"
expect_out "require-lock-timeout"
reset_repo

add 002_truncate.sql "SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '60s';
TRUNCATE a;"
run
check 1 "an added TRUNCATE fails"
expect_out "TRUNCATE"
reset_repo

add 002_do_block.sql "SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '60s';
DO \$\$ BEGIN ALTER TABLE a DROP COLUMN n; DROP TABLE b; END \$\$;"
run
check 1 "DDL hidden in a DO block fails"
expect_out "DO blocks are not allowed"
reset_repo

add 002_rls.sql "SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '60s';
CREATE TABLE IF NOT EXISTS b (id bigint PRIMARY KEY);
ALTER TABLE b ENABLE ROW LEVEL SECURITY;"
run
check 0 "a migration the runner wraps in a transaction needs no BEGIN of its own"
reset_repo

add 002_nested_begin.sql "BEGIN;
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '60s';
ALTER TABLE a ADD COLUMN IF NOT EXISTS note text;
COMMIT;"
run
check 1 "a BEGIN inside a file the runner already wraps fails"
expect_out "transaction"
reset_repo

add 002_concurrent.sql "SET lock_timeout = '5s';
SET statement_timeout = '10min';
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_a_note ON a (n);"
run
check 0 "a CONCURRENTLY index file runs in autocommit and passes without a transaction"
reset_repo

add 002_marker.sql "-- migrate:no-transaction
SET lock_timeout = '5s';
SET statement_timeout = '10min';
ALTER TABLE a ADD COLUMN IF NOT EXISTS note text;"
run
check 0 "a file the runner applies in autocommit by its marker is checked without a transaction"
reset_repo

add 002_marker_not_robust.sql "-- migrate:no-transaction
SET lock_timeout = '5s';
SET statement_timeout = '10min';
ALTER TABLE a ADD COLUMN note text;"
run
check 1 "a file the runner applies in autocommit by its marker is held to the rules that need no wrapping transaction"
expect_out "prefer-robust-stmts"
reset_repo

add 002_concurrent_no_timeouts.sql "CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_a_note ON a (n);"
run
check 1 "a CONCURRENTLY index file is still held to the timeout rules"
expect_out "require-lock-timeout"
reset_repo

add 002_contract_drop_note.sql "SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '60s';
ALTER TABLE a DROP COLUMN IF EXISTS n;"
run
check 1 "a contract migration is checked like any other and fails ban-drop-column"
expect_out "ban-drop-column"

exit "$fail"
