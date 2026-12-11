#!/usr/bin/env bash
set -euo pipefail
usage="usage: pr-reviewed-head.sh PR   fails unless the PR body's ## Review section is a review of the PR's current head commit (its last HEAD: sha is a prefix of the head, at least 7 characters, or the patch of that commit against its merge base with PR_BASE_REF (default gitea/main) equals the head's patch against its own, as after a rebase) and its last line is VERDICT: approve"
[ $# = 1 ] || { echo "$usage" >&2; exit 2; }
pr=$1
forge=${FORGE:-$(command -v forge || echo /home/ubuntu/.local/bin/forge)}
view=$("$forge" pr view "$pr" --json body,headRefOid) || { echo "::error::pr-reviewed-head could not read PR #$pr, so its review was not checked"; exit 1; }
head=$(jq -r '.headRefOid // ""' <<<"$view")
body=$(jq -r '.body // ""' <<<"$view" | tr -d '\r')
grep -qE '^[0-9a-f]{40}$' <<<"$head" || { echo "::error::pr-reviewed-head got no head commit for PR #$pr, so its review was not checked"; exit 1; }
grep -qE '^## Review[[:space:]]*$' <<<"$body" || { echo "::error::the PR body has no ## Review section: run the review skill on the PR head and paste its report under ## Review."; exit 1; }
section=$(awk '/^## Review[[:space:]]*$/{on=1; next} /^## /{on=0} on' <<<"$body")
covered=$(awk '/^HEAD:/{v=$2} END{print v}' <<<"$section")
grep -qE '^[0-9a-f]{7,40}$' <<<"$covered" || { echo "::error::the ## Review section has no valid HEAD: <sha> line (found '$covered'), so it does not say which commit it read: run the review skill on the new head and update the PR body."; exit 1; }
same_patch() {
  local full
  full=$(git rev-parse --verify --quiet "$covered^{commit}") || {
    grep -qE '^[0-9a-f]{40}$' <<<"$covered" && git fetch -q gitea "$covered" 2>/dev/null && full=$(git rev-parse --verify --quiet "$covered^{commit}")
  } || { echo "pr-reviewed-head: the reviewed commit $covered is not in this repository and could not be fetched, so its patch was not compared"; return 1; }
  case $full in "$covered"*) ;; *) echo "pr-reviewed-head: $covered resolved to $full, not a commit starting with it"; return 1 ;; esac
  bash "$(dirname "$0")/same-patch.sh" "$main" "$full" "$head"
}
main=${PR_BASE_REF:-gitea/main}
case $head in
  "$covered"*) ;;
  *)
    if note=$(same_patch); then echo "$note"; else
      echo "$note"
      echo "::error::the review covers $covered, but the PR head is $head: run the review skill on the new head and update the PR body."; exit 1
    fi ;;
esac
verdict=$(awk 'NF{v=$0} END{gsub(/[[:space:]]+$/, "", v); print v}' <<<"$section")
[ "$verdict" = "VERDICT: approve" ] || { echo "::error::the ## Review section ends with '$verdict', not 'VERDICT: approve': fix every blocker, run the review skill on the PR head and update the PR body."; exit 1; }
echo "pr-reviewed-head: the review covers PR #$pr's head $head and ends with VERDICT: approve"
