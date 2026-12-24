#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
wd=$PWD/worktree-deps.sh
fail=0

scratch=$(mktemp -d); trap 'rm -rf "$scratch"' EXIT
export HOME="$scratch/home"; mkdir -p "$HOME"
stubbin="$scratch/stubbin"; mkdir -p "$stubbin"

cat >"$stubbin/node" <<'EOF'
#!/usr/bin/env bash
if [ "$1" = "-e" ]; then
  echo "${STUB_NODE_MAJOR:-22}"
  exit 0
fi
echo "v${STUB_NODE_MAJOR:-22}.0.0"
EOF

cat >"$stubbin/npm" <<'EOF'
#!/usr/bin/env bash
case "$1" in
  ls) [ -f node_modules/.complete ] ;;
  ci)
    rm -rf node_modules
    if [ "${STUB_NPM_CI_EXIT:-0}" = 0 ]; then
      mkdir node_modules && : >node_modules/.complete
    fi
    exit "${STUB_NPM_CI_EXIT:-0}"
    ;;
esac
EOF
cat >"$stubbin/corepack" <<'EOF'
#!/usr/bin/env bash
echo "$*" >>"$STUB_PNPM_LOG"
exit "${STUB_PNPM_EXIT:-0}"
EOF
cat >"$stubbin/cp" <<'STUB'
#!/usr/bin/env bash
[ -z "${STUB_CP_FAIL:-}" ] || exit 1
/bin/cp "$@" || exit
[ -z "${STUB_RACE_LINK:-}" ] || [ -e apps/web/node_modules ] || ln -s "$STUB_RACE_LINK" apps/web/node_modules
STUB
chmod +x "$stubbin"/*
sysbin="$scratch/sysbin"; mkdir -p "$sysbin"
for tool in /usr/local/bin/* /usr/bin/* /bin/*; do
  case ${tool##*/} in node | nodejs | npm | npx | corepack | pnpm) continue ;; esac
  [ -e "$sysbin/${tool##*/}" ] || [ -L "$sysbin/${tool##*/}" ] || ln -s "$tool" "$sysbin/${tool##*/}"
done
export PATH="$stubbin:$sysbin"

main=$scratch/main
git init -q "$main" && git -C "$main" config user.email t@t && git -C "$main" config user.name t
: >"$main/package-lock.json"
git -C "$main" add -A && git -C "$main" commit -qm base

wt=$scratch/wt
git -C "$main" worktree add -q -B wt "$wt" >/dev/null

OUT=""; CODE=0
run() {
  OUT=$(cd "$wt" && bash "$wd" "$@" 2>"$wt/err.log"); CODE=$?
}

check() {
  [ "$CODE" = "$1" ] || {
    echo "FAIL want $1 got $CODE: $2"
    sed 's/^/    /' "$wt/err.log"
    fail=1
  }
}

borrowed() {
  if [ -L "$wt/node_modules" ] || [ ! -f "$wt/node_modules/.complete" ]; then
    echo "FAIL $1 should be a folder of the worktree's own, not a link to the main checkout"; fail=1
  fi
}

rm -rf "$wt/node_modules"
mkdir -p "$wt/node_modules" && : >"$wt/node_modules/.complete"
export STUB_NPM_CI_EXIT=1
run .
check 0 "a complete node_modules is kept as-is"
[ -L "$wt/node_modules" ] && { echo "FAIL a kept node_modules should not be a symlink"; fail=1; }
unset STUB_NPM_CI_EXIT

rm -rf "$wt/node_modules" "$main/node_modules"
mkdir -p "$main/node_modules" && : >"$main/node_modules/.complete"
run .
check 0 "a complete main-checkout node_modules is borrowed"
borrowed "a borrowed node_modules"
rm -rf "$main/node_modules"

complete_main() {
  rm -rf "$wt/node_modules" "$main/node_modules"
  mkdir -p "$main/node_modules/.bin" "$main/node_modules/.vite" "$main/node_modules/react"
  : >"$main/node_modules/.complete"
  echo shared >"$main/node_modules/react/index.js"
  echo shared >"$main/node_modules/.package-lock.json"
  echo shared >"$main/node_modules/.vite/results.json"
  ln -s ../react/index.js "$main/node_modules/.bin/react"
}

