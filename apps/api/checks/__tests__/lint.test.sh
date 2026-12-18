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

[ $fail = 0 ] && echo "lint.test.sh: all cases pass"
exit $fail
