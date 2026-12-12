#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/tier-extensions.sh
fail=0
name="tier-extensions-test-$$"
trap 'docker rm -fv "$name" >/dev/null 2>&1' EXIT

check() {
  local label=$1 want=$2 got=$3
  [ "$got" = "$want" ] || { echo "FAIL $label: want '$want', got '$got'"; fail=1; }
}

docker run -d --name "$name" -e POSTGRES_PASSWORD=pw -p 127.0.0.1::5432 postgres:16-alpine >/dev/null || { echo "FAIL could not start postgres"; exit 1; }
port=$(docker port "$name" 5432/tcp | head -1 | awk -F: '{print $NF}')
url="postgres://postgres:pw@127.0.0.1:$port/postgres?sslmode=disable"
ready=0
for _ in $(seq 60); do
  psql "$url" -X -q -At -c 'SELECT 1' >/dev/null 2>&1 && { ready=1; break; }
  sleep 1
done
[ "$ready" = 1 ] || { echo "FAIL postgres never answered a query"; exit 1; }

check "no argument is refused" 2 "$(bash "$script" >/dev/null 2>&1; echo $?)"
bash "$script" "$url" || { echo "FAIL first run"; fail=1; }
bash "$script" "$url" || { echo "FAIL second run"; fail=1; }
layout=$(psql "$url" -X -q -At -c "SELECT string_agg(extname || ' in ' || extnamespace::regnamespace, ', ' ORDER BY extname) FROM pg_extension WHERE extname IN ('uuid-ossp', 'pg_trgm')")
check "the layout matches the tiers" "pg_trgm in public, uuid-ossp in extensions" "$layout"

[ "$fail" = 0 ] && echo "tier-extensions.test.sh: all cases pass"
exit "$fail"
