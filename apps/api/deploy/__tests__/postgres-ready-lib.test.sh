#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")" && pwd)
RUN_ID="postgres-ready-lib-test-$$"
IMAGE=postgres:17
WORK=$(mktemp -d)
FAILURES=0

cleanup() {
    docker rm -fv "$RUN_ID" >/dev/null 2>&1
    rm -rf "$WORK"
}
trap cleanup EXIT

. "$HERE/postgres-ready-lib.sh"

check() {
    local label=$1 want=$2 got=$3
    if [ "$got" != "$want" ]; then
        printf 'FAIL: %s\n      want [%s], got [%s]\n' "$label" "$want" "$got"
        FAILURES=$((FAILURES + 1))
    fi
}

mkdir -p "$WORK/initdb"
printf 'sleep 5\n' >"$WORK/initdb/slow-init.sh"
chmod 755 "$WORK" "$WORK/initdb"
chmod 644 "$WORK/initdb/slow-init.sh"

docker run -d --label altune-ci=1 --name "$RUN_ID" -e POSTGRES_PASSWORD=pw \
    -v "$WORK/initdb:/docker-entrypoint-initdb.d:ro" "$IMAGE" >/dev/null ||
    { printf 'FAIL: could not start %s\n' "$IMAGE"; exit 1; }
wait_for_postgres "$RUN_ID"

check "ready means the entrypoint's init phase has finished" 1 \
    "$(docker logs "$RUN_ID" 2>&1 | grep -c 'PostgreSQL init process complete; ready for start up.')"
check "ready means the final server takes TCP connections" 1 \
    "$(docker exec "$RUN_ID" psql -X -q -At -h 127.0.0.1 -U postgres -c 'SELECT 1' 2>&1)"

[ "$FAILURES" = 0 ] || { printf '%s check(s) failed\n' "$FAILURES"; exit 1; }
printf 'ok   wait_for_postgres waits for the final server\n'
