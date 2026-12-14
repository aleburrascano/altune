#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/../../.." && pwd)
FAILURES=0
RUN_ID="undeclared-event-fields-test-$$"
IMAGE=postgres:17
WORK=$(mktemp -d)

cleanup() {
    docker rm -fv "$RUN_ID" >/dev/null 2>&1
    rm -rf "$WORK"
}
trap cleanup EXIT

check() {
    local label=$1 want=$2 got=$3
    if [ "$got" != "$want" ]; then
        printf 'FAIL: %s\n      want [%s], got [%s]\n' "$label" "$want" "$got"
        FAILURES=$((FAILURES + 1))
    fi
}

check_row() {
    local label=$1 want=$2
    if ! grep -qxF -- "$want" "$WORK/out"; then
        printf 'FAIL: %s\n      expected the row [%s]; output:\n' "$label" "$want"
        sed 's/^/        /' "$WORK/out"
        FAILURES=$((FAILURES + 1))
    fi
}

check_no_row() {
    local label=$1 unwanted=$2
    if grep -qF -- "$unwanted" "$WORK/out"; then
        printf 'FAIL: %s\n      did not expect [%s]; output:\n' "$label" "$unwanted"
        sed 's/^/        /' "$WORK/out"
        FAILURES=$((FAILURES + 1))
    fi
}

in_pg() {
    docker exec -i "$RUN_ID" psql -X -q -At -v ON_ERROR_STOP=1 -U postgres "$@"
}

report() {
    (cd "$HERE" && PG_CONTAINER="$RUN_ID" bash deploy/ops/undeclared-event-fields.sh "$@") >"$WORK/out" 2>"$WORK/err"
}

start_postgres() {
    docker run -d --label altune-ci=1 --name "$RUN_ID" -e POSTGRES_PASSWORD=pw "$IMAGE" >/dev/null || exit 1
    for _ in $(seq 1 60); do
        docker exec "$RUN_ID" pg_isready -q -U postgres -h 127.0.0.1 && return 0
        sleep 0.5
    done
    printf 'FAIL: postgres never became ready\n'
    exit 1
}

seed() {
    in_pg -c 'CREATE DATABASE altune_staging' || exit 1
    in_pg -d altune_staging -c 'CREATE EXTENSION IF NOT EXISTS "uuid-ossp"' || exit 1
    in_pg -d altune_staging -1 <"$HERE/migrations/060_client_events.sql" || exit 1
    in_pg -d altune_staging <<'SQL' || exit 1
CREATE TABLE search_events (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id uuid NOT NULL,
    event_type text NOT NULL,
    payload jsonb NOT NULL DEFAULT '{}'::jsonb,
    occurred_at timestamptz NOT NULL DEFAULT now()
);

CREATE FUNCTION add_client(kind text, body jsonb, age interval) RETURNS void
LANGUAGE sql AS $$
    INSERT INTO client_events (user_id, event_type, payload, occurred_at)
    VALUES (uuid_generate_v4(), kind, body, now() - age)
$$;

CREATE FUNCTION add_search(kind text, body jsonb, age interval) RETURNS void
LANGUAGE sql AS $$
    INSERT INTO search_events (user_id, event_type, payload, occurred_at)
    VALUES (uuid_generate_v4(), kind, body, now() - age)
$$;

SELECT add_search('play', jsonb_build_object('title', 'First Light', 'artist', 'Ada', 'track_id', 't-1', 'session_id', 's'), interval '1 hour')
FROM generate_series(1, 3);
SELECT add_search('play', jsonb_build_object('title', 'Old', 'track_id', 't-1'), interval '10 days');
SELECT add_search('result_clicked', jsonb_build_object('kind', 'track', 'position', 1, 'correlation_id', 'c'), interval '1 hour');
SELECT add_client('client_error', jsonb_build_object('source', 'query', 'message', 'boom', 'extra', true), interval '1 hour');
SELECT add_client('playback_health', jsonb_build_object('anything', 1), interval '1 hour');
SELECT add_client('not_in_catalog', jsonb_build_object('anything', 1), interval '1 hour');
INSERT INTO client_events (user_id, event_type, payload, occurred_at)
VALUES (uuid_generate_v4(), 'screen_view', '[]'::jsonb, now());
SQL
}

row_count() {
    in_pg -d altune_staging -c 'SELECT (SELECT count(*) FROM client_events) + (SELECT count(*) FROM search_events)'
}

test_usage_and_bad_arguments() {
    report
    check "no arguments exit 2" 2 "$?"
    report staging extra 7
    check "too many arguments exit 2" 2 "$?"
    report dev
    check "an unknown tier exits 2" 2 "$?"
    local days
    for days in 0 31 abc -1 ""; do
        report staging "$days"
        check "days [$days] exits 2" 2 "$?"
    done
}

test_a_missing_cluster_fails_loudly() {
    (cd "$HERE" && PG_CONTAINER="$RUN_ID-gone" bash deploy/ops/undeclared-event-fields.sh staging) >"$WORK/out" 2>&1
    check "a missing container exits 1" 1 "$?"
    grep -qF -- "$RUN_ID-gone" "$WORK/out" || {
        printf 'FAIL: the missing container is not named:\n'
        sed 's/^/        /' "$WORK/out"
        FAILURES=$((FAILURES + 1))
    }
}

test_it_counts_only_undeclared_keys_of_declared_events() {
    local before after tab=$'\t'
    before=$(row_count)
    report staging 7
    check "a valid run exits 0" 0 "$?"
    after=$(row_count)
    check "the report writes nothing" "$before" "$after"
    check_row "header" "store${tab}event_type${tab}field${tab}n"
    check_row "a title an older build still sends is counted per event" "search_events${tab}play${tab}title${tab}3"
    check_row "an artist an older build still sends is counted" "search_events${tab}play${tab}artist${tab}3"
    check_row "an extra key on a client event is counted" "client_events${tab}client_error${tab}extra${tab}1"
    check_no_row "a declared key is not counted" "track_id"
    check_no_row "the implicit session id is not counted" "session_id"
    check_no_row "the implicit correlation id is not counted" "correlation_id"
    check_no_row "a legacy event is left out" "playback_health"
    check_no_row "an event the catalog does not know is left out" "not_in_catalog"
}

test_the_window_decides_which_rows_count() {
    local tab=$'\t'
    report staging 30
    check "a 30 day run exits 0" 0 "$?"
    check_row "the 10 day old play joins the 30 day window" "search_events${tab}play${tab}title${tab}4"
}

start_postgres
seed
test_usage_and_bad_arguments
test_a_missing_cluster_fails_loudly
test_it_counts_only_undeclared_keys_of_declared_events
test_the_window_decides_which_rows_count
[ "$FAILURES" -eq 0 ] || { printf '%s failure(s)\n' "$FAILURES"; exit 1; }
echo "undeclared-event-fields: all checks passed"
