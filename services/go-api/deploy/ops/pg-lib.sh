#!/usr/bin/env bash
PG_CONTAINER="${PG_CONTAINER:-altune-pg}"
PG_SECRETS_DIR="${PG_SECRETS_DIR:-$HOME/altune-pg}"
PG_HOST=172.30.0.2
PG_IMAGE="${PG_IMAGE:-altune-postgres:17.6-walg3.0.10}"
PG_TLS_VOLUME="${PG_TLS_VOLUME:-altune-pg-tls}"
PG_TLS_RENEW_BEFORE_DAYS="${PG_TLS_RENEW_BEFORE_DAYS:-60}"
PG_TLS_VALID_DAYS="${PG_TLS_VALID_DAYS:-3650}"
PG_TLS_SETUP_FILE="$(dirname "${BASH_SOURCE[0]}")/../postgres/tls-setup.sh"
export PG_IMAGE PG_TLS_VOLUME
COUNTS_SQL="SELECT table_schema || '.' || table_name || '|' || (xpath('/row/c/text()', query_to_xml(format('SELECT count(*) AS c FROM %I.%I', table_schema, table_name), false, true, '')))[1]::text FROM information_schema.tables WHERE table_type = 'BASE TABLE' AND (table_schema = 'public' OR (table_schema = 'auth' AND table_name = 'users')) ORDER BY 1;"
export PG_CONTAINER PG_SECRETS_DIR PG_HOST

table_counts() {
    pg_psql -d "$1" -c "$COUNTS_SQL"
}

ensure_pg_tls() {
    docker volume create "$PG_TLS_VOLUME" >/dev/null
    PG_TLS_STATE=$(docker run --rm -i --user root --entrypoint sh -v "$PG_TLS_VOLUME:/tls" \
        -e "RENEW_DAYS=$PG_TLS_RENEW_BEFORE_DAYS" -e "VALID_DAYS=$PG_TLS_VALID_DAYS" -e "PG_HOST=$PG_HOST" \
        "$PG_IMAGE" -s <"$PG_TLS_SETUP_FILE") || { log "FAILED: could not create the server key and certificate in volume $PG_TLS_VOLUME"; return 1; }
    case $PG_TLS_STATE in
        kept | created | renewed) ;;
        *) log "FAILED: unexpected answer from the certificate step: $PG_TLS_STATE"; return 1 ;;
    esac
}

pg_psql() {
    docker exec -i "$PG_CONTAINER" psql -X -q -At -v ON_ERROR_STOP=1 -U postgres "$@"
}

walg() {
    docker exec -i -u postgres "$PG_CONTAINER" wal-g "$@"
}

require_tier() {
    case "$1" in
        staging | prod) ;;
        *) log "FAILED: unknown tier '$1'; the in-house cluster serves staging and prod"; exit 2 ;;
    esac
}

env_name_of() {
    case "$1" in
        prod) printf production ;;
        *) printf '%s' "$1" ;;
    esac
}

require_pg_running() {
    local state
    state=$(docker inspect -f '{{.State.Status}}' "$PG_CONTAINER" 2>/dev/null || true)
    if [ "$state" != running ]; then
        log "FAILED: container $PG_CONTAINER is '${state:-missing}'; run deploy/ops/pg-up.sh <staging|prod>"
        exit 1
    fi
}

require_command() {
    command -v "$1" >/dev/null || { log "FAILED: $1 not found on PATH"; exit 1; }
}
