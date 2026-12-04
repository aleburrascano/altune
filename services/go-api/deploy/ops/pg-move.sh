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

PRELUDE_SQL="SET LOCAL TIME ZONE 'UTC'; SET LOCAL DateStyle = 'ISO, MDY'; SET LOCAL IntervalStyle = 'postgres'; SET LOCAL extra_float_digits = 1; SET LOCAL bytea_output = 'hex';"
GO_API_CHECK_IMAGE="${GO_API_CHECK_IMAGE:-}"
GOTRUE_SECRETS_DIR="${GOTRUE_SECRETS_DIR:-$HOME/altune-gotrue}"
CANDIDATE_ENV=""
REPLACE_TARGET=""
RESUMING=""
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
    [ -z "$CANDIDATE_ENV" ] || rm -f -- "$CANDIDATE_ENV"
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
    out=$(printf 'BEGIN READ ONLY;\n%s\n%s\n%s\nROLLBACK;\n' "$PRELUDE_SQL" "$MOVE_COUNTS_SQL" "$MOVE_DIGEST_SQL" | psql_url "$1") ||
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

log_set_aside_steps() {
    local aside="${DATABASE}_unfinished_$STAMP"
    log "set the copy aside and move again: docker exec $PG_CONTAINER psql -U postgres -c 'ALTER DATABASE $DATABASE RENAME TO $aside', then bash deploy/ops/pg-up.sh $TIER, then bash deploy/ops/pg-move.sh move $TIER"
}

refuse_unfinished_restore() {
    log "FAILED: $DATABASE holds tables, but no restore into it finished cleanly (indexes, triggers or constraints may be missing, and a count match would not show it)"
    log_set_aside_steps
    exit 1
}

verify_failed() {
    if [ -n "$RESUMING" ]; then
        log "the copy in $DATABASE no longer matches the live old database; writes there since the restore (a phone refreshing its token) change rows, so a resume cannot succeed"
        log_set_aside_steps
    fi
    exit 1
}

state_is_quiet() {
    case $1 in
        "" | exited | created) return 0 ;;
        *) return 1 ;;
    esac
}

container_state() {
    docker inspect -f '{{.State.Status}}' "$1" 2>/dev/null || true
}

