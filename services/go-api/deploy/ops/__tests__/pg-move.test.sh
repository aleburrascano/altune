#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/../../.." && pwd)
CLUSTER="pg-move-test-$$"
OLD="pg-move-old-$$"
WORK=$(mktemp -d)
. "$HERE/deploy/ops/__tests__/pg-test-lib.sh"

cleanup() {
    docker rm -fv "$OLD" >/dev/null 2>&1
    remove_cluster "$CLUSTER" "$WORK"
}
trap cleanup EXIT

old_sql() {
    docker exec -i "$OLD" psql -X -q -At -v ON_ERROR_STOP=1 -U postgres "$@"
}

start_old_database() {
    local attempt
    docker run -d --label altune-ci=1 --name "$OLD" -e POSTGRES_PASSWORD=pw postgres:17.6-bookworm >/dev/null || exit 1
    for attempt in $(seq 1 120); do
        docker exec "$OLD" pg_isready -q -h 127.0.0.1 -U postgres && break
        sleep 0.5
    done
    OLD_IP=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "$OLD")
    [ -n "$OLD_IP" ] || { printf 'FAIL: the old database has no address\n'; exit 1; }
    old_sql <<'SQL'
CREATE SCHEMA extensions;
CREATE EXTENSION "uuid-ossp" SCHEMA extensions;
CREATE EXTENSION pg_trgm;
CREATE SCHEMA auth;
CREATE TABLE auth.users (id uuid PRIMARY KEY, email text, encrypted_password text);
CREATE TABLE public.tracks (id serial PRIMARY KEY, title text);
CREATE INDEX tracks_title_trgm ON public.tracks USING gin (title gin_trgm_ops);
CREATE TABLE public.playlists (id serial PRIMARY KEY, name text, public_id uuid DEFAULT extensions.uuid_generate_v4());
INSERT INTO auth.users VALUES ('11111111-1111-1111-1111-111111111111', 'a@example.com', 'hash-one-do-not-print'),
                              ('22222222-2222-2222-2222-222222222222', 'b@example.com', 'hash-two-do-not-print');
INSERT INTO public.tracks (title) SELECT 'track ' || g FROM generate_series(1, 250) g;
INSERT INTO public.playlists (name) SELECT 'list ' || g FROM generate_series(1, 7) g;
SQL
}

setup_tree() {
    mkdir -p "$WORK/api/deploy/ops" "$WORK/secrets"
    chmod 700 "$WORK/secrets"
    cp "$HERE/deploy/prod_host.sh" "$WORK/api/deploy/"
    cp "$HERE/deploy/ops/pg-move.sh" "$HERE/deploy/ops/pg-lib.sh" "$WORK/api/deploy/ops/"
    printf '#!/usr/bin/env bash\necho "db-role $*" >>"%s/calls.log"\n[ "$1" = create ] && ! grep -q ^APP_DATABASE_URL ".env.migrate.$2" && echo "APP_DATABASE_URL=stub-$2" >>".env.migrate.$2"\n[ "$1" = "$(cat "%s/fail-on" 2>/dev/null)" ] && exit 1\nexit 0\n' "$WORK" "$WORK" \
        >"$WORK/api/deploy/ops/db-role.sh"
    chmod +x "$WORK/api/deploy/ops/db-role.sh"
}

write_env_files() {
    local old_url="postgresql://postgres:pw@$OLD_IP:5432/postgres"
    printf 'MIGRATE_DATABASE_URL=%s\nAPP_DATABASE_URL=postgresql://old-app:x@old:5432/postgres\n' "$old_url" >"$WORK/api/.env.migrate.staging"
    printf 'PORT=8000\nDATABASE_URL=postgresql://old-app:x@old:5432/postgres\nOTHER=keep-me\n' >"$WORK/api/.env.staging"
    printf 'MIGRATE_DATABASE_URL=postgresql://altune_staging_owner:pw@/altune_staging?host=/var/run/postgresql\nAPP_ROLE=altune_staging_app\n' \
        >"$WORK/api/.env.migrate.staging.pg"
    chmod 600 "$WORK/api/.env.migrate.staging" "$WORK/api/.env.staging" "$WORK/api/.env.migrate.staging.pg"
    : >"$WORK/calls.log"
    rm -f "$WORK/fail-on" "$WORK"/api/.env.*.bak-pg-*
}

fresh_target() {
    sql -c "DROP DATABASE IF EXISTS altune_staging" -c "CREATE DATABASE altune_staging OWNER altune_staging_owner"
}

pg_move() {
    (cd "$WORK/api" && PG_CONTAINER="$CLUSTER" PG_SECRETS_DIR="$WORK/secrets" bash deploy/ops/pg-move.sh "$@") >"$WORK/out" 2>&1
}

mode() {
    stat -c %a "$1"
}

test_usage() {
    pg_move
    check "no arguments exit 2" 2 "$?"
    pg_move move prod
    check "an unknown tier exits 2" 2 "$?"
    pg_move frobnicate staging
    check "an unknown action exits 2" 2 "$?"
}

