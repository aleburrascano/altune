#!/usr/bin/env bash
export name="shellcheck on every tracked shell script"
export tiers="push ci"
export inputs="@shell scripts/check/shellcheck.pin scripts/check/shellcheck.sh"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/shellcheck.sh