require_prod_quiet() {
    local name state running=""
    for name in $GO_API_CONTAINERS; do
        state=$(container_state "$name")
        state_is_quiet "$state" || running+=" $name($state)"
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
        verify_failed
    fi
    if [ "$(counts_part "$want")" != "$(counts_part "$got")" ]; then
        log "FAILED: row counts differ after the restore:"
        diff <(counts_part "$want") <(counts_part "$got") >&2 || true
        verify_failed
    fi
    if [ "$want" != "$got" ]; then
        log "FAILED: the counts match but auth row contents differ after the restore (sessions and refresh tokens must be identical):"
        diff <(printf '%s\n' "$want") <(printf '%s\n' "$got") >&2 || true
        verify_failed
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
    if ! state_is_quiet "$state"; then
        log "FAILED: $DATABASE holds only an empty auth schema from a dark GoTrue run, but $GOTRUE_CONTAINER is $state; stop it first: docker stop $GOTRUE_CONTAINER"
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

env_points_at_cluster() {
    grep -qE "@($PG_HOST|altune-pg):" "$MIGRATE_ENV" || grep -qE "^[[:space:]]*(export[[:space:]]+)?DATABASE_URL=.*@($PG_HOST|altune-pg):" "$APP_ENV"
}

refuse_env_points_at_copy() {
    log "FAILED: $TIER's env already points at the in-house cluster ($MIGRATE_ENV or $APP_ENV names $PG_HOST), so $DATABASE may hold rows $TIER wrote; refusing to touch it"
    log "to start over: bash deploy/ops/pg-move.sh rollback $TIER, release the old sha so nothing uses $DATABASE, then run move again"
    exit 1
}

plan_replacing_the_copy() {
    local state
    state=$(container_state "$GOTRUE_CONTAINER")
    if ! state_is_quiet "$state"; then
        log "FAILED: $DATABASE holds a copy from an earlier attempt, but $GOTRUE_CONTAINER is $state and holds it open; stop it first: docker stop $GOTRUE_CONTAINER"
        exit 1
    fi
    REPLACE_TARGET=1
    log "$DATABASE holds a copy from an earlier attempt; $TIER's env points at the old database, no go-api runs and $GOTRUE_CONTAINER is stopped, so the copy is replaced from a fresh snapshot (after the new dump succeeds)"
}

app_role_name() {
    local role
    role=$(ENV_FILE=$STAGED_ENV read_env_var APP_ROLE || true)
    role=${role:-altune_${TIER}_app}
    [[ $role =~ ^[a-z_][a-z0-9_]*$ ]] || { log "FAILED: bad APP_ROLE '$role' in $STAGED_ENV"; exit 1; }
    printf '%s' "$role"
}

recreate_target() {
    local app_role tmp
    app_role=$(app_role_name)
    log "dropping the earlier copy $DATABASE and its app role $app_role (the role's stored password is lost with the rollback; db-role.sh create makes a new one)"
    pg_psql -c "DROP DATABASE \"$DATABASE\"" >/dev/null ||
        { log "FAILED: could not drop $DATABASE (something is connected to it?); nothing else changed"; exit 1; }
    if ! pg_psql -c "DROP ROLE IF EXISTS \"$app_role\"" >/dev/null || ! pg_psql -c "CREATE DATABASE \"$DATABASE\" OWNER \"altune_${TIER}_owner\"" >/dev/null; then
        log "FAILED: $DATABASE was dropped but not recreated; no env points at it, so nothing is lost. Run bash deploy/ops/pg-up.sh $TIER, then this again"
        exit 1
    fi
    tmp=$(umask 077 && mktemp "$STAGED_ENV.XXXXXX")
    grep -v '^APP_DATABASE_URL=' "$STAGED_ENV" >"$tmp" || true
    mv -- "$tmp" "$STAGED_ENV"
    log "recreated $DATABASE empty, owned by altune_${TIER}_owner"
}

drop_orphan_app_role() {
    local role
    role=$(app_role_name)
    [ "$(pg_psql -c "SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '$role')")" = t ] || return 0
    [ -z "$(ENV_FILE=$STAGED_ENV read_env_var APP_DATABASE_URL || true)" ] || return 0
    pg_psql -c "DROP ROLE \"$role\"" >/dev/null ||
        { log "FAILED: $role exists, its URL is stored nowhere, and it cannot be dropped; drop it by hand, then run this again"; exit 1; }
    log "dropped the app role $role: it existed with no stored URL (an earlier attempt, rolled back), and db-role.sh create makes a new one"
}

candidate_app_url() {
    local stored
    stored=$(ENV_FILE=$STAGED_ENV read_env_var APP_DATABASE_URL || true)
    if [ -n "$stored" ] && [[ $stored == *"@$PG_HOST:"* ]]; then
        printf '%s' "$stored"
        return 0
    fi
    printf 'postgresql://%s:preflight@%s' "$(app_role_name)" "${NEW_URL#*@}"
}

auth_base_url() {
    local file=$GOTRUE_SECRETS_DIR/$TIER.env base
    if [ ! -f "$file" ]; then
        log "FAILED: $file not found; run deploy/ops/gotrue-up.sh $TIER first (the auth URLs to check come from its API_EXTERNAL_URL)"
        exit 1
    fi
    base=$(ENV_FILE=$file read_env_var API_EXTERNAL_URL || true)
    [ -n "$base" ] || { log "FAILED: API_EXTERNAL_URL is empty in $file"; exit 1; }
    printf '%s' "${base%/}"
}

redact_urls() {
    sed -E 's#(://[^:/@ ]*):[^@ ]*@#\1:***@#g'
}

