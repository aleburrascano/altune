#!/usr/bin/env bash
export name="string outputs match packages/strings/en (build --check), every key is used as declared, and the package tests pass"
export tiers="push ci"
export inputs="packages/strings apps/web/src apps/ios"
export needs="node"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
command -v swift >/dev/null 2>&1 || PATH=${SWIFTLY_BIN_DIR:-${SWIFTLY_HOME_DIR:-$HOME/.local/share/swiftly}/bin}:$PATH
command -v swift >/dev/null 2>&1 \
  || { echo "strings: swift is not installed, so the Swift outputs were not checked; install the Swift toolchain with swiftly" >&2; exit 3; }
cd packages/strings
npm run --silent check
npm run --silent usage
npm run --silent test
