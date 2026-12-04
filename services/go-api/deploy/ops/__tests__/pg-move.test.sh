#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/../../.." && pwd)
CLUSTER="pg-move-test-$$"
OLD="pg-move-old-$$"
API_BLUE="pg-move-api-blue-$$"
API_GREEN="pg-move-api-green-$$"
GOTRUE="pg-move-gotrue-$$"
WORK=$(mktemp -d)
CHECK_IMAGE="pg-move-api-check-$$:test"
. "$HERE/deploy/ops/__tests__/pg-test-lib.sh"

cleanup() {
    docker rm -fv "$OLD" "$API_BLUE" "$API_GREEN" "$GOTRUE" >/dev/null 2>&1
    docker rmi "$CHECK_IMAGE" >/dev/null 2>&1
    remove_cluster "$CLUSTER" "$WORK"
}
trap cleanup EXIT

build_config_check_image() {
    local ctx="$WORK/check-image"
    mkdir -p "$ctx"
    (cd "$HERE" && CGO_ENABLED=0 GOOS=linux go build -o "$ctx/app" ./cmd/api) ||
        { printf 'FAIL: go-api did not build for the config check image\n'; exit 1; }
    printf 'FROM scratch\nCOPY app /app\nENTRYPOINT ["/app"]\n' >"$ctx/Dockerfile"
    docker build -q -t "$CHECK_IMAGE" "$ctx" >/dev/null || { printf 'FAIL: the config check image did not build\n'; exit 1; }
}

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
if [ "\$1" = switch ] && [ "\$2" = production ]; then
    mode=require
    [ ! -f "$WORK/switch-plain" ] || mode=disable
    sed -i "s#^DATABASE_URL=.*#DATABASE_URL=postgresql://altune_prod_app:x@172.30.0.2:5432/altune_prod?sslmode=\$mode#" .env.production
fi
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
        GO_API_PROD_CONTAINERS="$API_BLUE $API_GREEN" GOTRUE_CONTAINER="$GOTRUE" GOTRUE_SECRETS_DIR="$WORK/gotrue" \
        GO_API_CHECK_IMAGE="$CHECK_IMAGE" bash deploy/ops/pg-move.sh "$@") >"$WORK/out" 2>&1
}

write_docker_shim() {
    local real
    real=$(command -v docker)
    mkdir -p "$WORK/bin"
    cat >"$WORK/bin/docker" <<SHIM
#!/usr/bin/env bash
printf '%s\n' "\$*" >>"$WORK/docker-args.log"
if [ "\$1" = inspect ] && [ -f "$WORK/fake-state" ] && [ "\${@: -1}" = "\$(cut -d' ' -f1 "$WORK/fake-state")" ]; then
    cut -d' ' -f2 "$WORK/fake-state"
    exit 0
fi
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
    local sslmode=${1:-require}
    printf 'MIGRATE_DATABASE_URL=%s\nAPP_DATABASE_URL=postgresql://old-app:x@old:5432/postgres\n' "$old_url" >"$WORK/api/.env.migrate.production"
    printf 'PORT=8000\nENV=production\nMUSICBRAINZ_USER_AGENT=altune-test/1.0 (ops@example.com)\nSUPABASE_PROJECT_URL=https://old.supabase.co\nSUPABASE_JWT_JWKS_URL=https://old.supabase.co/auth/v1/.well-known/jwks.json\nDATABASE_URL=postgresql://old-app:x@old:5432/postgres?sslmode=require\nOTHER=keep-me\n' >"$WORK/api/.env.production"
    printf 'MIGRATE_DATABASE_URL=postgresql://altune_prod_owner:pw@172.30.0.2:5432/altune_prod?sslmode=%s\nAPP_ROLE=altune_prod_app\n' "$sslmode" \
        >"$WORK/api/.env.migrate.production.pg"
    mkdir -p "$WORK/gotrue"
    printf 'API_EXTERNAL_URL=https://altune.app\n' >"$WORK/gotrue/prod.env"
    chmod 600 "$WORK/api/.env.migrate.production" "$WORK/api/.env.production" "$WORK/api/.env.migrate.production.pg"
    : >"$WORK/calls.log"
    : >"$WORK/docker-args.log"
    rm -f "$WORK/fail-on" "$WORK/fake-state" "$WORK/switch-plain" "$WORK"/api/.env.*.bak-pg-*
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
    check_out "the preflight ran go-api's own config check on the would-be env" "go-api's own config check passed: config ok: ENV=production"
    check_out "the preflight names the auth URLs it used" "the auth URLs of https://altune.app"
    check_out "the preflight connected over TLS and a plaintext attempt was refused" "connected to altune_prod as the owner role encrypted, and a plaintext attempt is refused"
    check_out "the preflight says why the app role is not connected as" "the app role does not exist yet"
    check_out "the preflight opened and rolled back the real exported snapshot" "exported a read-only snapshot, counted 5 tables through it, pg_dump read it, rolled it back"
    check "the snapshot session is gone from the source" 0 "$(old_sql -c "SELECT count(*) FROM pg_stat_activity WHERE state LIKE 'idle in transaction%'")"
    check "the preflight's pg_dump read through the exported snapshot" 1 "$(grep -c 'pg_dump --schema-only .*--snapshot=' "$WORK/docker-args.log")"
    check "the candidate env file is gone" 0 "$(count_entries "$WORK/secrets")"
    check_out "the preflight says a running colour must stop" "$API_GREEN: running (must be stopped before the move)"
    check_out "the preflight says a stopped colour is quiet" "$API_BLUE: exited (quiet)"
    check "the preflight wrote nothing" 0 "$(sql -d altune_prod -c "SELECT count(*) FROM pg_tables WHERE schemaname IN ('public', 'auth')")"
    check "the preflight dumped nothing to a file" 0 "$(grep -c 'pg_dump --format=custom' "$WORK/docker-args.log" || true)"
    docker rm -fv "$API_GREEN" >/dev/null
}

