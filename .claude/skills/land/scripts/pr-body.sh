#!/usr/bin/env bash
set -euo pipefail
usage="usage: pr-body.sh [--before-push] <summary file> <review report file> <body file to write> <PR title>"
before_push=0
if [ "${1:-}" = --before-push ]; then before_push=1; shift; fi
[ $# = 4 ] || { echo "$usage" >&2; exit 2; }
summary=$1 report=$2 out=$3 title=$4
remote=${LAND_REMOTE:-gitea}
shape=${LAND_PR_SHAPE:-$(git rev-parse --show-toplevel)/scripts/check/pr-shape.sh}
[ -f "$shape" ] || { echo "land/pr-body: $shape not found; run from the repo's worktree" >&2; exit 2; }
[ -s "$summary" ] || { echo "land/pr-body: $summary is missing or empty" >&2; exit 2; }
here=$(cd "$(dirname "$0")" && pwd)
bash "$here/check-report.sh" "$report"
[ "$before_push" = 1 ] || bash "$here/main-green.sh" "$summary"
clean=$(tr -d '\r' <"$report")
summary_text=$(tr -d '\r' <"$summary")
if grep -q '^## Review[[:space:]]*$' <<<"$summary_text"; then
  echo "land/pr-body: the summary has its own ## Review heading; this script adds the only one" >&2
  exit 1
fi
head=$(git rev-parse HEAD)
branch=$(git branch --show-current)
if [ "$before_push" = 0 ]; then
  pushed=$(git ls-remote "$remote" "refs/heads/$branch" | cut -f1)
  [ "$pushed" = "$head" ] || { echo "land/pr-body: $remote/$branch is at '${pushed:-nothing}', not HEAD $head: push first" >&2; exit 1; }
fi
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
echo "land/pr-body: wrote $out; the review covers HEAD $head and the draft passes pr-shape"
