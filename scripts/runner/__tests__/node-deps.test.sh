#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/node-deps.sh
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

mkdir -p "$work/bin"
cat >"$work/bin/npm" <<'STUB'
#!/usr/bin/env bash
echo "npm $* in $PWD legacy-peer-deps=$(cat .npmrc 2>/dev/null)" >>"$NPM_LOG"
mkdir -p node_modules
STUB
chmod +x "$work/bin/npm"
export NPM_LOG=$work/npm.log PATH="$work/bin:$PATH"

repo=$work/repo
wt=$work/wt
lock='{"lockfileVersion":3,"packages":{"":{"name":"x"},"node_modules/a":{"version":"1.0.0"}}}'

reset() {
  rm -rf "$repo" "$wt" "$NPM_LOG"
  mkdir -p "$repo/apps/expo/node_modules/a" "$wt/apps/expo"
  echo "$lock" >"$repo/apps/expo/package-lock.json"
  echo "$lock" >"$wt/apps/expo/package-lock.json"
  echo legacy-peer-deps=true >"$wt/apps/expo/.npmrc"
}

run() { ALTUNE_REPO=$repo WT=$wt bash "$script" apps/expo >"$work/out.log" 2>&1; }

reset
run || { echo "FAIL matching lockfiles: exited non-zero"; fail=1; }
[ "$(readlink "$wt/apps/expo/node_modules")" = "$repo/apps/expo/node_modules" ] || { echo "FAIL matching lockfiles should link the main node_modules"; fail=1; }

run || { echo "FAIL second run: exited non-zero"; fail=1; }
[ -e "$repo/apps/expo/node_modules/node_modules" ] || [ -L "$repo/apps/expo/node_modules/node_modules" ] \
  && { echo "FAIL a second run must not create node_modules/node_modules inside the main checkout"; fail=1; }

reset
ln -s "$work/gone" "$wt/apps/expo/node_modules"
run || { echo "FAIL a dangling link: exited non-zero"; sed 's/^/    /' "$work/out.log"; fail=1; }
[ "$(readlink "$wt/apps/expo/node_modules")" = "$repo/apps/expo/node_modules" ] || { echo "FAIL a dangling node_modules link should be replaced"; fail=1; }

newer='{"lockfileVersion":3,"packages":{"":{"name":"x"},"node_modules/a":{"version":"2.0.0"}}}'
export ALTUNE_DEPS_CACHE=$work/cache

reset
rm -rf "$ALTUNE_DEPS_CACHE"
echo "$newer" >"$wt/apps/expo/package-lock.json"
run || { echo "FAIL differing lockfiles: exited non-zero"; sed 's/^/    /' "$work/out.log"; fail=1; }
grep -q "^npm ci .*legacy-peer-deps=legacy-peer-deps=true$" "$NPM_LOG" \
  || { echo "FAIL differing lockfiles should npm ci with apps/expo/.npmrc applied"; sed 's/^/    /' "$NPM_LOG" 2>/dev/null; fail=1; }
case $(readlink "$wt/apps/expo/node_modules") in
  "$ALTUNE_DEPS_CACHE"/*) ;;
  *) echo "FAIL differing lockfiles should link an install cached for that lockfile, got '$(readlink "$wt/apps/expo/node_modules")'"; fail=1 ;;
esac

rm -rf "$wt"
mkdir -p "$wt/apps/expo"
echo "$newer" >"$wt/apps/expo/package-lock.json"
echo legacy-peer-deps=true >"$wt/apps/expo/.npmrc"
run || { echo "FAIL a second worktree with the same lockfile: exited non-zero"; fail=1; }
[ "$(grep -c '^npm ci' "$NPM_LOG")" = 1 ] || { echo "FAIL the same lockfile installed $(grep -c '^npm ci' "$NPM_LOG") times, want once"; fail=1; }
[ -d "$wt/apps/expo/node_modules/" ] || { echo "FAIL the second worktree has no node_modules"; fail=1; }

[ $fail = 0 ] && echo "node-deps.test.sh: all cases pass"
exit $fail
