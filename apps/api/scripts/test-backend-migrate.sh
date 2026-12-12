#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")/.." >/dev/null 2>&1 || { echo "test-backend-migrate: the apps/api folder was not found above $(dirname "$0"), so no migration was applied" >&2; exit 2; }

export PGOPTIONS="${PGOPTIONS:-} -c search_path=public,extensions"

for f in migrations/*.sql; do
  echo "applying $f"
  psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -q -f "$f"
done
