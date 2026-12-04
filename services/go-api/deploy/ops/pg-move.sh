#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")/../.." || exit
. deploy/prod_host.sh
. deploy/ops/pg-lib.sh

USAGE="usage: pg-move.sh <move|check|rollback> <staging|prod>"
[ $# -eq 2 ] || { echo "$USAGE" >&2; exit 2; }
ACTION=$1
TIER=$2
require_tier "$TIER"

ENV_NAME=$(env_name_of "$TIER")
APP_ENV=".env.$ENV_NAME"
MIGRATE_ENV=".env.migrate.$ENV_NAME"
STAGED_ENV=".env.migrate.$ENV_NAME.pg"
DATABASE="altune_$TIER"
STAMP=$(date -u +%Y%m%dT%H%M%SZ)
DUMP_FILE=""
SNAP_OPEN=""
EXTENSIONS="pg_trgm uuid-ossp pgcrypto"
GO_API_CONTAINERS="${GO_API_PROD_CONTAINERS:-altune-go-api-blue altune-go-api-green altune-go-api}"
GOTRUE_CONTAINER="${GOTRUE_CONTAINER:-altune-$TIER-gotrue}"
LOCK_FILE="${LOCK_FILE:-$HOME/.altune-staging.lock}"
LOCK_TIMEOUT="${LOCK_TIMEOUT:-60}"
TIMINGS=""
LAP_START=$SECONDS

PRELUDE_SQL="SET TIME ZONE 'UTC'; SET DateStyle = 'ISO, MDY'; SET IntervalStyle = 'postgres'; SET extra_float_digits = 1; SET bytea_output = 'hex';"
MOVE_COUNTS_SQL="SELECT schemaname || '.' || tablename || '|' || (xpath('/row/c/text()', query_to_xml(format('SELECT count(*) AS c FROM %I.%I', schemaname, tablename), false, true, '')))[1]::text FROM pg_tables WHERE schemaname IN ('public', 'auth');"
MOVE_DIGEST_SQL="SELECT t || '|digest|' || coalesce((xpath('/row/d/text()', query_to_xml(format('SELECT md5(string_agg(x::text, chr(10) ORDER BY x::text COLLATE \"C\")) AS d FROM %s x', t), false, true, '')))[1]::text, 'empty') FROM unnest(ARRAY['auth.users', 'auth.identities', 'auth.sessions', 'auth.refresh_tokens']) t WHERE to_regclass(t) IS NOT NULL;"
COUNT_LINE_RE='^[a-z_]+\.[a-z_]+\|[0-9]+$'

close_snapshot() {
    [ -n "$SNAP_OPEN" ] || return 0
    SNAP_OPEN=""
    if [ -n "${SRC_PID:-}" ] && kill -0 "$SRC_PID" 2>/dev/null; then
        printf 'ROLLBACK;\n\\q\n' >&"${SRC[1]}" || true
        wait "$SRC_PID" 2>/dev/null || true
    fi
}

cleanup() {
    [ -z "$DUMP_FILE" ] || rm -f -- "$DUMP_FILE" "$DUMP_FILE.err"
    close_snapshot
}
trap cleanup EXIT
trap '' PIPE

lap() {
    TIMINGS+="${TIMINGS:+, }$1 $((SECONDS - LAP_START))s"
    LAP_START=$SECONDS
}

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

psql_url() {
    local url=$1
    shift
    in_pg_url "$url" psql -X -q -At -v ON_ERROR_STOP=1 "$@"
}

fingerprint_of() {
    local out
    out=$(printf '%s\n%s\n%s\n' "$PRELUDE_SQL" "$MOVE_COUNTS_SQL" "$MOVE_DIGEST_SQL" | psql_url "$1") ||
        { log "FAILED: could not read the row counts of a database"; exit 1; }
    LC_ALL=C sort <<<"$out"
}

RESTORED_MARK="altune-pg-move: restored and verified"

read_target_tables() {
    TARGET_TABLES=$(psql_url "$1" -c "SELECT count(*) FROM pg_tables WHERE schemaname IN ('public', 'auth')") ||
        { log "FAILED: cannot read $DATABASE on the in-house cluster (is the owner URL in $STAGED_ENV right?)"; exit 1; }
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

container_state() {
    docker inspect -f '{{.State.Status}}' "$1" 2>/dev/null || true
}

require_prod_quiet() {
    local name state running=""
    for name in $GO_API_CONTAINERS; do
        state=$(container_state "$name")
        case $state in
            "" | exited | created) ;;
            *) running+=" $name($state)" ;;
        esac
    done
    if [ -n "$running" ]; then
        log "FAILED: prod go-api is not stopped:$running"
        log "stop it first: docker stop $GO_API_CONTAINERS, then run this again"
        exit 1
    fi
    require_command flock
    exec 9>"$LOCK_FILE"
    flock -w "$LOCK_TIMEOUT" 9 || { log "FAILED: a release or backup holds $LOCK_FILE; waited ${LOCK_TIMEOUT}s"; exit 1; }
    log "prod go-api is stopped and $LOCK_FILE is held, so no release can start while this runs"
}

