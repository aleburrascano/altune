#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/ci-precheck.sh
fail=0
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

repo=$work/repo
mkdir -p "$repo/scripts/check"
git init -qb main "$repo"
g() { git -C "$repo" -c user.email=t@example.com -c user.name=t -c commit.gpgsign=false "$@"; }
cat >"$repo/scripts/check/run.sh" <<STUB
#!/usr/bin/env bash
printf 'args=%s mutate_elsewhere=%s\n' "\$*" "\${CLIENT_MUTATE_RUNS_ELSEWHERE:-}" >"$work/call.log"
exit "\${STUB_RC:-0}"
STUB
printf 'one\n' >"$repo/a.txt"
g add -A
g commit -qm one

run() { (cd "$repo" && env -u CHECK_SHARD "$@" bash "$script" 2>&1); }
t() {
  local want=$1 name=$2 contains=$3; shift 3
  local out rc=0
  : >"$work/call.log"
  out=$(run "$@") || rc=$?
  if [ "$rc" != "$want" ] || ! grep -qF -- "$contains" "$work/call.log"; then
    echo "FAIL $name: exit $rc (want $want), call: $(cat "$work/call.log"), output: $out"
    fail=1
  fi
}

t 0 "CI runs the ci tier with mutation left to its own job" "args=ci mutate_elsewhere=1" GITHUB_REF=refs/pull/1/merge
t 1 "a red run is a red CI step" "args=ci" GITHUB_REF=refs/pull/1/merge STUB_RC=1
t 0 "a shard is passed through to the runner" "args=ci --shard 2/4 mutate_elsewhere=1" GITHUB_REF=refs/pull/1/merge CHECK_SHARD=2/4

out=$(cd "$repo" && bash "$script" extra 2>&1) && rc=0 || rc=$?
if [ "$rc" != 2 ] || ! grep -qF "usage:" <<<"$out"; then
  echo "FAIL an argument must print the usage and exit 2: exit $rc, output: $out"
  fail=1
fi

[ "$fail" = 0 ] && echo "ci-precheck.test.sh: all cases pass"
exit "$fail"
