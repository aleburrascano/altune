#!/usr/bin/env bash
set -euo pipefail
usage="usage: vuln-scan.sh   run anywhere in the repo; exits 1 when govulncheck finds a reachable vulnerability in go-api or the check tools module (scripts/check/tools), and 2 when it could not run"
[ $# = 0 ] || { echo "$usage" >&2; exit 2; }
root=$(git rev-parse --show-toplevel)
cd "$root"
govulncheck_version=$(awk -F= '$1 == "govulncheck_version" { print $2; exit }' scripts/runner/go-tools.sh)
[ -n "$govulncheck_version" ] || { echo "vuln-scan: govulncheck_version is not set in scripts/runner/go-tools.sh" >&2; exit 2; }
failed=0
broken=0
tools=${VULN_SCAN_TOOLS:-${XDG_CACHE_HOME:-$HOME/.cache}/altune-vuln-scan}

tool() {
  local name=$1 package=$2 version=$3 dir="$tools/$3" goversion
  goversion=$(GOTOOLCHAIN=auto go env GOVERSION) || return 1
  if [ "$(go version "$dir/$name" 2>/dev/null)" != "$dir/$name: $goversion" ]; then
    mkdir -p "$dir"
    GOTOOLCHAIN=auto GOBIN="$dir" go install "$package@$version" >&2 || return 1
  fi
  printf '%s\n' "$dir/$name"
}

scan_modules() {
  local module rc bin tool_list patterns
  bin=$(tool govulncheck golang.org/x/vuln/cmd/govulncheck "$govulncheck_version") || {
    echo "vuln-scan: could not build govulncheck $govulncheck_version, so the Go modules were not checked" >&2
    broken=1
    return
  }
  for module in apps/api scripts/check/tools; do
    rc=0
    patterns=(./...)
    if [ "$module" = scripts/check/tools ]; then
      tool_list=$(cd "$module" && go list tool) || {
        echo "vuln-scan: go list tool failed in $module, so it was not checked" >&2
        broken=1
        continue
      }
      mapfile -t patterns <<<"$tool_list"
    fi
    (cd "$module" && "$bin" "${patterns[@]}") || rc=$?
    case $rc in
      0) ;;
      3) echo "vuln-scan: govulncheck found a reachable vulnerability in $module" >&2; failed=1 ;;
      *) echo "vuln-scan: govulncheck could not run in $module (exit $rc), so it was not checked" >&2; broken=1 ;;
    esac
  done
}

scan_modules
[ "$broken" = 0 ] || exit 2
exit "$failed"
