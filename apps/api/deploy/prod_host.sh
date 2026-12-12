#!/usr/bin/env bash
set -euo pipefail

COMPOSE_FILE=deploy/compose.prod.yml
CADDYFILE=deploy/Caddyfile
UPSTREAM_FILE=deploy/caddy/upstream.conf
LEGACY_UPSTREAM_FILE=caddy/upstream.conf
PUBLIC_HEALTH_URL=""
HEALTH_TIMEOUT="${HEALTH_TIMEOUT:-180}"
DRAIN_SECONDS="${DRAIN_SECONDS:-20}"
MIGRATION_SEARCH_PATH="\"\$user\", public, extensions"

token_failures() {
    grep -E 'permission denied|persisting rotated refresh token failed|refresh_token_already_used|read-only token refresh failed at status: status 400|read-only token refresh failed at password_grant' || true
}

use_compose_file() {
    COMPOSE_FILE=$1
}

compose() {
    local git_sha
    git_sha=$(git rev-parse HEAD 2>/dev/null) || git_sha=unknown
    GIT_SHA="$git_sha" docker compose -f "$COMPOSE_FILE" "$@"
}

log() {
    printf '[deploy] %s\n' "$*" >&2
}

write_upstream() {
    mkdir -p "$(dirname "$UPSTREAM_FILE")"
    printf 'reverse_proxy altune-go-api-%s:8000\n' "$1" >"$UPSTREAM_FILE"
}

seed_upstream_if_missing() {
    if [ -f "$UPSTREAM_FILE" ]; then
        return 0
    fi
    mkdir -p "$(dirname "$UPSTREAM_FILE")"
    if [ -f "$LEGACY_UPSTREAM_FILE" ]; then
        log "adopting the pre-move upstream file at $LEGACY_UPSTREAM_FILE"
        mv "$LEGACY_UPSTREAM_FILE" "$UPSTREAM_FILE"
        return 0
    fi
    if grep -qx altune-go-api < <(docker ps --format '{{.Names}}'); then
        log "first blue-green deploy: holding Caddy on the legacy container during the swap"
        printf 'reverse_proxy altune-go-api:8000\n' >"$UPSTREAM_FILE"
    else
        write_upstream blue
    fi
}

active_color() {
    seed_upstream_if_missing
    local color
    color=$(sed -n 's/.*altune-go-api-\(blue\|green\):8000.*/\1/p' "$UPSTREAM_FILE" | head -1)
    printf '%s' "${color:-blue}"
}

idle_color() {
    if [ "$1" = blue ]; then echo green; else echo blue; fi
}

host_caddyfile_hash() {
    sha256sum "$CADDYFILE" | cut -d' ' -f1
}

container_caddyfile_hash() {
    compose exec -T caddy sha256sum /etc/caddy/Caddyfile | cut -d' ' -f1
}

sync_caddyfile() {
    local host container
    host=$(host_caddyfile_hash)
    container=$(container_caddyfile_hash || true)
    [ "$host" = "$container" ] && return 0
    log "Caddyfile drift: host=$host container=$container, recreating caddy"
    compose run --rm --no-deps caddy caddy validate --config /etc/caddy/Caddyfile || return 1
    compose up -d --no-deps --force-recreate caddy
    container=$(container_caddyfile_hash || true)
    [ "$host" = "$container" ] && return 0
    log "FAILED: caddy still serves a different Caddyfile: host=$host container=$container"
    return 1
}

reload_caddy() {
    sync_caddyfile || return 1
    compose exec -T caddy caddy reload --config /etc/caddy/Caddyfile
}

wait_healthy() {
    local color=$1
    local deadline=$((SECONDS + HEALTH_TIMEOUT))
    while [ "$SECONDS" -lt "$deadline" ]; do
        if compose exec -T caddy wget -q -O /dev/null "http://altune-go-api-$color:8000/health"; then
            return 0
        fi
        sleep 3
    done
    return 1
}

