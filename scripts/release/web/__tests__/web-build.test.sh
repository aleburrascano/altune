#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
here=$PWD
script=$here/web-build.sh
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
mkdir -p "$work/bin" "$work/wt/apps/expo" "$work/wt/apps/web" "$work/wt/scripts/release/web"
cp "$here/web-app.sh" "$work/wt/scripts/release/web/"

for tool in npx npm; do
  printf "#!/usr/bin/env bash\necho \"%s \$PWD \$*\" >> \"\$TOOL_LOG\"\n" "$tool" > "$work/bin/$tool"
  chmod +x "$work/bin/$tool"
done
for s in deploy-web-csp-check deploy-web-pack; do
  printf "#!/usr/bin/env bash\necho \"%s \$APP\" >> \"\$TOOL_LOG\"\n" "$s" > "$work/wt/scripts/release/web/$s.sh"
done
export TOOL_LOG=$work/tools.log
failures=0
fail() { echo "FAIL $1"; failures=$((failures + 1)); }

run_build() {
  : > "$TOOL_LOG"
  env "$@" PATH="$work/bin:$PATH" WT="$work/wt" bash "$script" 2>&1
}

run_build >/dev/null || fail "default build exited non-zero"
grep -qE "^npm $work/wt/apps/web run build$" "$TOOL_LOG" || fail "default build did not run npm run build in apps/web: $(cat "$TOOL_LOG")"
grep -q '^npx' "$TOOL_LOG" && fail "default build ran npx"

run_build APP=expo >/dev/null || fail "APP=expo build exited non-zero"
grep -qE "^npx $work/wt/apps/expo expo export -p web( .*)? --clear( |$)" "$TOOL_LOG" ||
  fail "APP=expo did not run expo export --clear in apps/expo (shared Metro cache reuses another checkout's router root): $(cat "$TOOL_LOG")"

run_build APP=web >/dev/null || fail "APP=web build exited non-zero"
grep -qE "^npm $work/wt/apps/web run build$" "$TOOL_LOG" || fail "APP=web did not run npm run build in apps/web: $(cat "$TOOL_LOG")"
grep -q '^npx' "$TOOL_LOG" && fail "APP=web ran npx"
grep -qx 'deploy-web-csp-check web' "$TOOL_LOG" || fail "APP=web did not pass APP to the CSP check"
grep -qx 'deploy-web-pack web' "$TOOL_LOG" || fail "APP=web did not pass APP to the pack step"

out=$(run_build APP=ios) && fail "APP=ios was accepted"
case "$out" in *"APP must be expo or web"*) ;; *) fail "APP=ios gave no clear error: $out" ;; esac
[ ! -s "$TOOL_LOG" ] || fail "APP=ios still built: $(cat "$TOOL_LOG")"

[ "$failures" -eq 0 ] || exit 1
echo "web-build tests ok"