test_prod_check_fails_on_the_env_that_broke_the_window() {
    write_prod_env_files disable
    fresh_prod_target
    local before
    before=$(cat "$WORK/api/.env.migrate.production")
    pg_move check prod
    check "the preflight fails on a staged URL with sslmode=disable" 1 "$?"
    check_out "go-api's own message is shown" "DATABASE_URL must require TLS unless ENV is development, test or staging"
    check_out "the failure says go-api would refuse to start" "go-api would refuse to start with this env"
    check "no password reaches the output" 0 "$(grep -cE 'pw@|:pw|preflight@' "$WORK/out" || true)"
    pg_move move prod
    check "the move fails on it too, before anything changes" 1 "$?"
    check_out "the move shows go-api's message" "DATABASE_URL must require TLS"
    check "the env is untouched" "$before" "$(cat "$WORK/api/.env.migrate.production")"
    check "no dump was taken" 0 "$(grep -c 'pg_dump --format=custom' "$WORK/docker-args.log" || true)"
    check "the target stayed empty" 0 "$(sql -d altune_prod -c "SELECT count(*) FROM pg_tables WHERE schemaname IN ('public', 'auth')")"
    printf 'PORT=8000\nENV=staging\nMUSICBRAINZ_USER_AGENT=x@y.zz\n' >"$WORK/api/.env.production"
    pg_move check prod
    check "an env that does not say ENV=production is refused" 1 "$?"
    check_out "the refusal says why" "must say ENV=production"
    write_prod_env_files
}

test_prod_roles_take_tls_only() {
    local role mode
    sql -c "CREATE ROLE altune_prod_app LOGIN PASSWORD 'pw'" -c "CREATE ROLE altune_prod_auth LOGIN PASSWORD 'pw'"
    fresh_prod_target
    fresh_target
    for role in owner app auth; do
        for mode in require disable; do
            docker exec -e PGPASSWORD=pw "$CLUSTER" psql -X -At "host=172.30.0.2 user=altune_prod_$role dbname=altune_prod sslmode=$mode" \
                -c "SELECT ssl FROM pg_stat_ssl WHERE pid = pg_backend_pid()" >"$WORK/tls-$role-$mode" 2>&1
            if [ "$mode" = require ]; then
                check "prod $role connects with sslmode=require, encrypted" t "$(cat "$WORK/tls-$role-$mode")"
            else
                check "prod $role is refused with sslmode=disable" 1 "$(grep -c 'pg_hba.conf rejects connection .* no encryption' "$WORK/tls-$role-$mode")"
            fi
        done
    done
    docker exec -e PGPASSWORD=pw "$CLUSTER" psql -X -At "host=172.30.0.2 user=altune_staging_owner dbname=altune_staging sslmode=disable" -c 'SELECT 1' >"$WORK/tls-staging" 2>&1
    check "a staging role with sslmode=disable still connects" 1 "$(cat "$WORK/tls-staging")"
    sql -c "DROP DATABASE altune_staging" -c "DROP ROLE altune_prod_app" -c "DROP ROLE altune_prod_auth"
}

