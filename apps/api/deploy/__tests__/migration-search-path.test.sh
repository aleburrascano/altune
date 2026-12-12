#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/.." && pwd)
API=$(cd "$HERE/.." && pwd)
RUN_ID="migration-search-path-test-$$"
IMAGE=postgres:17
FAILURES=0

cleanup() {
    docker rm -fv "$RUN_ID" >/dev/null 2>&1
}
trap cleanup EXIT

check() {
    local name=$1 want=$2 got=$3
    if [ "$got" = "$want" ]; then
        printf 'ok   %s\n' "$name"
    else
        printf 'FAIL %s: want %q, got %q\n' "$name" "$want" "$got"
        FAILURES=$((FAILURES + 1))
    fi
}

admin() {
    docker exec -i "$RUN_ID" psql -X -q -At -v ON_ERROR_STOP=1 -U postgres "$@"
}

docker run -d --name "$RUN_ID" -e POSTGRES_PASSWORD=pw -p 127.0.0.1::5432 "$IMAGE" >/dev/null ||
    { echo "FAIL: could not start $IMAGE"; exit 1; }
for _ in $(seq 1 60); do
    admin -c 'SELECT 1' >/dev/null 2>&1 && break
    sleep 1
done
admin -c 'SELECT 1' >/dev/null 2>&1 || { echo "FAIL: $IMAGE never became ready"; exit 1; }

PORT=$(docker port "$RUN_ID" 5432/tcp | head -1 | awk -F: '{print $NF}')
URL="postgresql://tier_owner:pw@127.0.0.1:$PORT/tier"

admin <<'SQL' || { echo "FAIL: the tier layout was not built"; exit 1; }
CREATE ROLE tier_owner LOGIN PASSWORD 'pw';
CREATE DATABASE tier OWNER tier_owner;
SQL
admin -d tier <<'SQL' || { echo "FAIL: the tier layout was not built"; exit 1; }
CREATE SCHEMA extensions;
CREATE EXTENSION "uuid-ossp" SCHEMA extensions;
GRANT USAGE ON SCHEMA extensions TO tier_owner;
SQL

check "layout reproduces the incident: the default search_path cannot see uuid_generate_v4" \
    1 "$(psql "$URL" -X -q -At -c 'SELECT uuid_generate_v4()' >/dev/null 2>&1; echo $?)"

run_runner() {
    MIGRATE_DATABASE_URL=$URL MIGRATE_TIER=test MIGRATIONS_DIR="$API/migrations" \
        bash -c '. "$1" && ensure_migration_tracker >/dev/null && apply_migration_file 073_open_client_events' \
        _ "$HERE/prod_host.sh" >"$1" 2>&1
}

OUT=$(mktemp)
run_runner "$OUT"
check "the runner applies the real 073 under the tier layout" 0 "$?"
check "073 is recorded as applied" 1 "$(psql "$URL" -X -q -At -c "SELECT count(*) FROM schema_migrations WHERE version = '073_open_client_events'")"
check "the new table fills its id from the default" 1 \
    "$(psql "$URL" -X -q -At -c "INSERT INTO open_client_events (event_type, event_id, occurred_at, platform, app_version) VALUES ('t', gen_random_uuid(), now(), 'web', '1') RETURNING length(id::text) = 36" | head -1 | sed 's/^t$/1/')"
rm -f "$OUT"

[ "$FAILURES" = 0 ] || { printf '%s check(s) failed\n' "$FAILURES"; exit 1; }
