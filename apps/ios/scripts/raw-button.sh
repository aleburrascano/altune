#!/usr/bin/env bash
set -euo pipefail

usage="usage: raw-button.sh [repo-root]   fails when a tracked .swift file of the app, other than the ActionButton wrapper, builds a SwiftUI Button or calls onTapGesture: a control goes through ActionButton, JourneyActionButton or onActionTap so its action is recorded. Exit 0 at zero violations, 1 on any, 2 when nothing could be checked"
[ $# -le 1 ] || { echo "$usage" >&2; exit 2; }

root=${1:-$(CDPATH='' cd -- "$(dirname "$0")/../../.." >/dev/null 2>&1 && pwd)}
git -C "$root" rev-parse --show-toplevel >/dev/null 2>&1 \
  || { echo "raw-button: $root is not a git checkout, so nothing was checked" >&2; exit 2; }
. "$root/apps/ios/scripts/app.pin"

wrapper=$swift_app_dir/Altune/Actions/ActionButton.swift
pattern='(^|[^A-Za-z0-9_.])Button[[:space:]]*[({]|(^|[^A-Za-z0-9_])onTapGesture([^A-Za-z0-9_]|$)'

mapfile -d '' -t files < <(git -C "$root" ls-files -z -- "$swift_app_dir/*.swift")
[ ${#files[@]} -gt 0 ] \
  || { echo "raw-button: git tracks no .swift file under $swift_app_dir, so there is nothing to check" >&2; exit 2; }

found=0
for file in "${files[@]}"; do
  [ "$file" = "$wrapper" ] && continue
  [ -f "$root/$file" ] || continue
  if hits=$(grep -nE -- "$pattern" "$root/$file"); then
    while IFS= read -r line; do
      echo "raw-button: $file:${line}"
      found=$((found + 1))
    done <<<"$hits"
  fi
done

if [ "$found" -gt 0 ]; then
  echo "raw-button: $found raw control(s); use ActionButton(.action) or JourneyActionButton, or onActionTap, and declare the action in its feature file" >&2
  exit 1
fi
echo "raw-button: no raw Button or onTapGesture outside $wrapper in ${#files[@]} Swift files"
