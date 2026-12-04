#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/../../.." && pwd)
CLUSTER="pg-move-test-$$"
OLD="pg-move-old-$$"
API_BLUE="pg-move-api-blue-$$"
API_GREEN="pg-move-api-green-$$"
GOTRUE="pg-move-gotrue-$$"
WORK=$(mktemp -d)
. "$HERE/deploy/ops/__tests__/pg-test-lib.sh"

cleanup() {
    docker rm -fv "$OLD" "$API_BLUE" "$API_GREEN" "$GOTRUE" >/dev/null 2>&1
    remove_cluster "$CLUSTER" "$WORK"
}
trap cleanup EXIT

old_sql() {
    docker exec -i "$OLD" psql -X -q -At -v ON_ERROR_STOP=1 -U postgres "$@"
}

start_old_database() {
    docker run -d --label altune-ci=1 --name "$OLD" -e POSTGRES_PASSWORD=pw ${PG_MOVE_OLD_PORT:+-p "127.0.0.1:$PG_MOVE_OLD_PORT:5432"} \
        postgres:17.6-bookworm >/dev/null || exit 1
    for _ in $(seq 1 120); do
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
CREATE TABLE auth.sessions (id uuid PRIMARY KEY, user_id uuid NOT NULL, created_at timestamptz, refreshed_at timestamp, user_agent text);
CREATE TABLE auth.refresh_tokens (id bigserial PRIMARY KEY, token varchar(255) UNIQUE, user_id varchar(255), revoked boolean, created_at timestamptz, updated_at timestamptz, parent varchar(255), session_id uuid);
INSERT INTO auth.sessions VALUES ('aaaaaaaa-0000-0000-0000-000000000001', '11111111-1111-1111-1111-111111111111', '2026-12-01 10:11:12.123456+00', '2026-12-04 01:02:03.654321', 'Mozilla/5.0 (iPhone; ünïcode)'),
                                 ('aaaaaaaa-0000-0000-0000-000000000002', '22222222-2222-2222-2222-222222222222', '2026-12-02 00:00:00+00', NULL, NULL);
INSERT INTO auth.refresh_tokens (token, user_id, revoked, created_at, updated_at, parent, session_id) VALUES
    ('rt-AbC123_-xyz', '11111111-1111-1111-1111-111111111111', false, '2026-12-04 01:02:03.987654+02', '2026-12-04 01:02:03.987654+02', NULL, 'aaaaaaaa-0000-0000-0000-000000000001'),
    ('rt-old-revoked', '11111111-1111-1111-1111-111111111111', true, '2026-12-01 10:11:12.5+00', '2026-12-04 01:02:03+00', NULL, 'aaaaaaaa-0000-0000-0000-000000000001'),
    ('rt-two', '22222222-2222-2222-2222-222222222222', false, '2026-12-02 00:00:00+00', '2026-12-02 00:00:00+00', 'rt-AbC123_-xyz', 'aaaaaaaa-0000-0000-0000-000000000002');
CREATE ROLE supa_admin LOGIN SUPERUSER PASSWORD 's3cret-argv-probe';
INSERT INTO public.tracks (title) SELECT 'track ' || g FROM generate_series(1, 250) g;
INSERT INTO public.playlists (name) SELECT 'list ' || g FROM generate_series(1, 7) g;
SQL
}

setup_tree() {
    mkdir -p "$WORK/api/deploy/ops" "$WORK/secrets"
    chmod 700 "$WORK/secrets"
    cp "$HERE/deploy/prod_host.sh" "$WORK/api/deploy/"
    cp "$HERE/deploy/ops/pg-move.sh" "$HERE/deploy/ops/pg-lib.sh" "$WORK/api/deploy/ops/"
    cat >"$WORK/api/deploy/ops/db-role.sh" <<STUB
#!/usr/bin/env bash
echo "db-role \$*" >>"$WORK/calls.log"
[ "\$1" = create ] && ! grep -q ^APP_DATABASE_URL ".env.migrate.\$2" && echo "APP_DATABASE_URL=stub-\$2" >>".env.migrate.\$2"
[ "\$1" = "\$(cat "$WORK/fail-on" 2>/dev/null)" ] && exit 1
exit 0
STUB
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
    (cd "$WORK/api" && PATH="$WORK/bin:$PATH" PG_CONTAINER="$CLUSTER" PG_SECRETS_DIR="$WORK/secrets" LOCK_FILE="$WORK/lock" LOCK_TIMEOUT=2 \
        GO_API_PROD_CONTAINERS="$API_BLUE $API_GREEN" GOTRUE_CONTAINER="$GOTRUE" bash deploy/ops/pg-move.sh "$@") >"$WORK/out" 2>&1
}

