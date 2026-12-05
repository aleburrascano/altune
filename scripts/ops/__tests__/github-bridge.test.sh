#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/github-bridge.sh
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

cat > "$work/curl" <<'STUB'
#!/usr/bin/env bash
url=${*: -1}
case $url in
  *"/pulls?"*"page=1") cat "$WORK/pulls.json" ;;
  *"/pulls?"*) echo '[]' ;;
  *"/statuses?"*) cat "$WORK/statuses.json" ;;
  *"/statuses/"*) printf '%s %s\n' "$url" "$*" >> "$WORK/posts.log" ;;
  *"/issues?"*) cat "$WORK/issues.json" ;;
  *"/issues"|*"/issues/"*) printf '%s %s\n' "$url" "$*" >> "$WORK/issues.log" ;;
esac
STUB
cat > "$work/gh" <<'STUB'
#!/usr/bin/env bash
cat "$WORK/checks.json"
STUB
cat > "$work/git" <<'STUB'
#!/usr/bin/env bash
echo "$*" >> "$WORK/git.log"
case " $* " in
  *" ls-remote "*) cat "$WORK/remote.txt" ;;
  *' rev-parse --verify -q '*'^2 '*) echo "$PARENT2" ;;
  *" rev-parse "*) echo "$HEAD_SHA" ;;
  *" show "*) printf '%s\n' "$MERGE_SCRIPT" ;;
esac
exit 0
STUB
chmod +x "$work/curl" "$work/gh" "$work/git"

run() {
  : > "$work/posts.log"; : > "$work/git.log"; : > "$work/issues.log"
  PATH="$work:$PATH" WORK="$work" HEAD_SHA=abc123 PARENT2=${PARENT2:-} MERGE_SCRIPT=${MERGE_SCRIPT:-'echo abc123'} BRIDGE_GIT="$work/bridge.git" \
    GITEA_API=http://gitea/api/v1 GITEA_TOKEN=t REPO=o/r MIRROR_KEY=/k GITHUB_REMOTE=git@github.com:o/r.git \
    bash "$script" >"$work/out" 2>&1; got=$?
}

check() {
  local desc=$1 want=$2 have=$3
  [ "$want" = "$have" ] || { echo "FAIL $desc: want '$want' got '$have'"; fail=1; }
}

posted() { grep -c "\"state\":\"$1\"" "$work/posts.log"; }

echo '[{"number":7}]' > "$work/pulls.json"
echo '[]' > "$work/statuses.json"
echo '[]' > "$work/issues.json"
: > "$work/remote.txt"
echo '{"check_runs":[]}' > "$work/checks.json"
run
check "new pr exits 0" "0" "$got"
grep -q 'push -q --force git@github.com:o/r.git abc123:refs/heads/pr/7' "$work/git.log" || { echo "FAIL new pr not pushed"; fail=1; }
check "new pr posts pending" "1" "$(posted pending)"
grep -q 'statuses/abc123' "$work/posts.log" || { echo "FAIL status not posted to sha"; fail=1; }
grep -qF 'github / pr-checks' "$work/posts.log" || { echo "FAIL context missing"; fail=1; }

printf 'abc123\trefs/heads/pr/7\n' > "$work/remote.txt"
echo '{"check_runs":[{"id":1,"name":"other","status":"completed","conclusion":"failure"},{"id":2,"name":"pr-checks","status":"completed","conclusion":"success","html_url":"http://gh/run/2"}]}' > "$work/checks.json"
run
check "up to date pr is not pushed" "0" "$(grep -c ' push ' "$work/git.log")"
check "success posts success" "1" "$(posted success)"
grep -qF '"target_url":"http://gh/run/2"' "$work/posts.log" || { echo "FAIL target_url missing"; fail=1; }

echo '{"check_runs":[{"id":2,"name":"pr-checks","status":"completed","conclusion":"cancelled"}]}' > "$work/checks.json"
run
check "failure posts failure" "1" "$(posted failure)"

echo '[{"id":9,"context":"github / pr-checks","status":"failure","description":"pr-checks failed on github"},{"id":3,"context":"github / pr-checks","status":"pending"}]' > "$work/statuses.json"
run
check "unchanged state posts nothing" "0" "$(wc -l < "$work/posts.log")"

echo '[]' > "$work/statuses.json"
echo '{"check_runs":[{"id":2,"name":"pr-checks","status":"completed","conclusion":"success"}]}' > "$work/checks.json"
echo '[{"number":7}]' > "$work/pulls.json"
printf 'oldsha\trefs/heads/pr/7\n' > "$work/remote.txt"
MERGE_SCRIPT='echo def456' run
grep -q 'push -q --force git@github.com:o/r.git def456:refs/heads/pr/7' "$work/git.log" || { echo "FAIL merge result not pushed to the pr branch"; fail=1; }
grep -q 'statuses/abc123' "$work/posts.log" || { echo "FAIL status for a merge result not posted to the pr head"; fail=1; }
grep -q 'statuses/def456' "$work/posts.log" && { echo "FAIL status posted to the merge commit, which is not the pr head"; fail=1; }

pushes() { grep -c ' push ' "$work/git.log"; }
echo '{"check_runs":[{"id":2,"name":"pr-checks","status":"in_progress","html_url":"http://gh/run/2"}]}' > "$work/checks.json"
PARENT2=abc123 MERGE_SCRIPT='echo def456' run
check "main moved, run pending: no push" "0" "$(pushes)"
check "main moved, run pending: reports pending" "1" "$(posted pending)"
grep -q 'statuses/abc123' "$work/posts.log" || { echo "FAIL pending status not posted to the pr head"; fail=1; }

