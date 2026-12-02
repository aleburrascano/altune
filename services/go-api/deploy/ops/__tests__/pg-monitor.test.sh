#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/../../.." && pwd)
CLUSTER="pg-monitor-test-$$"
WORK=$(mktemp -d)
. "$HERE/deploy/ops/__tests__/pg-test-lib.sh"

cleanup() {
    remove_cluster "$CLUSTER" "$WORK"
}
trap cleanup EXIT

monitor() {
    PG_MIN_FREE_BYTES=1 run_tool pg-monitor.sh check staging
}

ready_files() {
    docker exec "$CLUSTER" sh -c 'ls /var/lib/postgresql/data/pg_wal/archive_status | grep -c "\.ready$"' || true
}

test_usage() {
    run_tool pg-monitor.sh
    check "no arguments exit 2" 2 "$?"
    run_tool pg-monitor.sh check prod
    check "an unknown tier exits 2" 2 "$?"
}

test_healthy_cluster_passes() {
    monitor
    check "a healthy, backed-up cluster passes" 0 "$?"
    check_out "the run says so" "postgres monitor passed on staging"
}

test_each_monitor_fires_on_a_bad_value() {
    PG_MIN_FREE_BYTES=999999999999999 run_tool pg-monitor.sh check staging
    check "low disk fails" 1 "$?"
    check_out "low disk is named" "FAILED: disk: only"

    PG_MAX_WAL_BYTES=1 monitor
    check "an oversized pg_wal fails" 1 "$?"
    check_out "pg_wal is named" "FAILED: pg_wal holds"

    PG_MAX_BASE_AGE_HOURS=-1 monitor
    check "a stale base backup fails" 1 "$?"
    check_out "base backup age is named" "FAILED: base backup: newest is"

    PG_MAX_DUMP_AGE_HOURS=-1 monitor
    check "a stale dump fails" 1 "$?"
    check_out "dump age is named" "FAILED: dump: newest is"
}

test_stuck_archive_fires_lag_and_failure() {
    sql -c "ALTER SYSTEM SET archive_command = '/bin/false'" -c "SELECT pg_reload_conf()" >/dev/null
    local n
    for n in 1 2 3 4 5; do
        sql -d altune_staging -c "INSERT INTO public.tracks (title) VALUES ('wal $n')" -c "SELECT pg_switch_wal()" >/dev/null
    done
    for n in $(seq 1 30); do
        [ "$(ready_files)" -gt 3 ] && break
        sleep 1
    done
    monitor
    check "a stuck archive fails" 1 "$?"
    check_out "the lag is named" "FAILED: WAL archive lag:"
    check_out "the failing archiver is named" "FAILED: WAL archiver: the last archive attempt failed"

    sql -c "ALTER SYSTEM RESET archive_command" -c "SELECT pg_reload_conf()" >/dev/null
    for n in $(seq 1 90); do
        [ "$(ready_files)" -eq 0 ] && break
        sleep 1
    done
    monitor
    check "the monitor recovers once archiving does" 0 "$?"
}

test_missing_backups_fire() {
    docker exec "$CLUSTER" sh -c 'rm -rf /store/dumps /store/basebackups_005 /store/backup_reservations'
    monitor
    check "missing backups fail" 1 "$?"
    check_out "no dump is named" "FAILED: dump: none in the bucket for staging"
    check_out "no base backup is named" "FAILED: base backup: none in the bucket"
}

test_stopped_cluster_fails() {
    docker stop -t 5 "$CLUSTER" >/dev/null
    monitor
    check "a stopped cluster fails" 1 "$?"
    check_out "the stop is named" "is 'exited'"
}

build_image
start_cluster "$CLUSTER" "$WORK/store"
seed_tier_database
run_tool pg-backup.sh dump staging || { printf 'FAIL: setup dump failed\n'; cat "$WORK/out"; exit 1; }
run_tool pg-backup.sh base || { printf 'FAIL: setup base backup failed\n'; cat "$WORK/out"; exit 1; }
test_usage
test_healthy_cluster_passes
test_each_monitor_fires_on_a_bad_value
test_stuck_archive_fires_lag_and_failure
test_missing_backups_fire
test_stopped_cluster_fails

if [ "$FAILURES" -gt 0 ]; then
    printf '%s failure(s)\n' "$FAILURES"
    exit 1
fi
echo "pg-monitor: all checks passed"