open_source_snapshot() {
    local url=$1
    coproc SRC { psql_url "$url"; }
    SNAP_OPEN=1
    printf 'BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY;\n%s\nSELECT pg_export_snapshot();\n' "$PRELUDE_SQL" >&"${SRC[1]}"
    IFS= read -r SNAPSHOT <&"${SRC[0]}" || true
    if ! [[ ${SNAPSHOT:-} =~ ^[0-9A-F-]+$ ]]; then
        log "FAILED: could not open a read-only snapshot on the old $TIER database"
        exit 1
    fi
}

snapshot_fingerprint() {
    local line out=""
    printf '%s\n%s\nSELECT %s;\n' "$MOVE_COUNTS_SQL" "$MOVE_DIGEST_SQL" "'--end--'" >&"${SRC[1]}"
    while IFS= read -r line <&"${SRC[0]}"; do
        [ "$line" != "--end--" ] || { printf '%s' "$out" | LC_ALL=C sort; return 0; }
        out+="$line"$'\n'
    done
    log "FAILED: the snapshot session on the old $TIER database ended early"
    exit 1
}

dump_source() {
    local source_url=$1
    DUMP_FILE=$(umask 077 && mktemp "$PG_SECRETS_DIR/move.XXXXXX")
    open_source_snapshot "$source_url"
    WANT=$(snapshot_fingerprint)
    log "dumping public and auth from the old $TIER database into a mode-600 temp file (read-only)"
    (umask 077 && in_pg_url "$source_url" pg_dump --format=custom --no-owner --no-privileges --schema=public --schema=auth \
        --snapshot="$SNAPSHOT" >"$DUMP_FILE") || { log "FAILED: pg_dump of the old $TIER database"; exit 1; }
    close_snapshot
}

install_extensions() {
    local source_url=$1 name schema
    for name in $EXTENSIONS; do
        schema=$(psql_url "$source_url" -c "SELECT extnamespace::regnamespace FROM pg_extension WHERE extname = '$name'")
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
    (umask 077 && in_pg_url "$target_url" pg_restore --no-owner --no-privileges --dbname "$DATABASE" <"$DUMP_FILE" 2>"$DUMP_FILE.err") || true
    sed -i '/^pg_restore: error: could not execute query: ERROR:  schema "public" already exists$/d' "$DUMP_FILE.err"
    errors=$(grep -c '^pg_restore: error' "$DUMP_FILE.err" || true)
    if [ "$errors" != 0 ]; then
        log "FAILED: pg_restore reported $errors error(s); first ones:"
        grep '^pg_restore: error' "$DUMP_FILE.err" | head -5 | cut -c1-220 >&2
        exit 1
    fi
}

counts_part() {
    grep -E "$COUNT_LINE_RE" <<<"$1" || true
}

verify_fingerprints() {
    local want=$1 got=$2
    if ! grep -qE '^public\.' <<<"$want"; then
        log "FAILED: the old $TIER database has no public tables to copy; refusing to call an empty move a success"
        exit 1
    fi
    if [ "$(counts_part "$want")" != "$(counts_part "$got")" ]; then
        log "FAILED: row counts differ after the restore:"
        diff <(counts_part "$want") <(counts_part "$got") >&2 || true
        exit 1
    fi
    if [ "$want" != "$got" ]; then
        log "FAILED: the counts match but auth row contents differ after the restore (sessions and refresh tokens must be identical):"
        diff <(printf '%s\n' "$want") <(printf '%s\n' "$got") >&2 || true
        exit 1
    fi
    log "row counts match across $(counts_part "$got" | grep -c .) tables, and users, identities, sessions and refresh tokens are identical row for row"
}

install_new_env() {
    cp -p -- "$MIGRATE_ENV" "$MIGRATE_ENV.bak-pg-$STAMP"
    cp -p -- "$APP_ENV" "$APP_ENV.bak-pg-$STAMP"
    (umask 077 && cp -- "$STAGED_ENV" "$MIGRATE_ENV.new" && mv -- "$MIGRATE_ENV.new" "$MIGRATE_ENV")
    log "the old env files are kept as $MIGRATE_ENV.bak-pg-$STAMP and $APP_ENV.bak-pg-$STAMP"
}

switch_app_role() {
    bash deploy/ops/db-role.sh create "$ENV_NAME" &&
        bash deploy/ops/db-role.sh switch "$ENV_NAME" &&
        bash deploy/ops/db-role.sh check "$ENV_NAME"
}