test_prod_move() {
    local digest_before
    digest_before=$(old_tokens_digest)
    pg_move move prod
    check "the prod move succeeds with go-api stopped" 0 "$?"
    check_out "the lock is reported" "prod go-api is stopped and $WORK/lock is held"
    check_out "the counts and digests are reported" "row counts match across 5 tables, and users, identities, sessions and refresh tokens are identical row for row"
    check_out "the timing is reported" "timing: dump "
    check_out "the installed env passed go-api's config check" "go-api's own config check passed"
    check_out "the success line names gotrue-up.sh prod" "Next: bash deploy/ops/gotrue-up.sh prod"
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

test_prod_rerun_after_a_rollback_replaces_the_copy() {
    pg_move rollback prod
    check "the rollback puts the old prod env back" 0 "$?"
    check "the old prod URL is back" 1 "$(grep -c "@$OLD_IP:" "$WORK/api/.env.migrate.production")"
    check "the old app env is back" 1 "$(grep -c '^DATABASE_URL=postgresql://old-app:' "$WORK/api/.env.production")"
    sql -c "CREATE ROLE altune_prod_app LOGIN PASSWORD 'lost'" -c "GRANT altune_pg_health TO altune_prod_app"
    sql -d altune_prod -c "CREATE TABLE public.stale_marker (id int)" -c "UPDATE auth.refresh_tokens SET revoked = true WHERE token = 'rt-two'" \
        -c "DELETE FROM auth.sessions WHERE id = 'aaaaaaaa-0000-0000-0000-000000000002'"
    printf 'APP_DATABASE_URL=stub-from-the-failed-run\n' >>"$WORK/api/.env.migrate.production.pg"
    : >"$WORK/calls.log"
    : >"$WORK/docker-args.log"
    pg_move check prod
    check "the preflight over a copy and a rolled-back env passes" 0 "$?"
    check_out "the preflight says the copy would be replaced" "holds a copy from an earlier attempt; the move would drop it and its app role"
    check "the preflight dropped nothing" 1 "$(sql -d altune_prod -c "SELECT count(*) FROM pg_tables WHERE tablename = 'stale_marker'")"
    pg_move move prod
    check "the move over an earlier copy succeeds" 0 "$?"
    check_out "the replacement is reported" "the copy is replaced from a fresh snapshot (after the new dump succeeds)"
    check_out "the drop is reported" "dropping the earlier copy altune_prod and its app role altune_prod_app"
    check "the stale table is gone" 0 "$(sql -d altune_prod -c "SELECT count(*) FROM pg_tables WHERE tablename = 'stale_marker'")"
    check "the tampered session is back" 2 "$(sql -d altune_prod -c 'SELECT count(*) FROM auth.sessions')"
    check "the tampered refresh token is identical to the source again" "$(old_token_row)" "$(new_token_row)"
    check "the old app role with its lost password is gone" 0 "$(sql -c "SELECT count(*) FROM pg_roles WHERE rolname = 'altune_prod_app'")"
    check "the owner owns the new copy" altune_prod_owner "$(sql -c "SELECT pg_get_userbyid(datdba) FROM pg_database WHERE datname = 'altune_prod'")"
    check "the dump was taken before the drop" yes \
        "$([ "$(grep -n 'pg_dump --format=custom' "$WORK/docker-args.log" | head -1 | cut -d: -f1)" -lt "$(grep -n 'DROP DATABASE' "$WORK/docker-args.log" | head -1 | cut -d: -f1)" ] && echo yes || echo no)"
    check "the stored app URL of the failed run did not survive into the live env" 1 "$(grep -c '^APP_DATABASE_URL=stub-production$' "$WORK/api/.env.migrate.production")"
    check "the role setup ran in order" "db-role create production|db-role switch production|db-role check production" "$(paste -sd'|' "$WORK/calls.log")"
    check "the env points at the copy again" 1 "$(grep -c '^DATABASE_URL=postgresql://altune_prod_app:x@172.30.0.2:5432/altune_prod?sslmode=require$' "$WORK/api/.env.production")"
}

test_prod_rerun_refuses_when_env_points_at_the_copy() {
    sql -d altune_prod -c "CREATE TABLE public.written_by_prod (id int)"
    : >"$WORK/docker-args.log"
    local before
    before=$(cat "$WORK/api/.env.migrate.production")
    pg_move move prod
    check "a move with the env pointing at the copy is refused" 1 "$?"
    check_out "the refusal says what points at the copy" "env already points at the in-house cluster"
    check_out "the refusal says how to start over" "pg-move.sh rollback prod"
    check "the copy and what prod wrote to it are untouched" 1 "$(sql -d altune_prod -c "SELECT count(*) FROM pg_tables WHERE tablename = 'written_by_prod'")"
    check "the env is untouched" "$before" "$(cat "$WORK/api/.env.migrate.production")"
    check "nothing was dropped or dumped" 0 "$(grep -cE 'DROP DATABASE|pg_dump --format=custom' "$WORK/docker-args.log" || true)"
    pg_move check prod
    check "the preflight refuses it too" 1 "$?"
    printf 'MIGRATE_DATABASE_URL=%s\n' "postgresql://supa_admin:s3cret-argv-probe@$OLD_IP:5432/postgres" >"$WORK/api/.env.migrate.production"
    pg_move move prod
    check "a prod app env alone pointing at the copy is refused as well" 1 "$?"
    check_out "that refusal is the same" "env already points at the in-house cluster"
    check "still nothing dropped" 1 "$(sql -d altune_prod -c "SELECT count(*) FROM pg_tables WHERE tablename = 'written_by_prod'")"
    printf 'PORT=8000\nENV=production\nDATABASE_URL=postgresql://altune_prod_app:x@altune-pg:5432/altune_prod?sslmode=require\n' >"$WORK/api/.env.production"
    pg_move move prod
    check "an app env that reaches the cluster by its container name is refused too" 1 "$?"
    check_out "that refusal is the same" "env already points at the in-house cluster"
    check "the copy is still there after the hostname refusal" 1 "$(sql -d altune_prod -c "SELECT count(*) FROM pg_tables WHERE tablename = 'written_by_prod'")"
}

test_prod_rerun_refuses_while_something_uses_the_copy() {
    write_prod_env_files
    sql -d altune_prod -c "CREATE TABLE IF NOT EXISTS public.keep_me (id int)"
    start_idle_container "$API_GREEN"
    pg_move move prod
    check "a running go-api refuses a rerun over a copy" 1 "$?"
    check_out "the refusal names the colour" "prod go-api is not stopped: $API_GREEN(running)"
    docker rm -fv "$API_GREEN" >/dev/null
    start_idle_container "$GOTRUE"
    pg_move move prod
    check "a running GoTrue refuses a rerun over a copy" 1 "$?"
    check_out "the refusal names GoTrue" "$GOTRUE is running and holds it open"
    docker stop "$GOTRUE" >/dev/null
    echo "$GOTRUE restarting" >"$WORK/fake-state"
    pg_move move prod
    check "a restarting GoTrue counts as running" 1 "$?"
    check_out "the refusal names the state" "$GOTRUE is restarting"
    pg_move check prod
    check "the preflight says the same" 1 "$?"
    rm -f "$WORK/fake-state"
    check "no drop happened in any refusal" 1 "$(sql -d altune_prod -c "SELECT count(*) FROM pg_tables WHERE tablename = 'keep_me'")"
    docker rm -fv "$GOTRUE" >/dev/null
}

test_a_restarting_gotrue_blocks_the_dark_run_clean_up() {
    write_env_files
    fresh_target
    sql -d altune_staging -c "CREATE SCHEMA auth; CREATE TABLE auth.users (id uuid PRIMARY KEY); CREATE TABLE auth.sessions (id uuid PRIMARY KEY); CREATE TABLE auth.refresh_tokens (id bigserial PRIMARY KEY)"
    echo "$GOTRUE restarting" >"$WORK/fake-state"
    pg_move move staging
    check "a restarting GoTrue blocks the empty auth schema drop" 1 "$?"
    check_out "the refusal names the state" "is restarting"
    check "the empty auth schema is still there" 3 "$(sql -d altune_staging -c "SELECT count(*) FROM pg_tables WHERE schemaname = 'auth'")"
    rm -f "$WORK/fake-state"
}

test_prod_a_late_failure_keeps_the_env_and_a_rerun_replaces_the_copy() {
    write_prod_env_files
    fresh_prod_target
    echo switch >"$WORK/fail-on"
    pg_move move prod
    check "a failing app role setup fails the prod move" 1 "$?"
    check_out "the failure says the env is back" "the old env files are back in place"
    check "the migrator env is the old one" 1 "$(grep -c "@$OLD_IP:" "$WORK/api/.env.migrate.production")"
    check "the app env is the old one" 1 "$(grep -c '^DATABASE_URL=postgresql://old-app:' "$WORK/api/.env.production")"
    rm -f "$WORK/fail-on"
    pg_move move prod
    check "a rerun succeeds" 0 "$?"
    check_out "the rerun replaces the copy from a fresh snapshot" "replaced from a fresh snapshot"
    check "the stored app URL of the failed run is not duplicated" 1 "$(grep -c '^APP_DATABASE_URL=' "$WORK/api/.env.migrate.production")"
}

test_prod_an_installed_env_that_fails_the_config_check_is_rolled_back() {
    write_prod_env_files
    fresh_prod_target
    touch "$WORK/switch-plain"
    pg_move move prod
    check "an installed env that go-api would refuse fails the move" 1 "$?"
    check_out "go-api's message is shown" "DATABASE_URL must require TLS"
    check_out "the failure says the env is back" "does not pass go-api's config check; the old env files are back in place"
    check "the migrator env is the old one" 1 "$(grep -c "@$OLD_IP:" "$WORK/api/.env.migrate.production")"
    check "the app env is the old one" 1 "$(grep -c '^DATABASE_URL=postgresql://old-app:' "$WORK/api/.env.production")"
    rm -f "$WORK/switch-plain"
}

test_prod_an_orphan_app_role_is_dropped_so_create_never_stalls() {
    write_prod_env_files
    fresh_prod_target
    sql -c "CREATE ROLE altune_prod_app LOGIN PASSWORD 'lost'"
    pg_move move prod
    check "a move with an app role whose URL is lost succeeds" 0 "$?"
    check_out "the orphan role is reported" "it existed with no stored URL"
    check "the orphan role is gone" 0 "$(sql -c "SELECT count(*) FROM pg_roles WHERE rolname = 'altune_prod_app'")"
}

test_pg_env_from_url_drops_inherited_variables() {
    local got
    got=$(
        . "$HERE/deploy/prod_host.sh"
        . "$HERE/deploy/ops/pg-lib.sh"
        export PGPORT=1 PGUSER=inherited PGPASSWORD=inherited PGSSLMODE=disable PGCONNECT_TIMEOUT=99 PGDATABASE=inherited PGHOST=inherited
        pg_env_from_url 'postgresql://u:p@h/db' 2>&1
        printf '%s|%s|%s|%s|%s|%s|%s' "${PGHOST-unset}" "${PGPORT-unset}" "${PGUSER-unset}" "${PGPASSWORD-unset}" "${PGSSLMODE-unset}" "${PGCONNECT_TIMEOUT-unset}" "${PGDATABASE-unset}"
    )
    check "a URL without a port, password-less parts or sslmode inherits nothing" "h|unset|u|p|unset|unset|db" "$got"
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
    check_out "the refusal says the copy no longer matches" "the copy in altune_staging no longer matches the live old database"
    check_out "the refusal says what to do next" "set the copy aside and move again"
    check_out "the refusal names the rename step" "RENAME TO altune_staging_unfinished_"
    check_out "the refusal names the move to run after the rename" "bash deploy/ops/pg-move.sh move staging"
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
build_config_check_image
PG_TEST_TLS=1 PG_TEST_ALTUNE_NET=1 PG_TEST_PUBLISH=${PG_MOVE_NEW_PORT:-} start_cluster "$CLUSTER" "$WORK/store"
docker network connect bridge "$CLUSTER" || { printf 'FAIL: the cluster cannot reach the old database\n'; exit 1; }
sql -c "CREATE ROLE altune_staging_owner LOGIN CREATEROLE BYPASSRLS PASSWORD 'pw'" -c "CREATE ROLE altune_prod_owner LOGIN CREATEROLE BYPASSRLS PASSWORD 'pw'" \
    -c "CREATE ROLE altune_pg_health NOLOGIN"
start_old_database
setup_tree
write_docker_shim
test_prod_roles_take_tls_only
test_prod_refuses_while_go_api_runs
test_prod_check_writes_nothing
test_prod_check_fails_on_the_env_that_broke_the_window
test_prod_move
test_prod_rerun_after_a_rollback_replaces_the_copy
test_prod_rerun_refuses_when_env_points_at_the_copy
test_prod_rerun_refuses_while_something_uses_the_copy
test_prod_a_late_failure_keeps_the_env_and_a_rerun_replaces_the_copy
test_prod_an_installed_env_that_fails_the_config_check_is_rolled_back
test_prod_an_orphan_app_role_is_dropped_so_create_never_stalls
test_a_restarting_gotrue_blocks_the_dark_run_clean_up
test_pg_env_from_url_drops_inherited_variables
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
