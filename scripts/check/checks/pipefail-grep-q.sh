#!/usr/bin/env bash
export name="no pipefail script pipes into grep -q"
export tiers="push ci"
export inputs="."
. "$(dirname "$0")/../lib.sh"
bash scripts/check/pipefail-grep-q.sh