complete_main
before=$(cd "$main/node_modules" && find . -type f -exec grep -H '' {} + | sort; find "$main/node_modules" -printf '%y %P %l\n' | sort)
run .
check 0 "borrows a complete main-checkout node_modules"
mkdir -p "$wt/node_modules/.vite"
echo installer >"$wt/node_modules/.package-lock.json"
echo runner >"$wt/node_modules/.vite/results.json"
mv "$wt/node_modules/react" "$wt/node_modules/.ignored_react"
mkdir "$wt/node_modules/react" && echo installer >"$wt/node_modules/react/index.js"
/bin/rm "$wt/node_modules/.bin/react"
: >"$wt/node_modules/.modules.yaml"
after=$(cd "$main/node_modules" && find . -type f -exec grep -H '' {} + | sort; find "$main/node_modules" -printf '%y %P %l\n' | sort)
[ "$before" = "$after" ] || { echo "FAIL an install in a worktree must not change the main checkout's node_modules"; diff <(echo "$before") <(echo "$after") | sed 's/^/    /'; fail=1; }

run .
check 0 "runs again after pnpm wrote into the worktree's node_modules"
[ "$(cat "$wt/node_modules/react/index.js")" = shared ] || { echo "FAIL a node_modules that pnpm wrote is not complete, and should be borrowed again"; fail=1; }

rm -rf "$wt/node_modules"
ln -s "$main/node_modules" "$wt/node_modules"
: >"$wt/pnpm-lock.yaml"
export STUB_PNPM_LOG="$scratch/stray.log"
run .
check 0 "runs where an earlier pnpm command left a pnpm-lock.yaml beside package-lock.json"
[ ! -e "$STUB_PNPM_LOG" ] || { echo "FAIL a folder with package-lock.json is an npm package: pnpm must not install into it"; fail=1; }
borrowed "an npm package with a stray pnpm-lock.yaml"
rm -f "$wt/pnpm-lock.yaml"
unset STUB_PNPM_LOG

rm -rf "$wt/node_modules"
ln -s "$main/node_modules" "$wt/node_modules"
run .
check 0 "runs in a worktree that an older script linked to the main checkout"
borrowed "a link an older script made"

complete_main
mv "$main/node_modules" "$scratch/cached" && ln -s "$scratch/cached" "$main/node_modules"
run .
check 0 "borrows when the main checkout's node_modules is itself a link"
borrowed "a copy of a linked main folder"
rm -rf "$scratch/cached"

export STUB_NPM_CI_EXIT=0
refuses_main() {
  run .
  check 0 "$1"
  if [ -L "$wt/node_modules" ] || [ -e "$wt/node_modules/react" ] || [ ! -f "$wt/node_modules/.complete" ]; then
    echo "FAIL $1: should run npm ci, not borrow"; fail=1
  fi
}
complete_main
ln -s "$scratch/removed-worktree/node_modules/vitest" "$main/node_modules/vitest"
refuses_main "the main checkout's node_modules has a broken link"
complete_main
mkdir -p "$wt/other/vitest"
ln -s "$wt/other/vitest" "$main/node_modules/vitest"
refuses_main "the main checkout's node_modules has a link into a worktree"
rm -rf "$wt/other"
for through in ../../wt/node_modules "$wt/node_modules"; do
  complete_main
  ln -s "$main/node_modules" "$wt/node_modules"
  ln -s "$through/react" "$main/node_modules/vitest"
  [ "$(readlink -e "$main/node_modules/vitest")" = "$main/node_modules/react" ] || { echo "FAIL the setup link should resolve back into the main checkout"; fail=1; }
  refuses_main "a link of the main checkout goes through a worktree and back, as $through"
done
complete_main
ln -s "$main/node_modules/react" "$main/node_modules/vitest"
refuses_main "the main checkout's node_modules has an absolute link, which a copy would follow back to it"
complete_main
STUB_CP_FAIL=1 refuses_main "the worktree is on another disk, where hard links fail"
[ -z "$(find "$wt" -maxdepth 1 -name '.deps.*')" ] || { echo "FAIL a failed borrow should leave no staging folder"; fail=1; }
complete_main
: >"$main/node_modules/.modules.yaml"
refuses_main "pnpm wrote the main checkout's node_modules"
rm -rf "$wt/node_modules" "$main/node_modules"
mkdir -p "$wt/node_modules/react" && : >"$wt/node_modules/.complete"
ln -s "$scratch/removed-worktree/node_modules/vitest" "$wt/node_modules/vitest"
refuses_main "the worktree's own node_modules has a broken link"
unset STUB_NPM_CI_EXIT

rm -rf "$wt/node_modules" "$main/node_modules"
mkdir -p "$main/node_modules"
export STUB_NPM_CI_EXIT=0
run .
check 0 "runs npm ci when the main checkout's node_modules is present but stale"
if ! { [ -f "$wt/node_modules/.complete" ] && [ ! -L "$wt/node_modules" ]; }; then
  echo "FAIL a stale main node_modules should trigger npm ci, not a symlink"; fail=1
fi
unset STUB_NPM_CI_EXIT
rm -rf "$main/node_modules"

