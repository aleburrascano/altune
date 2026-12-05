#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")/../.." || exit
. deploy/prod_host.sh
. deploy/ops/pg-lib.sh

USAGE="usage: pg-backup.sh dump <staging|prod> | pg-backup.sh base"
KEEP_DUMPS="${PG_KEEP_DUMPS:-2}"
KEEP_BASE="${PG_KEEP_BASE_BACKUPS:-2}"
STAMP_RE='^[0-9]{8}T[0-9]{6}Z$'

SNAP_OPEN=""

close_snapshot() {
    [ -n "$SNAP_OPEN" ] || return 0
    { printf 'ROLLBACK;\n\\q\n' >&"${SNAP[1]}"; } 2>/dev/null || true
    wait "$SNAP_PID" 2>/dev/null || true
    SNAP_OPEN=""
}

cleanup_container_tmp() {
    docker exec "$PG_CONTAINER" rm -f /tmp/altune-dump.tmp /tmp/altune-dump.counts >/dev/null 2>&1 || true
}

open_snapshot() {
    coproc SNAP { docker exec -i "$PG_CONTAINER" psql -X -q -At -v ON_ERROR_STOP=1 -U postgres -d "$DATABASE"; }
    SNAP_OPEN=1
    printf 'BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY;\nSELECT pg_export_snapshot();\n' >&"${SNAP[1]}"
    IFS= read -r SNAPSHOT <&"${SNAP[0]}" || true
    if ! [[ ${SNAPSHOT:-} =~ ^[0-9A-F-]+$ ]]; then
        log "FAILED: could not export a snapshot of $DATABASE (is the database there?)"
        exit 1
    fi
}

read_counts() {
    local line
    printf '%s\nSELECT %s;\n' "$COUNTS_SQL" "'--end--'" >&"${SNAP[1]}"
    COUNTS=""
    while IFS= read -r line <&"${SNAP[0]}"; do
        [ "$line" != "--end--" ] || break
        COUNTS+="$line"$'\n'
    done
    if [ -z "$COUNTS" ]; then
        log "FAILED: $DATABASE has no tables to count; refusing to ship an empty dump"
        exit 1
    fi
}

remote_size() {
    walg st ls "dumps/$TIER/" | awk -v n="$1" '$1 == "obj" && $NF == n { print $2 }'
}

upload_dump() {
    local stamp=$1 size remote
    docker exec -i -u postgres "$PG_CONTAINER" sh -c 'cat > /tmp/altune-dump.counts' <<<"$COUNTS"
    docker exec -u postgres "$PG_CONTAINER" bash -euo pipefail -c '
        umask 077
        pg_dump -U postgres -Fc --snapshot="$1" -f /tmp/altune-dump.tmp "$2"
        wal-g st put --no-compress --no-encrypt /tmp/altune-dump.tmp "$3.dump"
        wal-g st put --no-compress --no-encrypt /tmp/altune-dump.counts "$3.counts"
    ' _ "$SNAPSHOT" "$DATABASE" "dumps/$TIER/$stamp"
    size=$(docker exec "$PG_CONTAINER" stat -c %s /tmp/altune-dump.tmp)
    remote=$(remote_size "$stamp.dump")
    if [ -z "$remote" ] || [ "$remote" != "$size" ]; then
        log "FAILED: dump $stamp.dump is ${remote:-missing} bytes in the bucket, $size bytes made; keeping older dumps"
        exit 1
    fi
    log "dump dumps/$TIER/$stamp.dump is in the bucket ($size bytes)"
}

prune_dumps() {
    local names count stamp
    names=$(walg st ls "dumps/$TIER/" | awk '$1 == "obj" && $NF ~ /\.dump$/ { sub(/\.dump$/, "", $NF); print $NF }' | sort -r)
    count=$(grep -c . <<<"$names" || true)
    [ "$count" -gt "$KEEP_DUMPS" ] || return 0
    for stamp in $(tail -n +$((KEEP_DUMPS + 1)) <<<"$names"); do
        [[ $stamp =~ $STAMP_RE ]] || { log "FAILED: refusing to prune unexpected name '$stamp'"; exit 1; }
        walg st rm "dumps/$TIER/$stamp.dump"
        walg st rm "dumps/$TIER/$stamp.counts"
        log "pruned dumps/$TIER/$stamp (keeping the newest $KEEP_DUMPS)"
    done
}

do_dump() {
    TIER=${1:-}
    require_tier "$TIER"
    DATABASE="altune_$TIER"
    require_pg_running
    trap 'close_snapshot; cleanup_container_tmp' EXIT
    open_snapshot
    read_counts
    upload_dump "$(date -u +%Y%m%dT%H%M%SZ)"
    close_snapshot
    prune_dumps
}

do_base() {
    require_pg_running
    walg backup-push /var/lib/postgresql/data
    walg delete retain FULL "$KEEP_BASE" --confirm
    local listed
    listed=$(walg backup-list --json | jq 'length')
    if [ "$listed" -lt 1 ]; then
        log "FAILED: no base backup is listed after backup-push"
        exit 1
    fi
    log "base backups in the bucket: $listed"
}

require_command jq
case "${1:-}" in
    dump) shift; do_dump "$@" ;;
    base) do_base ;;
    *) echo "$USAGE" >&2; exit 2 ;;
esac
