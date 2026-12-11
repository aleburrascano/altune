#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/require-golangci.sh
pin=$(awk -F= '$1 == "golangci_version" { sub(/^v/, "", $2); print $2; exit }' "$PWD/go-tools.sh")
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

mkdir -p "$work/bin" "$work/none"
cat >"$work/bin/golangci-lint" <<'SH'
#!/usr/bin/env bash
echo "golangci-lint has version ${STUB_VERSION} built with go1.27.4 from 4142a21e on 2026-12-09T12:11:09Z"
SH
chmod +x "$work/bin/golangci-lint"

t() {
  local want=$1 name=$2 contains=$3 path=$4 version=$5
  local out rc=0
  out=$(PATH="$path:/usr/bin:/bin" STUB_VERSION=$version bash "$script" 2>&1) || rc=$?
  if [ "$rc" != "$want" ] || ! grep -qF -- "$contains" <<<"$out"; then
    echo "FAIL $name: exit $rc (want $want), output: $out"
    fail=1
  fi
}

t 0 "the pinned golangci-lint passes" "" "$work/bin" "$pin"
t 3 "an older golangci-lint first on PATH fails and names the pin" "go-tools.sh pins v$pin" "$work/bin" 2.13.2
t 3 "an older golangci-lint names the install command" "bash scripts/runner/go-tools.sh" "$work/bin" 2.13.2
t 3 "an older golangci-lint names the stale binary" "$work/bin/golangci-lint" "$work/bin" 2.13.2
t 3 "a version that only starts with the pin is refused" "go-tools.sh pins v$pin" "$work/bin" "$pin.1"
t 3 "a golangci-lint that prints no version is refused" "of an unknown version" "$work/bin" ""
t 3 "no golangci-lint on PATH fails and names the install command" "not installed or not on PATH. Install the pinned version with: bash scripts/runner/go-tools.sh" "$work/none" "$pin"

[ $fail = 0 ] && echo "require-golangci.test.sh: all cases pass"
exit $fail
