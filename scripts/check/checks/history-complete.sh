#!/usr/bin/env bash
export name="history is whole, so the whole-tree checks see every file"
export tiers="push ci"
export inputs="@head"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/history-complete.sh
