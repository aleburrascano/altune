#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/../.." && pwd)
CLUSTER="compose-postgres-test-$$"
WORK=$(mktemp -d)
. "$HERE/deploy/ops/__tests__/pg-test-lib.sh"

cluster_compose() {
    PG_SECRETS_DIR="$WORK/secrets" docker compose -p "$CLUSTER" \
        -f "$HERE/deploy/compose.postgres.yml" -f "$WORK/throwaway.yml" "$@"
}

cleanup() {
    cluster_compose down -v --timeout 5 >/dev/null 2>&1
    remove_cluster "$CLUSTER" "$WORK"
}
trap cleanup EXIT

write_throwaway_settings() {
    mkdir -p "$WORK/secrets" "$WORK/initdb"
    printf 'POSTGRES_PASSWORD=pw\n' >"$WORK/secrets/pg.env"
    : >"$WORK/secrets/oci.env"
    printf 'sleep 5\n' >"$WORK/initdb/slow-init.sh"
    chmod 755 "$WORK" "$WORK/initdb"
    chmod 644 "$WORK/initdb/slow-init.sh"
    cat >"$WORK/throwaway.yml" <<YAML
services:
  postgres:
    image: $IMAGE
    container_name: $CLUSTER
    restart: "no"
    labels:
      altune-ci: "1"
    environment: !override
      - WALG_FILE_PREFIX=/tmp
    volumes:
      - $WORK/initdb:/docker-entrypoint-initdb.d:ro
    healthcheck:
      interval: 1s
      start_interval: 1s
networks:
  altune-pg:
    name: $(network_of "$CLUSTER")
volumes:
  pgtls:
    name: $(tls_volume_of "$CLUSTER")
YAML
}

wait_until() {
    local what=$1 attempt
    shift
    for attempt in $(seq 1 240); do
        "$@" && return 0
        sleep 0.25
    done
    printf 'FAIL: %s never happened (%s tries); last probe and log lines:\n' "$what" "$attempt"
    docker inspect -f '{{json .State.Health}}' "$CLUSTER"
    docker logs --tail 20 "$CLUSTER" 2>&1
    exit 1
}

is_healthy() {
    [ "$(docker inspect -f '{{.State.Health.Status}}' "$CLUSTER")" = healthy ]
}

probes_since() {
    docker inspect -f '{{range .State.Health.Log}}{{.Start.UTC.Format "2006-01-02T15:04:05.000000000Z"}} {{.ExitCode}}{{"\n"}}{{end}}' "$CLUSTER" |
        awk -v since="$1" '$1 > since'
}

three_probes_ran_since() {
    [ "$(probes_since "$1" | grep -c .)" -ge 3 ]
}

test_healthy_means_the_final_server_is_up() {
    wait_until "a healthy first start" is_healthy
    check "healthy on an empty volume means the entrypoint's setup phase has finished" 1 \
        "$(docker logs "$CLUSTER" 2>&1 | grep -c 'PostgreSQL init process complete; ready for start up.')"
    check "healthy means the server listens for TCP clients, not only on the setup socket" '*' \
        "$(sql -c 'SHOW listen_addresses' 2>&1)"
}

test_the_probe_is_quiet() {
    wait_until "the end of the setup phase" final_server_is_up
    local since
    since=$(date -u +%Y-%m-%dT%H:%M:%S.%NZ)
    wait_until "three probes of the running server" three_probes_ran_since "$since"
    check "every probe of the running server passes" 0 "$(probes_since "$since" | grep -vc ' 0$')"
    check "a probe leaves no refused or broken connection in the server log" "" \
        "$(docker logs --since "$since" "$CLUSTER" 2>&1 | grep -E 'FATAL|ERROR|connection' | head -1)"
}

final_server_is_up() {
    [ "$(sql -c 'SHOW listen_addresses' 2>/dev/null)" = '*' ]
}

build_image
make_tls_volume "$(tls_volume_of "$CLUSTER")"
write_throwaway_settings
cluster_compose up -d --no-build >"$WORK/up.log" 2>&1 ||
    { printf 'FAIL: the cluster did not start\n'; cat "$WORK/up.log"; exit 1; }
test_healthy_means_the_final_server_is_up
test_the_probe_is_quiet

[ "$FAILURES" = 0 ] || { printf '%s check(s) failed\n' "$FAILURES"; exit 1; }
echo "compose.postgres: all checks passed"
