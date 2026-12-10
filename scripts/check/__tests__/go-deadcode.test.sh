#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/go-deadcode.sh
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

mkdir -p "$work/scripts/check" "$work/apps/api/deep/er" "$work/bin" "$work/elsewhere"
cp "$script" "$PWD/go-tool.sh" "$work/scripts/check/"
printf 'module altune/api\n\ngo 1.25.0\n' >"$work/apps/api/go.mod"
module=$(cd "$work/apps/api" && pwd -P)
cat >"$work/bin/go" <<'SH'
#!/usr/bin/env bash
case $1 in
  version) echo "go version stub" ;;
  install)
    printf 'install %s\n' "$*" >>"$STUB_LOG"
    cat >"$GOBIN/deadcode" <<'BIN'
#!/usr/bin/env bash
printf '%s deadcode %s\n' "$(pwd -P)" "$*" >>"$STUB_LOG"
printf '%s' "${STUB_OUT:-}"
exit "${STUB_RC:-0}"
BIN
    chmod +x "$GOBIN/deadcode"
    ;;
esac
SH
chmod +x "$work/bin/go"

run() {
  local dir=$1; shift
  (cd "$dir" && PATH="$work/bin:$PATH" CHECK_BIN_DIR="$work/cache" STUB_LOG="$work/go.log" "$@" bash "$work/scripts/check/go-deadcode.sh" 2>&1)
}
t() {
  local want=$1 name=$2 contains=$3 dir=$4; shift 4
  local out rc=0
  out=$(run "$dir" env "$@") || rc=$?
  if [ "$rc" != "$want" ] || ! grep -qF -- "$contains" <<<"$out"; then
    echo "FAIL $name: exit $rc (want $want), output: $out"
    fail=1
  fi
}

: >"$work/go.log"
for dir in "$work" "$work/scripts" "$work/apps/api/deep/er" "$work/elsewhere"; do
  t 0 "a clean tree passes from ${dir#"$work"}" "" "$dir"
  grep -qxF "$module deadcode -test ./..." "$work/go.log" || {
    echo "FAIL from ${dir#"$work"} deadcode did not run over the whole module: $(cat "$work/go.log")"
    fail=1
  }
done
[ "$(grep -c '^install install golang.org/x/tools/cmd/deadcode@v0.53.0$' "$work/go.log")" = 1 ] || {
  echo "FAIL deadcode should be installed once and reused from cache: $(cat "$work/go.log")"
  fail=1
}

: >"$work/go.log"
out=$(cd "$work" && CDPATH="$work" PATH="$work/bin:$PATH" CHECK_BIN_DIR="$work/cache" STUB_LOG="$work/go.log" bash scripts/check/go-deadcode.sh 2>&1) || { echo "FAIL with CDPATH set: $out"; fail=1; }
grep -qxF "$module deadcode -test ./..." "$work/go.log" || { echo "FAIL with CDPATH set deadcode did not run in the module: $(cat "$work/go.log")"; fail=1; }

t 1 "a finding fails and is shown" "unreachable func: Orphan" "$work/elsewhere" STUB_OUT="x/x.go:5:6: unreachable func: Orphan"
t 2 "a deadcode run that fails is not a clean tree" "nothing was checked" "$work/elsewhere" STUB_RC=1

rm "$work/apps/api/go.mod"
t 2 "a missing module is an error, not a pass" "go.mod is missing, so nothing was checked" "$work/elsewhere"

rm -rf "$work/apps"
t 2 "a missing module folder is exit 2, not the exit 1 of a finding" "apps/api was not found" "$work/elsewhere"

[ "$fail" = 0 ] && echo "go-deadcode.test.sh: all cases pass"
exit "$fail"
