#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
here=$PWD
script=$here/web-build.sh
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
mkdir -p "$work/bin" "$work/wt/apps/web" "$work/wt/scripts/release/web"
cp "$here/web-app.sh" "$work/wt/scripts/release/web/"

for tool in npx npm; do
  printf "#!/usr/bin/env bash\necho \"%s \$PWD \$*\" >> \"\$TOOL_LOG\"\n" "$tool" > "$work/bin/$tool"
  chmod +x "$work/bin/$tool"
done
for s in deploy-web-csp-check deploy-web-pack; do
  printf "#!/usr/bin/env bash\necho \"%s\" >> \"\$TOOL_LOG\"\n" "$s" > "$work/wt/scripts/release/web/$s.sh"
done
export TOOL_LOG=$work/tools.log
failures=0
fail() { echo "FAIL $1"; failures=$((failures + 1)); }

run_build() {
  : > "$TOOL_LOG"
  env "$@" PATH="$work/bin:$PATH" WT="$work/wt" bash "$script" 2>&1
}

run_build >/dev/null || fail "the build exited non-zero"
grep -qE "^npm $work/wt/apps/web run build$" "$TOOL_LOG" || fail "the build did not run npm run build in apps/web: $(cat "$TOOL_LOG")"
grep -q '^npx' "$TOOL_LOG" && fail "the build ran npx"
grep -qx 'deploy-web-csp-check' "$TOOL_LOG" || fail "the build did not run the CSP check"
grep -qx 'deploy-web-pack' "$TOOL_LOG" || fail "the build did not run the pack step"

run_build APP=expo >/dev/null || fail "an APP left in the environment broke the build"
grep -qE "^npm $work/wt/apps/web run build$" "$TOOL_LOG" || fail "an APP left in the environment changed what is built: $(cat "$TOOL_LOG")"

bash -c '
  . "$1"
  [[ "/_expo/static/js/web/entry-0123abcd.js" =~ $WEB_ANY_ENTRY_ERE ]] || exit 1
  [[ "/assets/index-AbC_-9.js" =~ $WEB_ANY_ENTRY_ERE ]] || exit 2
  [[ "/_expo/static/js/web/entry-0123abcd.js" =~ $WEB_ENTRY_ERE ]] && exit 3
  exit 0
' _ "$here/web-app.sh" || fail "WEB_ANY_ENTRY_ERE must read an old Expo entry and a web entry back, WEB_ENTRY_ERE only a web one (exit $?)"

[ "$failures" -eq 0 ] || exit 1
echo "web-build tests ok"
