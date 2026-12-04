#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")/../.." || exit
. deploy/prod_host.sh
. deploy/ops/pg-lib.sh

USAGE="usage: pg-restore-drill.sh <staging|prod>"
RECOVERY_TIMEOUT="${PG_DRILL_TIMEOUT:-180}"
ARCHIVE_TIMEOUT="${PG_DRILL_ARCHIVE_TIMEOUT:-90}"
read -r -a EXTRA_RUN_ARGS <<<"${PG_DRILL_RUN_ARGS:-}"
RECOVER_SCRIPT=$(cat <<'SCRIPT'
set -eu
gosu postgres wal-g backup-fetch "$PGDATA" LATEST
gosu postgres touch "$PGDATA/recovery.signal"
chmod 700 "$PGDATA"
exec gosu postgres postgres "$@"
SCRIPT
)
SCRATCH="altune-pg-drill-$$"
POSTGRES_ARGS=(-c config_file=/etc/altune-pg/postgresql.conf -c hba_file=/etc/altune-pg/pg_hba.conf -c archive_mode=off -c archive_command=/bin/true)

[ $# -eq 1 ] || { echo "$USAGE" >&2; exit 2; }
TIER=$1
require_tier "$TIER"
DATABASE="altune_$TIER"

umask 077
WORK=$(mktemp -d)
cleanup() {
    docker rm -fv "$SCRATCH" >/dev/null 2>&1 || true
    rm -rf "$WORK"
}
trap cleanup EXIT

scratch_psql() {
    docker exec -i "$SCRATCH" psql -X -q -At -v ON_ERROR_STOP=1 -U postgres "$@"
}

write_storage_env() {
    docker inspect -f '{{range .Config.Env}}{{println .}}{{end}}' "$PG_CONTAINER" | grep -E '^(WALG_|AWS_)' >"$WORK/storage.env" || true
    [ -s "$WORK/storage.env" ] || { log "FAILED: $PG_CONTAINER has no WALG_/AWS_ storage settings to restore from"; exit 1; }
}

require_backups_exist() {
    local dumps counts bases
    dumps=$(walg st ls "dumps/$TIER/" 2>/dev/null | awk '$1 == "obj" && $NF ~ /\.dump$/ { print $NF }' | sort | tail -1) || true
    if [ -z "$dumps" ]; then
        log "FAILED: no dump in the bucket under dumps/$TIER/"
        exit 1
    fi
    DUMP_STAMP=${dumps%.dump}
    counts=$(walg st ls "dumps/$TIER/" | awk -v n="$DUMP_STAMP.counts" '$1 == "obj" && $NF == n { print $2 }')
    if [ -z "$counts" ] || [ "$counts" -eq 0 ]; then
        log "FAILED: dump $DUMP_STAMP has no row-count manifest in the bucket"
        exit 1
    fi
    if [ "$(walg st ls "dumps/$TIER/" | awk -v n="$dumps" '$1 == "obj" && $NF == n { print $2 }')" -eq 0 ]; then
        log "FAILED: dump $dumps is 0 bytes in the bucket"
        exit 1
    fi
    bases=$(walg backup-list --json 2>/dev/null | jq 'if type == "array" then length else 0 end' 2>/dev/null || echo 0)
    if [ "$bases" -lt 1 ]; then
        log "FAILED: no base backup in the bucket"
        exit 1
    fi
}

start_scratch() {
    local image options=()
    image=$(docker inspect -f '{{.Config.Image}}' "$PG_CONTAINER")
    while [ $# -gt 0 ] && [ "$1" != -- ]; do
        options+=("$1")
        shift
    done
    shift
    docker rm -fv "$SCRATCH" >/dev/null 2>&1 || true
    docker run -d --label altune-drill=1 --name "$SCRATCH" -m 256m --env-file "$WORK/storage.env" \
        -e POSTGRES_PASSWORD=drill "${EXTRA_RUN_ARGS[@]}" "${options[@]}" "$image" "$@" >/dev/null
}

wait_scratch_ready() {
    local deadline=$((SECONDS + RECOVERY_TIMEOUT)) up
    while [ "$SECONDS" -lt "$deadline" ]; do
        [ "$(docker inspect -f '{{.State.Running}}' "$SCRATCH")" = true ] || break
        if docker exec "$SCRATCH" pg_isready -q -h 127.0.0.1 -U postgres 2>/dev/null; then
            up=$(scratch_psql -d "${1:-postgres}" -c 'SELECT NOT pg_is_in_recovery()' 2>/dev/null || true)
            [ "$up" = t ] && return 0
        fi
        sleep 2
    done
    log "FAILED: the scratch cluster did not come up and finish recovery (waited at most ${RECOVERY_TIMEOUT}s); a WAL segment or the base backup is probably missing or unreadable"
    docker logs --tail 25 "$SCRATCH" >&2 || true
    exit 1
}

compare_counts() {
    local label=$1 want=$2 got=$3 line bad=0
    while IFS= read -r line; do
        [ -n "$line" ] || continue
        if ! grep -qxF -- "$line" <<<"$got"; then
            log "FAILED: $label: restored lacks '$line'"
            bad=1
        fi
    done <<<"$want"
    [ "$(grep -c . <<<"$want")" = "$(grep -c . <<<"$got")" ] || { log "FAILED: $label: the table lists differ in length"; bad=1; }
    return "$bad"
}

drill_dump() {
    local want got
    log "drill 1/2: restoring dump $DUMP_STAMP into a scratch cluster"
    start_scratch -- postgres "${POSTGRES_ARGS[@]}"
    wait_scratch_ready
    want=$(walg st cat "dumps/$TIER/$DUMP_STAMP.counts")
    docker exec -u postgres "$SCRATCH" bash -euo pipefail -c '
        createdb drill
        wal-g st cat "$1" | pg_restore --no-owner --no-privileges --exit-on-error -d drill
    ' _ "dumps/$TIER/$DUMP_STAMP.dump" || { log "FAILED: pg_restore of $DUMP_STAMP failed"; exit 1; }
    got=$(scratch_psql -d drill -c "$COUNTS_SQL")
    compare_counts "dump $DUMP_STAMP" "$want" "$got" || exit 1
    log "ok: dump $DUMP_STAMP restored; $(grep -c . <<<"$got") tables match their manifest"
    docker rm -fv "$SCRATCH" >/dev/null
}

wait_archived() {
    local deadline=$((SECONDS + ARCHIVE_TIMEOUT)) ready
    while [ "$SECONDS" -lt "$deadline" ]; do
        ready=$(docker exec "$PG_CONTAINER" ls /var/lib/postgresql/data/pg_wal/archive_status | grep -c '\.ready$' || true)
        [ "$ready" -eq 0 ] && return 0
        sleep 2
    done
    log "FAILED: the live cluster has not archived its WAL after ${ARCHIVE_TIMEOUT}s; the drill cannot prove a restore"
    exit 1
}

drill_physical() {
    local before after restored
    log "drill 2/2: restoring the newest base backup plus archived WAL into a scratch cluster"
    before=$(table_counts "$DATABASE")
    pg_psql -c "SELECT pg_switch_wal()" >/dev/null
    wait_archived
    start_scratch --entrypoint bash -- -c "$RECOVER_SCRIPT" _ "${POSTGRES_ARGS[@]}" -c recovery_target_timeline=latest -c recovery_target_action=promote
    wait_scratch_ready "$DATABASE"
    after=$(table_counts "$DATABASE")
    restored=$(scratch_psql -d "$DATABASE" -c "$COUNTS_SQL")
    if [ "$restored" != "$before" ] && [ "$restored" != "$after" ]; then
        log "FAILED: the restored cluster's row counts match neither the live counts before nor after the restore"
        diff <(printf '%s\n' "$before") <(printf '%s\n' "$restored") >&2 || true
        exit 1
    fi
    log "ok: base backup plus WAL restored; $(grep -c . <<<"$restored") tables match the live cluster"
}

require_command jq
require_command docker
require_pg_running
write_storage_env
require_backups_exist
drill_dump
drill_physical
log "restore drill passed on $TIER"
