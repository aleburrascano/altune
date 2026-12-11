#!/usr/bin/env bash
set -euo pipefail

usage="usage: bash scripts/runner/require-golangci.sh   exit 0 when the golangci-lint on PATH is exactly the version scripts/runner/go-tools.sh pins; exit 3 when it is missing or another version (stderr says which and how to fix it); exit 2 when go-tools.sh sets no pin"
[ $# = 0 ] || { echo "$usage" >&2; exit 2; }

tools="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/go-tools.sh"
pin=$(awk -F= '$1 == "golangci_version" { sub(/^v/, "", $2); print $2; exit }' "$tools")
[ -n "$pin" ] || { echo "require-golangci: golangci_version is not set in $tools" >&2; exit 2; }
fix="Install the pinned version with: bash scripts/runner/go-tools.sh"

path=$(command -v golangci-lint) || { echo "require-golangci: golangci-lint is not installed or not on PATH. $fix" >&2; exit 3; }
have=$("$path" --version 2>/dev/null | sed -nE 's/^golangci-lint has version ([^ ]+) .*/\1/p') || true
[ "$have" = "$pin" ] || {
  echo "require-golangci: golangci-lint on PATH is ${have:-of an unknown version} at $path, but go-tools.sh pins v$pin. $fix, then remove $path or move the directory that holds the pinned build ahead of it on PATH" >&2
  exit 3
}
