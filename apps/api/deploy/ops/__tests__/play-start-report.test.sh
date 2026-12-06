#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/../../.." && pwd)
FAILURES=0
RUN_ID="play-start-report-test-$$"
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

check_out() {
    grep -qF -- "$2" "$WORK/out" || {
        printf 'FAIL: %s\n      expected output to mention [%s]; output:\n' "$1" "$2"
        sed 's/^/        /' "$WORK/out"
        FAILURES=$((FAILURES + 1))
    }
}

in_pg() {
    docker exec -i "$RUN_ID" psql -X -q -At -v ON_ERROR_STOP=1 -U postgres "$@"
}

report() {
    (cd "$HERE" && PG_CONTAINER="$RUN_ID" bash deploy/ops/play-start-report.sh "$@") >"$WORK/out" 2>"$WORK/err"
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
    in_pg -d altune_staging -1 <"$HERE/migrations/068_client_events_platform_app_version.sql" || exit 1
    in_pg -d altune_staging <<'SQL' || exit 1
CREATE FUNCTION add_event(kind text, plat text, ver text, body jsonb, age interval) RETURNS void
LANGUAGE sql AS $$
    INSERT INTO client_events (user_id, event_type, payload, occurred_at, platform, app_version)
    VALUES (uuid_generate_v4(), kind, body, now() - age, plat, ver)
$$;

SELECT add_event('play_start', 'web', 'v1', jsonb_build_object(
    'outcome', 'playing', 'start_ms', n * 1000, 'urls_ms', n * 100, 'ready_ms', n * 100 + 300,
    'prefetched', false, 'local', false, 'acquired', false, 'first_play_since_launch', false,
    'route', 'unknown'), interval '1 hour')
FROM generate_series(1, 5) AS n;

SELECT add_event('play_start', 'ios', 'v2', jsonb_build_object(
    'outcome', 'playing', 'start_ms', 200, 'ready_ms', 150, 'progress_ms', 90,
    'prefetched', true, 'local', false, 'acquired', false, 'first_play_since_launch', true,
    'route', 'bluetoothA2DP'), interval '1 hour');

SELECT add_event('play_start', 'ios', 'v2', jsonb_build_object(
    'outcome', 'playing', 'start_ms', 20000, 'urls_ms', 400, 'ready_ms', 19000,
    'prefetched', false, 'local', false, 'acquired', true, 'acquire_ms', 18000,
    'first_play_since_launch', false, 'route', 'builtInSpeaker'), interval '1 hour');

SELECT add_event('play_start', 'ios', 'v3', jsonb_build_object('outcome', 'playing', 'start_ms', 300, 'route', E'x\ty'), interval '1 hour');
SELECT add_event('play_start', NULL, NULL, jsonb_build_object('outcome', 'playing', 'start_ms', 700), interval '1 hour');
SELECT add_event('play_start', 'web', 'v1', jsonb_build_object('outcome', 'never_started', 'start_ms', 60000), interval '1 hour');
SELECT add_event('play_start', 'web', 'v1', jsonb_build_object('outcome', 'playing', 'start_ms', 'fast'), interval '1 hour');
SELECT add_event('play_start', 'web', 'v1', jsonb_build_object('outcome', 'playing', 'start_ms', 99999), interval '10 days');
SELECT add_event('screen_view', 'web', 'v1', jsonb_build_object('start_ms', 99999), interval '1 hour');
SQL
}

row_count() {
    in_pg -d altune_staging -c 'SELECT count(*) FROM client_events'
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
    (cd "$HERE" && PG_CONTAINER="$RUN_ID-gone" bash deploy/ops/play-start-report.sh staging) >"$WORK/out" 2>&1
    check "a missing container exits 1" 1 "$?"
    check_out "the container is named" "$RUN_ID-gone"
}

test_percentiles_per_step_and_split() {
    local before after tab=$'\t'
    before=$(row_count)
    report staging 7
    check "a valid run exits 0" 0 "$?"
    after=$(row_count)
    check "the report writes nothing" "$before" "$after"
    check_row "header" "view${tab}platform${tab}split_a${tab}split_b${tab}step${tab}n${tab}p50_ms${tab}p90_ms${tab}p99_ms"
    check_row "web cold cached total" "path${tab}web${tab}cached${tab}cold${tab}tap_to_audible${tab}5${tab}3000${tab}4600${tab}4960"
    check_row "web tap to urls" "path${tab}web${tab}cached${tab}cold${tab}tap_to_urls${tab}5${tab}300${tab}460${tab}496"
    check_row "web urls to ready" "path${tab}web${tab}cached${tab}cold${tab}urls_to_ready${tab}5${tab}300${tab}300${tab}300"
    check_row "web ready to audible" "path${tab}web${tab}cached${tab}cold${tab}ready_to_audible${tab}5${tab}2400${tab}3840${tab}4164"
    check_row "ios prefetched path" "path${tab}ios${tab}cached${tab}prefetched${tab}tap_to_audible${tab}1${tab}200${tab}200${tab}200"
    check_row "ios prefetched has no urls step" "path${tab}ios${tab}cached${tab}prefetched${tab}audible_to_progress${tab}1${tab}90${tab}90${tab}90"
    check_row "ios acquired" "path${tab}ios${tab}acquired${tab}cold${tab}acquire${tab}1${tab}18000${tab}18000${tab}18000"
    check_row "a client with no platform is unknown" "path${tab}unknown${tab}cached${tab}cold${tab}tap_to_audible${tab}1${tab}700${tab}700${tab}700"
    check_row "version split" "version${tab}ios${tab}v2${tab}-${tab}tap_to_audible${tab}2${tab}10100${tab}18020${tab}19802"
    check_row "first play versus warm" "launch${tab}ios${tab}first_play${tab}-${tab}tap_to_audible${tab}1${tab}200${tab}200${tab}200"
    check_row "route split" "route${tab}ios${tab}bluetoothA2DP${tab}-${tab}tap_to_audible${tab}1${tab}200${tab}200${tab}200"
    check_row "a route with a tab cannot break the row layout" "route${tab}ios${tab}xy${tab}-${tab}tap_to_audible${tab}1${tab}300${tab}300${tab}300"
    check_row "the 10 day old play stays out of the 7 day window" "path${tab}web${tab}cached${tab}cold${tab}tap_to_audible${tab}5${tab}3000${tab}4600${tab}4960"
}

test_the_window_decides_which_rows_count() {
    local tab=$'\t'
    report staging 30
    check "a 30 day run exits 0" 0 "$?"
    check_row "the 10 day old play joins the 30 day window" "path${tab}web${tab}cached${tab}cold${tab}tap_to_audible${tab}6${tab}3500${tab}52500${tab}95249"
}

start_postgres
seed
test_usage_and_bad_arguments
test_a_missing_cluster_fails_loudly
test_percentiles_per_step_and_split
test_the_window_decides_which_rows_count
[ "$FAILURES" -eq 0 ] || { printf '%s failure(s)\n' "$FAILURES"; exit 1; }
echo "play-start-report: all checks passed"
