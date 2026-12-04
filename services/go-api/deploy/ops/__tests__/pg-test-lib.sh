#!/usr/bin/env bash
IMAGE=altune-postgres:test
FAILURES=${FAILURES:-0}

build_image() {
    docker build -q -t "$IMAGE" "$HERE/deploy/postgres" >/dev/null ||
        { printf 'FAIL: the cluster image did not build\n'; exit 1; }
}

tls_volume_of() {
    printf '%s-tls' "$1"
}

network_of() {
    printf '%s-net' "$1"
}

make_tls_volume() {
    local volume=$1
    (
        . "$HERE/deploy/prod_host.sh"
        . "$HERE/deploy/ops/pg-lib.sh"
        PG_IMAGE=$IMAGE PG_TLS_VOLUME=$volume ensure_pg_tls
    ) >/dev/null || { printf 'FAIL: the test certificate was not created\n'; exit 1; }
}

start_cluster() {
    local name=$1 store=$2 extra=()
    mkdir -p "$store"
    chmod 777 "$store"
    if [ -n "${PG_TEST_TLS:-}" ]; then
        make_tls_volume "$(tls_volume_of "$name")"
        extra+=(-v "$(tls_volume_of "$name"):/etc/altune-pg/tls:ro")
    fi
    if [ -n "${PG_TEST_ALTUNE_NET:-}" ]; then
        docker network create --label altune-ci=1 --subnet 172.30.0.0/24 "$(network_of "$name")" >/dev/null ||
            { printf 'FAIL: the network 172.30.0.0/24 is taken; stop the other altune-pg first\n'; exit 1; }
        extra+=(--network "$(network_of "$name")" --ip 172.30.0.2)
    fi
    docker run -d --label altune-ci=1 --name "$name" -m 512m -e POSTGRES_PASSWORD=pw ${PG_TEST_PUBLISH:+-p "127.0.0.1:$PG_TEST_PUBLISH:5432"} \
        -e WALG_FILE_PREFIX=/store -e WALG_COMPRESSION_METHOD=zstd \
        --health-cmd 'pg_isready -q -h 127.0.0.1 -U postgres' --health-interval 1s \
        "${extra[@]}" -v "$store:/store" "$IMAGE" >/dev/null || exit 1
    for _ in $(seq 1 120); do
        [ "$(docker inspect -f '{{.State.Health.Status}}' "$name")" = healthy ] && return 0
        sleep 0.5
    done
    printf 'FAIL: %s never became ready\n' "$name"
    exit 1
}

remove_cluster() {
    docker rm -fv "$1" >/dev/null 2>&1
    docker volume rm "$(tls_volume_of "$1")" >/dev/null 2>&1
    docker network rm "$(network_of "$1")" >/dev/null 2>&1
    [ ! -d "$2/store" ] || docker run --rm -v "$2/store:/store" "$IMAGE" sh -c 'rm -rf /store/*' >/dev/null 2>&1
    rm -rf "$2"
}

sql() {
    docker exec -i "$CLUSTER" psql -X -q -At -v ON_ERROR_STOP=1 -U postgres "$@"
}

seed_tier_database() {
    sql -c "CREATE DATABASE altune_staging"
    sql -d altune_staging <<'SQL'
CREATE SCHEMA auth;
CREATE TABLE auth.users (id uuid PRIMARY KEY, email text);
CREATE TABLE public.tracks (id serial PRIMARY KEY, title text);
CREATE TABLE public.playlists (id serial PRIMARY KEY, name text);
INSERT INTO auth.users VALUES ('11111111-1111-1111-1111-111111111111', 'a@example.com');
INSERT INTO public.tracks (title) SELECT 'track ' || g FROM generate_series(1, 250) g;
INSERT INTO public.playlists (name) SELECT 'list ' || g FROM generate_series(1, 7) g;
SQL
}

seed_prod_database() {
    sql -c "CREATE DATABASE altune_prod"
    sql -d altune_prod <<'SQL'
CREATE SCHEMA auth;
CREATE TABLE auth.users (id uuid PRIMARY KEY, email text);
CREATE TABLE auth.refresh_tokens (id bigserial PRIMARY KEY, token text);
CREATE TABLE public.tracks (id serial PRIMARY KEY, title text);
INSERT INTO auth.users VALUES ('22222222-2222-2222-2222-222222222222', 'p@example.com');
INSERT INTO auth.refresh_tokens (token) VALUES ('rt-prod-1');
INSERT INTO public.tracks (title) SELECT 'prod track ' || g FROM generate_series(1, 40) g;
SQL
}

check() {
    local label=$1 want=$2 got=$3
    if [ "$got" != "$want" ]; then
        printf 'FAIL: %s\n      want [%s], got [%s]\n' "$label" "$want" "$got"
        FAILURES=$((FAILURES + 1))
    fi
}

count_files() {
    find "$1" -maxdepth 1 -name "$2" | wc -l | tr -d ' '
}

count_entries() {
    find "$1" -mindepth 1 -maxdepth 1 | wc -l | tr -d ' '
}

check_out() {
    grep -qF -- "$2" "$WORK/out" || {
        printf 'FAIL: %s\n      expected output to mention [%s]; output:\n' "$1" "$2"
        sed 's/^/        /' "$WORK/out"
        FAILURES=$((FAILURES + 1))
    }
}

run_tool() {
    local script=$1
    shift
    (cd "$HERE" && PG_CONTAINER="$CLUSTER" bash "deploy/ops/$script" "$@") >"$WORK/out" 2>&1
}
