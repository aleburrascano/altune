#!/usr/bin/env bash
export name="the branch has changes beyond main (CI's changes job runs pr-not-empty on a PR)"
export tiers="push"
export inputs="@head"
export needs="git"
export base_key="1"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/pr-not-empty.sh "$CHECK_BASE_REF"
