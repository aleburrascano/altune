#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")/../.." || exit
. deploy/prod_host.sh
. deploy/ops/pg-lib.sh

USAGE="usage: pg-up.sh <staging|prod>"
[ $# -eq 1 ] || { echo "$USAGE" >&2; exit 2; }
TIER=$1
require_tier "$TIER"

OWNER_ROLE="altune_${TIER}_owner"
APP_ROLE_NAME="altune_${TIER}_app"
HEALTH_ROLE=altune_pg_health
DATABASE="altune_${TIER}"
ENV_NAME=$(env_name_of "$TIER")
STAGED_ENV=".env.migrate.$ENV_NAME.pg"
LIVE_MIGRATE_ENV=".env.migrate.$ENV_NAME"
HEALTH_TIMEOUT="${PG_HEALTH_TIMEOUT:-180}"

mode_of() {
    stat -c %a "$1"
}

require_secrets() {
    if [ ! -d "$PG_SECRETS_DIR" ] || [ "$(mode_of "$PG_SECRETS_DIR")" != 700 ]; then
        log "FAILED: $PG_SECRETS_DIR must be a directory with mode 700"
        exit 1
    fi
    local file=$PG_SECRETS_DIR/oci.env key
    if [ ! -f "$file" ] || [ "$(mode_of "$file")" != 600 ]; then
        log "FAILED: $file must exist with mode 600 (the bucket key: AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY)"
        exit 1
    fi
    for key in AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY; do
        grep -Eq "^$key=.+" "$file" || { log "FAILED: $key is unset in $file"; exit 1; }
    done
}

ensure_superuser_env() {
    local file=$PG_SECRETS_DIR/pg.env
    if [ -f "$file" ]; then
        [ "$(mode_of "$file")" = 600 ] || { log "FAILED: $file must be mode 600"; exit 1; }
        return 0
    fi
    require_command openssl
    (umask 077 && printf 'POSTGRES_PASSWORD=%s\n' "$(openssl rand -hex 24)" >"$file")
    log "created $file (mode 600) for the superuser, which only the unix socket inside the container can use"
}

wait_pg_healthy() {
    local deadline=$((SECONDS + HEALTH_TIMEOUT)) health
    while [ "$SECONDS" -lt "$deadline" ]; do
        health=$(docker inspect -f '{{.State.Health.Status}}' "$PG_CONTAINER" 2>/dev/null || true)
        [ "$health" = healthy ] && return 0
        sleep 2
    done
    log "FAILED: $PG_CONTAINER not healthy after ${HEALTH_TIMEOUT}s"
    docker logs --tail 40 "$PG_CONTAINER" >&2 || true
    exit 1
}

role_exists() {
    [ "$(pg_psql -c "SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '$OWNER_ROLE')")" = t ]
}

database_exists() {
    [ "$(pg_psql -c "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = '$DATABASE')")" = t ]
}

owner_url_is_stored() {
    [ -f "$STAGED_ENV" ] || { [ -f "$LIVE_MIGRATE_ENV" ] && grep -q "@$PG_HOST:" "$LIVE_MIGRATE_ENV"; }
}

set_owner_password() {
    local password=$1
    pg_psql >/dev/null <<SQL
\\set pw '$password'
ALTER ROLE "$OWNER_ROLE" PASSWORD :'pw';
SQL
    log "set the password of $OWNER_ROLE"
}

ensure_owner_role() {
    local password
    if ! role_exists; then
        password=$(openssl rand -hex 24)
        pg_psql -c "CREATE ROLE \"$OWNER_ROLE\" LOGIN CREATEROLE BYPASSRLS NOSUPERUSER NOCREATEDB NOREPLICATION" >/dev/null
    elif owner_url_is_stored; then
        return 0
    else
        password=$(openssl rand -hex 24)
    fi
    set_owner_password "$password"
    (umask 077 && printf 'MIGRATE_DATABASE_URL=postgresql://%s:%s@%s:5432/%s?sslmode=require\nAPP_ROLE=%s\n' \
        "$OWNER_ROLE" "$password" "$PG_HOST" "$DATABASE" "$APP_ROLE_NAME" >"$STAGED_ENV")
    log "wrote $STAGED_ENV (mode 600); pg-move.sh puts it in place"
}

require_tls_on() {
    if [ "$(pg_psql -c 'SHOW ssl')" != on ]; then
        log "FAILED: $PG_CONTAINER runs with ssl off; the volume $PG_TLS_VOLUME must hold ssl.conf, server.crt and server.key"
        exit 1
    fi
    if [ "$PG_TLS_STATE" = renewed ]; then
        pg_psql -c 'SELECT pg_reload_conf()' >/dev/null
        log "the server certificate was renewed and the running server reloaded it"
    fi
    log "TLS is on (certificate in volume $PG_TLS_VOLUME, valid ${PG_TLS_VALID_DAYS} days, renewed by this script within ${PG_TLS_RENEW_BEFORE_DAYS} days of its end)"
}

require_tls_in_staged_env() {
    [ -f "$STAGED_ENV" ] || return 0
    grep -q '^MIGRATE_DATABASE_URL=.*sslmode=disable' "$STAGED_ENV" || return 0
    local tmp
    tmp=$(umask 077 && mktemp "$STAGED_ENV.XXXXXX")
    sed -E '/^MIGRATE_DATABASE_URL=/ s/sslmode=disable/sslmode=require/' "$STAGED_ENV" >"$tmp"
    chmod --reference="$STAGED_ENV" "$tmp"
    mv "$tmp" "$STAGED_ENV"
    log "$STAGED_ENV now says sslmode=require (it said disable; the prod roles refuse plaintext)"
}

ensure_health_role() {
    pg_psql >/dev/null <<SQL
DO \$\$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '$HEALTH_ROLE') THEN
        CREATE ROLE "$HEALTH_ROLE" NOLOGIN;
    END IF;
END \$\$;
GRANT EXECUTE ON FUNCTION pg_catalog.pg_ls_waldir(), pg_catalog.pg_ls_archive_statusdir() TO "$HEALTH_ROLE";
GRANT "$HEALTH_ROLE" TO "$OWNER_ROLE" WITH ADMIN OPTION, INHERIT FALSE, SET FALSE;
SQL
    log "$HEALTH_ROLE can run pg_ls_waldir and pg_ls_archive_statusdir and nothing else; $OWNER_ROLE may hand it to the app role but not use it"
}

ensure_database() {
    if database_exists; then
        return 0
    fi
    pg_psql -c "CREATE DATABASE \"$DATABASE\" OWNER \"$OWNER_ROLE\"" >/dev/null
    log "created database $DATABASE"
}

container_id() {
    docker inspect -f '{{.Id}}' "$PG_CONTAINER" 2>/dev/null || true
}

take_base_after_recreate() {
    [ "$(container_id)" != "$CONTAINER_BEFORE" ] || return 0
    log "the cluster container was recreated; taking a fresh base backup"
    if ! bash deploy/ops/pg-backup.sh base; then
        log "FAILED: the base backup after the recreate failed; run 'bash deploy/ops/pg-backup.sh base' before anything relies on the restore drill"
        exit 1
    fi
}

require_command docker
require_command openssl
require_secrets
ensure_superuser_env
use_compose_file deploy/compose.postgres.yml
log "building the cluster image"
compose build
ensure_pg_tls
log "starting the cluster"
CONTAINER_BEFORE=$(container_id)
compose up -d --build
wait_pg_healthy
require_tls_on
ensure_owner_role
require_tls_in_staged_env
ensure_health_role
ensure_database
take_base_after_recreate
log "cluster up; $DATABASE ready"