echo '{"check_runs":[{"id":2,"name":"pr-checks","status":"completed","conclusion":"success"}]}' > "$work/checks.json"
PARENT2=abc123 MERGE_SCRIPT='echo def456' run
check "main moved, run completed, not posted: no push" "0" "$(pushes)"
check "main moved, run completed, not posted: posts success" "1" "$(posted success)"
grep -q 'statuses/abc123' "$work/posts.log" || { echo "FAIL completed status not posted to the pr head"; fail=1; }

echo '[{"id":5,"context":"github / pr-checks","status":"success","description":"pr-checks passed on github"}]' > "$work/statuses.json"
PARENT2=abc123 MERGE_SCRIPT='echo def456' run
check "main moved, run completed and posted: push" "1" "$(pushes)"
grep -q 'push -q --force git@github.com:o/r.git def456:refs/heads/pr/7' "$work/git.log" || { echo "FAIL completed run: merge result not pushed"; fail=1; }

echo '{"check_runs":[{"id":2,"name":"pr-checks","status":"in_progress"}]}' > "$work/checks.json"
PARENT2=other999 MERGE_SCRIPT='echo def456' run
check "head moved, run pending: push" "1" "$(pushes)"

echo '{"check_runs":[{"id":2,"name":"pr-checks","status":"in_progress"}]}' > "$work/checks.json"
printf 'abc123\trefs/heads/pr/7\n' > "$work/remote.txt"
MERGE_SCRIPT='echo def456' run
check "pr/N is the head itself, run pending: no push" "0" "$(pushes)"
printf 'oldsha\trefs/heads/pr/7\n' > "$work/remote.txt"

echo '{"check_runs":[{"id":2,"name":"pr-checks","status":"completed","conclusion":"success"}]}' > "$work/checks.json"
MERGE_SCRIPT='echo "conflict in x" >&2; exit 1' run
check "conflict exits 0" "0" "$got"
check "conflict posts failure" "1" "$(posted failure)"
grep -qF '"description":"update your branch onto main"' "$work/posts.log" || { echo "FAIL conflict does not say to update the branch onto main"; fail=1; }
grep -q 'statuses/abc123' "$work/posts.log" || { echo "FAIL conflict status not posted to the pr head"; fail=1; }
check "conflict pushes nothing" "0" "$(grep -c ' push ' "$work/git.log")"

echo '[{"id":4,"context":"github / pr-checks","status":"failure","description":"update your branch onto main"}]' > "$work/statuses.json"
MERGE_SCRIPT='exit 1' run
check "an unchanged conflict posts nothing" "0" "$(wc -l < "$work/posts.log")"

MERGE_SCRIPT='exit 2' run
check "a merge that cannot be built fails the run" "1" "$got"
check "a merge that cannot be built posts nothing" "0" "$(wc -l < "$work/posts.log")"

echo '[]' > "$work/statuses.json"
echo '[]' > "$work/pulls.json"
printf 'abc123\trefs/heads/pr/7\n' > "$work/remote.txt"
run
grep -q 'push -q git@github.com:o/r.git --delete refs/heads/pr/7' "$work/git.log" || { echo "FAIL closed pr branch not deleted"; fail=1; }

echo '[{"number":7}]' > "$work/pulls.json"
printf 'abc123\trefs/heads/pr/7\n' > "$work/remote.txt"
echo 'not json' > "$work/checks.json"
run
check "every pr failing exits 1" "1" "$got"

echo '[]' > "$work/pulls.json"
: > "$work/remote.txt"
echo '[]' > "$work/statuses.json"
echo '[]' > "$work/issues.json"
created() { grep -c '/repos/o/r/issues .*"title":"main red: pr-checks failed on abc123"' "$work/issues.log"; }

echo '{"check_runs":[{"id":2,"name":"pr-checks","status":"completed","conclusion":"failure","html_url":"http://gh/run/2"}]}' > "$work/checks.json"
run
check "a red main exits 0" "0" "$got"
check "a red main opens one alert" "1" "$(created)"
grep -qF 'http://gh/run/2' "$work/issues.log" || { echo "FAIL the alert does not link the failed run"; fail=1; }
grep -qF 'Closes #' "$work/issues.log" || { echo "FAIL the alert does not say how a PR may proceed"; fail=1; }

echo '[{"number":41,"title":"main red: pr-checks failed on 0123456789ab"},{"number":5,"title":"something else"}]' > "$work/issues.json"
run
check "a red main with an open alert opens no second one" "0" "$(wc -l < "$work/issues.log")"

echo '[{"number":5,"title":"something else"}]' > "$work/issues.json"
run
check "an unrelated open issue is not the alert" "1" "$(created)"

echo '[{"number":41,"title":"main red: pr-checks failed on 0123456789ab"}]' > "$work/issues.json"
echo '{"check_runs":[{"id":2,"name":"pr-checks","status":"in_progress"}]}' > "$work/checks.json"
run
check "a pending main leaves the alert alone" "0" "$(wc -l < "$work/issues.log")"

echo '{"check_runs":[{"id":2,"name":"pr-checks","status":"completed","conclusion":"success"}]}' > "$work/checks.json"
run
grep -qF 'issues/41/comments' "$work/issues.log" || { echo "FAIL a green main does not comment on the alert"; fail=1; }
if ! grep -qF -- '-X PATCH' "$work/issues.log" || ! grep -qF '"state":"closed"' "$work/issues.log"; then
  echo "FAIL a green main does not close the alert: $(cat "$work/issues.log")"; fail=1
fi

echo '[]' > "$work/issues.json"
run
check "a green main with no alert does nothing" "0" "$(wc -l < "$work/issues.log")"

echo 'not json' > "$work/checks.json"
run
check "an unreadable main run exits 1" "1" "$got"

[ "$fail" = 0 ] && echo "github-bridge tests ok"
[ "$fail" = 0 ]
