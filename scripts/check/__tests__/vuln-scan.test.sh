#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/vuln-scan.sh
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

mkdir -p "$work/scripts/check" "$work/scripts/runner" "$work/apps/api" "$work/scripts/check/tools" "$work/bin"
cp "$script" "$work/scripts/check/"
cp "$PWD/../runner/go-tools.sh" "$work/scripts/runner/"
govuln_version=$(awk -F= '$1 == "govulncheck_version" { print $2; exit }' "$work/scripts/runner/go-tools.sh")
git -C "$work" init -q
cat >"$work/bin/go" <<'SH'
#!/usr/bin/env bash
printf 'go %s toolchain=%s\n' "$*" "${GOTOOLCHAIN:-}" >>"$STUB_LOG"
if [ "$1" = env ]; then echo "${STUB_CURRENT_GO:-go1.26.6}"; exit 0; fi
if [ "$1" = version ]; then [ -e "$2" ] || exit 1; echo "$2: ${STUB_BUILT_GO:-go1.26.6}"; exit 0; fi
if [ "$1 $2" = "list tool" ]; then
  [ "${STUB_LIST_RC:-0}" = 0 ] || exit "$STUB_LIST_RC"
  echo example.com/tool/cmd/oslo
  exit 0
fi
[ "$1" = install ] || exit 99
[ "${STUB_INSTALL_RC:-0}" = 0 ] || exit "$STUB_INSTALL_RC"
name=$(basename "${2%@*}")
cat >"$GOBIN/$name" <<TOOL
#!/usr/bin/env bash
printf '%s %s\n' "\$(pwd -P | sed "s#^\$WORK##")" "$name \$*" >>"\$STUB_LOG"
case "$name" in
  govulncheck) exit "\${STUB_GOVULN_RC:-0}" ;;
esac
TOOL
chmod +x "$GOBIN/$name"
SH
chmod +x "$work/bin/go"

run() {
  rm -rf "$work/tools"
  if [ -n "${PLANT_OLD:-}" ]; then
    mkdir -p "$work/tools/$govuln_version"
    printf '#!/usr/bin/env bash\nexit 0\n' >"$work/tools/$govuln_version/govulncheck"
    chmod +x "$work/tools/$govuln_version/govulncheck"
  fi
  (cd "$work/apps" && PATH="$work/bin:$PATH" VULN_SCAN_TOOLS="$work/tools" WORK="$(cd "$work" && pwd -P)" STUB_LOG="$work/go.log" "$@" bash "$work/scripts/check/vuln-scan.sh" "${ARGS[@]}" 2>&1)
}
t() {
  local want=$1 name=$2 contains=$3; shift 3
  local out rc=0
  : >"$work/go.log"
  out=$(run env "$@") || rc=$?
  if [ "$rc" != "$want" ] || ! grep -qF -- "$contains" <<<"$out"; then
    echo "FAIL $name: exit $rc (want $want), output: $out"
    fail=1
  fi
}
logged() {
  grep -qF -- "$1" "$work/go.log" || { echo "FAIL $2: go.log lacks '$1': $(cat "$work/go.log")"; fail=1; }
}
not_logged() {
  ! grep -qF -- "$1" "$work/go.log" || { echo "FAIL $2: go.log has '$1': $(cat "$work/go.log")"; fail=1; }
}

ARGS=()
t 0 "clean scans pass" ""
logged "/apps/api govulncheck ./..." "go-api is scanned from its own module"
logged "/scripts/check/tools govulncheck example.com/tool/cmd/oslo" "the check tools module is scanned from its own module, by its tool packages"

t 0 "tools build with their own toolchain when the job pins one" "" GOTOOLCHAIN=go1.26.12
logged "go install golang.org/x/vuln/cmd/govulncheck@$govuln_version toolchain=auto" "govulncheck builds under GOTOOLCHAIN=auto"

PLANT_OLD=1 t 0 "a govulncheck built with the current Go is kept" ""
not_logged "go install golang.org/x/vuln/cmd/govulncheck" "a govulncheck built with the current Go was rebuilt"
PLANT_OLD=1 t 0 "a govulncheck built with an older Go is rebuilt" "" STUB_BUILT_GO=go1.20.1
logged "go install golang.org/x/vuln/cmd/govulncheck@$govuln_version toolchain=auto" "a stale govulncheck was rebuilt"
PLANT_OLD=1 t 1 "a stale govulncheck that is rebuilt still runs and its findings fail the run" "found a reachable vulnerability in apps/api" STUB_BUILT_GO=go1.20.1 STUB_GOVULN_RC=3

t 1 "a reachable vulnerability fails the run" "found a reachable vulnerability in apps/api" STUB_GOVULN_RC=3
t 2 "a tools module that cannot list its tools exits 2" "go list tool failed in scripts/check/tools" STUB_LIST_RC=1
t 2 "a govulncheck that cannot run exits 2" "govulncheck could not run in apps/api (exit 2)" STUB_GOVULN_RC=2
t 2 "a tool that cannot be built exits 2" "could not build govulncheck" STUB_INSTALL_RC=1

ARGS=(--nonsense)
t 2 "an unknown flag is refused" "usage: vuln-scan.sh"

[ $fail = 0 ] && echo "vuln-scan.test.sh: ok"
exit $fail
