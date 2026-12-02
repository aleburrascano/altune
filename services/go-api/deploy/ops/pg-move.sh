#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")/../.." || exit
. deploy/prod_host.sh
. deploy/ops/pg-lib.sh

USAGE="usage: pg-move.sh <move|rollback> <staging>"
[ $# -eq 2 ] || { echo "$USAGE" >&2; exit 2; }
ACTION=$1
TIER=$2
require_tier "$TIER"

APP_ENV=".env.$TIER"
MIGRATE_ENV=".env.migrate.$TIER"
STAGED_ENV=".env.migrate.$TIER.pg"
DATABASE="altune_$TIER"
STAMP=$(date -u +%Y%m%dT%H%M%SZ)
DUMP_FILE=""
EXTENSIONS="pg_trgm uuid-ossp pgcrypto"

cleanup() {
    [ -z "$DUMP_FILE" ] || rm -f -- "$DUMP_FILE" "$DUMP_FILE.err"
}
trap cleanup EXIT

url_of() {
    ENV_FILE=$1 read_env_var MIGRATE_DATABASE_URL
}

restore_env_files() {
    local stamp=$1
    cp -p -- "$MIGRATE_ENV.bak-pg-$stamp" "$MIGRATE_ENV"
    cp -p -- "$APP_ENV.bak-pg-$stamp" "$APP_ENV"
}

in_pg() {
    docker exec -i "$PG_CONTAINER" "$@"
}

counts_of() {
    in_pg psql -X -q -At -v ON_ERROR_STOP=1 "$1" -c "$COUNTS_SQL"
}

RESTORED_MARK="altune-pg-move: restored and verified"

target_table_count() {
    in_pg psql -X -q -At -v ON_ERROR_STOP=1 "$1" -c "SELECT count(*) FROM pg_tables WHERE schemaname IN ('public', 'auth')"
}

mark_restored() {
    pg_psql -c "COMMENT ON DATABASE \"$DATABASE\" IS '$RESTORED_MARK'" >/dev/null
}

is_marked_restored() {
    [ "$(pg_psql -c "SELECT coalesce(shobj_description(oid, 'pg_database'), '') FROM pg_database WHERE datname = '$DATABASE'")" = "$RESTORED_MARK" ]
}

refuse_unfinished_restore() {
    local aside="${DATABASE}_unfinished_$STAMP"
    log "FAILED: $DATABASE holds tables, but no restore into it finished cleanly (indexes, triggers or constraints may be missing, and a count match would not show it)"
    log "keep it aside and start over: docker exec $PG_CONTAINER psql -U postgres -c 'ALTER DATABASE $DATABASE RENAME TO $aside', then bash deploy/ops/pg-up.sh $TIER, then run this again"
    exit 1
}

dump_source() {
    local source_url=$1
    DUMP_FILE=$(umask 077 && mktemp "$PG_SECRETS_DIR/move.XXXXXX")
    log "dumping public and auth from the old $TIER database into a mode-600 temp file (read-only)"
    (umask 077 && in_pg pg_dump --format=custom --no-owner --no-privileges --schema=public --schema=auth \
        "$source_url" >"$DUMP_FILE") || { log "FAILED: pg_dump of the old $TIER database"; exit 1; }
}

install_extensions() {
    local source_url=$1 name schema
    for name in $EXTENSIONS; do
        schema=$(in_pg psql -X -q -At -v ON_ERROR_STOP=1 "$source_url" -c "SELECT extnamespace::regnamespace FROM pg_extension WHERE extname = '$name'")
        [ -n "$schema" ] || continue
        if ! [[ $schema =~ ^[a-z_]+$ ]]; then
            log "FAILED: extension $name sits in an unexpected schema '$schema'"
            exit 1
        fi
        pg_psql -d "$DATABASE" -c "CREATE SCHEMA IF NOT EXISTS \"$schema\"" -c "CREATE EXTENSION IF NOT EXISTS \"$name\" SCHEMA \"$schema\"" \
            -c "GRANT USAGE ON SCHEMA \"$schema\" TO \"altune_${TIER}_owner\"" >/dev/null
        log "extension $name installed in schema $schema, as on the old database"
    done
}

restore_into_target() {
    local target_url=$1 errors
    log "restoring into $DATABASE"
    (umask 077 && in_pg pg_restore --no-owner --no-privileges --dbname "$target_url" <"$DUMP_FILE" 2>"$DUMP_FILE.err") || true
    sed -i '/^pg_restore: error: could not execute query: ERROR:  schema "public" already exists$/d' "$DUMP_FILE.err"
    errors=$(grep -c '^pg_restore: error' "$DUMP_FILE.err" || true)
    if [ "$errors" != 0 ]; then
        log "FAILED: pg_restore reported $errors error(s); first ones:"
        grep '^pg_restore: error' "$DUMP_FILE.err" | head -5 | cut -c1-220 >&2
        exit 1
    fi
}

verify_counts() {
    local source_url=$1 target_url=$2 want got
    want=$(counts_of "$source_url")
    got=$(counts_of "$target_url")
    if [ -z "$want" ]; then
        log "FAILED: the old $TIER database has no public tables to copy; refusing to call an empty move a success"
        exit 1
    fi
    if [ "$want" != "$got" ]; then
        log "FAILED: row counts differ after the restore:"
        diff <(printf '%s\n' "$want") <(printf '%s\n' "$got") >&2 || true
        exit 1
    fi
    log "row counts match across $(grep -c . <<<"$got") tables"
}

install_new_env() {
    cp -p -- "$MIGRATE_ENV" "$MIGRATE_ENV.bak-pg-$STAMP"
    cp -p -- "$APP_ENV" "$APP_ENV.bak-pg-$STAMP"
    (umask 077 && cp -- "$STAGED_ENV" "$MIGRATE_ENV.new" && mv -- "$MIGRATE_ENV.new" "$MIGRATE_ENV")
    log "the old env files are kept as $MIGRATE_ENV.bak-pg-$STAMP and $APP_ENV.bak-pg-$STAMP"
}

switch_app_role() {
    bash deploy/ops/db-role.sh create "$TIER" &&
        bash deploy/ops/db-role.sh switch "$TIER" &&
        bash deploy/ops/db-role.sh check "$TIER"
}

do_move() {
    local old_url new_url
    require_pg_running
    if [ ! -f "$MIGRATE_ENV" ] || [ ! -f "$APP_ENV" ]; then
        log "FAILED: $MIGRATE_ENV and $APP_ENV must both exist"
        exit 1
    fi
    if grep -q "@$PG_HOST:" "$MIGRATE_ENV"; then
        log "$TIER already uses the in-house cluster; nothing to do"
        return 0
    fi
    [ -f "$STAGED_ENV" ] || { log "FAILED: $STAGED_ENV not found; run deploy/ops/pg-up.sh $TIER first"; exit 1; }
    old_url=$(url_of "$MIGRATE_ENV")
    new_url=$(url_of "$STAGED_ENV")
    if [ -z "$old_url" ] || [ -z "$new_url" ]; then
        log "FAILED: a MIGRATE_DATABASE_URL is empty"
        exit 1
    fi
    if [ "$(target_table_count "$new_url")" != 0 ]; then
        is_marked_restored || refuse_unfinished_restore
        log "$DATABASE already holds a verified restore (an earlier move stopped after it); checking the counts against the old database instead of restoring again"
        verify_counts "$old_url" "$new_url"
    else
        dump_source "$old_url"
        install_extensions "$old_url"
        restore_into_target "$new_url"
        verify_counts "$old_url" "$new_url"
        mark_restored
        rm -f -- "$DUMP_FILE" "$DUMP_FILE.err"
        DUMP_FILE=""
    fi
    install_new_env
    if ! switch_app_role; then
        (umask 077 && cp -- "$MIGRATE_ENV" "$STAGED_ENV")
        restore_env_files "$STAMP"
        log "FAILED: the app role could not be set up; the old env files are back in place (the new database keeps its data)"
        exit 1
    fi
    log "$TIER now points at the in-house cluster; release the running sha to pick it up"
}

do_rollback() {
    local newest stamp
    newest=$(find . -maxdepth 1 -name "$MIGRATE_ENV.bak-pg-*" -printf '%f\n' | sort | tail -1)
    if [ -z "$newest" ]; then
        log "FAILED: no $MIGRATE_ENV.bak-pg-* to restore"
        exit 1
    fi
    stamp=${newest##*.bak-pg-}
    [ -f "$APP_ENV.bak-pg-$stamp" ] || { log "FAILED: $APP_ENV.bak-pg-$stamp is missing"; exit 1; }
    restore_env_files "$stamp"
    log "$TIER env files restored from the $stamp backup; release the running sha to point it back at the old database"
}

case "$ACTION" in
    move) do_move ;;
    rollback) do_rollback ;;
    *) echo "$USAGE" >&2; exit 2 ;;
esac
