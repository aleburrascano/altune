#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/check-setup.sh
fail=0
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

repo=$work/repo
mkdir -p "$repo/scripts/runner" "$repo/scripts/check" "$repo/apps/ios/scripts" "$work/bin"
git init -qb main "$repo"

stub() {
  printf '%s\n' '#!/usr/bin/env bash' "echo \"$1 \$*\"" "[ \"\${FAIL_STEP:-}\" != $1 ] || { echo \"$1 broke\"; exit $2; }" >"$3"
}
stub go-tools 7 "$repo/scripts/runner/go-tools.sh"
stub shellcheck-install 7 "$repo/scripts/check/shellcheck-install.sh"
stub swiftlint-install 7 "$repo/apps/ios/scripts/swiftlint-install.sh"
for tool in corepack pnpm npm; do
  stub "$tool" 9 "$work/bin/$tool"
  chmod +x "$work/bin/$tool"
done

t() {
  local want=$1 desc=$2 contains=$3; shift 3
  local out rc=0
  out=$(cd "$repo" && env PATH="$work/bin:$PATH" "$@" bash "$script" 2>&1) || rc=$?
  if [ "$rc" != "$want" ] || ! grep -qF -- "$contains" <<<"$out"; then
    echo "FAIL want $want got $rc: $desc"; printf '    %s\n' "${out//$'\n'/$'\n'    }"; fail=1
  fi
  LAST=$out
}

t 0 "every install runs and its output is shown" "npm ci --prefix apps/dashboard"
for want in "go-tools " "shellcheck-install " "swiftlint-install " "corepack enable" "pnpm install --frozen-lockfile" "npm ci --prefix apps/expo" "npm ci --prefix packages/design-tokens" "npm ci --prefix apps/web"; do
  grep -qF -- "$want" <<<"$LAST" || { echo "FAIL missing output: $want"; fail=1; }
done
order=$(grep '^::group::' <<<"$LAST" | sed -E 's/^::group::([a-z-]+).*/\1/' | tr '\n' ' ')
[ "$order" = "go-tools shellcheck swiftlint root-deps client-deps dashboard-deps tokens-deps web-deps " ] || { echo "FAIL output order: $order"; fail=1; }

t 1 "a failed install fails the run and shows its output" "go-tools broke" FAIL_STEP=go-tools
grep -qF "go-tools failed with exit 7" <<<"$LAST" || { echo "FAIL the failing install is not named"; fail=1; }
grep -qF "npm ci --prefix apps/expo" <<<"$LAST" || { echo "FAIL the other installs did not finish after one failed"; fail=1; }

t 1 "a failed node install fails the run" "npm broke" FAIL_STEP=npm

t 1 "a failed SwiftLint install fails the run" "swiftlint-install broke" FAIL_STEP=swiftlint-install

out=$(cd "$repo" && bash "$script" extra 2>&1) && { echo "FAIL arguments are refused"; fail=1; }
grep -qF "usage: check-setup.sh" <<<"$out" || { echo "FAIL usage is printed for arguments"; fail=1; }

[ $fail = 0 ] && echo "check-setup.test.sh: all cases pass"
exit $fail
