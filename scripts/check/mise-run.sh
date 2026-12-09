#!/usr/bin/env bash
set -euo pipefail

usage="usage: mise-run.sh <tool> [args...]   runs a tool pinned in the repo's mise.toml (biome, ast-grep, squawk, ...) at the pinned version, whatever binary of that name is earlier on PATH; fails with 'run: mise install' when mise is missing"
if [ $# -lt 1 ]; then echo "$usage" >&2; exit 2; fi

root=$(cd "$(dirname "$0")/../.." && pwd)
[ -f "$root/mise.toml" ] || { echo "mise-run: $root/mise.toml does not exist, so no tool version is pinned and $1 was not run" >&2; exit 3; }
command -v mise >/dev/null 2>&1 || {
  echo "mise-run: mise is not installed, so $1 was not run at its pinned version (see mise.toml). Install mise from https://mise.jdx.dev, then run: mise install" >&2
  exit 3
}

export MISE_CONFIG_FILE="$root/mise.toml"
exec mise exec -- "$@"
