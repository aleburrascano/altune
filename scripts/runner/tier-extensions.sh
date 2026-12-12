#!/usr/bin/env bash
set -euo pipefail
usage="usage: tier-extensions.sh <database url>   gives a test Postgres the extension layout of the staging and prod databases (uuid-ossp in schema extensions, pg_trgm in public), so a migration that only works with the extension on the role's own search_path fails here as it does on a tier; safe to rerun"
[ $# = 1 ] || { echo "$usage" >&2; exit 2; }
psql "$1" -X -q -v ON_ERROR_STOP=1 \
  -c 'CREATE SCHEMA IF NOT EXISTS extensions' \
  -c 'CREATE EXTENSION IF NOT EXISTS "uuid-ossp" SCHEMA extensions' \
  -c 'CREATE EXTENSION IF NOT EXISTS pg_trgm SCHEMA public'
