#!/usr/bin/env bash
export name="no comments (changes since main)"
export tiers="commit"
export needs="go"
. "$(dirname "$0")/../lib.sh"
bin=$(bash scripts/check/go-tool.sh nocomments)
base=$CHECK_BASE
for ref in gitea/main origin/main; do
  git rev-parse --verify --quiet "$ref^{commit}" >/dev/null || continue
  base=$(git merge-base "$ref" HEAD) || { echo "nocomments-pending: no merge base of HEAD and $ref, so the changes since main were not located"; exit 1; }
  break
done
cd apps/api
"$bin" diff "$base"
