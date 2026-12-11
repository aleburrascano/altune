#!/usr/bin/env bash
set -uo pipefail

script=$(cd "$(dirname "$0")/.." && pwd)/go-tool.sh
fail=0
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

repo=$work/repo
mkdir -p "$repo/apps/api/scripts/nocomments" "$repo/apps/api/scripts/lintdoors" "$work/bin"
git init -qb main "$repo"
printf 'module example.com/api\n\ngo 1.25.0\n' >"$repo/apps/api/go.mod"
printf 'sum\n' >"$repo/apps/api/go.sum"
printf 'package main\n' >"$repo/apps/api/scripts/nocomments/main.go"
printf 'package main\n' >"$repo/apps/api/scripts/lintdoors/main.go"

cat >"$work/bin/go" <<'SH'
#!/usr/bin/env bash
printf '%s\n' "$*" >>"$STUB_LOG"
case $1 in
  version) echo "go version stub" ;;
  build)
    [ "${STUB_BUILD_RC:-0}" = 0 ] || exit "$STUB_BUILD_RC"
    printf '#!/bin/sh\n' >"$3"
    chmod +x "$3"
    ;;
  install)
    [ "${STUB_BUILD_RC:-0}" = 0 ] || exit "$STUB_BUILD_RC"
    case $2 in
      *gitleaks*) name=gitleaks ;;
      *) name=$(basename "${2%@*}") ;;
    esac
    printf '#!/bin/sh\n' >"$GOBIN/$name"
    chmod +x "$GOBIN/$name"
    ;;
esac
SH
chmod +x "$work/bin/go"

run() { (cd "$repo" && PATH="$work/bin:$PATH" CHECK_ROOT="$repo" STUB_LOG="$work/go.log" CHECK_BIN_DIR="$work/cache" bash "$script" "$@" 2>&1); }
builds() { grep -cE "^(build|install) " "$work/go.log" || true; }

: >"$work/go.log"
first=$(run nocomments) || { echo "FAIL the first call must build and print a path: $first"; fail=1; }
[ -x "$first" ] || { echo "FAIL the printed path is not an executable: $first"; fail=1; }
[ "$(builds)" = 1 ] || { echo "FAIL the first call builds once: $(cat "$work/go.log")"; fail=1; }
second=$(run nocomments)
[ "$second" = "$first" ] || { echo "FAIL an unchanged source must give the same path: $first vs $second"; fail=1; }
[ "$(builds)" = 1 ] || { echo "FAIL an unchanged source must not rebuild: $(cat "$work/go.log")"; fail=1; }

printf 'package main\n\nfunc main() {}\n' >"$repo/apps/api/scripts/nocomments/main.go"
third=$(run nocomments)
[ "$third" != "$first" ] || { echo "FAIL a changed source must give a new path"; fail=1; }
[ "$(builds)" = 2 ] || { echo "FAIL a changed source must rebuild once: $(cat "$work/go.log")"; fail=1; }

printf 'package main\n\nfunc other() {}\n' >"$repo/apps/api/scripts/nocomments/extra_test.go"
fourth=$(run nocomments)
[ "$fourth" = "$third" ] || { echo "FAIL a test file must not change the key: $third vs $fourth"; fail=1; }

: >"$work/go.log"
leaks=$(run gitleaks) || { echo "FAIL gitleaks must build and print a path: $leaks"; fail=1; }
[ -x "$leaks" ] || { echo "FAIL the gitleaks path is not an executable: $leaks"; fail=1; }
grep -qF "install github.com/zricethezav/gitleaks/v8@v8.30.1" "$work/go.log" || { echo "FAIL gitleaks must be installed at its pinned version: $(cat "$work/go.log")"; fail=1; }

mkdir -p "$repo/scripts/check/tools"
printf 'module example.com/tools\n' >"$repo/scripts/check/tools/go.mod"
printf 'sum\n' >"$repo/scripts/check/tools/go.sum"
: >"$work/go.log"
oslo=$(run oslo) || { echo "FAIL oslo must build and print a path: $oslo"; fail=1; }
[ -x "$oslo" ] || { echo "FAIL the oslo path is not an executable: $oslo"; fail=1; }
grep -qF "github.com/OpenSLO/oslo/cmd/oslo" "$work/go.log" || { echo "FAIL oslo must be built from the tools module: $(cat "$work/go.log")"; fail=1; }
printf 'sum2\n' >"$repo/scripts/check/tools/go.sum"
[ "$(run oslo)" != "$oslo" ] || { echo "FAIL a changed tools go.sum must rebuild oslo"; fail=1; }

: >"$work/go.log"
doors=$(run lintdoors) || { echo "FAIL lintdoors must build and print a path: $doors"; fail=1; }
[ -x "$doors" ] || { echo "FAIL the lintdoors path is not an executable: $doors"; fail=1; }
[ "$(run lintdoors)" = "$doors" ] || { echo "FAIL lintdoors second call must reuse cached binary"; fail=1; }
[ "$(builds)" = 1 ] || { echo "FAIL lintdoors must build once: $(cat "$work/go.log")"; fail=1; }

printf 'package main\n\nfunc broken() {}\n' >"$repo/apps/api/scripts/nocomments/main.go"
out=$(STUB_BUILD_RC=1 run nocomments) && rc=0 || rc=$?
{ [ "$rc" = 2 ] && grep -qF "nothing was checked" <<<"$out"; } || { echo "FAIL a failed build is an error, not a pass (exit $rc): $out"; fail=1; }

out=$(run bogus) && rc=0 || rc=$?
{ [ "$rc" = 2 ] && grep -qF "usage:" <<<"$out"; } || { echo "FAIL an unknown tool prints the usage and exits 2 (exit $rc): $out"; fail=1; }
out=$(run) && rc=0 || rc=$?
[ "$rc" = 2 ] || { echo "FAIL no argument exits 2 (exit $rc): $out"; fail=1; }

[ "$fail" = 0 ] && echo "go-tool.test.sh: all cases pass"
exit "$fail"
