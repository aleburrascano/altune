#!/usr/bin/env bash
PG_CONTAINER="${PG_CONTAINER:-altune-pg}"
PG_SECRETS_DIR="${PG_SECRETS_DIR:-$HOME/altune-pg}"
PG_HOST=172.30.0.2
COUNTS_SQL="SELECT table_schema || '.' || table_name || '|' || (xpath('/row/c/text()', query_to_xml(format('SELECT count(*) AS c FROM %I.%I', table_schema, table_name), false, true, '')))[1]::text FROM information_schema.tables WHERE table_type = 'BASE TABLE' AND (table_schema = 'public' OR (table_schema = 'auth' AND table_name = 'users')) ORDER BY 1;"
export PG_CONTAINER PG_SECRETS_DIR PG_HOST

table_counts() {
    pg_psql -d "$1" -c "$COUNTS_SQL"
}

pg_psql() {
    docker exec -i "$PG_CONTAINER" psql -X -q -At -v ON_ERROR_STOP=1 -U postgres "$@"
}

walg() {
    docker exec -i -u postgres "$PG_CONTAINER" wal-g "$@"
}

require_tier() {
    case "$1" in
        staging) ;;
        *) log "FAILED: unknown tier '$1'; the in-house cluster serves staging only in phase 1"; exit 2 ;;
    esac
}

require_pg_running() {
    local state
    state=$(docker inspect -f '{{.State.Status}}' "$PG_CONTAINER" 2>/dev/null || true)
    if [ "$state" != running ]; then
        log "FAILED: container $PG_CONTAINER is '${state:-missing}'; run deploy/ops/pg-up.sh staging"
        exit 1
    fi
}

require_command() {
    command -v "$1" >/dev/null || { log "FAILED: $1 not found on PATH"; exit 1; }
}
