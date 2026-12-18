#!/usr/bin/env bash
cd "$(dirname "$0")/../../../.." || exit 1
root=$PWD
script=$root/apps/api/checks/lint.sh
pin=$(awk -F= '$1 == "golangci_version" { sub(/^v/, "", $2); print $2; exit }' "$root/scripts/runner/go-tools.sh")
fail=0
unset CHECK_AFFECTED_SINCE CHECK_AFFECTED_WHY
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

mkdir -p "$work/stale" "$work/pinned"
printf '#!/usr/bin/env bash\necho "golangci-lint has version 2.13.2 built with go1.25.1 from 0000000 on 2025-01-01T00:00:00Z"\n' >"$work/stale/golangci-lint"
cat >"$work/pinned/golangci-lint" <<SH
#!/usr/bin/env bash
[ "\$1" != --version ] || { echo "golangci-lint has version $pin built with go1.27.4 from 4142a21e on 2026-12-09T12:11:09Z"; exit 0; }
echo "lint \$*" >>"$work/lint.log"
SH
chmod +x "$work/stale/golangci-lint" "$work/pinned/golangci-lint"

out=$(CHECK_ROOT="$root" CHECK_PROJECT=apps/api PATH="$work/stale:$PATH" bash "$script" 2>&1) && rc=0 || rc=$?
if [ "$rc" != 3 ] || ! grep -qF "go-tools.sh pins v$pin" <<<"$out"; then
  echo "FAIL an older golangci-lint first on PATH: exit $rc (want 3), output: $out"
  fail=1
fi
[ ! -e "$work/lint.log" ] || { echo "FAIL the stale golangci-lint still linted"; fail=1; }

out=$(CHECK_ROOT="$root" CHECK_PROJECT=apps/api PATH="$work/pinned:$PATH" bash "$script" 2>&1) && rc=0 || rc=$?
if [ "$rc" != 0 ] || [ "$out" != "selected: all Go packages: no base to compare with" ]; then
  echo "FAIL the pinned golangci-lint: exit $rc (want 0), output: $out"
  fail=1
fi
grep -qF "lint run --config .golangci.strict.yml --allow-serial-runners ./..." "$work/lint.log" 2>/dev/null \
  || { echo "FAIL the pinned golangci-lint did not run the strict lint"; fail=1; }

repo=$work/repo
mkdir -p "$repo/scripts/check" "$repo/scripts/runner" "$repo/apps/api/scripts" "$repo/apps/api/changed" "$repo/apps/api/unrelated"
cp "$root/scripts/check/lib.sh" "$repo/scripts/check/"
cp "$root/scripts/runner/go-tools.sh" "$root/scripts/runner/golangci-cache.sh" "$root/scripts/runner/require-golangci.sh" "$repo/scripts/runner/"
cp "$root/apps/api/scripts/affected-packages.sh" "$repo/apps/api/scripts/"
: >"$repo/apps/api/scripts/test-reads"
printf 'module example.com/api\n\n%s\n' "$(grep '^go ' "$root/apps/api/go.mod")" >"$repo/apps/api/go.mod"
printf 'package changed\n' >"$repo/apps/api/changed/changed.go"
printf 'package unrelated\n' >"$repo/apps/api/unrelated/unrelated.go"
git init -qb main "$repo"
git -C "$repo" add -A
git -C "$repo" -c user.email=t@example.com -c user.name=t -c commit.gpgsign=false commit -qm base

narrowed_lint() {
  rm -f "$work/lint.log"
  out=$(env -u GITHUB_REF CHECK_ROOT="$repo" CHECK_PROJECT=apps/api CHECK_AFFECTED_SINCE=main PATH="$work/pinned:$PATH" bash "$script" 2>&1) && rc=0 || rc=$?
  linted=$(cat "$work/lint.log" 2>/dev/null || true)
}
narrowed_lint
if [ "$rc" != 0 ] || [ -n "$linted" ] || ! grep -qF "selected: 0 of 2 Go packages" <<<"$out"; then
  echo "FAIL a change to no Go package lints nothing and says so: exit $rc, linted '$linted', output: $out"
  fail=1
fi
printf 'package changed\n\nconst Added = 1\n' >"$repo/apps/api/changed/changed.go"
narrowed_lint
if [ "$rc" != 0 ] || [ "$linted" != "lint run --config .golangci.strict.yml --allow-serial-runners ./changed" ]; then
  echo "FAIL a narrowed run lints the changed package and no other: exit $rc, linted '$linted', output: $out"
  fail=1
fi

[ $fail = 0 ] && echo "lint.test.sh: all cases pass"
exit $fail
