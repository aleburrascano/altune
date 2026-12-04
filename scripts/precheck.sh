#!/usr/bin/env bash
set -uo pipefail

stage=push
full=0
fast=0
explicit_full=0
usage="usage: precheck.sh [--lint] [--full] [--fast] [BASE_REF]   env: PRECHECK_NO_CACHE=1 reruns every check (--full does too, unless PRECHECK_CACHE_DIR names a cache on purpose), PRECHECK_JOBS=N runs at most N checks at once (never more than the CPUs)"
while [ $# -gt 0 ]; do
  case "$1" in
    --lint) stage=commit; shift ;;
    --full) full=1; explicit_full=1; shift ;;
    --fast) full=1; fast=1; shift ;;
    -*) echo "$usage" >&2; exit 2 ;;
    *) break ;;
  esac
done
[ $# -le 1 ] || { echo "$usage" >&2; exit 2; }
[ $fast = 0 ] || [ $stage = push ] || { echo "precheck: --fast and --lint are different stages; pick one" >&2; exit 2; }
lint_only=0
[ $stage = commit ] && lint_only=1

root=$(git rev-parse --show-toplevel) || exit 3
cd "$root" || exit 3
export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=diff.renameLimit GIT_CONFIG_VALUE_0=20000
export GOFLAGS=-mod=readonly
lint_cache=$(bash "$root/scripts/ci/golangci-cache.sh" "$root") || exit 3
default_base_ref() { git remote get-url gitea >/dev/null 2>&1 && git rev-parse --verify --quiet gitea/main >/dev/null && echo gitea/main || echo origin/main; }
base_ref=${1:-$(default_base_ref)}
base=$(git merge-base "$base_ref" HEAD) || { echo "precheck: no merge base with $base_ref. Fetch it with: git fetch ${base_ref%%/*} ${base_ref#*/}"; exit 3; }

PATH="$PATH:$(go env GOPATH 2>/dev/null)/bin"

result_dir="$root/.cache/precheck"
result_key=
if [ $stage = push ] && [ "${PRECHECK_NO_CACHE:-}" != 1 ] && [ -z "$(git status --porcelain)" ]; then
  result_key=$(
    {
      git rev-parse 'HEAD^{tree}'
      echo "$base"
      git rev-parse "$base_ref"
      go version 2>/dev/null
      golangci-lint --version 2>/dev/null
      node --version 2>/dev/null
      jq --version 2>/dev/null
      date -u +%Y-%m-%d
      echo "integration=${INTEGRATION:-} client_mutate_elsewhere=${CLIENT_MUTATE_RUNS_ELSEWHERE:-} full=$full fast=$fast"
    } | sha256sum | cut -d' ' -f1
  )
  if [ -f "$result_dir/$result_key" ]; then
    echo "precheck: green, already proven for this exact tree, base and tool versions ($(cat "$result_dir/$result_key")); rerun with PRECHECK_NO_CACHE=1 to force"
    exit 0
  fi
fi

untracked() { [ $stage = commit ] || git ls-files --others --exclude-standard; }
if [ $stage = commit ]; then
  base=$(git rev-parse HEAD) || { echo "precheck: no HEAD commit to compare the pending changes with"; exit 3; }
  if merging=$(git rev-parse -q --verify MERGE_HEAD) && merge_base=$(git merge-base "$base_ref" "$merging"); then
    base=$merge_base
  fi
  changed=$(git -c core.quotePath=false diff --name-only --diff-filter=ACMR "$base" | sort -u)
  deleted=$(git -c core.quotePath=false diff --name-only --no-renames --diff-filter=D "$base")
else
  changed=$( { git diff --name-only --diff-filter=ACMR "$base"; untracked; } | sort -u)
  deleted=$(git diff --name-only --no-renames --diff-filter=D "$base")
fi
touches() { grep -qE "$1" <<<"$changed"$'\n'"$deleted"; }

main_tree=$(git worktree list --porcelain | awk '/^worktree /{print $2; exit}')
declare -A deps_env=() deps_rc=()
link_deps() {
  if [ -z "${deps_rc[$1]:-}" ]; then
    deps_rc[$1]=0
    deps_env[$1]=$(bash scripts/worktree-deps.sh "$1") || deps_rc[$1]=1
  fi
  [ "${deps_rc[$1]}" = 0 ] || return 1
  eval "${deps_env[$1]}"
}

heavy=()
[ -f "$HOME/.claude/bin/heavy.sh" ] && heavy=(bash "$HOME/.claude/bin/heavy.sh")
db_env=()
[ ${#heavy[@]} -gt 0 ] && [ -z "${HEAVY_HELD:-}" ] && [ -z "${DATABASE_URL:-}${TEST_DATABASE_URL:-}" ] && db_env=(env INTEGRATION=1)

failed=0
missing=0
log=$(mktemp)

fail_summaries=()
current_step=start
finished=0
record_fail() {
  local name=$1 rc=$2 text=$3 first
  first=$(printf '%s\n' "$text" | sed -E 's/\x1b\[[0-9;]*m//g' | grep -v '^[[:space:]]*$' | head -n 3 | sed 's/^[[:space:]]*/    /')
  [ -n "$first" ] || first="    (no output; exit $rc)"
  fail_summaries+=("FAIL $name (exit $rc):"$'\n'"$first")
}
abort_rc=
announce_abort() {
  local rc=${abort_rc:-$?}
  [ $finished = 1 ] && return
  [ "$rc" = 0 ] && return
  echo "precheck: stopped early with exit $rc during: $current_step"
  [ ${#fail_summaries[@]} -eq 0 ] || printf '%s\n' "${fail_summaries[@]}"
  echo "FAIL precheck itself (exit $rc): died during $current_step"
}
cpus=$(nproc 2>/dev/null || echo 1)
jobs_max=${PRECHECK_JOBS:-$cpus}
case $jobs_max in ''|*[!0-9]*|0) jobs_max=$cpus ;; esac
[ "$jobs_max" -le "$cpus" ] || jobs_max=$cpus
command -v flock >/dev/null 2>&1 || jobs_max=1

par_dir=$(mktemp -d)
job_name=()
job_pid=()
job_done=()
next_flush=0
running=0
pending_reads=()
pending_locks=()
pending_alone=0

reads() { pending_reads=("$@"); }
locks() { pending_locks=("$@"); }
alone() { pending_alone=1; }

cache_dir=${PRECHECK_CACHE_DIR:-${HOME:-/nonexistent}/.cache/altune-precheck}
cache_days=14
cache_on=1
[ "${PRECHECK_NO_CACHE:-}" != 1 ] || cache_on=0
[ $stage = push ] || cache_on=0
{ [ $explicit_full = 0 ] || [ -n "${PRECHECK_CACHE_DIR:-}" ]; } || cache_on=0
cache_toolchain=
if [ $cache_on = 1 ]; then
  mkdir -p "$cache_dir" 2>/dev/null || cache_on=0
fi
if [ $cache_on = 1 ]; then
  git status --porcelain=v1 --no-renames -uall -z >"$par_dir/dirty"
  cache_toolchain=$( { go version; golangci-lint --version; node --version; jq --version; } 2>/dev/null)
fi

cache_dirty() {
  local p=$1 entry
  while IFS= read -r -d '' entry; do
    entry=${entry:3}
    if [ "$p" = . ] || [ "$entry" = "$p" ] || [[ $entry == "$p"/* ]]; then return 0; fi
  done <"$par_dir/dirty"
  return 1
}

cache_key() {
  local name=$1 p fp parts=()
  shift
  [ $cache_on = 1 ] && [ ${#pending_reads[@]} -gt 0 ] || return 1
  for p in "${pending_reads[@]}"; do
    if [ "$p" = @daily ]; then parts+=("day=$(date -u +%F)"); continue; fi
    if cache_dirty "$p"; then return 1; fi
    if [ "$p" = . ]; then fp=$(git rev-parse --verify --quiet 'HEAD^{tree}') || return 1; else fp=$(git rev-parse --verify --quiet "HEAD:$p") || return 1; fi
    parts+=("$p=$fp")
  done
  { printf '%s\n' "v1" "$name" "${parts[@]}" "$cache_toolchain" "${GOTOOLCHAIN:-}"; printf '%s\0' "${@//"$root"/@root}"; } | sha256sum | cut -d' ' -f1
}

cache_hit() {
  [ -f "$cache_dir/$1" ] && [ -z "$(find "$cache_dir/$1" -mtime +"$cache_days" 2>/dev/null)" ]
}

cache_store() {
  local tmp="$cache_dir/.$1.$$"
  { mkdir -p "$cache_dir" && date -u +"passed at %Y-%m-%dT%H:%M:%SZ" >"$tmp" && mv -f "$tmp" "$cache_dir/$1"; } 2>/dev/null \
    || { rm -f "$tmp"; echo "precheck: could not record the pass in $cache_dir, so this check reruns next time"; }
}

job_run() {
  local id=$1 res lockfd
  shift
  log=$(mktemp)
  trap 'rm -f "$log"' EXIT
  failed=0
  missing=0
  fail_summaries=()
  for res in $job_locks; do
    exec {lockfd}>"$par_dir/lock.$res"
    flock "$lockfd"
  done
  cur_key=$job_key
  "$@"
  [ ${#fail_summaries[@]} -eq 0 ] || printf '%s\0' "${fail_summaries[@]}" >"$par_dir/$id.summaries"
  [ "$missing" = 0 ] || : >"$par_dir/$id.missing"
  printf '%s' "$failed" >"$par_dir/$id.failed"
}

flush_ready() {
  local id summary
  while [ "$next_flush" -lt "${#job_pid[@]}" ] && [ -n "${job_done[$next_flush]:-}" ]; do
    id=$next_flush
    cat "$par_dir/$id.out"
    if [ ! -f "$par_dir/$id.failed" ]; then
      failed=1
      echo "FAIL  ${job_name[$id]} ended before it finished"
      record_fail "${job_name[$id]}" 1 "it ended before it finished"
    else
      [ "$(cat "$par_dir/$id.failed")" = 1 ] && failed=1
      [ ! -f "$par_dir/$id.missing" ] || missing=1
      if [ -f "$par_dir/$id.summaries" ]; then
        while IFS= read -r -d '' summary; do fail_summaries+=("$summary"); done <"$par_dir/$id.summaries"
      fi
    fi
    next_flush=$((next_flush + 1))
  done
}

name_unfinished() {
  local i names=()
  for ((i = next_flush; i < ${#job_pid[@]}; i++)); do
    [ -n "${job_done[$i]:-}" ] || names+=("${job_name[$i]}")
  done
  [ ${#names[@]} -gt 0 ] || { current_step="between steps"; return; }
  current_step=$(IFS=,; printf '%s' "${names[*]}")
}

reap_one() {
  local pid='' i
  name_unfinished
  wait -n -p pid || true
  if [ -z "$pid" ]; then
    running=0
    for i in "${!job_pid[@]}"; do job_done[i]=1; done
  else
    for i in "${!job_pid[@]}"; do
      if [ "${job_pid[$i]}" = "$pid" ] && [ -z "${job_done[$i]:-}" ]; then job_done[i]=1; running=$((running - 1)); fi
    done
  fi
  flush_ready
  name_unfinished
}

drain() {
  while [ $running -gt 0 ]; do reap_one; done
  flush_ready
}

enqueue() {
  local name=$1 id
  shift
  job_key=$(cache_key "$name" "$@") || job_key=
  job_locks=$(printf '%s\n' "${pending_locks[@]}" | sort -u | tr '\n' ' ')
  pending_reads=()
  pending_locks=()
  if [ $pending_alone = 1 ]; then drain; fi
  while [ $running -ge "$jobs_max" ]; do reap_one; done
  id=${#job_pid[@]}
  job_name[id]=$name
  job_run "$id" "$@" >"$par_dir/$id.out" 2>&1 &
  job_pid[id]=$!
  running=$((running + 1))
  if [ $pending_alone = 1 ]; then pending_alone=0; drain; fi
}

say() {
  local id=${#job_pid[@]}
  job_name[id]=note
  job_pid[id]=0
  job_done[id]=1
  printf '%s\n' "$*" >"$par_dir/$id.out"
  printf '0' >"$par_dir/$id.failed"
  flush_ready
}

stop_tree() {
  local child
  for child in $(ps -o pid= --ppid "$1" 2>/dev/null); do stop_tree "$child"; done
  kill "$1" 2>/dev/null || true
}

par_stop() {
  local i unfinished=()
  for ((i = next_flush; i < ${#job_pid[@]}; i++)); do
    if [ -n "${job_done[$i]:-}" ]; then
      cat "$par_dir/$i.out"
    else
      unfinished+=("${job_name[$i]}")
      ! kill -0 "${job_pid[$i]}" 2>/dev/null || stop_tree "${job_pid[$i]}"
    fi
  done
  [ ${#unfinished[@]} -eq 0 ] || printf 'still running when stopped: %s\n' "${unfinished[@]}"
  rm -rf "$par_dir"
}

stop_everything() {
  local exit_rc=$?
  par_stop
  abort_rc=${abort_rc:-$exit_rc}
  announce_abort
  rm -f "$log"
}

trap stop_everything EXIT
trap 'abort_rc=129; exit 129' HUP
trap 'abort_rc=130; exit 130' INT
trap 'abort_rc=143; exit 143' TERM

last_rc=0
cur_key=
run_check() {
  local show=$1 name=$2 dir=$3; shift 3
  current_step=$name
  if [ -n "$cur_key" ] && cache_hit "$cur_key"; then
    last_rc=0
    echo "ok    $name (cached: its inputs are unchanged since it last passed)"
    return
  fi
  (cd "$dir" && "$@") >"$log" 2>&1
  last_rc=$?
  if [ $last_rc = 0 ]; then
    echo "ok    $name"
    [ -z "$cur_key" ] || cache_store "$cur_key"
  else
    echo "FAIL  $name   ($dir: $*)"
    "$show" | sed 's/^/      /'
    record_fail "$name" "$last_rc" "$("$show")"
    failed=1
  fi
  current_step="between steps, after $name"
}

log_tail() { tail -n 40 "$log"; }

check() { enqueue "$1" run_check log_tail "$@"; }

drop_pending() { pending_reads=(); pending_locks=(); pending_alone=0; }

test_check() {
  if [ $lint_only = 1 ]; then drop_pending; else check "$@"; fi
}

run_check_or_skip() { enqueue "$1" run_check_or_skip_now "$@"; }

run_check_or_skip_now() {
  local name=$1 dir=$2; shift 2
  current_step=$name
  (cd "$dir" && "$@") >"$log" 2>&1
  last_rc=$?
  case $last_rc in
    0) echo "ok    $name" ;;
    3) echo "SKIP  $name: could not run"; log_tail | sed 's/^/      /'; missing=1 ;;
    *) echo "FAIL  $name   ($dir: $*)"; log_tail | sed 's/^/      /'; record_fail "$name" "$last_rc" "$(log_tail)"; failed=1 ;;
  esac
  current_step="between steps, after $name"
}

go_test_failures() {
  local failures others
  failures=$(awk '
    race { print; if ($0 == "==================") race = 0; next }
    pan && pan_lines < 40 { print; pan_lines++; next }
    /^WARNING: DATA RACE/ { race = 1; print; next }
    /^panic:/ { pan = 1; pan_lines = 1; print; next }
    /^--- FAIL:/ { on = 1; print; next }
    /^FAIL/ { on = 0; print; next }
    on && /^[[:space:]]/ { print; next }
    { on = 0 }
  ' "$log")
  if grep -qE '^(--- FAIL:|panic:|WARNING: DATA RACE)' <<<"$failures"; then
    head -n 300 <<<"$failures"
    [ "$(wc -l <<<"$failures")" -le 300 ] || echo "(cut at 300 lines)"
    echo "(only the failed tests and their output are shown; rerun the command above for the logs of passing tests)"
    return
  fi
  others=$(grep -vE '^(ok|\?)[[:space:]]' "$log")
  if [ -z "$others" ]; then
    log_tail
  else
    head -n 200 <<<"$others"
    [ "$(wc -l <<<"$others")" -le 200 ] || echo "(cut at 200 lines; rerun the command above for the rest)"
  fi
}

ci_test_check() {
  if [ $fast = 1 ]; then drop_pending; else test_check "$@"; fi
}

go_test_check() {
  if [ $lint_only = 1 ]; then drop_pending; else enqueue "$1" run_check go_test_failures "$@"; fi
}

jest_limit=${PRECHECK_JEST_TIMEOUT:-1800}
jest_cache=../.cache/jest

jest_failed_suites() {
  sed -E 's/\x1b\[[0-9;]*m//g' "$log" | awk -v limit=200 '
    function emit(text) {
      if (shown >= limit) { cut = 1; return }
      print text
      shown++
    }
    /^[[:space:]]*FAIL[[:space:]]/ {
      path = $2
      for (i = 2; i <= NF; i++) if ($i ~ /\.(test|spec)\.[cm]?[jt]sx?$/) { path = $i; break }
      capturing = !(path in seen)
      seen[path] = 1
      count = 0
      inconsole = 0
      if (capturing) emit("  " path)
      next
    }
    /^[[:space:]]*(PASS[[:space:]]|Summary of all failing tests)/ { capturing = 0; next }
    /^(Test Suites:|Tests:|Snapshots?:|Snapshot Summary|Time:|Ran all test suites)/ { capturing = 0; next }
    /^[[:space:]]*● Console$/ { inconsole = 1; next }
    /^[[:space:]]*● / { inconsole = 0 }
    capturing && !inconsole && NF > 0 && !/^[[:space:]]+at / && !/^[[:space:]]*>?[[:space:]]*[0-9]*[[:space:]]*\|/ && count < 6 {
      sub(/^[[:space:]]+/, "")
      emit("      " $0)
      count++
    }
    END { if (cut) print "  (list cut at " limit " lines; more suites failed than are shown)" }'
}

jest_failures() {
  if [ "$last_rc" = 124 ] || [ "$last_rc" = 137 ]; then
    echo "jest did not exit within ${jest_limit}s and was killed (raise PRECHECK_JEST_TIMEOUT if the suite is just slow)"
  fi
  if grep -qF 'JavaScript heap out of memory' "$log"; then
    echo "a jest worker ran out of memory (the V8 heap limit, about 2 GB on chudbox). Jest reports that kill as 'terminated by another process: signal=SIGTERM'; nothing outside jest sent it."
    echo "client/jest.config.js caps this with workerIdleMemoryLimit: rebase onto main if your branch lacks it. If it has it, one suite allocates more than the cap between checks: run the suites named below alone."
  fi
  local names suites
  names=$(sed -E 's/\x1b\[[0-9;]*m//g' "$log" | grep -E '^[[:space:]]*● ' | grep -vE '● Console$' | sed -E 's/^[[:space:]]+//' | awk '!seen[$0]++')
  suites=$(jest_failed_suites)
  if [ -n "$names" ]; then
    echo "failed tests:"
    echo "$names"
    sed -E 's/\x1b\[[0-9;]*m//g' "$log" | grep -E '^(Test Suites|Tests):'
    if [ -n "$suites" ]; then
      echo "failed suites (path, then the first lines of its error):"
      echo "$suites"
    fi
    echo "first failure:"
    sed -E 's/\x1b\[[0-9;]*m//g' "$log" | awk '
      /^[[:space:]]*● / { if (on) exit; if (!/● Console$/) on = 1 }
      on && /^[[:space:]]+at / { next }
      on { print; if (++n >= 25) exit }'
  else
    log_tail
  fi
}

jest_check() {
  if [ $lint_only = 1 ] || [ $fast = 1 ]; then drop_pending; return 0; fi
  local name=$1 dir=$2; shift 2
  if [ "${PRECHECK_JEST_IN_CI_JOB:-}" = 1 ] && touches '^client/'; then
    drop_pending
    say "SKIP  $name: the mobile-tests CI job runs the whole jest suite on every change under client/"
    return 0
  fi
  enqueue "$name" run_check jest_failures "$name" "$dir" "${heavy[@]}" timeout --kill-after=30 "$jest_limit" "$@"
}

need() { command -v "$1" >/dev/null 2>&1 || { drop_pending; say "SKIP  $2: $1 not installed"; missing=1; return 1; }; }

go_pin() {
  local go_version
  go_version=$(awk '/^go /{print $2; exit}' "$1/go.mod")
  export GOTOOLCHAIN="go$go_version"
}

go_ignored='(^|/)(testdata|vendor|[._][^/]*)/'

go_pkgs() {
  local m=$1 d
  printf '%s\n%s\n' "$changed" "$deleted" | grep -E "^$m/.*\.go$" | grep -vE "$go_ignored" | xargs -r -d '\n' -n1 dirname | sort -u \
    | sed "s#^$m#.#" | while read -r d; do
      [ -d "$m/$d" ] || continue
      (cd "$m" && go list "$d") >/dev/null 2>&1 && echo "$d"
    done
}

go_affected() {
  local m=$1 mod files
  mod=$(cd "$m" && go list -m) || return 1
  files=$(printf '%s\n%s\n' "$changed" "$deleted" | grep -E "^$m/" | sed "s#^$m/##")
  (cd "$m" && go list -f '{{.ImportPath}} {{join .Imports " "}} {{join .TestImports " "}} {{join .XTestImports " "}}' ./... 2>/dev/null) | awk -v files="$files" -v mod="$mod" '
    function rel(p) { return p == mod ? "." : substr(p, length(mod) + 2) }
    { for (i = 2; i <= NF; i++) importers[$i] = importers[$i] " " $1; byDir[rel($1)] = $1 }
    END {
      n = split(files, list, "\n")
      for (k = 1; k <= n; k++) {
        d = list[k]
        if (d == "") continue
        while (1) {
          if (d ~ /\//) sub(/\/[^\/]*$/, "", d); else d = "."
          if (d in byDir) { queue[++tail] = byDir[d]; break }
          if (d == ".") break
        }
      }
      for (head = 1; head <= tail; head++) {
        p = queue[head]
        if (p in seen) continue
        seen[p] = 1
        print p
        count = split(importers[p], who, " ")
        for (j = 1; j <= count; j++) queue[++tail] = who[j]
      }
    }'
}

if touches '^services/go-api/openapi\.json$|^services/go-api/scripts/genoverseertypes/|^services/go-api/internal/overseer/internal/adapters/goapi/wire\.generated\.go$' || [ $full = 1 ]; then
  go_pin services/go-api
  if [ -d services/go-api/scripts/genoverseertypes ] && need go "overseer wire types"; then
    reads services/go-api
    check "overseer wire types match the go-api spec (genoverseertypes --check)" services/go-api go run ./scripts/genoverseertypes --check openapi.json internal/overseer/internal/adapters/goapi/wire.generated.go
  fi
fi

if [ -f client/scripts/genWireTypes.ts ] && { touches '^services/go-api/openapi\.json$|^client/scripts/genWireTypes\.ts$|^client/src/shared/apiClient/core/wire\.generated\.ts$|^client/src/shared/failure/core/apiErrorCodes\.generated\.ts$|^client/package(-lock)?\.json$' || [ $full = 1 ]; }; then
  if need node "client wire types"; then
    if link_deps client; then
      reads client services/go-api/openapi.json
      check "client wire types match the go-api spec (genWireTypes --check)" client npm run --silent gen:wire:check
    else
      say "SKIP  client wire types: no node_modules here or in $main_tree"; missing=1
    fi
  fi
fi

if [ -f scripts/api-breaking-changes.sh ] && { touches '^services/go-api/openapi\.json$|^scripts/api-breaking-changes\.sh$' || [ $full = 1 ]; }; then
  go_pin services/go-api
  if need go "api breaking changes" && need jq "api breaking changes"; then
    test_check "go-api spec breaks nothing the base promised (api-breaking-changes.sh)" . bash scripts/api-breaking-changes.sh "$base"
  fi
fi

if touches '^services/go-api/'; then
  m=services/go-api
  go_pin $m
  if need go "go-api" && need golangci-lint "go-api lint"; then
    if [ $stage = commit ] || [ $full = 0 ]; then
      mapfile -t staged_go < <(grep -E "^$m/.*\.go\$" <<<"$changed" | grep -vE "$go_ignored" | sed "s#^$m/##")
      if [ ${#staged_go[@]} -gt 0 ]; then
        mapfile -t staged_pkgs < <(printf '%s\n' "${staged_go[@]}" | xargs -r -d '\n' -n1 dirname | sort -u | sed 's#^#./#')
        scoped_rev=$base
        check "go-api fast linters and format (changed packages)" $m env GOLANGCI_LINT_CACHE="$lint_cache" golangci-lint run --config .golangci.strict.yml --fast-only --new-from-rev="$scoped_rev" --allow-parallel-runners "${staged_pkgs[@]}"
        check "go-api no comments (changed files)" $m go run ./scripts/lintcomments --all "${staged_go[@]}"
        check "go-api no new vague names" $m go run ./scripts/lintnames "$base"
      fi
      if [ $stage = push ]; then
        if touches "^$m/.*\.go\$"; then
          reads $m; check "go-api module doors and imports: a module imports only itself and shared, nothing outside a module imports its inner packages, test support only from tests, no unused root export (lintdoors --exports)" $m go run ./scripts/lintdoors --exports .
          reads $m; check "go-api no inline duration literals: name each as a const or take it from config (lintdurations)" $m go run ./scripts/lintdurations internal
          reads $m; check "go-api no sleeping to wait in a test: wait on the event, a condition or a synctest bubble (lintsleeps)" $m go run ./scripts/lintsleeps .
        fi
        if touches "^$m/(.*\.go|migrations/.*\.sql)\$"; then
          reads $m; check "go-api table owners: only the module whose adapters/persistence repo files write a table writes it, every written table has one owner (lintarch)" $m go run ./scripts/lintarch .
        fi
        if touches "^$m/(.*\.go\$|README\.md\$|internal/)"; then
          reads $m; check "go-api module shape: root, door, layers, file map, setters, globals, names, README line 1, README size and names (lintdoors --shape)" $m go run ./scripts/lintdoors --shape .
        fi
        if touches "^$m/go\.(mod|sum)\$"; then
          reads $m; check "go-api go.mod and go.sum are tidy" $m go mod tidy -diff
        fi
        if touches "^$m/.*\.go\$|^$m/go\.(mod|sum)\$"; then
          reads $m; check "go-api vet (whole module, so an importer a change broke fails here)" $m "${heavy[@]}" go vet ./...
        fi
        if [ ${#staged_go[@]} -gt 0 ]; then
          reads $m; check "go-api strict linters (changed packages, every linter, as CI runs them)" $m "${heavy[@]}" env GOLANGCI_LINT_CACHE="$lint_cache" golangci-lint run --config .golangci.strict.yml --new-from-rev="$base" --allow-parallel-runners "${staged_pkgs[@]}"
        fi
        mapfile -t pkgs < <(go_pkgs $m)
        if [ ${#pkgs[@]} -gt 0 ]; then locks db; go_test_check "go-api tests (race, changed packages)" $m "${heavy[@]}" go test -race -shuffle=on -count=1 "${pkgs[@]}"; fi
        if touches "^$m/.*\.go\$"; then
          reads $m; check "go-api collaborators: no nil guard on a required one, no collaborator option (collabcheck)" $m go run ./cmd/collabcheck ./...
          reads $m scripts/ci/noop-reachable.sh; check "go-api every Noop constructor is used by production code" . bash scripts/ci/noop-reachable.sh
        fi
      fi
    else
      affected=()
      if [ "${PRECHECK_WHOLE_MODULE:-}" = 1 ] || touches "^$m/(go\.(mod|sum)|\.golangci[^/]*|_rules/.*|tools\.go)\$" || ! affected_out=$(go_affected $m); then
        whole_module=1
      else
        whole_module=0
        [ -n "$affected_out" ] && mapfile -t affected <<<"$affected_out"
      fi
      if touches "^$m/go\.(mod|sum)\$"; then
        reads $m; check "go-api go.mod and go.sum are tidy" $m go mod tidy -diff
      fi
      if [ $whole_module = 1 ]; then
        reads $m; check "go-api vet" $m "${heavy[@]}" go vet ./...
      elif [ ${#affected[@]} -gt 0 ]; then
        reads $m; check "go-api vet" $m "${heavy[@]}" go vet "${affected[@]}"
      fi
      if [ $whole_module = 1 ]; then
        reads $m; check "go-api strict linters (whole module)" $m "${heavy[@]}" env GOLANGCI_LINT_CACHE="$lint_cache" golangci-lint run --config .golangci.strict.yml --allow-serial-runners ./...
      elif [ ${#affected[@]} -gt 0 ]; then
        module_path=$(cd "$m" && go list -m)
        lint_dirs=()
        for pkg in "${affected[@]}"; do
          if [ "$pkg" = "$module_path" ]; then lint_dirs+=(.); else lint_dirs+=("./${pkg#"$module_path"/}"); fi
        done
        reads $m; check "go-api strict linters (changed packages and their importers)" $m "${heavy[@]}" env GOLANGCI_LINT_CACHE="$lint_cache" golangci-lint run --config .golangci.strict.yml --allow-serial-runners "${lint_dirs[@]}"
      fi
      reads $m; check "go-api no comments (whole tree)" $m go run ./scripts/lintcomments --all .
      check "history is whole, so the whole-tree checks see every file" . bash scripts/history-complete.sh
      check "go-api no vague names (whole tree)" $m go run ./scripts/lintnames "$(git rev-list --max-parents=0 HEAD | tail -n 1)"
      reads $m; check "go-api module doors and imports: a module imports only itself and shared, nothing outside a module imports its inner packages, test support only from tests, no unused root export (lintdoors --exports, whole tree)" $m go run ./scripts/lintdoors --exports .
      reads $m; check "go-api module shape: root, door, layers, file map, setters, globals, names, README line 1, README size and names (lintdoors --shape, whole tree)" $m go run ./scripts/lintdoors --shape .
      reads $m; check "go-api no inline duration literals: name each as a const or take it from config (lintdurations, whole tree)" $m go run ./scripts/lintdurations internal
      reads $m; check "go-api no sleeping to wait in a test: wait on the event, a condition or a synctest bubble (lintsleeps, whole tree)" $m go run ./scripts/lintsleeps .
      reads $m; check "go-api table owners: only the module whose adapters/persistence repo files write a table writes it, every written table has one owner (lintarch, whole tree)" $m go run ./scripts/lintarch .
      mapfile -t pkgs < <(go_pkgs $m)
      if [ $whole_module = 1 ]; then test_pkgs=(./...); else test_pkgs=("${affected[@]}"); fi
      if [ ${#pkgs[@]} -gt 0 ] && [ ${#test_pkgs[@]} -gt 0 ]; then locks db; go_test_check "go-api tests (race, changed packages and their importers)" $m "${heavy[@]}" "${db_env[@]}" go test -race -shuffle=on -count=1 "${test_pkgs[@]}"; fi
      if [ ${#pkgs[@]} -gt 0 ] && [ "${INTEGRATION:-}" != 1 ]; then
        say "SKIP  go-api mutation (changed lines): integration tests cover lines here, so it needs INTEGRATION=1 and a database; the backend-tests CI job runs it"
      elif [ ${#pkgs[@]} -gt 0 ] && need jq "go-api mutation"; then
        alone; locks db; test_check "go-api mutation (changed lines)" . "${heavy[@]}" bash scripts/ci/go-mutate.sh "$base" $m
      fi
      if [ $whole_module = 1 ] || grep -qE '(^| )[^ ]*/cmd/acquisitioneval( |$)' <<<"${affected[*]}"; then
        test_check "go-api acquisition selection gate" $m "${heavy[@]}" go run ./cmd/acquisitioneval -baseline ./cmd/acquisitioneval/baselines.json
      fi
      if need govulncheck "go-api govulncheck"; then reads @daily $m; check "go-api govulncheck" $m "${heavy[@]}" govulncheck ./...; fi
      reads $m scripts/ci/go-deadcode.sh; check "go-api deadcode" $m "${heavy[@]}" bash "$root/scripts/ci/go-deadcode.sh"
      reads $m; check "go-api collaborators: no nil guard on a required one, no collaborator option (collabcheck)" $m go run ./cmd/collabcheck ./...
      reads $m scripts/ci/noop-reachable.sh; check "go-api every Noop constructor is used by production code" . bash scripts/ci/noop-reachable.sh
    fi
  fi
fi

if [ $lint_only = 0 ] && [ -d services/go-api/_rules ] && { [ $full = 1 ] || touches '^services/go-api/(_rules/|.*/testdata/ruleguard/|\.golangci[^/]*$)|^scripts/ci/(ruleguard-selftest|golangci-cache)\.sh$'; } && need go "ruleguard self-test" && need golangci-lint "ruleguard self-test"; then
  go_pin services/go-api
  reads services/go-api scripts/ci/ruleguard-selftest.sh scripts/ci/golangci-cache.sh
  check "go-api every ruleguard rule flags its probe and passes its near miss (ruleguard-selftest)" . "${heavy[@]}" bash scripts/ci/ruleguard-selftest.sh
fi

if touches '^services/go-api/migrations/|^scripts/migration-prefixes\.sh$'; then
  check "go-api migration numbers are unique" . bash scripts/migration-prefixes.sh services/go-api/migrations "$base_ref"
fi

if touches '^client/src/features/|^services/go-api/internal/[^/]+/[^/]+\.go$|^scripts/feature-names\.sh$' || [ $full = 1 ]; then
  check "client feature folders are backend module names or device-only (feature-names)" . bash scripts/feature-names.sh
fi

if touches '^services/go-api/.*\.go$|^scripts/capability-probes\.sh$'; then
  check "go-api no type assertion probes for an optional capability" . bash scripts/capability-probes.sh
fi

if touches '\.sh$'; then
  check "no pipefail script pipes into grep -q" . bash scripts/pipefail-grep-q.sh
fi

if need go "secret scan" && need jq "secret scan"; then
  if [ $stage = commit ]; then
    check "secret scan (pending changes)" . bash "$root/scripts/ci/secret-scan.sh" --pending
  else
    check "secret scan (commits since base)" . bash "$root/scripts/ci/secret-scan.sh" "$base"
  fi
fi

if [ $stage = push ] && touches '(^|/)(go\.sum|pnpm-lock\.yaml|package-lock\.json)$' && need go "dependency scan"; then
  check "dependency scan (osv-scanner)" . bash "$root/scripts/ci/vuln-scan.sh" --osv
fi

run_each_listed_test=$'for t in "$@"; do [ -f "$t" ] || continue; bash "$t" || exit 1; done'
run_each_deploy_test=$'for t in deploy/__tests__/*.test.sh deploy/ops/__tests__/*.test.sh; do bash "$t" || exit 1; done'
run_each_client_deploy_test=$'for t in deploy/__tests__/*.test.sh; do bash "$t" || exit 1; done'
run_each_guardrail_test=$'for t in scripts/__tests__/*.test.sh; do bash "$t" || exit 1; done'
build_dashboard_within_budget=$'out=$(mktemp -d) && npx tsc --noEmit && npx vite build --outDir "$out" --emptyOutDir >/dev/null && node scripts/size.mjs "$out"; rc=$?; rm -rf "$out"; exit $rc'
run_mobile_script_tests=$'files=$(git ls-files "scripts/__tests__/*.test.mjs" "eslint/rules/__tests__/*.test.js"); [ -z "$files" ] || node --test $files'

mapfile -t script_tests < <(grep -E '^scripts/(ci/)?(__tests__/)?[a-z0-9-]+(\.test)?\.(sh|mjs)$' <<<"$changed" | grep -vE '/(precheck|test-home)(\.test)?\.(sh|mjs)$' | sed -E 's#^(scripts/(ci/)?)(__tests__/)?([a-z0-9-]+)(\.test)?\.(sh|mjs)$#\1__tests__/\4.test.sh#' | sort -u)
if touches '^client/(stryker\.config\.json|jest\.mutate\.config\.js)$'; then
  mapfile -t script_tests < <(printf '%s\n' "${script_tests[@]}" scripts/ci/__tests__/client-mutate.test.sh | sort -u)
fi
if touches '^scripts/(__tests__/(precheck|acq-debug|temp-cleanup)\.test\.sh|ci/deploy-web-smoke\.sh)$'; then
  mapfile -t script_tests < <(printf '%s\n' "${script_tests[@]}" scripts/__tests__/temp-cleanup.test.sh | sort -u)
fi
if touches '^(services/go-api/deploy/Caddyfile|\.gitea/workflows/deploy-web\.yml)$'; then
  mapfile -t script_tests < <(printf '%s\n' "${script_tests[@]}" scripts/ci/__tests__/deploy-web-hosts-check.test.sh | sort -u)
fi
while IFS= read -r skill_scripts; do
  [ -n "$skill_scripts" ] || continue
  mapfile -t script_tests < <(printf '%s\n' "${script_tests[@]}" "$skill_scripts"__tests__/*.test.sh | sort -u)
done < <(grep -oE '^\.claude/skills/[a-z0-9-]+/scripts/' <<<"$changed" | sort -u)
if [ ${#script_tests[@]} -gt 0 ] && [ $lint_only = 0 ] && [ $fast = 0 ] && ! link_deps .; then
  say "SKIP  repo script self-tests: no root node_modules here or in $main_tree"; missing=1
elif [ ${#script_tests[@]} -gt 0 ]; then
  ci_test_check "repo script self-tests" . bash -c "$run_each_listed_test" _ "${script_tests[@]}"
fi

if touches '\.sh$|^scripts/duckdns$|^\.husky/'; then
  run_check_or_skip "shellcheck on every tracked shell script" . bash scripts/ci/shellcheck.sh
fi

if touches '^services/go-api/(deploy|migrations)/' && need docker "go-api deploy self-tests"; then
  locks docker; test_check "go-api deploy self-tests" services/go-api bash -c "$run_each_deploy_test"
fi

if touches '^services/go-api/(migrations/|scripts/migration-safety\.sh$)'; then
  check "go-api migration safety" services/go-api bash scripts/migration-safety.sh
fi

if touches '^client/deploy/'; then
  test_check "client deploy self-tests" client bash -c "$run_each_client_deploy_test"
fi

if touches '^services/go-api/scripts/|^scripts/ci/go-tools\.sh$'; then
  test_check "go-api guardrail script self-tests" services/go-api bash -c "$run_each_guardrail_test"
fi

if touches '^scripts/uptime/'; then
  test_check "uptime probe self-tests" . sh -c 'bash scripts/uptime/__tests__/journey.test.sh && bash scripts/uptime/__tests__/check.test.sh'
fi

if touches '^services/supabase/'; then
  test_check "supabase auth config self-tests" . bash services/supabase/__tests__/supabase-auth.test.sh
fi

if touches '^(docs/features/[^/]+/notes\.md|services/go-api/internal/app/)' && need go "capability notes" && ! { [ $lint_only = 0 ] && [[ " ${pkgs[*]:-} " == *" ./internal/app/internal/wiring "* ]]; }; then
  go_pin services/go-api
  locks db; go_test_check "capability notes name mounted routes" services/go-api "${heavy[@]}" go test -count=1 ./internal/app/internal/wiring -run TestCapabilityNotes_NameMountedRoutes
fi

if touches '^apps/dashboard/'; then
  m=apps/dashboard
  if need npm "dashboard"; then
    if link_deps $m; then
      check "dashboard typecheck" $m "${heavy[@]}" npm run --silent typecheck
      check "dashboard lint" $m "${heavy[@]}" npm run --silent lint
      ci_test_check "dashboard test" $m "${heavy[@]}" npm run --silent test
      check "dashboard build and bundle budget" $m "${heavy[@]}" sh -c "$build_dashboard_within_budget"
    else
      say "SKIP  dashboard: no node_modules here or in $main_tree"; missing=1
    fi
  fi
fi

if [ $lint_only = 0 ] && { touches '^(services/go-api/internal/(shared/events/|search/internal/domain/events\.go))' || { touches '^services/go-api/' && [ -d client/src ]; }; } && need npx "mobile contract tests"; then
  if link_deps client; then
    jest_check "mobile contract tests (go-api changed)" client npx jest --ci --forceExit --watchman=false --testTimeout=30000 --cacheDirectory "$jest_cache" '(\.contract|Contract)\.test\.tsx?$'
  else
    say "SKIP  mobile contract tests: no node_modules here or in $main_tree"; missing=1
  fi
fi

if touches '^client/'; then
  m=client
  if need npx "mobile" && link_deps $m; then
    mapfile -t src < <(grep -E '^client/src/.*\.(ts|tsx)$' <<<"$changed" | sed 's#^client/##')
    mapfile -t linted < <(grep -E '^client/.*\.(ts|tsx|js|jsx|mjs|cjs)$' <<<"$changed" | sed 's#^client/##')
    if [ $stage = commit ]; then
      [ ${#linted[@]} -gt 0 ] && check "mobile lint (pending files, no type info)" $m env ESLINT_WITHOUT_TYPES=1 npx eslint "${linted[@]}"
      check "mobile mechanical style (pending lines, no type info)" $m env ESLINT_WITHOUT_TYPES=1 node scripts/lint-changed-lines.mjs "$base"
    else
      reads client; check "mobile typecheck" $m "${heavy[@]}" npx tsc --noEmit
      if [ ${#linted[@]} -gt 0 ]; then reads client; check "mobile lint (changed files)" $m "${heavy[@]}" npx eslint "${linted[@]}"; fi
      reads client; check "mobile mechanical style (changed lines)" $m node scripts/lint-changed-lines.mjs "$base"
    fi
    reads client; check "mobile prettier (changed files)" $m node scripts/prettier-changed.mjs "$base"
    reads client; ci_test_check "mobile script and rule tests" $m bash -c "$run_mobile_script_tests"
    if touches '^client/eslint'; then reads client; ci_test_check "mobile eslint config tests" $m "${heavy[@]}" node --test eslint.config.test.js; fi
    if touches '^client/jest\.config'; then reads client; ci_test_check "mobile jest config tests" $m "${heavy[@]}" node --test jest.config.test.js; fi
    jest_check "mobile doctor config test (reads the whole client tree)" $m npx jest --ci --forceExit --watchman=false --testTimeout=30000 --cacheDirectory "$jest_cache" __tests__/doctor.config.test.ts
    if [ ${#src[@]} -gt 0 ]; then jest_check "mobile tests (related)" $m npx jest --ci --passWithNoTests --forceExit --watchman=false --testTimeout=30000 --cacheDirectory "$jest_cache" --findRelatedTests "${src[@]}"; fi
    reads client; test_check "mobile fallow" $m npm run --silent fallow
    reads client; test_check "mobile boundaries and duplication (changed files)" $m "${heavy[@]}" node scripts/fallow-changed.mjs "$base"
    if [ ${#src[@]} -gt 0 ] && { [ "${CLIENT_MUTATE_RUNS_ELSEWHERE:-}" = 1 ] || [ $fast = 1 ]; }; then
      say "SKIP  mobile mutation (changed lines): the mobile-mutation CI job runs it"
    elif [ ${#src[@]} -gt 0 ] && need jq "mobile mutation"; then
      alone; test_check "mobile mutation (changed lines)" . "${heavy[@]}" bash scripts/ci/client-mutate.sh "$base"
    fi
    reads client; test_check "mobile react-doctor" $m "${heavy[@]}" npm run --silent react-doctor
  elif [ -n "$(command -v npx)" ]; then
    say "SKIP  mobile: no node_modules here or in $main_tree"; missing=1
  fi
fi

if touches '(_test\.go|\.(test|spec)\.[cm]?[jt]sx?)$|^scripts/test-home' && need node "test-home"; then
  run_check_or_skip "test files live with their unit" . node scripts/test-home.mjs "$base"
  if touches '^scripts/test-home'; then
    test_check "test-home regression suite" . bash scripts/test-home.test.sh
  fi
  if [ -f "$HOME/.claude/bin/vendor-test-home.sh" ]; then
    check "test-home in step with ~/.claude/bin" . bash "$HOME/.claude/bin/vendor-test-home.sh" "$root" --check
  fi
fi

if [ "$full" = 1 ] && [ $fast = 0 ] && [ $stage != commit ] && need node "test-home whole tree"; then
  reads .; check "go-api test files live with their unit (whole tree)" . bash scripts/test-home-tree.sh services/go-api
fi

if touches '^scripts/(__tests__/)?precheck(\.test)?\.sh$'; then
  reads scripts; ci_test_check "precheck self-tests" . bash scripts/__tests__/precheck.test.sh
fi

workflow_files='^(\.github|\.gitea)/|^scripts/(ci/|gate-parity\.mjs|precheck\.sh$)'

if [ -f scripts/gate-parity.mjs ] && { [ $stage = push ] || touches "$workflow_files"; } && need node "gate parity" && link_deps .; then
  check "gate parity with main" . node scripts/gate-parity.mjs
fi

if [ -f scripts/ci/pr-ci-dupes.mjs ] && { [ $stage = push ] || touches "$workflow_files"; } && need node "duplicate PR CI work" && link_deps .; then
  check "no duplicate PR CI work" . node scripts/ci/pr-ci-dupes.mjs
fi

if [ -d services/go-api/scripts/nocomments ] && need go "nocomments"; then
  go_pin services/go-api
  if [ $stage = commit ]; then
    check "no comments (pending changes)" services/go-api go run ./scripts/nocomments diff "$base"
  else
    reads .; check "no comments (whole tree)" services/go-api go run ./scripts/nocomments check ../..
  fi
fi

drain
finished=1
[ $cache_on = 0 ] || find "$cache_dir" -maxdepth 1 -type f -mtime +"$cache_days" -delete 2>/dev/null
if [ $failed = 1 ]; then
  rerun_flag=
  if [ $fast = 1 ]; then
    rerun_flag='--fast '
  elif [ $full = 1 ]; then
    rerun_flag='--full '
  fi
  echo "precheck: red. Fix the FAIL lines, then rerun: bash scripts/precheck.sh $rerun_flag$base_ref"
  printf '%s\n' "${fail_summaries[@]}"
  exit 1
fi
[ $missing = 1 ] && { echo "precheck: incomplete, see SKIP lines"; exit 3; }
[ $lint_only = 1 ] && { echo "precheck: lint green, tests left to CI"; exit 0; }
fast_note=
[ $fast = 1 ] && fast_note=" (fast: test suites left to CI)"
if [ -n "$result_key" ]; then
  { mkdir -p "$result_dir" && date -u +"green at %Y-%m-%dT%H:%M:%SZ" >"$result_dir/$result_key"; } \
    || echo "precheck: could not record this green run in $result_dir, so the next push will rerun it"
fi
echo "precheck: green$fast_note"
