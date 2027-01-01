#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")/../.." || exit
. deploy/prod_host.sh

USAGE="usage: search-catalog-load.sh"
CPU_SHARES="${LOAD_CPU_SHARES:-2}"
MEMORY="${LOAD_MEMORY:-768m}"
ENV_FILE="${LOAD_ENV_FILE:-.env.production}"
MIGRATE_ENV_FILE="${LOAD_MIGRATE_ENV_FILE:-.env.migrate.production}"
DISK_PATH="${LOAD_DISK_PATH:-/var/lib/docker}"
MIRROR_KB=$((3500 * 1024))
SPARE_KB=$((2000 * 1024))
NEED_KB=$((2 * MIRROR_KB + SPARE_KB))
NETWORK=altune-pg
CONTAINER=altune-search-catalog-load
SHADOWS="FROM pg_tables WHERE schemaname = current_schema() AND tablename LIKE 'mb\_%\_load'"
COUNT_SHADOWS="SELECT count(*) $SHADOWS"
DROP_SHADOWS="DO \$\$ DECLARE t text; BEGIN FOR t IN SELECT tablename $SHADOWS LOOP EXECUTE format('DROP TABLE %I', t); END LOOP; END \$\$"

[ "$#" -eq 0 ] || { echo "$USAGE" >&2; exit 2; }
[ -f "$ENV_FILE" ] || { log "FAILED: $ENV_FILE is missing"; exit 1; }
DATABASE_URL=$(migrate_database_url "$MIGRATE_ENV_FILE") || exit 1
export DATABASE_URL
export MIGRATE_DATABASE_URL="$DATABASE_URL"

RUNNING=$(docker ps -q --filter "name=^${CONTAINER}\$") || { log "FAILED: could not ask docker whether a load runs"; exit 1; }
[ -z "$RUNNING" ] || { log "FAILED: a catalog load is already running"; exit 1; }
LEFT=$(psql_value "$COUNT_SHADOWS") || { log "FAILED: could not count the shadow tables an earlier load left"; exit 1; }
[[ "$LEFT" =~ ^[0-9]+$ ]] || { log "FAILED: the shadow table count is not a number"; exit 1; }
if [ "$LEFT" -gt 0 ]; then
    log "dropping $LEFT shadow tables an earlier load left"
    psql_value "$DROP_SHADOWS" >/dev/null || { log "FAILED: could not drop the shadow tables an earlier load left"; exit 1; }
fi

FREE_KB=$(df -Pk "$DISK_PATH" | awk 'NR == 2 { print $4 }')
[[ "$FREE_KB" =~ ^[0-9]+$ ]] || { log "FAILED: could not read the free disk of $DISK_PATH"; exit 1; }
[ "$FREE_KB" -ge "$NEED_KB" ] || { log "FAILED: $DISK_PATH has $((FREE_KB / 1024)) MB free; the load needs $((NEED_KB / 1024)) MB, twice the mirror's 3500 MB plus 2000 MB"; exit 1; }

IMAGE="altune-go-api:$(active_color)"
docker image inspect "$IMAGE" >/dev/null 2>&1 || { log "FAILED: image $IMAGE is not on this host"; exit 1; }

log "loading the search catalog mirror in $IMAGE at cpu-shares $CPU_SHARES with $((FREE_KB / 1024)) MB free"
exec docker run --rm --name "$CONTAINER" \
    --cpu-shares "$CPU_SHARES" --memory "$MEMORY" --memory-swap "$MEMORY" \
    --network "$NETWORK" --env-file "$ENV_FILE" --env DATABASE_URL --env YTDLP_COOKIE_FILE= \
    "$IMAGE" search-catalog-load