test_move() {
    write_env_files
    fresh_target
    pg_move move staging
    check "the move succeeds" 0 "$?"
    check "the tracks arrived" 250 "$(sql -d altune_staging -c 'SELECT count(*) FROM public.tracks')"
    check "the auth users arrived" 2 "$(sql -d altune_staging -c 'SELECT count(*) FROM auth.users')"
    check "pg_trgm arrived in public, as on the old database" public "$(sql -d altune_staging -c "SELECT extnamespace::regnamespace FROM pg_extension WHERE extname = 'pg_trgm'")"
    check "uuid-ossp arrived in the extensions schema, as on the old database" extensions \
        "$(sql -d altune_staging -c "SELECT extnamespace::regnamespace FROM pg_extension WHERE extname = 'uuid-ossp'")"
    check "the trigram index was rebuilt" 1 "$(sql -d altune_staging -c "SELECT count(*) FROM pg_indexes WHERE indexname = 'tracks_title_trgm'")"
    check "a default that calls the extension works" t \
        "$(docker exec -i "$CLUSTER" psql -X -q -At -U altune_staging_owner -d altune_staging -c "INSERT INTO public.playlists (name) VALUES ('new') RETURNING public_id IS NOT NULL")"
    check_out "the counts are reported" "row counts match across 3 tables"
    check "the owner owns the restored tables" altune_staging_owner "$(sql -d altune_staging -c "SELECT tableowner FROM pg_tables WHERE tablename = 'tracks'")"
    check "the migrator env now holds the new URL" 1 "$(grep -c '^MIGRATE_DATABASE_URL=postgresql://altune_staging_owner:' "$WORK/api/.env.migrate.staging")"
    check "the migrator env names the app role" 1 "$(grep -c '^APP_ROLE=altune_staging_app$' "$WORK/api/.env.migrate.staging")"
    check "the migrator env keeps mode 600" 600 "$(mode "$WORK/api/.env.migrate.staging")"
    check "the old migrator env is kept" 1 "$(ls "$WORK"/api/.env.migrate.staging.bak-pg-* | wc -l | tr -d ' ')"
    check "the old migrator env still holds the old URL" 1 "$(grep -c "@$OLD_IP:" "$WORK"/api/.env.migrate.staging.bak-pg-*)"
    check "the old app env is kept" 1 "$(ls "$WORK"/api/.env.staging.bak-pg-* | wc -l | tr -d ' ')"
    check "the app role was created, switched to and checked, in that order" "db-role create staging|db-role switch staging|db-role check staging" \
        "$(paste -sd'|' "$WORK/calls.log")"
    check "no dump file is left in the secrets dir" 0 "$(ls -A "$WORK/secrets" | wc -l | tr -d ' ')"
    check "no password hash reaches the output" 0 "$(grep -c 'hash-.*-do-not-print' "$WORK/out")"
    check "the source database is untouched" 250 "$(old_sql -c 'SELECT count(*) FROM public.tracks')"
}

test_refuses_a_target_that_differs_from_the_source() {
    write_env_files
    pg_move move staging
    check "a target that no longer matches the source is refused" 1 "$?"
    check_out "the refusal says it found a verified restore" "already holds a verified restore"
    check_out "the refusal says what differs" "row counts differ"
    check "the data is still there" 250 "$(sql -d altune_staging -c 'SELECT count(*) FROM public.tracks')"
    check "the env is untouched" 0 "$(grep -c 'altune_staging_owner' "$WORK/api/.env.migrate.staging")"
    check "no role setup ran" 0 "$(wc -l <"$WORK/calls.log" | tr -d ' ')"
}

test_already_moved() {
    printf 'MIGRATE_DATABASE_URL=postgresql://altune_staging_owner:x@172.30.0.2:5432/altune_staging\n' >"$WORK/api/.env.migrate.staging"
    pg_move move staging
    check "a moved tier is a no-op" 0 "$?"
    check_out "it says so" "already uses the in-house cluster"
}

test_db_role_failure_restores_the_env() {
    write_env_files
    fresh_target
    echo switch >"$WORK/fail-on"
    local before_migrate before_app
    before_migrate=$(cat "$WORK/api/.env.migrate.staging")
    before_app=$(cat "$WORK/api/.env.staging")
    pg_move move staging
    check "a failing app role setup fails the move" 1 "$?"
    check_out "the failure says the env is back" "the old env files are back in place"
    check "the migrator env is restored" "$before_migrate" "$(cat "$WORK/api/.env.migrate.staging")"
    check "the app env is restored" "$before_app" "$(cat "$WORK/api/.env.staging")"
    check "the generated app URL is kept for the retry" 1 "$(grep -c '^APP_DATABASE_URL=stub-staging$' "$WORK/api/.env.migrate.staging.pg")"
    check "the kept env stays mode 600" 600 "$(mode "$WORK/api/.env.migrate.staging.pg")"
}