write_docker_shim() {
    local real
    real=$(command -v docker)
    mkdir -p "$WORK/bin"
    cat >"$WORK/bin/docker" <<SHIM
#!/usr/bin/env bash
printf '%s\n' "\$*" >>"$WORK/docker-args.log"
exec "$real" "\$@"
SHIM
    chmod +x "$WORK/bin/docker"
    : >"$WORK/docker-args.log"
}

start_idle_container() {
    docker run -d --label altune-ci=1 --name "$1" --entrypoint sleep postgres:17.6-bookworm 600 >/dev/null || exit 1
}

write_prod_env_files() {
    local old_url="postgresql://supa_admin:s3cret-argv-probe@$OLD_IP:5432/postgres"
    printf 'MIGRATE_DATABASE_URL=%s\nAPP_DATABASE_URL=postgresql://old-app:x@old:5432/postgres\n' "$old_url" >"$WORK/api/.env.migrate.production"
    printf 'PORT=8000\nDATABASE_URL=postgresql://old-app:x@old:5432/postgres\nOTHER=keep-me\n' >"$WORK/api/.env.production"
    printf 'MIGRATE_DATABASE_URL=postgresql://altune_prod_owner:pw@/altune_prod?host=/var/run/postgresql\nAPP_ROLE=altune_prod_app\n' \
        >"$WORK/api/.env.migrate.production.pg"
    chmod 600 "$WORK/api/.env.migrate.production" "$WORK/api/.env.production" "$WORK/api/.env.migrate.production.pg"
    : >"$WORK/calls.log"
    : >"$WORK/docker-args.log"
    rm -f "$WORK/fail-on" "$WORK"/api/.env.*.bak-pg-*
}

fresh_prod_target() {
    sql -c "DROP DATABASE IF EXISTS altune_prod" -c "CREATE DATABASE altune_prod OWNER altune_prod_owner"
}

old_token_row() {
    old_sql -c "SET TIME ZONE 'UTC'" -c "SELECT x::text FROM auth.refresh_tokens x WHERE token = 'rt-AbC123_-xyz'"
}

new_token_row() {
    sql -d altune_prod -c "SET TIME ZONE 'UTC'" -c "SELECT x::text FROM auth.refresh_tokens x WHERE token = 'rt-AbC123_-xyz'"
}

old_tokens_digest() {
    old_sql -c "SELECT md5(string_agg(x::text, chr(10) ORDER BY x::text)) FROM auth.refresh_tokens x"
}

test_prod_refuses_while_go_api_runs() {
    write_prod_env_files
    fresh_prod_target
    start_idle_container "$API_BLUE"
    local before
    before=$(cat "$WORK/api/.env.migrate.production")
    pg_move move prod
    check "a running prod go-api refuses the move" 1 "$?"
    check_out "the refusal names the running colour" "prod go-api is not stopped: $API_BLUE(running)"
    check_out "the refusal says how to stop it" "docker stop"
    check "the target stayed empty" 0 "$(sql -d altune_prod -c "SELECT count(*) FROM pg_tables WHERE schemaname IN ('public', 'auth')")"
    check "the env is untouched" "$before" "$(cat "$WORK/api/.env.migrate.production")"
    check "no dump was taken" 0 "$(grep -c pg_dump "$WORK/docker-args.log" || true)"
    check "no role setup ran" 0 "$(wc -l <"$WORK/calls.log" | tr -d ' ')"
    docker stop "$API_BLUE" >/dev/null
}

test_prod_check_writes_nothing() {
    start_idle_container "$API_GREEN"
    pg_move check prod
    check "the preflight passes with go-api running" 0 "$?"
    check_out "the preflight reports the empty target" "target altune_prod: empty, ready for the move"
    check_out "the preflight says a running colour must stop" "$API_GREEN: running (must be stopped before the move)"
    check_out "the preflight says a stopped colour is quiet" "$API_BLUE: exited (quiet)"
    check "the preflight wrote nothing" 0 "$(sql -d altune_prod -c "SELECT count(*) FROM pg_tables WHERE schemaname IN ('public', 'auth')")"
    check "the preflight dumped nothing" 0 "$(grep -c pg_dump "$WORK/docker-args.log" || true)"
    docker rm -fv "$API_GREEN" >/dev/null
}