rm -rf "$wt/node_modules" "$main/node_modules"
mkdir -p "$main/node_modules" && : >"$main/node_modules/.complete"
echo '{"added":"dep"}' >"$wt/package-lock.json"
export STUB_NPM_CI_EXIT=0
run .
check 0 "runs npm ci when the worktree's lockfile differs from the main checkout's"
if ! { [ -f "$wt/node_modules/.complete" ] && [ ! -L "$wt/node_modules" ]; }; then
  echo "FAIL a lockfile that differs from main should trigger npm ci, not a symlink"; fail=1
fi

rm -rf "$wt/node_modules"
ln -s "$main/node_modules" "$wt/node_modules"
rm -f "$main/node_modules/.complete"
run .
check 0 "replaces a stale borrowed symlink when the lockfile differs"
if ! { [ -f "$wt/node_modules/.complete" ] && [ ! -L "$wt/node_modules" ]; }; then
  echo "FAIL a stale borrowed symlink should be replaced by a real node_modules"; fail=1
fi
[ -d "$main/node_modules" ] || { echo "FAIL replacing the symlink must leave the main checkout's node_modules"; fail=1; }
unset STUB_NPM_CI_EXIT
git -C "$wt" checkout -q -- package-lock.json
rm -rf "$main/node_modules"

rm -rf "$wt/node_modules"
export STUB_NPM_CI_EXIT=0
run .
check 0 "falls back to npm ci when neither node_modules is complete"
if ! { [ -f "$wt/node_modules/.complete" ] && [ ! -L "$wt/node_modules" ]; }; then
  echo "FAIL npm ci fallback should leave a real node_modules"; fail=1
fi

rm -rf "$wt/node_modules"
export STUB_NPM_CI_EXIT=1
run .
check 1 "exits 1 when npm ci fails"
unset STUB_NPM_CI_EXIT

mkdir -p "$wt/pnpmroot" && : >"$wt/pnpmroot/pnpm-lock.yaml"
export STUB_PNPM_LOG="$scratch/pnpm.log"
run pnpmroot
check 0 "runs a frozen pnpm install through corepack where the folder has pnpm-lock.yaml"
grep -q -- '^pnpm install --frozen-lockfile' "$STUB_PNPM_LOG" 2>/dev/null \
  || { echo "FAIL pnpm install should keep the lockfile frozen, got: $(cat "$STUB_PNPM_LOG" 2>/dev/null)"; fail=1; }

export STUB_PNPM_EXIT=1
run pnpmroot
check 1 "exits 1 when pnpm install fails"
unset STUB_PNPM_EXIT STUB_PNPM_LOG
rm -rf "$wt/pnpmroot"

rm -rf "$wt/node_modules"
export STUB_NODE_MAJOR=20
run .
check 3 "exits 3 when no Node >= 22 is found anywhere"
unset STUB_NODE_MAJOR

