#!/usr/bin/env bash
set -euo pipefail
remote=${LAND_REMOTE:-gitea}
base=${LAND_BASE:-main}
git rev-parse --is-inside-work-tree >/dev/null 2>&1 || { echo "land/sync: not inside a git checkout" >&2; exit 2; }
for state in rebase-merge rebase-apply; do
  [ ! -d "$(git rev-parse --git-path "$state")" ] || { echo "land/sync: a rebase is in progress: resolve and git rebase --continue, or git rebase --abort, then run this again" >&2; exit 1; }
done
branch=$(git branch --show-current)
[ -n "$branch" ] || { echo "land/sync: HEAD is detached: check out the change's branch first" >&2; exit 1; }
[ "$branch" != "$base" ] || { echo "land/sync: on $base: land a change from its own worktree branch" >&2; exit 1; }
[ -z "$(git status --porcelain)" ] || { echo "land/sync: the tree has uncommitted changes: commit them first" >&2; exit 1; }
git fetch -q "$remote" "$base"
target=$remote/$base
if git merge-base --is-ancestor "$target" HEAD; then
  echo "land/sync: in sync with $target $(git rev-parse --short "$target")"
  exit 0
fi
if out=$(git rebase -q "$target" 2>&1); then
  echo "land/sync: rebased onto $target; in sync with $target $(git rev-parse --short "$target")"
  exit 0
fi
conflicts=$(git diff --name-only --diff-filter=U | tr '\n' ' ')
if [ -z "$conflicts" ]; then
  git rebase --abort >/dev/null 2>&1 || true
  if [ -d "$(git rev-parse --git-path rebase-merge)" ] || [ -d "$(git rev-parse --git-path rebase-apply)" ]; then
    echo "land/sync: the rebase onto $target failed without a conflict, and git rebase --abort failed too: run it by hand. git said: $out" >&2
    exit 1
  fi
  echo "land/sync: the rebase onto $target failed without a conflict and was aborted; git said: $out" >&2
  exit 1
fi
echo "land/sync: the rebase onto $target stopped on conflicts in: $conflicts. Resolve each, git add it, git rebase --continue, then run this script again." >&2
exit 1
