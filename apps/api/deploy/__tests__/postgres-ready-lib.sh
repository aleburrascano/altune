#!/usr/bin/env bash

wait_for_postgres() {
    local container=$1 attempt
    for attempt in $(seq 1 120); do
        docker exec "$container" pg_isready -q -h 127.0.0.1 -U postgres && return 0
        sleep 0.5
    done
    printf 'FAIL: postgres in %s never became ready (%s tries)\n' "$container" "$attempt"
    exit 1
}
