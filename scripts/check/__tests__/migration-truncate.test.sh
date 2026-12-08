#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/migration-truncate.sh
fail=0

scratch=$(mktemp -d); trap 'rm -rf "$scratch"' EXIT

OUT=""; CODE=0
run() { OUT=$(bash "$script" "$@" 2>&1); CODE=$?; }
check() {
  [ "$CODE" = "$1" ] || { echo "FAIL want $1 got $CODE: $2"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}

printf 'TRUNCATE users;\n' >"$scratch/plain.sql"
run "$scratch/plain.sql"
check 1 "a TRUNCATE statement fails"

printf 'select 1;\n  truncate table users restart identity;\n' >"$scratch/lower.sql"
run "$scratch/lower.sql"
check 1 "a lowercase TRUNCATE after another statement fails"

printf -- '-- TRUNCATE users;\n/* TRUNCATE users; */\nINSERT INTO t VALUES (%s);\n' "'TRUNCATE x; y'" >"$scratch/quiet.sql"
run "$scratch/quiet.sql"
check 0 "TRUNCATE in a comment or a string literal passes"

printf 'ALTER TABLE users ADD COLUMN nick text;\n' >"$scratch/clean.sql"
run "$scratch/clean.sql"
check 0 "a migration without TRUNCATE passes"

run "$scratch/missing.sql"
check 1 "a missing file fails"

run
check 2 "no argument is a usage error"

exit "$fail"
