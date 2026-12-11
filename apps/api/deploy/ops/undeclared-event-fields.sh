#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")/../.." || exit
. deploy/prod_host.sh
. deploy/ops/pg-lib.sh

USAGE="usage: undeclared-event-fields.sh <staging|prod> [days 1-30, default 7]"
[ $# -ge 1 ] && [ $# -le 2 ] || { echo "$USAGE" >&2; exit 2; }
TIER=$1
DAYS=${2-7}
require_tier "$TIER"
case $DAYS in
    '' | *[!0-9]*) echo "$USAGE" >&2; exit 2 ;;
esac
[ "$DAYS" -ge 1 ] && [ "$DAYS" -le 30 ] || { echo "$USAGE" >&2; exit 2; }
SQL_FILE=deploy/ops/undeclared-event-fields.sql

require_command docker
require_pg_running
printf 'store\tevent_type\tfield\tn\n'
{
    printf "SET undeclared.days = '%s';\n" "$DAYS"
    cat "$SQL_FILE"
} | pg_psql -d "altune_$TIER"
