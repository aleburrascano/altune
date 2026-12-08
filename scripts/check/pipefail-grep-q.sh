#!/usr/bin/env bash
set -uo pipefail

if [ $# -gt 0 ]; then
  files=("$@")
else
  root=$(git rev-parse --show-toplevel 2>/dev/null) || { echo "pipefail-grep-q: not inside a git checkout, so nothing was checked" >&2; exit 2; }
  cd "$root" >/dev/null || exit 2
  mapfile -t files < <(git ls-files -- '*.sh')
fi

existing=()
for f in "${files[@]}"; do
  [ -f "$f" ] && existing+=("$f")
done
[ ${#existing[@]} -gt 0 ] || exit 0

mapfile -t pipefail_files < <(grep -lE '^[[:space:]]*set +-[a-zA-Z]*o +pipefail|^[[:space:]]*set +-o +pipefail' "${existing[@]}" || true)
[ ${#pipefail_files[@]} -gt 0 ] || exit 0

status=0
hits=$(grep -HnE '(^|[^|])[|] *grep +-[a-zA-Z]*q' "${pipefail_files[@]}" || true)
if [ -n "$hits" ]; then
  while IFS= read -r hit; do
    echo "pipefail-grep-q: $hit"
  done <<<"$hits"
  status=1
fi

if [ $status = 1 ]; then
  echo "pipefail-grep-q: grep -q exits at its first match and SIGPIPEs the writer, so a match reads as 141 under pipefail; use grep -q pattern <<<\"\$var\""
fi
exit $status
