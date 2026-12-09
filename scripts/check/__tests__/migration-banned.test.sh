#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/migration-banned.sh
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

printf 'DO $$ BEGIN DROP TABLE b; END $$;\n' >"$scratch/do.sql"
run "$scratch/do.sql"
check 1 "a DO block fails"

printf 'select 1;\n  do language plpgsql $$ BEGIN NULL; END $$;\n' >"$scratch/lowerdo.sql"
run "$scratch/lowerdo.sql"
check 1 "a lowercase DO block after another statement fails"

printf -- '-- DO $$ x $$;\nSELECT %s;\n' "'do it'" >"$scratch/quietdo.sql"
run "$scratch/quietdo.sql"
check 0 "DO in a comment or a string literal passes"

printf 'CREATE OR REPLACE FUNCTION zz() RETURNS void AS $$ BEGIN ALTER TABLE t DROP COLUMN c; DROP TABLE u; END $$ LANGUAGE plpgsql;\nSELECT zz();\n' >"$scratch/fn.sql"
run "$scratch/fn.sql"
check 1 "DDL in a function body fails"

printf 'CREATE FUNCTION zz() RETURNS void AS $$ BEGIN EXECUTE %s; END $$ LANGUAGE plpgsql;\n' "'select 1'" >"$scratch/exec.sql"
run "$scratch/exec.sql"
check 1 "dynamic SQL in a function body fails"

printf 'CREATE FUNCTION zz() RETURNS void AS $$ BEGIN CREATE TABLE big (id int PRIMARY KEY); END $$ LANGUAGE plpgsql;\n' >"$scratch/create.sql"
run "$scratch/create.sql"
check 1 "CREATE TABLE in a function body fails"

printf 'CREATE FUNCTION zz() RETURNS void AS $$ BEGIN LOCK TABLE t IN ACCESS EXCLUSIVE MODE; GRANT ALL ON t TO u; END $$ LANGUAGE plpgsql;\n' >"$scratch/lock.sql"
run "$scratch/lock.sql"
check 1 "LOCK and GRANT in a function body fail"

printf 'CREATE OR REPLACE FUNCTION zz() RETURNS void AS %s LANGUAGE plpgsql;\n' "'BEGIN ALTER TABLE t DROP COLUMN c; END'" >"$scratch/quoted.sql"
run "$scratch/quoted.sql"
check 1 "a single-quoted function body fails"

printf 'CREATE FUNCTION zz() RETURNS void AS E%s LANGUAGE plpgsql;\n' "'BEGIN DROP TABLE u; END'" >"$scratch/estring.sql"
run "$scratch/estring.sql"
check 1 "an E-string function body fails"

printf 'CREATE OR REPLACE FUNCTION touch() RETURNS trigger AS $$ BEGIN NEW.updated_at = now(); RETURN NEW; END $$ LANGUAGE plpgsql;\n' >"$scratch/trigger.sql"
run "$scratch/trigger.sql"
check 0 "a plain trigger function passes"

printf 'ALTER TABLE users ADD COLUMN nick text;\n' >"$scratch/clean.sql"
run "$scratch/clean.sql"
check 0 "a migration without TRUNCATE passes"

run "$scratch/missing.sql"
check 1 "a missing file fails"

run
check 2 "no argument is a usage error"

exit "$fail"
