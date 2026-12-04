#!/usr/bin/env bash

set -euo pipefail

usage="usage: shellcheck-install.sh   install the shellcheck version pinned in scripts/check/shellcheck.pin under \$SHELLCHECK_CACHE (default \${XDG_CACHE_HOME:-\$HOME/.cache}/altune/shellcheck, shared by every checkout on the machine), after its sha256 matches the pin"
[ $# = 0 ] || { echo "$usage" >&2; exit 2; }

root=$(CDPATH='' cd -- "$(dirname "$0")/../.." >/dev/null 2>&1 && git rev-parse --show-toplevel 2>/dev/null) \
  || { echo "shellcheck-install: no git checkout was found above $(dirname "$0"), so nothing was installed" >&2; exit 2; }
cd "$root"
. "$root/scripts/check/shellcheck.pin"

cache=${SHELLCHECK_CACHE:-${XDG_CACHE_HOME:-$HOME/.cache}/altune/shellcheck}
bin=$cache/$shellcheck_version/shellcheck

installed_version() {
  "$1" --version 2>/dev/null | awk '/^version:/{print $2}'
}

if [ -x "$bin" ] && [ "$(installed_version "$bin")" = "$shellcheck_version" ]; then
  echo "shellcheck-install: shellcheck $shellcheck_version is already at $bin"
  exit 0
fi

case "$(uname -sm)" in
  "Linux x86_64") arch=x86_64 ;;
  "Linux aarch64") arch=aarch64 ;;
  *) echo "shellcheck-install: no pinned shellcheck for $(uname -sm), so nothing was installed; install shellcheck $shellcheck_version by hand at $bin" >&2; exit 1 ;;
esac
sha_var=shellcheck_sha256_$arch
expected_sha256=${!sha_var}

archive=shellcheck-v$shellcheck_version.linux.$arch.tar.xz
url=https://github.com/koalaman/shellcheck/releases/download/v$shellcheck_version/$archive
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

curl -fsSL --retry 4 --retry-delay 5 --retry-connrefused --connect-timeout 20 --max-time 300 -o "$tmp/$archive" "$url" \
  || { echo "shellcheck-install: could not download $url after retries, so nothing was installed" >&2; exit 1; }
printf '%s  %s\n' "$expected_sha256" "$tmp/$archive" | sha256sum -c --status \
  || { echo "shellcheck-install: $archive does not match the sha256 pinned in scripts/check/shellcheck.pin, so nothing was installed" >&2; exit 1; }

tar -xJf "$tmp/$archive" -C "$tmp"
mkdir -p "$(dirname "$bin")"
install -m 0755 "$tmp/shellcheck-v$shellcheck_version/shellcheck" "$bin.tmp.$$"
mv -f "$bin.tmp.$$" "$bin"

[ "$(installed_version "$bin")" = "$shellcheck_version" ] \
  || { echo "shellcheck-install: $bin does not report version $shellcheck_version, so it is not usable" >&2; exit 1; }
echo "shellcheck-install: installed shellcheck $shellcheck_version at $bin"
