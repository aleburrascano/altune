#!/usr/bin/env bash
export name="a go.sum changes only in a range that also changes its go.mod (go-sum-paired)"
export tiers="push ci"
export inputs="."
export base_key="1"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/go-sum-paired.sh "$CHECK_BASE"
