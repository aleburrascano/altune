#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/../.." && pwd)
FAILURES=0
RUN_ID="restore-snapshot-test-$$"
IMAGE=postgres:17
WORK=$(mktemp -d)
MIGRATOR=migrator
SECRET=s3cretpw-restore

cleanup() {
    docker rm -fv "$RUN_ID" >/dev/null 2>&1
    rm -rf "$WORK"
}
trap cleanup EXIT

check() {
    local label=$1 want=$2 got=$3
    if [ "$got" != "$want" ]; then
        printf 'FAIL: %s\n      want [%s], got [%s]\n' "$label" "$want" "$got"
        FAILURES=$((FAILURES + 1))
    fi
}

check_out() {
    grep -qF -- "$2" "$WORK/out" || {
        printf 'FAIL: %s\n      expected output to mention [%s]; output:\n' "$1" "$2"
        sed 's/^/        /' "$WORK/out"
        FAILURES=$((FAILURES + 1))
    }
}

as_migrator() {
    docker exec -i -e PGPASSWORD="$SECRET" "$RUN_ID" psql -X -q -At -v ON_ERROR_STOP=1 -h 127.0.0.1 -U "$MIGRATOR" -d app "$@"
}

restore() {
    docker exec -u "$(id -u)" -w /api "$RUN_ID" bash deploy/ops/restore-snapshot.sh "$@" >"$WORK/out" 2>&1
}

start_postgres() {
    mkdir -p "$WORK/api/deploy/ops"
    cp "$HERE/prod_host.sh" "$WORK/api/deploy/"
    cp "$HERE/ops/restore-snapshot.sh" "$WORK/api/deploy/ops/"
    chmod 777 "$WORK/api"
    docker run -d --label altune-ci=1 --name "$RUN_ID" -e POSTGRES_PASSWORD=pw -v "$WORK/api:/api" "$IMAGE" >/dev/null || exit 1
    for _ in $(seq 1 60); do
        docker exec "$RUN_ID" pg_isready -q -U postgres -h 127.0.0.1 && break
        sleep 0.5
    done
    docker exec "$RUN_ID" pg_isready -q -U postgres -h 127.0.0.1 || { printf 'FAIL: postgres never became ready\n'; exit 1; }
    docker exec -i "$RUN_ID" psql -X -q -At -v ON_ERROR_STOP=1 -U postgres <<SQL || exit 1
CREATE ROLE "$MIGRATOR" LOGIN CREATEROLE CREATEDB PASSWORD '$SECRET';
CREATE DATABASE app OWNER "$MIGRATOR";
SQL
}

write_env() {
    printf 'MIGRATE_DATABASE_URL=postgresql://%s:%s@127.0.0.1:5432/app\n' "$MIGRATOR" "$SECRET" >"$WORK/api/$1"
    chmod "${2:-600}" "$WORK/api/$1"
}

seed_and_dump() {
    as_migrator -c "CREATE TABLE tracks (id int PRIMARY KEY, title text NOT NULL)" \
        -c "INSERT INTO tracks SELECT g, 'track ' || g FROM generate_series(1, 5) g"
    docker exec -u "$(id -u)" -e PGPASSWORD="$SECRET" "$RUN_ID" \
        pg_dump -Fc -h 127.0.0.1 -U "$MIGRATOR" -d app -f /api/snapshot.dump || { printf 'FAIL: setup dump failed\n'; exit 1; }
}

test_usage_and_refusals() {
    restore
    check "no arguments is a usage error" 2 "$?"
    check_out "the usage names both tiers" "usage: restore-snapshot.sh <staging|prod> <dump file>"

    restore nowhere "$WORK/api/snapshot.dump"
    check "an unknown tier is a usage error" 2 "$?"

    restore staging /api/missing.dump
    check "a missing dump is refused" 1 "$?"
    check_out "the refusal names the dump" "snapshot /api/missing.dump not found"

    restore staging /api/snapshot.dump
    check "a missing migrator env file is refused" 1 "$?"
    check_out "the refusal names the env file" ".env.migrate.staging not found"

    write_env .env.migrate.staging 644
    restore staging /api/snapshot.dump
    check "a migrator env file readable by others is refused" 1 "$?"
    check_out "the refusal says to chmod it" "chmod 600"
    check "a refused restore changes nothing" 5 "$(as_migrator -c 'SELECT count(*) FROM tracks')"
}

test_restores_the_snapshot() {
    write_env .env.migrate.staging
    as_migrator -c "DELETE FROM tracks WHERE id > 2" -c "UPDATE tracks SET title = 'edited' WHERE id = 1" \
        -c "CREATE TABLE kept_outside_the_dump (id int)"
    restore staging /api/snapshot.dump
    check "the restore succeeds" 0 "$?"
    check_out "the restore says what it restores" "restoring staging database from /api/snapshot.dump"
    check "every dumped row is back" 5 "$(as_migrator -c 'SELECT count(*) FROM tracks')"
    check "an edited row is back to its dumped value" "track 1" "$(as_migrator -c 'SELECT title FROM tracks WHERE id = 1')"
    check "a table the dump does not hold is left alone" t "$(as_migrator -c "SELECT to_regclass('kept_outside_the_dump') IS NOT NULL")"
    check "the password never reaches the output" 0 "$(grep -cF -- "$SECRET" "$WORK/out")"

    restore staging /api/snapshot.dump
    check "restoring the same snapshot twice succeeds" 0 "$?"
    check "a second restore leaves the same rows" 5 "$(as_migrator -c 'SELECT count(*) FROM tracks')"
}

test_prod_reads_its_own_env_file() {
    write_env .env.migrate.production
    as_migrator -c "DELETE FROM tracks"
    restore prod /api/snapshot.dump
    check "a prod restore succeeds with the prod env file" 0 "$?"
    check_out "the prod restore names the tier" "restoring prod database"
    check "the prod restore brings the rows back" 5 "$(as_migrator -c 'SELECT count(*) FROM tracks')"

    rm -f "$WORK/api/.env.migrate.production"
    restore prod /api/snapshot.dump
    check "prod does not fall back to the staging env file" 1 "$?"
    check_out "the refusal names the prod env file" ".env.migrate.production not found"
}

test_a_bad_dump_changes_nothing() {
    printf 'this is not a dump\n' >"$WORK/api/garbage.dump"
    as_migrator -c "UPDATE tracks SET title = 'live edit' WHERE id = 1"
    restore staging /api/garbage.dump
    check "a file that is not a dump fails" 1 "$?"
    check "the live data is untouched by the failed restore" "live edit" "$(as_migrator -c 'SELECT title FROM tracks WHERE id = 1')"
}

start_postgres
seed_and_dump
test_usage_and_refusals
test_restores_the_snapshot
test_prod_reads_its_own_env_file
test_a_bad_dump_changes_nothing

if [ "$FAILURES" -gt 0 ]; then
    printf '%s restore-snapshot check(s) failed\n' "$FAILURES"
    exit 1
fi
echo "all restore-snapshot checks passed"
