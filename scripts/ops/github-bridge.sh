#!/usr/bin/env bash
set -uo pipefail

: "${GITEA_API:?}" "${GITEA_TOKEN:?}" "${REPO:?}" "${MIRROR_KEY:?}" "${GITHUB_REMOTE:?}"
BRIDGE_GIT=${BRIDGE_GIT:-$HOME/.cache/altune-github-bridge.git}
CONTEXT="github / pr-checks"
GITEA_GIT="${GITEA_API%/api/v1}/$REPO.git"

gitea() {
  curl -fsS -K - "$@" <<<"header = \"Authorization: token $GITEA_TOKEN\""
}

bridge_git() {
  git -C "$BRIDGE_GIT" "$@"
}

github_git() {
  GIT_SSH_COMMAND="ssh -i $MIRROR_KEY -o IdentitiesOnly=yes" bridge_git "$@"
}

open_prs() {
  local page=1 body count
  while :; do
    body=$(gitea "$GITEA_API/repos/$REPO/pulls?state=open&limit=50&page=$page") || return 1
    count=$(jq 'length' <<<"$body") || return 1
    [ "$count" -gt 0 ] || return 0
    jq -r '.[].number' <<<"$body"
    page=$((page + 1))
  done
}

fetch_head() {
  GIT_TERMINAL_PROMPT=0 GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=http.extraHeader \
    GIT_CONFIG_VALUE_0="Authorization: token $GITEA_TOKEN" \
    bridge_git fetch -q "$GITEA_GIT" "+refs/pull/$1/head:refs/pull/$1/head" &&
    bridge_git rev-parse "refs/pull/$1/head"
}

check_run() {
  gh api "repos/$REPO/commits/$1/check-runs?per_page=100" |
    jq -c '[.check_runs[] | select(.name == "pr-checks")] | sort_by(.id) | last // {}'
}

to_state() {
  jq -r '
    if .status != "completed" then "pending"
    elif (.conclusion | IN("success", "skipped", "neutral")) then "success"
    else "failure" end' <<<"$1"
}

describe() {
  case $1 in
    conflict) echo "update your branch onto main" ;;
    success) echo "pr-checks passed on github" ;;
    failure) echo "pr-checks failed on github" ;;
    *) echo "pr-checks pending on github" ;;
  esac
}

latest_state() {
  local body
  body=$(gitea "$GITEA_API/repos/$REPO/commits/$1/statuses?limit=50") || return 1
  jq -r --arg c "$CONTEXT" '[.[] | select(.context == $c)] | sort_by(.id) | last | if . == null then "" else "\(.status // .state)|\(.description // "")" end' <<<"$body"
}

post_status() {
  local sha=$1 state=$2 url=$3
  local note=${4:-$state} payload
  payload=$(jq -nc --arg s "$state" --arg c "$CONTEXT" --arg u "$url" --arg d "$(describe "$note")" \
    '{state: $s, context: $c, description: $d} + (if $u == "" then {} else {target_url: $u} end)')
  gitea -X POST -H 'Content-Type: application/json' -d "$payload" "$GITEA_API/repos/$REPO/statuses/$sha" >/dev/null
}

merge_result() {
  bridge_git show main:scripts/check/merge-result.sh | bash -s -- "$BRIDGE_GIT" main "$1"
}

pending_run() {
  local n=$1 head=$2 old=${remote[$1]:-} run state last
  [ -n "$old" ] || return 1
  [ "$old" = "$head" ] || [ "$(bridge_git rev-parse --verify -q "$old^2" 2>/dev/null)" = "$head" ] || return 1
  run=$(check_run "$old") || return 1
  [ "$(jq -r '.id // empty' <<<"$run")" != "" ] || return 1
  state=$(to_state "$run")
  if [ "$state" != pending ]; then
    last=$(latest_state "$head") || return 1
    [ "$last" != "$state|$(describe "$state")" ] || return 1
  fi
  echo "$run"
}

