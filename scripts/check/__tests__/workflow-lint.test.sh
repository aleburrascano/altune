#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/workflow-lint.sh
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

repo=$work/repo
mkdir -p "$repo/.github/workflows" "$repo/.gitea/workflows" "$work/bin" "$work/empty"
git init -qb main "$repo"
: >"$repo/.github/actionlint.yaml"
: >"$repo/.github/workflows/a.yml"
: >"$repo/.gitea/workflows/b.yml"

cat >"$work/bin/actionlint" <<'SH'
#!/usr/bin/env bash
printf '%s\n' "$*" >"$STUB_LOG"
exit "${STUB_RC:-0}"
SH
chmod +x "$work/bin/actionlint"

t() {
  local want=$1 name=$2 contains=$3 path=$4; shift 4
  local out rc=0
  out=$(cd "$repo" && PATH="$path" STUB_LOG="$work/args.log" "$@" bash "$script" 2>&1) || rc=$?
  if [ "$rc" != "$want" ] || ! grep -qF -- "$contains" <<<"$out"; then
    echo "FAIL $name: exit $rc (want $want), output: $out"
    fail=1
  fi
}

with=$work/bin:/usr/bin:/bin
t 0 "a clean run passes" "" "$with" env
grep -qxF -- "-config-file .github/actionlint.yaml .github/workflows/a.yml .gitea/workflows/b.yml" "$work/args.log" || { echo "FAIL actionlint gets the config and both workflow folders: $(cat "$work/args.log")"; fail=1; }
t 1 "a finding fails the run" "" "$with" env STUB_RC=1
t 3 "a missing actionlint is exit 3, not a pass" "so no workflow was checked" "/usr/bin:/bin" env GOPATH="$work/empty"
out=$(cd "$repo" && bash "$script" extra 2>&1) && rc=0 || rc=$?
{ [ "$rc" = 2 ] && grep -qF "usage:" <<<"$out"; } || { echo "FAIL an argument prints the usage: exit $rc, output: $out"; fail=1; }

[ "$fail" = 0 ] && echo "workflow-lint.test.sh: all cases pass"
exit "$fail"
