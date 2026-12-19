#!/usr/bin/env bash
export name="shellcheck on every tracked shell script"
export tiers="push ci"
export inputs="."
export whole="a script may source any file, and the pass cache of each script already skips it while every file it reads is unchanged"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/shellcheck.sh
