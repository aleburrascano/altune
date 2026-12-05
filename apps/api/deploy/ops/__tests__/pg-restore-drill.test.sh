#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/../../.." && pwd)
CLUSTER="pg-drill-test-$$"
WORK=$(mktemp -d)
. "$HERE/deploy/ops/__tests__/pg-test-lib.sh"

cleanup() {
    remove_cluster "$CLUSTER" "$WORK"
    docker ps -aq --filter "name=altune-pg-drill-" --filter label=altune-drill=1 | xargs -r docker rm -fv >/dev/null 2>&1
}
trap cleanup EXIT

in_store() {
    docker exec "$CLUSTER" sh -c "$1"
}

drill() {
    PG_DRILL_RUN_ARGS="-v $WORK/store:/store" PG_DRILL_TIMEOUT=45 PG_DRILL_ARCHIVE_TIMEOUT=30 run_tool pg-restore-drill.sh staging
}

test_refuses_before_any_backup_exists() {
    drill
    check "a drill with no dump fails" 1 "$?"
    check_out "it says the dump is missing" "no dump in the bucket under dumps/staging/"
}

take_backups() {
    run_tool pg-backup.sh dump staging || { printf 'FAIL: setup dump failed\n'; cat "$WORK/out"; exit 1; }
    drill
    check "a drill with a dump but no base backup fails" 1 "$?"
    check_out "it says the base backup is missing" "no base backup in the bucket"
    run_tool pg-backup.sh base || { printf 'FAIL: setup base backup failed\n'; cat "$WORK/out"; exit 1; }
}

test_passes_on_real_backups() {
    sql -d altune_staging -c "INSERT INTO public.tracks (title) VALUES ('written after the base backup')"
    local segments_before
    sql -c "SELECT pg_switch_wal()" >/dev/null
    sleep 5
    segments_before=$(in_store 'ls /store/wal_005 | wc -l')
    drill
    check "the drill passes" 0 "$?"
    check_out "the dump restore is reported" "tables match their manifest"
    check_out "the WAL restore is reported" "base backup plus WAL restored"
    check "no scratch container is left" 0 "$(docker ps -aq --filter label=altune-drill=1 | wc -l)"
    local segments_after
    segments_after=$(in_store 'ls /store/wal_005 | wc -l')
    check "the scratch cluster archives nothing (only the live switch may add one segment)" yes \
        "$([ "$segments_after" -le $((segments_before + 1)) ] && echo yes || echo no)"
}

test_drills_prod() {
    PG_DRILL_RUN_ARGS="-v $WORK/store:/store" PG_DRILL_TIMEOUT=45 PG_DRILL_ARCHIVE_TIMEOUT=30 run_tool pg-restore-drill.sh prod
    check "a prod drill with no prod dump fails" 1 "$?"
    check_out "it names the prod prefix" "no dump in the bucket under dumps/prod/"
    run_tool pg-backup.sh dump prod
    sql -d altune_prod -c "INSERT INTO auth.refresh_tokens (token) VALUES ('rt-after-the-base-backup')"
    sql -c "SELECT pg_switch_wal()" >/dev/null
    PG_DRILL_RUN_ARGS="-v $WORK/store:/store" PG_DRILL_TIMEOUT=45 PG_DRILL_ARCHIVE_TIMEOUT=30 run_tool pg-restore-drill.sh prod
    check "the prod drill passes on real backups" 0 "$?"
    check_out "the prod dump restore is reported" "tables match their manifest"
    check_out "the prod WAL restore is reported" "base backup plus WAL restored"
    check_out "the run names prod" "restore drill passed on prod"
    PG_DRILL_RUN_ARGS="-v $WORK/store:/store" PG_DRILL_TIMEOUT=45 PG_DRILL_ARCHIVE_TIMEOUT=30 run_tool pg-restore-drill.sh bogus
    check "an unknown tier exits 2" 2 "$?"
}

test_fails_on_a_wrong_manifest() {
    in_store 'sed -i "s/^public.tracks|.*/public.tracks|9999/" /store/dumps/staging/*.counts'
    drill
    check "a manifest that disagrees fails the drill" 1 "$?"
    check_out "the failing row is named" "public.tracks|9999"
    run_tool pg-backup.sh dump staging
    in_store 'ls /store/dumps/staging/*.dump | head -n -1 | xargs rm -f; ls /store/dumps/staging/*.counts | head -n -1 | xargs rm -f'
}

test_fails_when_wal_is_missing() {
    in_store 'rm -rf /store/wal_005'
    drill
    check "a missing WAL segment fails the drill" 1 "$?"
    check_out "the failure says recovery did not finish" "did not come up and finish recovery"
}

test_fails_when_the_base_backup_is_gone() {
    in_store 'rm -rf /store/basebackups_005 /store/backup_reservations'
    drill
    check "a missing base backup fails the drill" 1 "$?"
    check_out "it says the base backup is missing" "no base backup in the bucket"
}

test_fails_when_every_dump_is_gone() {
    in_store 'rm -rf /store/dumps'
    drill
    check "a missing dump fails the drill" 1 "$?"
    check_out "it says the dump is missing" "no dump in the bucket under dumps/staging/"
}

build_image
start_cluster "$CLUSTER" "$WORK/store"
seed_tier_database
seed_prod_database
test_refuses_before_any_backup_exists
take_backups
test_passes_on_real_backups
test_drills_prod
test_fails_on_a_wrong_manifest
test_fails_when_wal_is_missing
test_fails_when_the_base_backup_is_gone
test_fails_when_every_dump_is_gone

if [ "$FAILURES" -gt 0 ]; then
    printf '%s failure(s)\n' "$FAILURES"
    exit 1
fi
echo "pg-restore-drill: all checks passed"
