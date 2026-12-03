#!/usr/bin/env bash
set -euo pipefail

usage="usage: golangci-cache.sh [ROOT]   print the golangci-lint cache folder for a checkout: ROOT/.cache/golangci-lint-<hash of services/go-api/_rules>. golangci-lint's own cache key leaves out the ruleguard .rules files, so a changed rule would reuse results cached under the old rules; a new folder per rules content makes every lint run after a rules change start cold"
[ $# -le 1 ] || { echo "$usage" >&2; exit 2; }

root=$(cd "${1:-$(git rev-parse --show-toplevel)}" && pwd -P) || { echo "golangci-cache: ${1:-} is not a folder" >&2; exit 2; }
rules=$root/services/go-api/_rules

hash=no-rules
if [ -d "$rules" ]; then
  hash=$(cd "$rules" && find . -type f -print0 | sort -z | xargs -r -0 sha256sum | sha256sum | cut -c1-16)
fi
echo "$root/.cache/golangci-lint-$hash"
