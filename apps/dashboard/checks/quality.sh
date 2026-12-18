#!/usr/bin/env bash
export name="dashboard typecheck, lint, bundle budget and the tests a change affects (every test on main)"
export tiers="ci"
export inputs="apps/dashboard biome.json sgconfig.yml tools/ast-grep/rules mise.toml scripts/check/mise-run.sh scripts/check/ast-grep-tracked.sh scripts/check/vitest-affected.sh"
export narrowed="1"
export needs="npm"
export deps="apps/dashboard"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
cache_dir=${CHECK_CACHE_DIR:-${HOME:-/tmp}/.cache/altune-check}
mkdir -p "$cache_dir"
cd apps/dashboard
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
heavy npx tsc --noEmit --incremental --tsBuildInfoFile "$cache_dir/tsc-dashboard.tsbuildinfo" >"$out/typecheck.log" 2>&1 &
p_tsc=$!
heavy npm run --silent lint >"$out/lint.log" 2>&1 &
p_lint=$!
bash "$CHECK_ROOT/scripts/check/vitest-affected.sh" apps/dashboard >"$out/test.log" 2>&1 &
p_test=$!
heavy npx vite build --outDir "$out/dist" --emptyOutDir >"$out/build.log" 2>&1 &
p_build=$!
rc=0
for step in "typecheck:$p_tsc" "lint:$p_lint" "test:$p_test" "build:$p_build"; do
  name_step=${step%%:*}
  pid=${step##*:}
  if ! wait "$pid"; then
    cat "$out/$name_step.log"
    rc=1
  fi
done
[ "$rc" = 0 ] || exit "$rc"
sed -n '/^selected: /p' "$out/test.log"
node scripts/size.mjs "$out/dist"