later="$scratch/laterbin"; mkdir -p "$later"
printf $'#!/usr/bin/env bash\n[ "$1" = "-e" ] && { echo 22; exit 0; }\necho v22.0.0\n' >"$later/node"
chmod +x "$later/node"
rm -rf "$wt/node_modules"
export STUB_NPM_CI_EXIT=0 STUB_NODE_MAJOR=20
OUT=$(cd "$wt" && PATH="$stubbin:$later:$PATH" bash "$wd" . 2>"$wt/err.log"); CODE=$?
check 0 "a Node 20 first on PATH and the wanted Node later on PATH uses the later one"
grep -qx "export PATH=$later:\$PATH" <<<"$OUT" \
  || { echo "FAIL should export the PATH of the later wanted node"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
unset STUB_NPM_CI_EXIT STUB_NODE_MAJOR

d="$HOME/.nvm/versions/node/v22.9.0/bin"
mkdir -p "$d" && cp "$stubbin/node" "$d/node"
rm -rf "$wt/node_modules"
export STUB_NPM_CI_EXIT=0
export STUB_NODE_MAJOR=20
run .
check 0 "no Node >= 22 on PATH, but the newest one under nvm is used"
grep -qx "export PATH=$d:\$PATH" <<<"$OUT" \
  || { echo "FAIL should print the nvm bin dir's PATH export line"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
unset STUB_NODE_MAJOR STUB_NPM_CI_EXIT
rm -rf "$HOME/.nvm"

rm -rf "$wt/node_modules"
run no-such-dir
check 0 "a dir without package-lock.json is skipped"
grep -q '^export PATH=' <<<"$OUT" || { echo "FAIL should still print the PATH export line"; fail=1; }

d22="$HOME/.nvm/versions/node/v22.23.3/bin"; d24="$HOME/.nvm/versions/node/v24.1.0/bin"
mkdir -p "$d22" "$d24"
cp "$stubbin/node" "$d22/node"; cp "$stubbin/node" "$d24/node"
rm -rf "$wt/node_modules"
export STUB_NPM_CI_EXIT=0 STUB_NODE_MAJOR=24
run .
check 0 "Node 24 on PATH with Node 22 under nvm"
grep -qx "export PATH=$d22:\$PATH" <<<"$OUT" \
  || { echo "FAIL should print the .nvmrc Node 22 PATH, not the Node 24 on PATH"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
echo 20 >"$wt/.nvmrc"
mkdir -p "$HOME/.nvm/versions/node/v20.5.0/bin" && cp "$stubbin/node" "$HOME/.nvm/versions/node/v20.5.0/bin/node"
run .
grep -qx "export PATH=$HOME/.nvm/versions/node/v20.5.0/bin:\$PATH" <<<"$OUT" \
  || { echo "FAIL should follow the major version in .nvmrc"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
rm -f "$wt/.nvmrc"
rm -rf "$HOME/.nvm/versions/node/v20.5.0" "$d22"
run .
check 0 "falls back to a newer Node when the .nvmrc version is missing"
grep -q "Node 22 (.nvmrc) not found" "$wt/err.log" || { echo "FAIL the fallback should say Node 22 is missing"; fail=1; }
unset STUB_NODE_MAJOR STUB_NPM_CI_EXIT
rm -rf "$HOME/.nvm"

mkdir -p "$wt/sub/dir" "$wt/apps/dashboard" "$wt/apps/web" "$main/apps/dashboard/node_modules" "$main/apps/web/node_modules"
: >"$wt/apps/web/package-lock.json"; : >"$main/apps/web/package-lock.json"; : >"$main/apps/web/node_modules/.complete"
: >"$wt/apps/dashboard/package-lock.json"; : >"$main/apps/dashboard/package-lock.json"
: >"$main/apps/dashboard/node_modules/.complete"
rm -rf "$wt/node_modules"
mkdir -p "$wt/node_modules" && : >"$wt/node_modules/.complete"
OUT=$(cd "$wt/sub/dir" && bash "$wd" 2>"$wt/err.log"); CODE=$?
check 0 "runs from a subdirectory of the worktree"
[ -f "$wt/apps/dashboard/node_modules/.complete" ] || { echo "FAIL the default set should borrow apps/dashboard too"; fail=1; }
[ -f "$wt/apps/web/node_modules/.complete" ] || { echo "FAIL the default set should borrow apps/web too"; fail=1; }
[ -e "$wt/sub/dir/node_modules" ] && { echo "FAIL nothing should be linked into the current directory"; fail=1; }

rm -rf "$wt/apps/web/node_modules"
STUB_RACE_LINK="$main/apps/web/node_modules" run apps/web
check 0 "a link made by a concurrent run of an older script is replaced"
{ [ -e "$main/apps/web/node_modules/node_modules" ] || [ -L "$main/apps/web/node_modules/node_modules" ]; } \
  && { echo "FAIL linking over an existing link must not create node_modules/node_modules in the main checkout"; fail=1; }
{ [ ! -L "$wt/apps/web/node_modules" ] && [ -f "$wt/apps/web/node_modules/.complete" ]; } \
  || { echo "FAIL apps/web node_modules should be the worktree's own folder"; fail=1; }
[ -d "$main/apps/web/node_modules" ] || { echo "FAIL replacing a link must leave the main checkout's node_modules"; fail=1; }
/bin/rm -rf "$main/apps/web/node_modules/node_modules"

OUT=$(cd "$main" && bash "$wd" apps/web 2>"$wt/err.log"); CODE=$?
check 0 "a run in the main checkout keeps a complete node_modules"
if ! { [ -d "$main/apps/web/node_modules" ] && [ ! -L "$main/apps/web/node_modules" ]; }; then
  echo "FAIL the main checkout must keep its own node_modules, never a link to itself"; fail=1
fi
rm -f "$main/apps/web/node_modules/.complete"
export STUB_NPM_CI_EXIT=0
OUT=$(cd "$main" && bash "$wd" apps/web 2>"$wt/err.log"); CODE=$?
check 0 "an incomplete node_modules in the main checkout is reinstalled, not borrowed from itself"
if ! { [ ! -L "$main/apps/web/node_modules" ] && [ -f "$main/apps/web/node_modules/.complete" ]; }; then
  echo "FAIL the main checkout should npm ci, not link to itself"; fail=1
fi
unset STUB_NPM_CI_EXIT
rm -rf "$wt/sub" "$wt/apps/web" "$wt/services" "$main/apps/web" "$main/services"

[ $fail = 0 ] && echo "worktree-deps.test.sh: all cases pass"
exit $fail