bridge_pr() {
  local n=$1 head sha run state note url last rc=0
  head=$(fetch_head "$n") || { echo "pr $n: fetch failed" >&2; return 1; }
  sha=$(merge_result "$head") || rc=$?
  case $rc in
    0) ;;
    1)
      last=$(latest_state "$head") || { echo "pr $n: statuses failed" >&2; return 1; }
      [ "$last" = "failure|$(describe conflict)" ] && return 0
      post_status "$head" failure "" conflict || { echo "pr $n: status post failed" >&2; return 1; }
      echo "pr $n: conflicts with main"
      return 0 ;;
    *) echo "pr $n: building the merge result failed" >&2; return 1 ;;
  esac
  if [ "${remote[$n]:-}" != "$sha" ] && run=$(pending_run "$n" "$head"); then
    echo "pr $n: main moved, keeping ${remote[$n]:0:12} until its result is posted"
  else
    if [ "${remote[$n]:-}" != "$sha" ]; then
      github_git push -q --force "$GITHUB_REMOTE" "$sha:refs/heads/pr/$n" || { echo "pr $n: push failed" >&2; return 1; }
      echo "pr $n: pushed ${sha:0:12} (${head:0:12} merged into main)"
    fi
    run=$(check_run "$sha") || { echo "pr $n: check-runs failed" >&2; return 1; }
  fi
  state=$(to_state "$run") || { echo "pr $n: unreadable check run" >&2; return 1; }
  url=$(jq -r '.html_url // ""' <<<"$run")
  last=$(latest_state "$head") || { echo "pr $n: statuses failed" >&2; return 1; }
  [ "$last" = "$state|$(describe "$state")" ] && return 0
  post_status "$head" "$state" "$url" || { echo "pr $n: status post failed" >&2; return 1; }
  echo "pr $n: $state"
}

MAIN_RED_PREFIX="main red:"

open_main_red_issues() {
  local body
  body=$(gitea "$GITEA_API/repos/$REPO/issues?state=open&type=issues&limit=50") || return 1
  jq -r --arg p "$MAIN_RED_PREFIX" '.[] | select(.title | startswith($p)) | .number' <<<"$body"
}

raise_main_red() {
  local sha=$1 url=$2 payload
  payload=$(jq -nc --arg t "$MAIN_RED_PREFIX pr-checks failed on ${sha:0:12}" \
    --arg b "The pr-checks run for main at $sha failed on GitHub${url:+: $url}.

Fix main first: the land skill refuses to open another PR until this issue is closed, unless the PR closes it (write \`Closes #<this issue>\` in the PR summary). The bridge closes this issue itself when pr-checks passes on main's head." \
    '{title: $t, body: $b}')
  gitea -X POST -H 'Content-Type: application/json' -d "$payload" "$GITEA_API/repos/$REPO/issues" >/dev/null
}

clear_main_red() {
  local n=$1 sha=$2
  gitea -X POST -H 'Content-Type: application/json' -d "$(jq -nc --arg b "pr-checks passed on main at $sha, so main is green again." '{body: $b}')" \
    "$GITEA_API/repos/$REPO/issues/$n/comments" >/dev/null &&
    gitea -X PATCH -H 'Content-Type: application/json' -d '{"state":"closed"}' "$GITEA_API/repos/$REPO/issues/$n" >/dev/null
}

bridge_main() {
  local sha run state url open n
  sha=$(bridge_git rev-parse --verify -q refs/heads/main) || { echo "main: no main in the bridge repo" >&2; return 1; }
  run=$(check_run "$sha") || { echo "main: check-runs failed" >&2; return 1; }
  state=$(to_state "$run") || { echo "main: unreadable check run" >&2; return 1; }
  open=$(open_main_red_issues) || { echo "main: listing issues failed" >&2; return 1; }
  case $state in
    failure)
      [ -z "$open" ] || return 0
      url=$(jq -r '.html_url // ""' <<<"$run")
      raise_main_red "$sha" "$url" || { echo "main: opening the alert failed" >&2; return 1; }
      echo "main: red at ${sha:0:12}, alert opened" ;;
    success)
      for n in $open; do
        clear_main_red "$n" "$sha" || { echo "main: closing alert #$n failed" >&2; return 1; }
        echo "main: green at ${sha:0:12}, alert #$n closed"
      done ;;
  esac
}

[ -e "$BRIDGE_GIT/HEAD" ] || git init -q --bare "$BRIDGE_GIT" || exit 1

prs=$(open_prs) || { echo "listing gitea pull requests failed" >&2; exit 1; }
listing=$(github_git ls-remote "$GITHUB_REMOTE" 'refs/heads/pr/*') || { echo "listing github branches failed" >&2; exit 1; }

declare -A remote open
while read -r sha ref; do
  num=${ref#refs/heads/pr/}
  [[ $num =~ ^[0-9]+$ ]] && remote[$num]=$sha
done <<<"$listing"

total=0
failed=0
for n in $prs; do
  open[$n]=1
  total=$((total + 1))
  bridge_pr "$n" || failed=$((failed + 1))
done

for n in "${!remote[@]}"; do
  [ -n "${open[$n]:-}" ] && continue
  github_git push -q "$GITHUB_REMOTE" --delete "refs/heads/pr/$n" && echo "pr $n: deleted github branch" ||
    echo "pr $n: branch delete failed" >&2
done

main_failed=0
bridge_main || main_failed=1

{ [ "$total" -eq 0 ] || [ "$failed" -lt "$total" ]; } && [ "$main_failed" = 0 ]
