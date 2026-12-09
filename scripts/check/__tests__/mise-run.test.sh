#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/mise-run.sh
root=$(cd ../.. && pwd)
fail=0

scratch=$(mktemp -d); trap 'rm -rf "$scratch"' EXIT
pinned=$(awk -F'"' '/^biome *=/ { print $2 }' "$root/mise.toml")
[ -n "$pinned" ] || { echo "FAIL mise.toml pins no biome version"; exit 1; }

OUT=""; CODE=0
check() {
  [ "$CODE" = "$1" ] || { echo "FAIL want $1 got $CODE: $2"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}
expect_out() {
  grep -qF -- "$1" <<<"$OUT" || { echo "FAIL output should mention '$1'"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}
reject_out() {
  ! grep -qF -- "$1" <<<"$OUT" || { echo "FAIL output must not mention '$1'"; printf '    %s\n' "${OUT//$'\n'/$'\n'    }"; fail=1; }
}

mkdir "$scratch/wrong"
printf '#!/usr/bin/env bash\necho "Version: 0.0.1-wrong-binary"\n' >"$scratch/wrong/biome"
chmod +x "$scratch/wrong/biome"

OUT=$(PATH="$scratch/wrong:$PATH" biome --version 2>&1); CODE=$?
check 0 "the planted wrong binary runs when called directly"
expect_out "0.0.1-wrong-binary"

OUT=$(PATH="$scratch/wrong:$PATH" bash "$script" biome --version 2>&1); CODE=$?
check 0 "mise-run runs the pinned biome"
expect_out "Version: $pinned"
reject_out "0.0.1-wrong-binary"

OUT=$(cd "$scratch" && PATH="$scratch/wrong:$PATH" bash "$script" biome --version 2>&1); CODE=$?
check 0 "mise-run pins the version from outside the repo too"
expect_out "Version: $pinned"

mkdir "$scratch/nomise"
for tool in bash dirname; do ln -s "$(command -v "$tool")" "$scratch/nomise/$tool"; done
OUT=$(PATH="$scratch/nomise" "$scratch/nomise/bash" "$script" biome --version 2>&1); CODE=$?
check 3 "a missing mise fails"
expect_out "run: mise install"
reject_out "Version:"

OUT=$(bash "$script" 2>&1); CODE=$?
check 2 "no tool is a usage error"

exit "$fail"
