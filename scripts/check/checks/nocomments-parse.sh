#!/usr/bin/env bash
export name="the no-comments tool parses every tracked file (its tests that read the whole tree)"
export tiers="ci"
export inputs="."
export whole="the tests it runs read every tracked file, and take no list of changed files"
export needs="go"
. "$(dirname "$0")/../lib.sh"
go_pin apps/api
cd apps/api
out=$(go test -count=1 -run Tracked -skip Caddy ./scripts/nocomments 2>&1) || { printf '%s\n' "$out"; exit 1; }
if grep -qF 'no tests to run' <<<"$out"; then
  echo "nocomments-parse: no test of apps/api/scripts/nocomments has Tracked in its name, so nothing was parsed"
  exit 1
fi
