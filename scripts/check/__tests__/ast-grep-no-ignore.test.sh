#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/ast-grep-no-ignore.sh
fail=0

scratch=$(mktemp -d); trap 'rm -rf "$scratch"' EXIT
git -C "$scratch" init -q
printf 'export const a = 1;\n' >"$scratch/clean.ts"
git -C "$scratch" add clean.ts

OUT=""; CODE=0
run() { OUT=$(bash "$script" "$@" 2>&1); CODE=$?; }
check() {
  [ "$CODE" = "$1" ] || { echo "FAIL want $1 got $CODE: $2"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}

run "$scratch"
check 0 "a tree without the directive passes"

printf 'import { y } from "../y"; // ast-grep-%s\n' ignore >"$scratch/planted.ts"
git -C "$scratch" add planted.ts
run "$scratch"
check 1 "a trailing ignore directive fails"

git -C "$scratch" rm -qf --cached planted.ts
printf '// ast-grep-%s-next-line\n' ignore >"$scratch/untracked.ts"
run "$scratch"
check 0 "an untracked file is not scanned"

run "$scratch/missing"
check 2 "a missing directory is a usage error"

run a b
check 2 "two arguments are a usage error"

exit "$fail"
