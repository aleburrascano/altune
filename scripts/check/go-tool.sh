#!/usr/bin/env bash
set -euo pipefail
usage="usage: go-tool.sh nocomments|gitleaks|collabcheck|oslo|lintnames|lintcomments|lintdoors|lintdurations|lintsleeps|lintstates|lintarch|genoverseertypes|diagrams   prints the path of a built copy of the tool, building it first when the cached copy is missing or its source changed, so a check starts the binary instead of paying for go run's build and link every time; the cache is \$CHECK_BIN_DIR, else ~/.cache/altune-check/bin"
[ $# = 1 ] || { echo "$usage" >&2; exit 2; }
tool=$1
root=${CHECK_ROOT:-$(cd "$(dirname "$0")/../.." && pwd)}
module=$root/apps/api
gitleaks=github.com/zricethezav/gitleaks/v8@v8.30.1
dir=${CHECK_BIN_DIR:-${CHECK_CACHE_DIR:-${HOME:-/nonexistent}/.cache/altune-check}/bin}
mkdir -p "$dir" || { echo "go-tool: cannot create $dir" >&2; exit 2; }
go_version=$(awk '/^go /{print $2; exit}' "$module/go.mod")
export GOTOOLCHAIN="go$go_version"

source_key() {
  local dirs=() d
  for d in "$@"; do
    [ -d "$d" ] && dirs+=("$d")
  done
  [ ${#dirs[@]} -gt 0 ] || { echo "go-tool: none of the source directories for $tool exist, so nothing was checked" >&2; exit 2; }
  { go version; cat "$module/go.mod" "$module/go.sum"; find "${dirs[@]}" -name '*.go' ! -name '*_test.go' | sort | xargs cat; } | sha256sum | cut -c1-16
}

case $tool in
  nocomments)
    key=$(source_key "$module/scripts/nocomments" "$module/shared/parallel" "$module/shared/background" "$module/shared/clock" "$module/shared/ids" "$module/shared/logging" "$module/shared/redact")
    build() { (cd "$module" && go build -o "$1/nocomments" ./scripts/nocomments); }
    ;;
  lintnames | lintcomments | lintdoors | lintdurations | lintsleeps | lintstates | lintarch | genoverseertypes | diagrams)
    key=$(source_key "$module/scripts/$tool")
    build() { (cd "$module" && go build -o "$1/$tool" "./scripts/$tool"); }
    ;;
  gitleaks)
    key=$({ go version; echo "$gitleaks"; } | sha256sum | cut -c1-16)
    build() { GOBIN=$1 go install "$gitleaks"; }
    ;;
  oslo)
    tools=$root/scripts/check/tools
    key=$({ go version; cat "$tools/go.mod" "$tools/go.sum"; } | sha256sum | cut -c1-16)
    build() { (cd "$tools" && go build -o "$1/oslo" github.com/OpenSLO/oslo/cmd/oslo); }
    ;;
  collabcheck)
    key=$(source_key "$module/cmd/collabcheck" "$module/shared/collabcheck")
    build() { (cd "$module" && go build -o "$1/collabcheck" ./cmd/collabcheck); }
    ;;
  *)
    echo "$usage" >&2
    exit 2
    ;;
esac

bin=$dir/$tool-$key
if [ ! -x "$bin" ]; then
  exec 9>"$dir/$tool.lock"
  flock 9
  if [ ! -x "$bin" ]; then
    stage=$(mktemp -d "$dir/.build.XXXXXX")
    trap 'rm -rf "$stage"' EXIT
    build "$stage" >&2 || { echo "go-tool: building $tool failed, so nothing was checked" >&2; exit 2; }
    mv -f "$stage/$tool" "$bin"
  fi
fi
find "$dir" -maxdepth 1 -type f -name "$tool-*" -mtime +14 -delete 2>/dev/null || true
echo "$bin"
