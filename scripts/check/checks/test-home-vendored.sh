#!/usr/bin/env bash
export name="test-home in step with ~/.claude/bin"
export tiers="push"
. "$(dirname "$0")/../lib.sh"
vendor=$HOME/.claude/bin/vendor-test-home.sh
[ -f "$vendor" ] || exit 0
bash scripts/check/test-home-vendored.sh "$vendor"
