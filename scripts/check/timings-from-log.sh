#!/usr/bin/env bash
set -euo pipefail
usage="usage: timings-from-log.sh LOG...   reads the ci-tier output of scripts/check/run.sh (a run's log from gh run view --log, or the output itself), takes every 'ok    <check name> (Ns)' line, and prints scripts/check/timings as it should be: the median seconds per check id (at least 1), longest first; a check no log shows keeps its weight from the current scripts/check/timings, a check with neither gets no line, and a cached or skipped check has no seconds and counts for nothing. TIMINGS_ROOT names another checkout (default: this one)"
[ $# -ge 1 ] || { echo "$usage" >&2; exit 2; }
here=$(cd "$(dirname "$0")" && pwd)
root=${TIMINGS_ROOT:-$(cd "$here/../.." && pwd)}
for log in "$@"; do
  [ -f "$log" ] || { echo "timings-from-log: $log is not a file, so no weight was computed" >&2; exit 2; }
done

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

bash "$here/check-files.sh" "$root" >"$work/files.tsv"
while IFS=$'\t' read -r id rel; do
  name=$(sed -n 's/^export name="\(.*\)"$/\1/p' "$root/$rel")
  [ -n "$name" ] || { echo "timings-from-log: $rel has no export name= line, so its id cannot be matched to a log line" >&2; exit 1; }
  printf '%s\t%s\n' "$id" "$name"
done <"$work/files.tsv" >"$work/names.tsv"

awk -F'\t' '
  FNR == NR { id[$2] = $1; next }
  {
    line = $0
    sub(/\r$/, "", line)
    gsub(/\033\[[0-9;]*m/, "", line)
    if (!match(line, /(^|[ \t])ok  +.* \([0-9]+s\)$/)) next
    line = substr(line, RSTART)
    sub(/^[ \t]*ok  +/, "", line)
    match(line, / \([0-9]+s\)$/)
    secs = substr(line, RSTART + 2, RLENGTH - 4)
    name = substr(line, 1, RSTART - 1)
    if (name in id) printf "%s\t%d\n", id[name], secs
  }' "$work/names.tsv" "$@" | sort -t$'\t' -k1,1 -k2,2n >"$work/seen.tsv"

awk -F'\t' '
  function flush() { if (count > 0) printf "%s %d\n", current, (vals[int((count + 1) / 2)] < 1 ? 1 : vals[int((count + 1) / 2)]) }
  $1 != current { flush(); current = $1; count = 0 }
  { vals[++count] = $2 }
  END { flush() }' "$work/seen.tsv" >"$work/measured.txt"

awk '
  FILENAME == ARGV[1] { known[$1] = 1; next }
  FILENAME == ARGV[2] { measured[$1] = 1; print; next }
  ($1 in known) && !($1 in measured) { print $1, $2 }
' "$work/names.tsv" "$work/measured.txt" "$root/scripts/check/timings" | sort -k2,2nr -k1,1