is_dark_run_residue() {
    [ "$(pg_psql -d "$DATABASE" -c "SELECT (SELECT count(*) FROM pg_tables WHERE schemaname NOT IN ('pg_catalog', 'information_schema', 'auth')) = 0 AND (SELECT count(*) FROM auth.users) = 0 AND (SELECT count(*) FROM auth.sessions) = 0 AND (SELECT count(*) FROM auth.refresh_tokens) = 0" 2>/dev/null || true)" = t ]
}

clear_dark_run_residue() {
    local state
    state=$(container_state "$GOTRUE_CONTAINER")
    if [ "$state" = running ]; then
        log "FAILED: $DATABASE holds only an empty auth schema from a dark GoTrue run, but $GOTRUE_CONTAINER is running; stop it first: docker stop $GOTRUE_CONTAINER"
        exit 1
    fi
    pg_psql -d "$DATABASE" -c "DROP SCHEMA auth CASCADE" >/dev/null
    log "dropped the empty auth schema a dark GoTrue run left in $DATABASE (0 users, 0 sessions, 0 refresh tokens); the restore brings the real one"
}

require_env_files() {
    if [ ! -f "$MIGRATE_ENV" ] || [ ! -f "$APP_ENV" ]; then
        log "FAILED: $MIGRATE_ENV and $APP_ENV must both exist"
        exit 1
    fi
}

load_urls() {
    [ -f "$STAGED_ENV" ] || { log "FAILED: $STAGED_ENV not found; run deploy/ops/pg-up.sh $TIER first"; exit 1; }
    OLD_URL=$(url_of "$MIGRATE_ENV")
    NEW_URL=$(url_of "$STAGED_ENV")
    if [ -z "$OLD_URL" ] || [ -z "$NEW_URL" ]; then
        log "FAILED: a MIGRATE_DATABASE_URL is empty"
        exit 1
    fi
}

do_move() {
    require_pg_running
    require_env_files
    if grep -q "@$PG_HOST:" "$MIGRATE_ENV"; then
        log "$TIER already uses the in-house cluster; nothing to do"
        return 0
    fi
    load_urls
    [ "$TIER" != prod ] || require_prod_quiet
    read_target_tables "$NEW_URL"
    if [ "$TARGET_TABLES" != 0 ]; then
        if is_marked_restored; then
            log "$DATABASE already holds a verified restore (an earlier move stopped after it); checking the counts against the old database instead of restoring again"
            verify_fingerprints "$(fingerprint_of "$OLD_URL")" "$(fingerprint_of "$NEW_URL")"
            lap "verify"
        elif is_dark_run_residue; then
            clear_dark_run_residue
            restore_fresh
        else
            refuse_unfinished_restore
        fi
    else
        restore_fresh
    fi
    install_new_env
    if ! switch_app_role; then
        (umask 077 && cp -- "$MIGRATE_ENV" "$STAGED_ENV")
        restore_env_files "$STAMP"
        log "FAILED: the app role could not be set up; the old env files are back in place (the new database keeps its data)"
        exit 1
    fi
    lap "env and roles"
    log "timing: $TIMINGS, total ${SECONDS}s"
    log "$TIER now points at the in-house cluster; release the running sha to pick it up"
}

restore_fresh() {
    dump_source "$OLD_URL"
    lap "dump"
    install_extensions "$OLD_URL"
    restore_into_target "$NEW_URL"
    lap "restore"
    verify_fingerprints "$WANT" "$(fingerprint_of "$NEW_URL")"
    mark_restored
    rm -f -- "$DUMP_FILE" "$DUMP_FILE.err"
    DUMP_FILE=""
    lap "verify"
}

do_check() {
    local state name
    require_pg_running
    require_env_files
    if grep -q "@$PG_HOST:" "$MIGRATE_ENV"; then
        log "$TIER already uses the in-house cluster; nothing to move"
        return 0
    fi
    load_urls
    log "old database: $(fingerprint_of "$OLD_URL" | grep -cE "$COUNT_LINE_RE") tables counted in $((SECONDS - LAP_START))s"
    read_target_tables "$NEW_URL"
    if [ "$TARGET_TABLES" = 0 ]; then
        log "target $DATABASE: empty, ready for the move"
    elif is_marked_restored; then
        log "target $DATABASE: holds a verified restore; the move would verify it and resume"
    elif is_dark_run_residue; then
        log "target $DATABASE: holds only an empty auth schema from a dark GoTrue run; the move would drop it (GoTrue must be stopped) and restore"
    else
        refuse_unfinished_restore
    fi
    if [ "$TIER" = prod ]; then
        for name in $GO_API_CONTAINERS; do
            state=$(container_state "$name")
            case $state in
                "" | exited | created) log "go-api container $name: ${state:-absent} (quiet)" ;;
                *) log "go-api container $name: $state (must be stopped before the move)" ;;
            esac
        done
    fi
    log "check passed on $TIER"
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
    check) do_check ;;
    rollback) do_rollback ;;
    *) echo "$USAGE" >&2; exit 2 ;;
esac
