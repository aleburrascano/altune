#!/usr/bin/env bash
set -uo pipefail
usage="usage: pr-shape.sh <pr number> | pr-shape.sh --draft <title> <body file> <base ref>"
forge=${FORGE:-$(command -v forge || echo /home/ubuntu/.local/bin/forge)}
here=$(cd "$(dirname "$0")" && pwd)
if [ "${1:-}" = --draft ]; then
  [ $# = 4 ] || { echo "$usage" >&2; exit 2; }
  title=$2
  [ -r "$3" ] || { echo "pr-shape: cannot read body file $3" >&2; exit 2; }
  body=$(<"$3")
  files=$(git diff --name-only "$4...HEAD") || { echo "pr-shape: git diff against $4 failed" >&2; exit 2; }
  size=$(git diff --numstat "$4...HEAD" | awk '{s += $1 + $2} END {print s + 0}')
  author=""
  label="the draft"
else
  [ $# = 1 ] || { echo "$usage" >&2; exit 2; }
  pr=$1
  view=$("$forge" pr view "$pr" --json author,title,body,additions,deletions,files) || { echo "::warning::pr-shape could not read PR #$pr"; exit 0; }
  title=$(jq -r '.title // ""' <<<"$view")
  body=$(jq -r '.body // ""' <<<"$view")
  files=$(jq -r '.files[].path' <<<"$view")
  author=$(jq -r '.author.login // ""' <<<"$view")
  size=$(jq '(.additions // 0) + (.deletions // 0)' <<<"$view")
  label="PR #$pr"
fi
found=0
errors=0
warn() { echo "::warning::$1"; found=$((found + 1)); }
fail() { echo "::error::$1"; errors=$((errors + 1)); }
require() { if [ "$author" = lane-bot ]; then warn "$1 The factory review gate checks Done-when on its own PRs."; else fail "$1"; fi; }
grep -qE '^(feat|fix|bug|refactor|perf|test|style|docs|chore|tooling|ci|security|spike|revert)\([a-z0-9-]+\)!?: [^ ]' <<<"$title" \
  || fail "PR title '$title' is not type(scope): subject, e.g. fix(playback): resume the queue after a crash."
[ "$(printf '%s' "$body" | tr -d '[:space:]' | wc -c)" -ge 20 ] \
  || warn "This PR has little or no description. A reviewer needs the why and the shape of the change, not just the diff."
if grep -qE '^services/go-api/.*\.go$|^client/src/.*\.tsx?$' <<<"$files" \
  && ! grep -qE '_test\.go$|\.(test|spec)\.tsx?$' <<<"$files"; then
  warn "Source changed but no test file did. A behavior change should carry a test that proves it."
fi
[ "$size" -le 600 ] || warn "This PR changes $size lines. Large diffs are hard to review well and often should be split."
issue=$(grep -ioE '(closes|fixes|resolves) #[0-9]+' <<<"$body" | head -n 1 | grep -oE '[0-9]+')
if [ -z "$issue" ]; then
  warn "No Closes #N in the PR body, so the ticket's Coverage and DONE-WHEN requirements were not checked."
elif ! ticket=$("$forge" issue view "$issue" --json labels,body); then
  warn "pr-shape could not read issue #$issue, so its Coverage and DONE-WHEN requirements were not checked."
else
  labels=$(jq -r '.labels[].name' <<<"$ticket")
  if grep -qxE 'risk|complexity:deep' <<<"$labels" && ! grep -qE '^## Coverage\b' <<<"$body"; then
    require "Issue #$issue is risk or complexity:deep, so the PR body needs a '## Coverage' section."
  fi
  done_when=$(jq -r '.body // ""' <<<"$ticket" | awk '/^## Done when/{on=1; next} /^## /{on=0} on && /^- /{print}')
  if [ -n "$done_when" ] && ! grep -qE '^DONE-WHEN:' <<<"$body"; then
    require "Issue #$issue has Done-when bullets, so the PR body needs 'DONE-WHEN: <bullet> → <file>::<test>' lines."
  fi
fi
bash "$here/close-keywords.sh" "$title" <<<"$body" || errors=$((errors + 1))
echo "pr-shape: $found note(s) on $label"
[ "$errors" -eq 0 ]
