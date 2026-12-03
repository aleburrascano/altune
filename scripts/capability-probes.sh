#!/usr/bin/env bash
set -uo pipefail

src=services/go-api

status=0
matches=$(git grep -nE '\.\((interface ?\{|[a-z][a-z0-9]*\.[A-Z][A-Za-z0-9]*\))' -- "$src/*.go" ":(exclude)*_test.go") || status=$?
[ "$status" -le 1 ] || { echo "capability-probes: git grep failed with exit $status, so nothing was checked" >&2; exit 2; }
probes=$(grep -vE 'http\.Flusher|events\.Subjected|service\.TapEvent|ast\.[A-Z]|\.Value\(' <<<"$matches")

if [ -n "$probes" ]; then
  echo "capability-probes: a type assertion probes for an optional capability; require it on the port and wire a real or named absent adapter instead:" >&2
  printf '  %s\n' "${probes//$'\n'/$'\n'  }" >&2
  exit 1
fi
