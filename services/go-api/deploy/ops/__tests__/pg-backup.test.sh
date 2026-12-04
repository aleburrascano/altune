#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/../../.." && pwd)
CLUSTER="pg-backup-test-$$"
WORK=$(mktemp -d)
. "$HERE/deploy/ops/__tests__/pg-test-lib.sh"

cleanup() {
    remove_cluster "$CLUSTER" "$WORK"
}
trap cleanup EXIT

stored() {
    docker exec "$CLUSTER" find "/store/$1" -type f 2>/dev/null | sed 's#^/store/##' | sort
}

test_rejects_bad_usage() {
    run_tool pg-backup.sh
    check "no action exits 2" 2 "$?"
    run_tool pg-backup.sh dump bogus
    check "an unknown tier exits 2" 2 "$?"
    check_out "the refusal names the tier" "unknown tier 'bogus'"
}

test_dump_covers_prod() {
    run_tool pg-backup.sh dump prod
    check "a prod dump succeeds" 0 "$?"
    check "the prod dump lands under its own prefix" 1 "$(stored dumps/prod | grep -c '\.dump$')"
    local counts
    counts=$(docker exec "$CLUSTER" sh -c 'cat /store/dumps/prod/*.counts')
    check "the prod manifest counts the tracks" 1 "$(grep -c '^public.tracks|40$' <<<"$counts")"
    check "the prod manifest counts the auth users" 1 "$(grep -c '^auth.users|1$' <<<"$counts")"
    check "the staging dumps are untouched by a prod dump" 0 "$(stored dumps/staging | grep -c prod || true)"
    sql -c "DROP DATABASE altune_prod"
    run_tool pg-backup.sh dump prod
    check "a missing prod database fails" 1 "$?"
    check_out "the failure says why" "could not export a snapshot of altune_prod"
    seed_prod_database
}

test_dump_uploads_dump_and_counts() {
    run_tool pg-backup.sh dump staging
    check "dump succeeds" 0 "$?"
    check "one dump is stored" 1 "$(stored dumps/staging | grep -c '\.dump$')"
    local counts
    counts=$(docker exec "$CLUSTER" sh -c 'cat /store/dumps/staging/*.counts')
    check "the manifest counts the tracks" 1 "$(grep -c '^public.tracks|250$' <<<"$counts")"
    check "the manifest counts the playlists" 1 "$(grep -c '^public.playlists|7$' <<<"$counts")"
    check "the manifest counts the auth users" 1 "$(grep -c '^auth.users|1$' <<<"$counts")"
    check "no temp file is left in the container" 0 "$(docker exec "$CLUSTER" sh -c 'ls /tmp/altune-dump.* 2>/dev/null | wc -l')"
}

test_dump_keeps_two() {
    local n
    for n in 1 2 3; do
        sleep 1
        run_tool pg-backup.sh dump staging
        check "dump $n succeeds" 0 "$?"
    done
    check "only 2 dumps remain" 2 "$(stored dumps/staging | grep -c '\.dump$')"
    check "only 2 manifests remain" 2 "$(stored dumps/staging | grep -c '\.counts$')"
    check_out "the prune is reported" "pruned dumps/staging/"
}

test_dump_fails_loudly_without_database() {
    sql -c "DROP DATABASE altune_staging"
    local before
    before=$(stored dumps/staging)
    run_tool pg-backup.sh dump staging
    check "a missing database fails" 1 "$?"
    check_out "the failure says why" "could not export a snapshot"
    check "older dumps are untouched" "$before" "$(stored dumps/staging)"
    seed_tier_database
}

test_base_backup_and_wal() {
    run_tool pg-backup.sh base
    check "base backup succeeds" 0 "$?"
    check "a base backup is stored" 1 "$(stored basebackups_005 | grep -c '_backup_stop_sentinel.json')"
    sql -c "SELECT pg_switch_wal()" >/dev/null
    for _ in $(seq 1 20); do
        [ -n "$(stored wal_005 | head -1)" ] && break
        sleep 0.5
    done
    check "a WAL segment is archived" 1 "$([ -n "$(stored wal_005 | head -1)" ] && echo 1 || echo 0)"
}

build_image
start_cluster "$CLUSTER" "$WORK/store"
seed_tier_database
seed_prod_database
test_rejects_bad_usage
test_dump_covers_prod
test_dump_uploads_dump_and_counts
test_dump_keeps_two
test_dump_fails_loudly_without_database
test_base_backup_and_wal

if [ "$FAILURES" -gt 0 ]; then
    printf '%s failure(s)\n' "$FAILURES"
    exit 1
fi
echo "pg-backup: all checks passed"
