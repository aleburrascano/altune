#!/usr/bin/env bash

set -euo pipefail

usage="usage: swiftlint-install.sh   install the SwiftLint version pinned in apps/ios/scripts/swiftlint.pin under \$SWIFTLINT_CACHE (default \${XDG_CACHE_HOME:-\$HOME/.cache}/altune/swiftlint, shared by every checkout on the machine), after its sha256 matches the pin"
[ $# = 0 ] || { echo "$usage" >&2; exit 2; }

root=$(CDPATH='' cd -- "$(dirname "$0")/../../.." >/dev/null 2>&1 && git rev-parse --show-toplevel 2>/dev/null) \
  || { echo "swiftlint-install: no git checkout was found above $(dirname "$0"), so nothing was installed" >&2; exit 2; }
cd "$root"
. "$root/apps/ios/scripts/swiftlint.pin"

cache=${SWIFTLINT_CACHE:-${XDG_CACHE_HOME:-$HOME/.cache}/altune/swiftlint}
bin=$cache/$swiftlint_version/swiftlint

installed_version() {
  "$1" --version 2>/dev/null
}

if [ -x "$bin" ] && [ "$(installed_version "$bin")" = "$swiftlint_version" ]; then
  echo "swiftlint-install: SwiftLint $swiftlint_version is already at $bin"
  exit 0
fi

case "$(uname -sm)" in
  "Linux x86_64") arch=amd64 ;;
  "Linux aarch64") arch=arm64 ;;
  *) echo "swiftlint-install: no pinned SwiftLint for $(uname -sm), so nothing was installed; install SwiftLint $swiftlint_version by hand at $bin" >&2; exit 1 ;;
esac
sha_var=swiftlint_sha256_$arch
expected_sha256=${!sha_var}

archive=swiftlint_linux_$arch.zip
url=${SWIFTLINT_RELEASE_URL:-https://github.com/realm/SwiftLint/releases/download/$swiftlint_version}/$archive
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

curl -fsSL --retry 4 --retry-delay 5 --retry-connrefused --connect-timeout 20 --max-time 600 -o "$tmp/$archive" "$url" \
  || { echo "swiftlint-install: could not download $url after retries, so nothing was installed" >&2; exit 1; }
printf '%s  %s\n' "$expected_sha256" "$tmp/$archive" | sha256sum -c --status \
  || { echo "swiftlint-install: $archive does not match the sha256 pinned in apps/ios/scripts/swiftlint.pin, so nothing was installed" >&2; exit 1; }

unzip -q -o "$tmp/$archive" swiftlint-static -d "$tmp/unpacked"
mkdir -p "$(dirname "$bin")"
install -m 0755 "$tmp/unpacked/swiftlint-static" "$bin.tmp.$$"
mv -f "$bin.tmp.$$" "$bin"

[ "$(installed_version "$bin")" = "$swiftlint_version" ] \
  || { echo "swiftlint-install: $bin does not report version $swiftlint_version, so it is not usable" >&2; exit 1; }
echo "swiftlint-install: installed SwiftLint $swiftlint_version at $bin"
