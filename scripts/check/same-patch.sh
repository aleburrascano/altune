#!/usr/bin/env bash
set -euo pipefail
usage="usage: same-patch.sh BASE_REF COMMIT_A COMMIT_B   exit 0 when the two commits make the same change: the diff from each commit's own merge base with BASE_REF is equal once line numbers and index lines are dropped, as after a rebase; unlike git patch-id --stable, whitespace counts, because indentation changes meaning in YAML and Makefiles. Exit 1 with the reason on stdout when they differ, when either has no change against BASE_REF, or when a commit is missing. Exit 2 on a usage error"
[ $# = 3 ] || { echo "$usage" >&2; exit 2; }
main=$1 first=$2 second=$3
git rev-parse --verify --quiet "$main^{commit}" >/dev/null || { echo "same-patch: $main is not a commit here, so the patches were not compared"; exit 1; }
patch_id() {
  local tip=$1 base
  base=$(git merge-base "$main" "$tip") || return 1
  local diff
  diff=$(git diff --binary --no-ext-diff --no-textconv --no-renames "$base" "$tip") || return 1
  [ -n "$diff" ] || return 0
  sed -E '/^index /d; s/^@@ -[0-9]+(,[0-9]+)? \+[0-9]+(,[0-9]+)? @@.*/@@/' <<<"$diff" | git hash-object --stdin
}
first_id=$(patch_id "$first") || { echo "same-patch: could not diff $first against $main"; exit 1; }
second_id=$(patch_id "$second") || { echo "same-patch: could not diff $second against $main"; exit 1; }
if [ -z "$first_id" ] || [ -z "$second_id" ]; then echo "same-patch: $first or $second has no change against $main, so there is no patch to compare"; exit 1; fi
[ "$first_id" = "$second_id" ] || { echo "same-patch: the patch of $second ($second_id) is not the patch of $first ($first_id)"; exit 1; }
echo "same-patch: $first and $second make the same change against $main"
