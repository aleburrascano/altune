#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/ts-layout.mjs
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

new_repo() {
  local repo=$work/$1
  mkdir -p "$repo"
  git -C "$repo" init -q
  echo "$repo"
}

plant() {
  local repo=$1 folder=$2 name
  shift 2
  mkdir -p "$repo/$folder"
  for name in "$@"; do printf '%s\n' 'export const x = 1;' >"$repo/$folder/$name"; done
  git -C "$repo" add -A
}

expect() {
  local want=$1 desc=$2 repo=$3 pattern=$4 out code=0
  out=$(cd "$repo" && node "$script" 2>&1) || code=$?
  [ "$code" = "$want" ] || { fail "$desc: want exit $want, got $code: $out"; return; }
  [ -z "$pattern" ] || grep -qF -- "$pattern" <<<"$out" || fail "$desc: output lacks '$pattern': $out"
}

repo=$(new_repo clean)
plant "$repo" apps/expo/src/features/library/view LibraryRow.tsx LibraryGrid.tsx TrackRow.tsx
expect 0 "two files sharing a prefix pass" "$repo" "no 3 share a name prefix"

repo=$(new_repo planted-camel)
plant "$repo" apps/expo/src/features/library/view LibraryRow.tsx LibraryGrid.tsx LibraryChips.tsx
expect 1 "three PascalCase files sharing a prefix fail" "$repo" 'rule 3: 3 files share the prefix "library"'
expect 1 "the failure names the README of the app" "$repo" "read File layout in apps/expo/src/README.md"
expect 1 "the failure names the first file" "$repo" "apps/expo/src/features/library/view/LibraryChips.tsx:"
expect 1 "the failure counts violations" "$repo" "file layout violations: 1"

repo=$(new_repo planted-lower)
plant "$repo" apps/web/src/shared/auth authApi.ts authFetch.ts authSource.ts
expect 1 "three camelCase files sharing a prefix fail" "$repo" 'share the prefix "auth"'
expect 1 "a prefix equal to the folder name asks to drop it" "$repo" "drop the repeated folder name"
expect 1 "the web failure names the web README" "$repo" "read File layout in apps/web/README.md"

repo=$(new_repo planted-dash)
plant "$repo" apps/web/eslint/rules no-a.js no-b.js no-c.js
expect 1 "three files sharing a dash prefix fail" "$repo" 'share the prefix "no"'

repo=$(new_repo planted-dot)
plant "$repo" apps/dashboard/src chart.ts chart-line.ts chartAxis.ts
expect 1 "a dot, a hump and a plain stem share a prefix" "$repo" 'share the prefix "chart"'
expect 1 "the dashboard failure names the dashboard README" "$repo" "read File layout in apps/dashboard/README.md"

repo=$(new_repo planted-package)
plant "$repo" packages/design-tokens/src tokenA.ts tokenB.ts tokenC.ts
expect 1 "a package folder is scanned" "$repo" "read File layout in packages/design-tokens/README.md"

repo=$(new_repo mixed-case)
plant "$repo" apps/expo/src/shared/lifecycle/view AppStateProvider.tsx appState.ts useAppState.ts
expect 1 "the prefix ignores case, so AppX, appX and useAppX are one group" "$repo" 'share the prefix "app"'

repo=$(new_repo hooks)
plant "$repo" apps/expo/src/features/library/view useAlpha.ts useBeta.ts useGamma.ts
expect 0 "the use marker is not a shared prefix" "$repo" "no 3 share a name prefix"

repo=$(new_repo hooks-same-noun)
plant "$repo" apps/expo/src/features/library/view useAlbumTracks.ts useAlbumSaveAll.ts AlbumRail.tsx
expect 1 "hooks and components of one noun share a prefix" "$repo" 'share the prefix "album"'

repo=$(new_repo variants)
plant "$repo" apps/expo/src/features/playback/view PlayerBar.tsx PlayerBar.web.tsx PlayerBar.native.tsx
expect 0 "platform variants of one file count once" "$repo" "no 3 share a name prefix"

repo=$(new_repo tests-excluded)
plant "$repo" apps/expo/src/features/library/view LibraryRow.tsx LibraryRow.test.tsx LibraryRow.spec.tsx LibraryRowX.test.tsx
plant "$repo" apps/expo/src/features/library/__tests__ libraryA.ts libraryB.ts libraryC.ts
expect 0 "test files and __tests__ folders are not counted" "$repo" "no 3 share a name prefix"

repo=$(new_repo other-extensions)
plant "$repo" apps/web/src/shared/auth authA.md authB.md authC.md authD.json
expect 0 "only source files are counted" "$repo" "no 3 share a name prefix"

repo=$(new_repo outside-clients)
plant "$repo" apps/api/web fooA.ts fooB.ts fooC.ts
expect 0 "folders outside the TS clients are not scanned" "$repo" "no 3 share a name prefix"

repo=$(new_repo untracked)
mkdir -p "$repo/apps/web/src"
printf '%s\n' 'x' >"$repo/apps/web/src/fooA.ts"
printf '%s\n' 'x' >"$repo/apps/web/src/fooB.ts"
printf '%s\n' 'x' >"$repo/apps/web/src/fooC.ts"
expect 0 "untracked files are not scanned" "$repo" "no 3 share a name prefix"

out=$(cd "$work" && node "$script" 2>&1) && code=0 || code=$?
[ "$code" = 2 ] || fail "outside a git checkout: want exit 2, got $code: $out"

out=$(node "$script" extra 2>&1) && code=0 || code=$?
[ "$code" = 2 ] || fail "an argument: want exit 2, got $code: $out"

[ "$failures" = 0 ] && echo "ts-layout.test.sh: all cases pass"
exit "$failures"
