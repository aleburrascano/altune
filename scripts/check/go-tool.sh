#!/usr/bin/env bash
set -euo pipefail
usage="usage: go-tool.sh nocomments|gitleaks|collabcheck|lintnames|lintcomments   prints the path of a built copy of the tool, building it first when the cached copy is missing or its source changed, so a check starts the binary instead of paying for go run's build and link every time; the cache is \$CHECK_BIN_DIR, else ~/.cache/altune-check/bin"
[ $# = 1 ] || { echo "$usage" >&2; exit 2; }
tool=$1
root=${CHECK_ROOT:-$(cd "$(dirname "$0")/../.." && pwd)}
module=$root/apps/api
gitleaks=github.com/zricethezav/gitleaks/v8@v8.30.1
dir=${CHECK_BIN_DIR:-${CHECK_CACHE_DIR:-${HOME:-/nonexistent}/.cache/altune-check}/bin}
mkdir -p "$dir" || { echo "go-tool: cannot create $dir" >&2; exit 2; }
go_version=$(awk '/^go /{print $2; exit}' "$module/go.mod")
export GOTOOLCHAIN="go$go_version"

case $tool in
  nocomments)
    key=$({ go version; cat "$module/go.mod" "$module/go.sum"; find "$module/scripts/nocomments" -name '*.go' ! -name '*_test.go' | sort | xargs cat; } | sha256sum | cut -c1-16)
    build() { (cd "$module" && go build -o "$1/nocomments" ./scripts/nocomments); }
    ;;
  gitleaks)
    key=$({ go version; echo "$gitleaks"; } | sha256sum | cut -c1-16)
    build() { GOBIN=$1 go install "$gitleaks"; }
    ;;
  collabcheck)
    key=$({ go version; cat "$module/go.mod" "$module/go.sum"; find "$module/cmd/collabcheck" "$module/shared/collabcheck" -name '*.go' ! -name '*_test.go' | sort | xargs cat; } | sha256sum | cut -c1-16)
    build() { (cd "$module" && go build -o "$1/collabcheck" ./cmd/collabcheck); }
    ;;
  lintnames)
    key=$({ go version; cat "$module/go.mod" "$module/go.sum"; find "$module/scripts/lintnames" -name '*.go' ! -name '*_test.go' | sort | xargs cat; } | sha256sum | cut -c1-16)
    build() { (cd "$module" && go build -o "$1/lintnames" ./scripts/lintnames); }
    ;;
  lintcomments)
    key=$({ go version; cat "$module/go.mod" "$module/go.sum"; find "$module/scripts/lintcomments" -name '*.go' ! -name '*_test.go' | sort | xargs cat; } | sha256sum | cut -c1-16)
    build() { (cd "$module" && go build -o "$1/lintcomments" ./scripts/lintcomments); }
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
