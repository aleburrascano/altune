#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")/../.." || exit
. deploy/prod_host.sh

USAGE="usage: search-refit.sh"
CPU_SHARES="${REFIT_CPU_SHARES:-2}"
MEMORY="${REFIT_MEMORY:-768m}"
ENV_FILE="${REFIT_ENV_FILE:-.env.production}"
NETWORK=altune-pg

[ "$#" -eq 0 ] || { echo "$USAGE" >&2; exit 2; }
[ -f "$ENV_FILE" ] || { log "FAILED: $ENV_FILE is missing"; exit 1; }

IMAGE="altune-go-api:$(active_color)"
docker image inspect "$IMAGE" >/dev/null 2>&1 || { log "FAILED: image $IMAGE is not on this host"; exit 1; }

log "refitting the search models in $IMAGE at cpu-shares $CPU_SHARES"
exec docker run --rm --name altune-search-refit \
    --cpu-shares "$CPU_SHARES" --memory "$MEMORY" --memory-swap "$MEMORY" \
    --network "$NETWORK" --env-file "$ENV_FILE" --env YTDLP_COOKIE_FILE= \
    "$IMAGE" search-refit
