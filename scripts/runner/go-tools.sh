#!/usr/bin/env bash

set -euo pipefail

golangci_version=v2.16.0
govulncheck_version=v1.8.0

bin=$(go env GOPATH)/bin
root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
go_pin=$(awk '/^go /{print $2; exit}' "$root/apps/api/go.mod")
go_minor=${go_pin%.*}

attempts=4
read -r -a backoff <<<"${GO_TOOLS_BACKOFF:-5 15 30}"

retry() {
  local label=$1 attempt rc=0
  shift
  for ((attempt = 1; attempt <= attempts; attempt++)); do
    rc=0
    "$@" || rc=$?
    if [ "$rc" -eq 0 ]; then
      return 0
    fi
    echo "go-tools: $label failed on attempt $attempt of $attempts (exit $rc)" >&2
    if [ "$attempt" -lt "$attempts" ]; then
      echo "go-tools: retrying $label in ${backoff[attempt - 1]:-30}s" >&2
      sleep "${backoff[attempt - 1]:-30}"
    fi
  done
  echo "go-tools: $label failed after $attempts attempts, giving up" >&2
  return 1
}

has_golangci() {
  local ver
  [ -x "$bin/golangci-lint" ] || return 1
  ver=$("$bin/golangci-lint" --version 2>/dev/null || true)
  grep -qF "${golangci_version#v}" <<<"$ver"
}

has_govulncheck() {
  local ver built
  [ -x "$bin/govulncheck" ] || return 1
  ver=$("$bin/govulncheck" -version 2>/dev/null || true)
  grep -qF "govulncheck@${govulncheck_version}" <<<"$ver" || return 1
  built=$(go version "$bin/govulncheck" 2>/dev/null || true)
  grep -qF ": go${go_minor}." <<<"$built"
}

install_golangci() {
  curl -sSfL "https://raw.githubusercontent.com/golangci/golangci-lint/${golangci_version}/install.sh" | sh -s -- -b "$bin" "$golangci_version"
}

has_golangci || retry golangci-lint install_golangci
has_govulncheck || retry govulncheck env "GOTOOLCHAIN=go${go_pin}" go install "golang.org/x/vuln/cmd/govulncheck@${govulncheck_version}"

if [ -n "${GITHUB_PATH:-}" ]; then
  echo "$bin" >> "$GITHUB_PATH"
fi