test_prod_move() {
    local digest_before
    digest_before=$(old_tokens_digest)
    pg_move move prod
    check "the prod move succeeds with go-api stopped" 0 "$?"
    check_out "the lock is reported" "prod go-api is stopped and $WORK/lock is held"
    check_out "the counts and digests are reported" "row counts match across 5 tables, and users, identities, sessions and refresh tokens are identical row for row"
    check_out "the timing is reported" "timing: dump "
    check "the prod database holds the tracks" 250 "$(sql -d altune_prod -c 'SELECT count(*) FROM public.tracks')"
    check "the sessions arrived" 2 "$(sql -d altune_prod -c 'SELECT count(*) FROM auth.sessions')"
    check "the refresh tokens arrived" 3 "$(sql -d altune_prod -c 'SELECT count(*) FROM auth.refresh_tokens')"
    check "a refresh token row is identical byte for byte" "$(old_token_row)" "$(new_token_row)"
    check "the row is really there" 1 "$(new_token_row | grep -c 'rt-AbC123_-xyz')"
    check "the token row carries its microseconds and unicode" 1 "$(new_token_row | grep -c '2026-12-03 23:02:03.987654+00')"
    check "the session's unicode user agent is identical" 'Mozilla/5.0 (iPhone; ünïcode)' \
        "$(sql -d altune_prod -c "SELECT user_agent FROM auth.sessions WHERE id = 'aaaaaaaa-0000-0000-0000-000000000001'")"
    check "the refresh token sequence carries on from the old value" "$(old_sql -c 'SELECT last_value FROM auth.refresh_tokens_id_seq')" \
        "$(sql -d altune_prod -c 'SELECT last_value FROM auth.refresh_tokens_id_seq')"
    check "the owner owns the restored tables" altune_prod_owner "$(sql -d altune_prod -c "SELECT tableowner FROM pg_tables WHERE tablename = 'refresh_tokens'")"
    check "the role setup uses the production env name, in order" "db-role create production|db-role switch production|db-role check production" "$(paste -sd'|' "$WORK/calls.log")"
    check "the migrator env now holds the new URL" 1 "$(grep -c '^MIGRATE_DATABASE_URL=postgresql://altune_prod_owner:' "$WORK/api/.env.migrate.production")"
    check "the old prod env files are kept" "1 1" "$(count_files "$WORK/api" '.env.migrate.production.bak-pg-*') $(count_files "$WORK/api" '.env.production.bak-pg-*')"
    check "the source password never rides in a command line" 0 "$(grep -c 's3cret-argv-probe' "$WORK/docker-args.log" || true)"
    check "the source password never reaches the output" 0 "$(grep -c 's3cret-argv-probe' "$WORK/out" || true)"
    check "the source is untouched, refresh tokens included" "$digest_before" "$(old_tokens_digest)"
    check "no dump file is left in the secrets dir" 0 "$(count_entries "$WORK/secrets")"
}

test_prod_a_tampered_target_fails() {
    pg_move rollback prod
    check "the rollback puts the old prod env back" 0 "$?"
    check "the old prod URL is back" 1 "$(grep -c "@$OLD_IP:" "$WORK/api/.env.migrate.production")"
    : >"$WORK/calls.log"
    sql -d altune_prod -c "UPDATE auth.refresh_tokens SET revoked = true WHERE token = 'rt-two'"
    pg_move move prod
    check "a refresh token changed on the target fails the move" 1 "$?"
    check_out "the failure says the contents differ" "auth row contents differ"
    check "the env is untouched" 1 "$(grep -c "@$OLD_IP:" "$WORK/api/.env.migrate.production")"
    check "no role setup ran" 0 "$(wc -l <"$WORK/calls.log" | tr -d ' ')"
    sql -d altune_prod -c "UPDATE auth.refresh_tokens SET revoked = false WHERE token = 'rt-two'"
    sql -d altune_prod -c "DELETE FROM auth.sessions WHERE id = 'aaaaaaaa-0000-0000-0000-000000000002'" -c "DELETE FROM auth.refresh_tokens WHERE token = 'rt-two'"
    pg_move move prod
    check "a missing session on the target fails the move" 1 "$?"
    check_out "the failure says the counts differ" "row counts differ"
    check_out "the diff names the table" "auth.sessions"
    check "no role setup ran either" 0 "$(wc -l <"$WORK/calls.log" | tr -d ' ')"
}

