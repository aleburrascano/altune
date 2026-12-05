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
    run_tool pg-monitor.sh check bogus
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

FACTS="$WORK/facts/vm-facts.json"
TIMESTAMP='^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$'

facts() {
    run_tool pg-monitor.sh facts staging "$FACTS"
}

fact() {
    jq -r "$1" "$FACTS"
}

test_facts_usage() {
    run_tool pg-monitor.sh facts staging
    check "facts without a file exits 2" 2 "$?"
    run_tool pg-monitor.sh facts bogus "$FACTS"
    check "facts for an unknown tier exits 2" 2 "$?"
}

test_facts_of_a_healthy_cluster() {
    facts
    check "facts of a healthy cluster exit 0" 0 "$?"
    check "the file is valid JSON" 0 "$(jq -e . "$FACTS" >/dev/null 2>&1; echo $?)"
    check "checked_at is a UTC timestamp" 1 "$(fact '.checked_at' | grep -cE "$TIMESTAMP")"
    check "the tier is named" staging "$(fact '.tier')"
    check "disk free is a positive number" true "$(fact '(.disk_free_bytes | type == "number") and .disk_free_bytes > 0')"
    check "the newest base backup is a UTC timestamp" 1 "$(fact '.newest_base_backup' | grep -cE "$TIMESTAMP")"
    check "the newest dump is a UTC timestamp" 1 "$(fact '.newest_dump' | grep -cE "$TIMESTAMP")"
    check "the disk floor is the monitor's default" 3221225472 "$(fact '.limits.disk_min_free_bytes')"
    check "the base backup limit is the monitor's default" 192 "$(fact '.limits.base_backup_max_age_hours')"
    check "the dump limit is the monitor's default" 26 "$(fact '.limits.dump_max_age_hours')"
    check "the file is world readable for the overseer container" 644 "$(stat -c '%a' "$FACTS")"
    check "no temporary file is left beside it" 1 "$(find "$(dirname "$FACTS")" -type f | wc -l)"
}

test_facts_limits_follow_the_monitor_settings() {
    PG_MIN_FREE_BYTES=7 PG_MAX_BASE_AGE_HOURS=8 PG_MAX_DUMP_AGE_HOURS=5 run_tool pg-monitor.sh facts staging "$FACTS"
    check "facts with custom limits exit 0" 0 "$?"
    check "the disk floor follows PG_MIN_FREE_BYTES" 7 "$(fact '.limits.disk_min_free_bytes')"
    check "the base backup limit follows PG_MAX_BASE_AGE_HOURS" 8 "$(fact '.limits.base_backup_max_age_hours')"
    check "the dump limit follows PG_MAX_DUMP_AGE_HOURS" 5 "$(fact '.limits.dump_max_age_hours')"
}

test_facts_that_cannot_be_written_keep_the_last_file() {
    facts
    local before
    before=$(cat "$FACTS")
    if [ "$(id -u)" -eq 0 ]; then
        return 0
    fi
    chmod 555 "$(dirname "$FACTS")"
    facts
    check "an unwritable directory fails" 1 "$?"
    chmod 755 "$(dirname "$FACTS")"
    check "the last file is untouched" "$before" "$(cat "$FACTS")"
}

test_facts_without_backups_say_unknown() {
    facts
    check "facts without backups still exit 0" 0 "$?"
    check "no base backup is null, not a date" null "$(fact '.newest_base_backup')"
    check "no dump is null, not a date" null "$(fact '.newest_dump')"
    check "disk free is still reported" true "$(fact '.disk_free_bytes > 0')"
}

test_facts_of_a_stopped_cluster_say_unknown() {
    facts
    check "facts of a stopped cluster exit 0" 0 "$?"
    check "the base backup is null" null "$(fact '.newest_base_backup')"
    check "the dump is null" null "$(fact '.newest_dump')"
    check "disk free is still reported" true "$(fact '.disk_free_bytes > 0')"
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
test_facts_usage
test_healthy_cluster_passes
test_facts_of_a_healthy_cluster
test_facts_limits_follow_the_monitor_settings
test_facts_that_cannot_be_written_keep_the_last_file
test_each_monitor_fires_on_a_bad_value
test_stuck_archive_fires_lag_and_failure
test_missing_backups_fire
test_facts_without_backups_say_unknown
test_stopped_cluster_fails
test_facts_of_a_stopped_cluster_say_unknown

if [ "$FAILURES" -gt 0 ]; then
    printf '%s failure(s)\n' "$FAILURES"
    exit 1
fi
echo "pg-monitor: all checks passed"
