#!/usr/bin/env bash
set -euo pipefail
usage="usage: pr-body.sh <summary file> <review report file> <body file to write> <PR title>"
[ $# = 4 ] || { echo "$usage" >&2; exit 2; }
summary=$1 report=$2 out=$3 title=$4
remote=${LAND_REMOTE:-gitea}
shape=${LAND_PR_SHAPE:-$(git rev-parse --show-toplevel)/scripts/ci/pr-shape.sh}
[ -f "$shape" ] || { echo "land/pr-body: $shape not found; run from the repo's worktree" >&2; exit 2; }
[ -s "$summary" ] || { echo "land/pr-body: $summary is missing or empty" >&2; exit 2; }
[ -s "$report" ] || { echo "land/pr-body: $report is missing or empty" >&2; exit 2; }
clean=$(tr -d '\r' <"$report")
if grep -q '^[[:space:]]*```' <<<"$clean"; then
  echo "land/pr-body: the report holds a code fence; paste the review agent's reply as plain lines" >&2
  exit 1
fi
if grep -q '^## ' <<<"$clean"; then
  echo "land/pr-body: the report holds a '## ' heading, which would end CI's ## Review section early; use ### inside the report" >&2
  exit 1
fi
summary_text=$(tr -d '\r' <"$summary")
if grep -q '^## Review[[:space:]]*$' <<<"$summary_text"; then
  echo "land/pr-body: the summary has its own ## Review heading; this script adds the only one" >&2
  exit 1
fi
covered=$(awk '/^HEAD:/{v=$2} END{print v}' <<<"$clean")
grep -qE '^[0-9a-f]{7,40}$' <<<"$covered" || { echo "land/pr-body: the report has no HEAD: <sha> line (found '$covered')" >&2; exit 1; }
verdict=$(awk 'NF{v=$0} END{gsub(/[[:space:]]+$/, "", v); print v}' <<<"$clean")
[ "$verdict" = "VERDICT: approve" ] || { echo "land/pr-body: the report ends with '$verdict', not 'VERDICT: approve': fix the blockers and review again" >&2; exit 1; }
head=$(git rev-parse HEAD)
case $head in
  "$covered"*) ;;
  *) echo "land/pr-body: the report covers $covered but HEAD is $head: review the new head" >&2; exit 1 ;;
esac
branch=$(git branch --show-current)
pushed=$(git ls-remote "$remote" "refs/heads/$branch" | cut -f1)
[ "$pushed" = "$head" ] || { echo "land/pr-body: $remote/$branch is at '${pushed:-nothing}', not HEAD $head: push first" >&2; exit 1; }
{
  printf '%s\n' "$summary_text"
  printf '\n## Review\n\n'
  printf '%s\n' "$clean"
} >"$out"
if ! bash "$shape" --draft "$title" "$out" "$remote/main"; then
  rm -f "$out"
  echo "land/pr-body: CI's pr-shape check would fail this PR; fix the title or the summary (DONE-WHEN: <bullet> → <file>::<test> lines, ## Coverage) and run again" >&2
  exit 1
fi
echo "land/pr-body: wrote $out; the review covers the pushed head $head and the draft passes pr-shape"