test_prod_a_dark_gotrue_run_is_cleared() {
    local empty_auth="CREATE SCHEMA auth; CREATE TABLE auth.users (id uuid PRIMARY KEY); CREATE TABLE auth.sessions (id uuid PRIMARY KEY); CREATE TABLE auth.refresh_tokens (id bigserial PRIMARY KEY)"
    write_prod_env_files
    fresh_prod_target
    sql -d altune_prod -c "$empty_auth"
    start_idle_container "$GOTRUE"
    pg_move move prod
    check "a running dark GoTrue blocks the clean-up" 1 "$?"
    check_out "the refusal names GoTrue" "$GOTRUE is running"
    check "the empty auth schema is still there" 3 "$(sql -d altune_prod -c "SELECT count(*) FROM pg_tables WHERE schemaname = 'auth'")"
    docker stop "$GOTRUE" >/dev/null
    sql -d altune_prod -c "INSERT INTO auth.users VALUES ('33333333-3333-3333-3333-333333333333')"
    pg_move move prod
    check "an auth schema holding a user is never dropped" 1 "$?"
    check_out "the refusal says the restore did not finish" "no restore into it finished cleanly"
    check "the user is still there" 1 "$(sql -d altune_prod -c 'SELECT count(*) FROM auth.users')"
    sql -d altune_prod -c "DELETE FROM auth.users"
    pg_move move prod
    check "an empty dark-run auth schema is dropped and the move succeeds" 0 "$?"
    check_out "the drop is reported" "dropped the empty auth schema a dark GoTrue run left"
    check "the real auth users arrived" 2 "$(sql -d altune_prod -c 'SELECT count(*) FROM auth.users')"
    check "the byte for byte row is identical after the clean-up" "$(old_token_row)" "$(new_token_row)"
    docker rm -fv "$GOTRUE" >/dev/null
}

test_prod_a_late_failure_keeps_the_env_and_resumes() {
    write_prod_env_files
    fresh_prod_target
    echo switch >"$WORK/fail-on"
    pg_move move prod
    check "a failing app role setup fails the prod move" 1 "$?"
    check_out "the failure says the env is back" "the old env files are back in place"
    check "the migrator env is the old one" 1 "$(grep -c "@$OLD_IP:" "$WORK/api/.env.migrate.production")"
    rm -f "$WORK/fail-on"
    pg_move move prod
    check "a rerun resumes from the verified restore" 0 "$?"
    check_out "the rerun verifies instead of restoring" "instead of restoring again"
}

mode() {
    stat -c %a "$1"
}

test_usage() {
    pg_move
    check "no arguments exit 2" 2 "$?"
    pg_move move bogus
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
    check_out "the counts are reported" "row counts match across 5 tables"
    check "the owner owns the restored tables" altune_staging_owner "$(sql -d altune_staging -c "SELECT tableowner FROM pg_tables WHERE tablename = 'tracks'")"
    check "the migrator env now holds the new URL" 1 "$(grep -c '^MIGRATE_DATABASE_URL=postgresql://altune_staging_owner:' "$WORK/api/.env.migrate.staging")"
    check "the migrator env names the app role" 1 "$(grep -c '^APP_ROLE=altune_staging_app$' "$WORK/api/.env.migrate.staging")"
    check "the migrator env keeps mode 600" 600 "$(mode "$WORK/api/.env.migrate.staging")"
    check "the old migrator env is kept" 1 "$(count_files "$WORK/api" '.env.migrate.staging.bak-pg-*')"
    check "the old migrator env still holds the old URL" 1 "$(grep -c "@$OLD_IP:" "$WORK"/api/.env.migrate.staging.bak-pg-*)"
    check "the old app env is kept" 1 "$(count_files "$WORK/api" '.env.staging.bak-pg-*')"
    check "the app role was created, switched to and checked, in that order" "db-role create staging|db-role switch staging|db-role check staging" \
        "$(paste -sd'|' "$WORK/calls.log")"
    check "no dump file is left in the secrets dir" 0 "$(count_entries "$WORK/secrets")"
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
    check_out "the counts are verified" "row counts match across 5 tables"
    check "the migrator env now holds the new URL" 1 "$(grep -c '^MIGRATE_DATABASE_URL=postgresql://altune_staging_owner:' "$WORK/api/.env.migrate.staging")"
    check "the role setup ran in order" "db-role create staging|db-role switch staging|db-role check staging" "$(paste -sd'|' "$WORK/calls.log")"
    check "the app URL from the failed attempt is in the live env" 1 "$(grep -c '^APP_DATABASE_URL=stub-staging$' "$WORK/api/.env.migrate.staging")"
    check "no dump file was made" 0 "$(count_entries "$WORK/secrets")"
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
    check_out "the failure names the snapshot" "could not open a read-only snapshot on the old staging database"
    check "the env is untouched" "$before" "$(cat "$WORK/api/.env.migrate.staging")"
    check "no dump file is left behind" 0 "$(count_entries "$WORK/secrets")"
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
PG_TEST_PUBLISH=${PG_MOVE_NEW_PORT:-} start_cluster "$CLUSTER" "$WORK/store"
sql -c "CREATE ROLE altune_staging_owner LOGIN CREATEROLE BYPASSRLS" -c "CREATE ROLE altune_prod_owner LOGIN CREATEROLE BYPASSRLS"
start_old_database
setup_tree
write_docker_shim
test_prod_refuses_while_go_api_runs
test_prod_check_writes_nothing
test_prod_move
test_prod_a_tampered_target_fails
test_prod_a_dark_gotrue_run_is_cleared
test_prod_a_late_failure_keeps_the_env_and_resumes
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
