#!/usr/bin/env bash
set -uo pipefail

BACKEND_MODULES_DIR=services/go-api/internal
CLIENT_FEATURES_DIR=client/src/features
DEVICE_ONLY="offline settings account"

usage() {
  echo "usage: feature-names.sh [client-features-dir [backend-modules-dir]]" >&2
  echo "fails when a client feature folder is neither a backend module nor on the device-only list ($DEVICE_ONLY)" >&2
  exit 2
}

[ $# -le 2 ] || usage
features=${1:-$CLIENT_FEATURES_DIR}
backend=${2:-$BACKEND_MODULES_DIR}
features=${features%/}
backend=${backend%/}

[ -d "$features" ] || { echo "feature-names: $features: no such directory" >&2; exit 2; }
[ -d "$backend" ] || { echo "feature-names: $backend: no such directory; the backend moved, so update BACKEND_MODULES_DIR in scripts/check/feature-names.sh" >&2; exit 2; }

modules=()
for dir in "$backend"/*/; do
  name=$(basename "$dir")
  [ -f "$dir$name.go" ] && modules+=("$name")
done
if [ ${#modules[@]} -eq 0 ]; then
  echo "feature-names: no module with a door file <name>/<name>.go under $backend; the layout changed, so update scripts/check/feature-names.sh" >&2
  exit 2
fi

known=" ${modules[*]} $DEVICE_ONLY "
status=0
for dir in "$features"/*/; do
  [ -d "$dir" ] || continue
  name=$(basename "$dir")
  case "$known" in
    *" $name "*) ;;
    *)
      echo "feature-names: $features/$name is not a backend module under $backend (${modules[*]}) and not device-only ($DEVICE_ONLY)"
      status=1
      ;;
  esac
done

if [ $status = 1 ]; then
  echo "feature-names: put new work in the module that owns its data, or rename the folder to the backend's module name; a device-only name needs a reason in the issue that adds it"
fi
exit $status