run_config_check() {
    local file=$1 image=$GO_API_CHECK_IMAGE out
    if [ -z "$image" ]; then
        image=altune-go-api:preflight
        docker build -q -f deploy/Dockerfile -t "$image" --build-arg "GIT_SHA=$(git rev-parse HEAD 2>/dev/null || echo unknown)" . >/dev/null ||
            { log "FAILED: could not build the go-api image to check the config with"; return 1; }
    fi
    if out=$(docker run --rm --env-file "$file" "$image" check-config 2>&1); then
        log "go-api's own config check passed: $out"
        return 0
    fi
    log "FAILED: go-api would refuse to start with this env:"
    redact_urls <<<"$out" >&2
    return 1
}

preflight_config() {
    [ "$TIER" = prod ] || return 0
    local base
    if ! grep -qE '^[[:space:]]*ENV=production[[:space:]]*$' "$APP_ENV"; then
        log "FAILED: $APP_ENV must say ENV=production; any other value skips the production-only rules this check exists for"
        exit 1
    fi
    base=$(auth_base_url)
    CANDIDATE_ENV=$(umask 077 && mktemp "$PG_SECRETS_DIR/candidate-env.XXXXXX")
    grep -vE '^[[:space:]]*(DATABASE_URL|SUPABASE_PROJECT_URL|SUPABASE_JWT_JWKS_URL)=' "$APP_ENV" >"$CANDIDATE_ENV" || true
    printf 'DATABASE_URL=%s\nSUPABASE_PROJECT_URL=%s\nSUPABASE_JWT_JWKS_URL=%s/auth/v1/.well-known/jwks.json\n' \
        "$(candidate_app_url)" "$base" "$base" >>"$CANDIDATE_ENV"
    log "checking the would-be $TIER env: $APP_ENV with DATABASE_URL for the app role on the in-house cluster and the auth URLs of $base"
    run_config_check "$CANDIDATE_ENV" || exit 1
    rm -f -- "$CANDIDATE_ENV"
    CANDIDATE_ENV=""
}

plaintext_url_of() {
    printf '%s?sslmode=disable' "${1%%\?*}"
}

preflight_tls() {
    [ "$TIER" = prod ] || return 0
    local url=$NEW_URL who="the owner role" stored got
    stored=$(ENV_FILE=$STAGED_ENV read_env_var APP_DATABASE_URL || true)
    if [ -n "$stored" ] && [[ $stored == *"@$PG_HOST:"* ]]; then
        url=$stored
        who="the app role"
    fi
    got=$(psql_url "$url" -c "SELECT ssl FROM pg_stat_ssl WHERE pid = pg_backend_pid()") ||
        { log "FAILED: cannot connect to $DATABASE as $who with the URL in $STAGED_ENV; is TLS on and the URL's sslmode require? run deploy/ops/pg-up.sh $TIER"; exit 1; }
    [ "$got" = t ] || { log "FAILED: the connection to $DATABASE as $who is not encrypted; run deploy/ops/pg-up.sh $TIER"; exit 1; }
    if psql_url "$(plaintext_url_of "$url")" -c 'SELECT 1' >/dev/null 2>&1; then
        log "FAILED: $DATABASE accepts a plaintext connection as $who; the prod roles must be hostssl only"
        exit 1
    fi
    log "TLS: connected to $DATABASE as $who encrypted, and a plaintext attempt is refused"
    if [ "$who" = "the owner role" ]; then
        if [ "$(pg_psql -c "SELECT count(*) FROM pg_hba_file_rules WHERE type = 'hostssl' AND 'altune_prod' = ANY(database) AND '$(app_role_name)' = ANY(user_name)")" = 0 ]; then
            log "FAILED: pg_hba.conf has no hostssl rule for $(app_role_name); run deploy/ops/pg-up.sh $TIER"
            exit 1
        fi
        log "the app role does not exist yet, so it is not connected as; pg_hba.conf has its hostssl rule, and db-role.sh check proves its connection is encrypted inside the move"
    fi
}

