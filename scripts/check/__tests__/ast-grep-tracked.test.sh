#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
src=$PWD
fail=0

scratch=$(mktemp -d); trap 'rm -rf "$scratch"' EXIT
repo=$scratch/repo
git init -q "$repo" && git -C "$repo" config user.email t@t && git -C "$repo" config user.name t
mkdir -p "$repo/scripts/check" "$repo/apps/web/src" "$repo/tools/ast-grep"
cp "$src/ast-grep-tracked.sh" "$src/mise-run.sh" "$repo/scripts/check/"
cp "$src/../../mise.toml" "$src/../../sgconfig.yml" "$repo/"
cp -r "$src/../../tools/ast-grep/rules" "$repo/tools/ast-grep/rules"
printf 'export const a = 1;\n' >"$repo/apps/web/src/clean.ts"
git -C "$repo" add -A && git -C "$repo" commit -qm base

OUT=""; CODE=0
run() { OUT=$(cd "$repo" && bash scripts/check/ast-grep-tracked.sh "$@" 2>&1); CODE=$?; }
check() {
  [ "$CODE" = "$1" ] || { echo "FAIL want $1 got $CODE: $2"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}

run apps/web
check 0 "a clean tracked tree passes"

printf '// a comment\nexport const b = 2;\n' >"$repo/apps/web/src/planted.ts"
git -C "$repo" add -A
run apps/web
check 1 "a comment in a tracked file fails"

printf 'planted.ts\n' >"$repo/apps/web/.ignore"
git -C "$repo" add -A
run apps/web
check 1 "a tracked file named in a .ignore file is still scanned"

printf 'planted.ts\n' >"$repo/apps/web/.gitignore"
run apps/web
check 1 "a tracked file named in a .gitignore file is still scanned"

rm "$repo/apps/web/.ignore" "$repo/apps/web/.gitignore" "$repo/apps/web/src/planted.ts"
mkdir -p "$repo/apps/ios/Altune"
printf 'let image = Image(systemName: Icon.play.systemName)\n' >"$repo/apps/ios/Altune/Clean.swift"
git -C "$repo" add -A
run apps/ios
check 0 "a Swift file that uses the Icon enum passes"

printf 'let image = Image(systemName: "play.fill")\n' >"$repo/apps/ios/Altune/Planted.swift"
git -C "$repo" add -A
run apps/ios
check 1 "a Swift file with an SF Symbol literal fails"

run apps/missing
check 1 "a path without tracked source files fails"

run
check 2 "no argument is a usage error"

exit "$fail"
