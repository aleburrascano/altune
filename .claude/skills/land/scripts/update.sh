#!/usr/bin/env bash
set -euo pipefail
usage="usage: update.sh <PR number> <summary file> <review report file> <body file to write> <PR title>"
[ $# = 5 ] || { echo "$usage" >&2; exit 2; }
pr=$1 summary=$2 report=$3 out=$4 title=$5
[[ $pr =~ ^[0-9]+$ ]] || { echo "$usage" >&2; exit 2; }
remote=${LAND_REMOTE:-gitea}
here=$(cd "$(dirname "$0")" && pwd)
bash "$here/pr-body.sh" --before-push "$summary" "$report" "$out" "$title"
git push --force-with-lease "$remote" HEAD
"${FORGE:-forge}" pr edit "$pr" --title "$title" --body-file "$out" || {
  echo "land/update: pushed, but the PR body was not updated, so its review gate stays red; run this script again, the push is then a no-op" >&2
  exit 1
}
echo "land/update: PR #$pr now carries the review of the pushed head $(git rev-parse HEAD)"