resolve_public_health_url() {
    local ENV_FILE=$1
    if [ ! -r "$ENV_FILE" ]; then
        log "FAILED: cannot read $ENV_FILE for PUBLIC_HEALTH_URL"
        exit 1
    fi
    PUBLIC_HEALTH_URL=$(read_env_var PUBLIC_HEALTH_URL || true)
    if [ -z "$PUBLIC_HEALTH_URL" ]; then
        log "FAILED: PUBLIC_HEALTH_URL is unset in $ENV_FILE"
        exit 1
    fi
    if ! [[ $PUBLIC_HEALTH_URL =~ ^https?://[^[:space:]]+$ ]]; then
        log "FAILED: PUBLIC_HEALTH_URL in $ENV_FILE is not an http(s) URL: '$PUBLIC_HEALTH_URL'"
        exit 1
    fi
}

verify_public() {
    curl -fsS -o /dev/null --max-time 10 --retry 5 --retry-delay 3 "$PUBLIC_HEALTH_URL"
}

auth_route_goes_to_go_api() {
    local route
    route=$(grep -A2 -E '^[[:space:]]*handle[[:space:]]+/auth/v1/\*' "$CADDYFILE" || true)
    grep -qF "import /etc/caddy/$1" <<<"$route"
}

verify_auth_jwks() {
    local upstream=$1 jwks_url=$2 body
    shift 2
    if ! auth_route_goes_to_go_api "$upstream"; then
        log "auth guard skipped: $CADDYFILE does not route /auth/v1 to go-api through $upstream"
        return 0
    fi
    command -v jq >/dev/null || { log "FAILED: jq not found on PATH; cannot check the auth keys"; return 1; }
    if ! body=$("$@" wget -q -O - "$jwks_url"); then
        log "FAILED: GET $jwks_url did not answer 200"
        return 1
    fi
    if ! jq -e '(.keys | length) >= 1 and all(.keys[]; .alg == "ES256" and (has("d") | not))' <<<"$body" >/dev/null 2>&1; then
        log "FAILED: $jwks_url does not serve ES256 public keys only (at least one)"
        return 1
    fi
    log "auth guard ok: $jwks_url serves ES256 keys"
}

flip_to() {
    write_upstream "$1"
    reload_caddy
}


read_env_var() {
    grep -E "^[[:space:]]*$1=" "$ENV_FILE" | head -1 | sed -E "s/^[[:space:]]*$1=//"
}

migrate_database_url() {
    local file=$1 mode migrator_url
    if [ ! -f "$file" ]; then
        log "FAILED: $file not found; schema changes need the migrator URL (MIGRATE_DATABASE_URL), kept apart from the app env"
        return 1
    fi
    mode=$(stat -c %a "$file")
    if [ "${mode: -2}" != 00 ]; then
        log "FAILED: $file is mode $mode; it holds the migrator credential, so chmod 600 it"
        return 1
    fi
    migrator_url=$(ENV_FILE=$file read_env_var MIGRATE_DATABASE_URL)
    if [ -z "$migrator_url" ]; then
        log "FAILED: MIGRATE_DATABASE_URL is unset or empty in $file"
        return 1
    fi
    printf '%s' "$migrator_url"
}

migration_versions() {
    local file
    for file in "$MIGRATIONS_DIR"/*.sql; do
        basename "$file" .sql
    done | sort -V
}

psql_value() {
    psql "$MIGRATE_DATABASE_URL" -tA -v ON_ERROR_STOP=1 -c "$1"
}

ensure_migration_tracker() {
    psql_value 'CREATE TABLE IF NOT EXISTS schema_migrations (
        version text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now());' >/dev/null
}

tracked_migration_count() {
    psql_value 'SELECT count(*) FROM schema_migrations;'
}

schema_is_present() {
    [ "$(psql_value "SELECT to_regclass('public.tracks') IS NOT NULL;")" = t ]
}

adopt_existing_schema() {
    [ "$(tracked_migration_count)" = 0 ] || return 0
    schema_is_present || return 0
    log "adopting existing $MIGRATE_TIER schema as the migration baseline"
    local version
    for version in $(migration_versions); do
        psql_value "INSERT INTO schema_migrations (version) VALUES ('$version') ON CONFLICT DO NOTHING;" >/dev/null
    done
}

migration_forbids_transaction() {
    local statements
    statements=$(sed -E 's/--.*//' "$1")
    grep -Eqi '^[[:space:]]*--[[:space:]]*migrate:no-transaction[[:space:]]*$' "$1" ||
        grep -qiw CONCURRENTLY <<<"$statements"
}

apply_migration_file() {
    local version=$1 file="$MIGRATIONS_DIR/$1.sql"
    local psql_args=("$MIGRATE_DATABASE_URL" -v ON_ERROR_STOP=1)
    if migration_forbids_transaction "$file"; then
        log "$version is no-transaction: applying it in autocommit"
    else
        psql_args+=(--single-transaction)
    fi
    psql "${psql_args[@]}" -c "SET search_path TO $MIGRATION_SEARCH_PATH" -f "$file" \
        -c "INSERT INTO schema_migrations (version) VALUES ('$version');"
}

pending_migration_versions() {
    local applied version
    applied=$(psql_value 'SELECT version FROM schema_migrations;') || return 1
    for version in $(migration_versions); do
        grep -qxF -- "$version" <<<"$applied" || echo "$version"
    done
}

prune_snapshots() {
    local keep=5 dumps
    dumps=$(printf '%s\n' "$SNAPSHOT_DIR/$MIGRATE_TIER"-*.dump | sort -r)
    printf '%s\n' "$dumps" | tail -n +$((keep + 1)) | while IFS= read -r old; do
        rm -f -- "$old"
    done
}

snapshot_database() {
    SNAPSHOT_DIR="${SNAPSHOT_DIR:-$HOME/altune-snapshots}"
    local file
    file="$SNAPSHOT_DIR/$MIGRATE_TIER-$(date -u +%Y%m%dT%H%M%SZ)-before-$1.dump"
    if ! (umask 077 && mkdir -p "$SNAPSHOT_DIR") || ! chmod 700 "$SNAPSHOT_DIR"; then
        log "FAILED: cannot create private snapshot dir $SNAPSHOT_DIR"
        exit 1
    fi
    log "snapshotting $MIGRATE_TIER database to $file"
    if ! (umask 077 && pg_dump --format=custom --file "$file" "$MIGRATE_DATABASE_URL"); then
        rm -f -- "$file"
        log "FAILED: snapshot $file could not be written; no migration applied"
        exit 1
    fi
    prune_snapshots
}

apply_new_migrations() {
    local pending version
    if ! pending=$(pending_migration_versions); then
        log "FAILED: cannot read schema_migrations; no snapshot taken, no migration applied"
        exit 1
    fi
    [ -n "$pending" ] || return 0
    snapshot_database "$(head -1 <<<"$pending")"
    for version in $pending; do
        log "applying $MIGRATE_TIER migration $version"
        apply_migration_file "$version"
    done
}

require_psql() {
    command -v psql >/dev/null || { log "FAILED: psql not found on PATH"; exit 1; }
}

apply_migrations() {
    MIGRATE_TIER=$1
    require_psql
    ensure_migration_tracker
    adopt_existing_schema
    apply_new_migrations
}

capture_upstream() {
    PREVIOUS_UPSTREAM=$(cat "$UPSTREAM_FILE")
}

restore_upstream() {
    printf '%s\n' "$PREVIOUS_UPSTREAM" >"$UPSTREAM_FILE"
    reload_caddy
}
