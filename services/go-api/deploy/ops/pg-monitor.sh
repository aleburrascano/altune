#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")/../.." || exit
. deploy/prod_host.sh
. deploy/ops/pg-lib.sh

USAGE="usage: pg-monitor.sh check <staging>"
MIN_FREE_BYTES="${PG_MIN_FREE_BYTES:-3221225472}"
DISK_PATH="${PG_DISK_PATH:-/}"
MAX_WAL_BYTES="${PG_MAX_WAL_BYTES:-536870912}"
MAX_READY_FILES="${PG_MAX_READY_FILES:-3}"
MAX_BASE_AGE_HOURS="${PG_MAX_BASE_AGE_HOURS:-192}"
MAX_DUMP_AGE_HOURS="${PG_MAX_DUMP_AGE_HOURS:-26}"
PGDATA_DIR=/var/lib/postgresql/data
BAD=0

bad() {
    log "FAILED: $*"
    BAD=1
}

good() {
    log "ok: $*"
}

hours_since() {
    local when=$1
    printf '%s' $(( ($(date -u +%s) - $(date -u -d "$when" +%s)) / 3600 ))
}

check_container() {
    local health
    health=$(docker inspect -f '{{.State.Health.Status}}' "$PG_CONTAINER" 2>/dev/null || true)
    if [ "$health" = healthy ]; then good "$PG_CONTAINER is healthy"; else bad "$PG_CONTAINER health is '${health:-missing}'"; fi
}

check_disk() {
    local free
    free=$(df -B1 --output=avail "$DISK_PATH" | tail -1 | tr -d ' ')
    if [ "$free" -ge "$MIN_FREE_BYTES" ]; then
        good "disk: $((free / 1048576)) MiB free on $DISK_PATH (floor $((MIN_FREE_BYTES / 1048576)) MiB)"
    else
        bad "disk: only $((free / 1048576)) MiB free on $DISK_PATH, floor is $((MIN_FREE_BYTES / 1048576)) MiB"
    fi
}

check_wal_size() {
    local bytes
    bytes=$(docker exec "$PG_CONTAINER" du -sb "$PGDATA_DIR/pg_wal" | cut -f1)
    if [ "$bytes" -le "$MAX_WAL_BYTES" ]; then
        good "pg_wal holds $((bytes / 1048576)) MiB (ceiling $((MAX_WAL_BYTES / 1048576)) MiB)"
    else
        bad "pg_wal holds $((bytes / 1048576)) MiB, over the $((MAX_WAL_BYTES / 1048576)) MiB ceiling; archiving is not keeping up and the disk will fill"
    fi
}

check_archiver() {
    local ready failing
    ready=$(docker exec "$PG_CONTAINER" ls "$PGDATA_DIR/pg_wal/archive_status" | grep -c '\.ready$' || true)
    if [ "$ready" -le "$MAX_READY_FILES" ]; then
        good "WAL archive lag: $ready segment(s) waiting (limit $MAX_READY_FILES)"
    else
        bad "WAL archive lag: $ready segment(s) waiting to be archived, limit is $MAX_READY_FILES"
    fi
    failing=$(pg_psql -c "SELECT COALESCE(last_failed_time > COALESCE(last_archived_time, '-infinity'), false) FROM pg_stat_archiver")
    if [ "$failing" = f ]; then good "WAL archiver: last attempt succeeded"; else bad "WAL archiver: the last archive attempt failed (see pg_stat_archiver and the container log)"; fi
}

check_base_backup() {
    local listing newest age
    if ! listing=$(walg backup-list --json 2>/dev/null); then
        bad "base backup: cannot list backups in the bucket"
        return 0
    fi
    newest=$(jq -r 'if type == "array" then (map(.time) | max // empty) else empty end' <<<"$listing" 2>/dev/null || true)
    if [ -z "$newest" ]; then
        bad "base backup: none in the bucket"
        return 0
    fi
    age=$(hours_since "$newest")
    if [ "$age" -le "$MAX_BASE_AGE_HOURS" ]; then good "base backup: newest is ${age}h old (limit ${MAX_BASE_AGE_HOURS}h)"; else bad "base backup: newest is ${age}h old, limit is ${MAX_BASE_AGE_HOURS}h"; fi
}

check_dump() {
    local listing newest age
    if ! listing=$(walg st ls "dumps/$TIER/" 2>/dev/null); then
        bad "dump: cannot list dumps in the bucket"
        return 0
    fi
    newest=$(awk '$1 == "obj" && $NF ~ /\.dump$/ { print $3 " " $4 }' <<<"$listing" | sort | tail -1)
    if [ -z "$newest" ]; then
        bad "dump: none in the bucket for $TIER"
        return 0
    fi
    age=$(hours_since "$newest UTC")
    if [ "$age" -le "$MAX_DUMP_AGE_HOURS" ]; then good "dump: newest is ${age}h old (limit ${MAX_DUMP_AGE_HOURS}h)"; else bad "dump: newest is ${age}h old, limit is ${MAX_DUMP_AGE_HOURS}h"; fi
}

if [ "${1:-}" != check ] || [ $# -ne 2 ]; then
    echo "$USAGE" >&2
    exit 2
fi
TIER=$2
require_tier "$TIER"
require_command jq
require_pg_running
check_container
check_disk
check_wal_size
check_archiver
check_base_backup
check_dump
if [ "$BAD" -ne 0 ]; then
    log "FAILED: postgres monitor found a problem on $TIER"
    exit 1
fi
log "postgres monitor passed on $TIER"