test_rerun_after_a_late_failure_resumes() {
    rm -f "$WORK/fail-on"
    : >"$WORK/calls.log"
    pg_move move staging
    check "a rerun after the role setup failed succeeds" 0 "$?"
    check_out "it checks instead of restoring again" "instead of restoring again"
    check_out "the counts are verified" "row counts match across 3 tables"
    check "the migrator env now holds the new URL" 1 "$(grep -c '^MIGRATE_DATABASE_URL=postgresql://altune_staging_owner:' "$WORK/api/.env.migrate.staging")"
    check "the role setup ran in order" "db-role create staging|db-role switch staging|db-role check staging" "$(paste -sd'|' "$WORK/calls.log")"
    check "the app URL from the failed attempt is in the live env" 1 "$(grep -c '^APP_DATABASE_URL=stub-staging$' "$WORK/api/.env.migrate.staging")"
    check "no dump file was made" 0 "$(ls -A "$WORK/secrets" | wc -l | tr -d ' ')"
}

test_a_restore_that_errored_is_never_resumed() {
    old_sql -c "CREATE SCHEMA util" -c "CREATE FUNCTION util.touch() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NEW; END'" \
        -c "CREATE TRIGGER tracks_touch BEFORE UPDATE ON public.tracks FOR EACH ROW EXECUTE FUNCTION util.touch()"
    write_env_files
    fresh_target
    pg_move move staging
    check "a restore with an error fails" 1 "$?"
    check_out "the error is named" "pg_restore reported"
    check "the data section did load, so counts alone would match" 250 "$(sql -d altune_staging -c 'SELECT count(*) FROM public.tracks')"
    check "the trigger did not arrive" 0 "$(sql -d altune_staging -c "SELECT count(*) FROM pg_trigger WHERE tgname = 'tracks_touch'")"
    pg_move move staging
    check "a rerun over that half restore is refused" 1 "$?"
    check_out "the refusal says the restore did not finish" "no restore into it finished cleanly"
    check_out "the refusal names the next step" "RENAME TO"
    check "the env is untouched" 0 "$(grep -c 'altune_staging_owner' "$WORK/api/.env.migrate.staging")"
    check "no role setup ran" 0 "$(wc -l <"$WORK/calls.log" | tr -d ' ')"
    old_sql -c "DROP TRIGGER tracks_touch ON public.tracks" -c "DROP SCHEMA util CASCADE"
}

test_unreachable_source_leaves_everything() {
    write_env_files
    fresh_target
    printf 'MIGRATE_DATABASE_URL=postgresql://postgres:pw@127.0.0.1:1/postgres\n' >"$WORK/api/.env.migrate.staging"
    local before
    before=$(cat "$WORK/api/.env.migrate.staging")
    pg_move move staging
    check "an unreachable source fails" 1 "$?"
    check_out "the failure names the dump" "pg_dump of the old staging database"
    check "the env is untouched" "$before" "$(cat "$WORK/api/.env.migrate.staging")"
    check "no dump file is left behind" 0 "$(ls -A "$WORK/secrets" | wc -l | tr -d ' ')"
    check "the target stayed empty" 0 "$(sql -d altune_staging -c "SELECT count(*) FROM pg_tables WHERE schemaname IN ('public', 'auth')")"
}

test_an_empty_source_is_not_a_success() {
    write_env_files
    fresh_target
    printf 'MIGRATE_DATABASE_URL=postgresql://postgres:pw@%s:5432/template1\n' "$OLD_IP" >"$WORK/api/.env.migrate.staging"
    local before
    before=$(cat "$WORK/api/.env.migrate.staging")
    pg_move move staging
    check "a source with no tables fails" 1 "$?"
    check_out "the failure says why" "has no public tables to copy"
    check "the env is untouched" "$before" "$(cat "$WORK/api/.env.migrate.staging")"
}

test_rollback() {
    write_env_files
    fresh_target
    pg_move move staging
    pg_move rollback staging
    check "rollback succeeds" 0 "$?"
    check "rollback restores the old migrator URL" 1 "$(grep -c "@$OLD_IP:" "$WORK/api/.env.migrate.staging")"
    check "rollback restores the old app env" 1 "$(grep -c '^DATABASE_URL=postgresql://old-app:' "$WORK/api/.env.staging")"
    rm -f "$WORK"/api/.env.*.bak-pg-*
    pg_move rollback staging
    check "rollback with no backup fails loudly" 1 "$?"
    check_out "it says what is missing" "no .env.migrate.staging.bak-pg-* to restore"
}

build_image
start_cluster "$CLUSTER" "$WORK/store"
sql -c "CREATE ROLE altune_staging_owner LOGIN CREATEROLE BYPASSRLS"
start_old_database
setup_tree
test_usage
test_move
test_refuses_a_target_that_differs_from_the_source
test_already_moved
test_db_role_failure_restores_the_env
test_rerun_after_a_late_failure_resumes
test_a_restore_that_errored_is_never_resumed
test_unreachable_source_leaves_everything
test_an_empty_source_is_not_a_success
test_rollback

if [ "$FAILURES" -gt 0 ]; then
    printf '%s failure(s)\n' "$FAILURES"
    exit 1
fi
echo "pg-move: all checks passed"