do_move() {
    require_pg_running
    require_env_files
    if [ "$TIER" = prod ]; then
        ! env_points_at_cluster || refuse_env_points_at_copy
    elif grep -q "@$PG_HOST:" "$MIGRATE_ENV"; then
        log "$TIER already uses the in-house cluster; nothing to do"
        return 0
    fi
    load_urls
    preflight_config
    [ "$TIER" != prod ] || require_prod_quiet
    read_target_tables "$NEW_URL"
    if [ "$TARGET_TABLES" != 0 ]; then
        if [ "$TIER" = prod ]; then
            plan_replacing_the_copy
            restore_fresh
        elif is_marked_restored; then
            log "$DATABASE already holds a verified restore (an earlier move stopped after it); checking the counts against the old database instead of restoring again"
            RESUMING=1
            verify_fingerprints "$(fingerprint_of "$OLD_URL")" "$(fingerprint_of "$NEW_URL")"
            RESUMING=""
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
    drop_orphan_app_role
    install_new_env
    if ! switch_app_role; then
        (umask 077 && cp -- "$MIGRATE_ENV" "$STAGED_ENV")
        restore_env_files "$STAMP"
        log "FAILED: the app role could not be set up; the old env files are back in place (the new database keeps its data)"
        exit 1
    fi
    if [ "$TIER" = prod ] && ! run_config_check "$APP_ENV"; then
        (umask 077 && cp -- "$MIGRATE_ENV" "$STAGED_ENV")
        restore_env_files "$STAMP"
        log "FAILED: the installed $APP_ENV does not pass go-api's config check; the old env files are back in place"
        exit 1
    fi
    lap "env and roles"
    log "timing: $TIMINGS, total ${SECONDS}s"
    log "$TIER now points at the in-house cluster. Next: bash deploy/ops/gotrue-up.sh $TIER (the restored auth schema belongs to altune_${TIER}_owner until auth-role.sql hands it to GoTrue's role), then release the running sha to pick it up"
}

restore_fresh() {
    dump_source "$OLD_URL"
    lap "dump"
    [ -z "$REPLACE_TARGET" ] || recreate_target
    install_extensions "$OLD_URL"
    restore_into_target "$NEW_URL"
    lap "restore"
    verify_fingerprints "$WANT" "$(fingerprint_of "$NEW_URL")"
    mark_restored
    rm -f -- "$DUMP_FILE" "$DUMP_FILE.err"
    DUMP_FILE=""
    lap "verify"
}

check_source_snapshot() {
    local tables fingerprint
    open_source_snapshot "$OLD_URL"
    fingerprint=$(snapshot_fingerprint)
    tables=$(grep -cE "$COUNT_LINE_RE" <<<"$fingerprint" || true)
    in_pg_url "$OLD_URL" pg_dump --schema-only --no-owner --no-privileges --schema=public --schema=auth --snapshot="$SNAPSHOT" >/dev/null ||
        { log "FAILED: pg_dump could not read the exported snapshot of the old $TIER database"; exit 1; }
    close_snapshot
    log "old database: exported a read-only snapshot, counted $tables tables through it, pg_dump read it, rolled it back"
}

do_check() {
    local state name
    require_pg_running
    require_env_files
    if [ "$TIER" = prod ]; then
        ! env_points_at_cluster || refuse_env_points_at_copy
    elif grep -q "@$PG_HOST:" "$MIGRATE_ENV"; then
        log "$TIER already uses the in-house cluster; nothing to move"
        return 0
    fi
    load_urls
    preflight_config
    preflight_tls
    check_source_snapshot
    read_target_tables "$NEW_URL"
    if [ "$TARGET_TABLES" = 0 ]; then
        log "target $DATABASE: empty, ready for the move"
    elif [ "$TIER" = prod ]; then
        state=$(container_state "$GOTRUE_CONTAINER")
        if state_is_quiet "$state"; then
            log "target $DATABASE: holds a copy from an earlier attempt; the move would drop it and its app role and restore a fresh snapshot"
        else
            log "FAILED: target $DATABASE holds a copy from an earlier attempt, but $GOTRUE_CONTAINER is $state; the move would refuse (docker stop $GOTRUE_CONTAINER)"
            exit 1
        fi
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
            if state_is_quiet "$state"; then
                log "go-api container $name: ${state:-absent} (quiet)"
            else
                log "go-api container $name: $state (must be stopped before the move)"
            fi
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
