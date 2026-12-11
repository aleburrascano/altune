#!/usr/bin/env bash
export name="ast-grep structural rules"
export tiers="push ci"
export inputs="sgconfig.yml tools/ast-grep apps/web apps/expo apps/dashboard apps/ios packages mise.toml scripts/check/mise-run.sh scripts/check/ast-grep-no-ignore.sh scripts/check/ast-grep-tracked.sh"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/ast-grep-no-ignore.sh .
pinned ast-grep test
bash scripts/check/ast-grep-tracked.sh apps/web apps/expo apps/dashboard apps/ios packages
