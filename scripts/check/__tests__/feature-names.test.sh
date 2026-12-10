#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/feature-names.sh
fail=0

scratch=$(mktemp -d); trap 'rm -rf "$scratch"' EXIT
feat=$scratch/features
back=$scratch/internal

OUT=""; CODE=0
run() { OUT=$(bash "$script" "$@" 2>&1); CODE=$?; }
check() {
  [ "$CODE" = "$1" ] || { echo "FAIL want $1 got $CODE: $2"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}
expect_out() {
  grep -qF -- "$1" <<<"$OUT" || { echo "FAIL output should mention '$1'"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}

for m in search download library playback; do
  mkdir -p "$back/$m"
  : >"$back/$m/$m.go"
  mkdir -p "$feat/$m"
done
mkdir -p "$back/shared/clock" "$back/platform/auth"
for d in offline settings account; do mkdir -p "$feat/$d"; done

run "$feat" "$back"
check 0 "backend names and the device-only list pass"

mkdir -p "$feat/discovery"
run "$feat" "$back"
check 1 "a feature named after neither a module nor the device-only list fails"
expect_out "features/discovery is not a backend module"
expect_out "(download library playback search)"
rmdir "$feat/discovery"

mkdir -p "$feat/shared"
run "$feat" "$back"
check 1 "a backend folder without a door file is not a module"
expect_out "features/shared is not a backend module"
rmdir "$feat/shared"

mv "$back/search" "$back/find"
mv "$back/find/search.go" "$back/find/find.go"
run "$feat" "$back"
check 1 "a backend rename fails the client check"
expect_out "features/search is not a backend module"
mv "$back/find/find.go" "$back/find/search.go"
mv "$back/find" "$back/search"

: >"$feat/notes.md"
run "$feat" "$back"
check 0 "a loose file in the features folder is not a feature"
rm "$feat/notes.md"

run "$scratch/missing" "$back"
check 2 "a missing features folder is an error, not a pass"
expect_out "no such directory"

run "$feat" "$scratch/missing"
check 2 "a missing backend folder is an error and names the constant to update"
expect_out "BACKEND_MODULES_DIR"

rm -r "$back/search" "$back/download" "$back/library" "$back/playback"
run "$feat" "$back"
check 2 "a backend with no door files is an error, not a pass"
expect_out "no module with a door file"

repo=$(cd .. && pwd)
if [ -d "$repo/apps/expo/src/features" ]; then
  OUT=$(cd "$repo" && bash "$script" 2>&1); CODE=$?
  check 0 "the real client features match the real backend modules"
fi

exit $fail
