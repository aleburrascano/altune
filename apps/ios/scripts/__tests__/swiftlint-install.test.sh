#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
install=$PWD/swiftlint-install.sh
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

failed() { echo "FAIL $1"; fail=1; }

case "$(uname -m)" in
  x86_64) arch=amd64 ;;
  aarch64) arch=arm64 ;;
  *) echo "skip: no pinned SwiftLint for $(uname -m)"; exit 0 ;;
esac

release=$work/release
mkdir -p "$release" "$work/pack"
cat >"$work/pack/swiftlint-static" <<'STUB'
#!/usr/bin/env bash
echo 9.9.9
STUB
chmod +x "$work/pack/swiftlint-static"
(cd "$work/pack" && zip -q "$release/swiftlint_linux_$arch.zip" swiftlint-static)
good_sha=$(sha256sum "$release/swiftlint_linux_$arch.zip" | awk '{print $1}')

new_repo() {
  local dir=$1 sha=$2
  mkdir -p "$dir/apps/ios/scripts"
  cp "$install" "$dir/apps/ios/scripts/swiftlint-install.sh"
  printf '%s\n' "swiftlint_version=9.9.9" "swiftlint_sha256_amd64=$sha" "swiftlint_sha256_arm64=$sha" >"$dir/apps/ios/scripts/swiftlint.pin"
  git -C "$dir" init -q
}

run_install() {
  local dir=$1 cache=$2 url=$3
  (cd "$dir" && SWIFTLINT_CACHE="$cache" SWIFTLINT_RELEASE_URL="$url" bash apps/ios/scripts/swiftlint-install.sh 2>&1)
}

repo=$work/repo
new_repo "$repo" "$good_sha"
cache=$work/cache

out=$(run_install "$repo" "$cache" "file://$release") || failed "a matching download installs: $out"
[ "$("$cache/9.9.9/swiftlint" --version)" = 9.9.9 ] || failed "the installed binary runs and reports the pinned version"
grep -qF "installed SwiftLint 9.9.9" <<<"$out" || failed "the install says what it installed: $out"

out=$(run_install "$repo" "$cache" "file://$work/nowhere") || failed "a second run needs no download: $out"
grep -qF "already at" <<<"$out" || failed "a second run says it is already installed: $out"

bad_repo=$work/bad
new_repo "$bad_repo" "0000000000000000000000000000000000000000000000000000000000000000"
bad_cache=$work/bad-cache
out=$(run_install "$bad_repo" "$bad_cache" "file://$release") && failed "a checksum mismatch must fail"
grep -qF "does not match the sha256 pinned" <<<"$out" || failed "a mismatch names the pin: $out"
[ ! -e "$bad_cache/9.9.9/swiftlint" ] || failed "a mismatch installs nothing"

missing_cache=$work/missing-cache
out=$(run_install "$repo" "$missing_cache" "file://$work/nowhere") && failed "an unreachable download must fail"
grep -qF "could not download" <<<"$out" || failed "a failed download says so: $out"
[ ! -e "$missing_cache/9.9.9/swiftlint" ] || failed "a failed download installs nothing"

out=$(bash "$install" extra 2>&1) && failed "an argument must fail"
grep -qF "usage:" <<<"$out" || failed "an argument prints the usage: $out"

[ $fail = 0 ] && echo "swiftlint-install.test.sh: all cases pass"
exit $fail
