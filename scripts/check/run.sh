#!/usr/bin/env bash
set -uo pipefail
usage="usage: run.sh commit|push|ci [--no-cache] [--shard I/N] [BASE_REF]   with --shard, only the I-th of N balanced groups of the checks (weights in scripts/check/timings keyed by check id, 10 when unlisted), so N jobs together run every check once; runs every check that scripts/check/check-files.sh lists (scripts/check/checks/, apps/*/checks/, packages/*/checks/) whose tiers name the tier, up to one per CPU at once, each one's output shown whole in file order; a check whose inputs are unchanged since it last passed is served from the cache (--no-cache reruns it); exit 0 green, 1 red, 2 usage, 3 a check could not run"
[ $# -ge 1 ] || { echo "$usage" >&2; exit 2; }
tier=$1
shift
case $tier in commit | push | ci) ;; *) echo "$usage" >&2; exit 2 ;; esac
use_cache=1
shard=
list_reqs=0
while [ $# -gt 0 ]; do
  case "$1" in
    --no-cache) use_cache=0; shift ;;
    --list-requirements) list_reqs=1; shift ;;
    --shard)
      [ $# -ge 2 ] || { echo "$usage" >&2; exit 2; }
      shard=$2
      shift 2
      ;;
    -*) echo "$usage" >&2; exit 2 ;;
    *) break ;;
  esac
done
[ $# -le 1 ] || { echo "$usage" >&2; exit 2; }
shard_index=0
shard_count=0
if [ -n "$shard" ]; then
  [[ $shard =~ ^([1-9][0-9]*)/([1-9][0-9]*)$ ]] || { echo "run: --shard wants I/N such as 2/4, got $shard" >&2; exit 2; }
  shard_index=${BASH_REMATCH[1]}
  shard_count=${BASH_REMATCH[2]}
  [ "$shard_index" -le "$shard_count" ] || { echo "run: --shard $shard has a shard number above the count" >&2; exit 2; }
fi

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd) || exit 3
root=$(git rev-parse --show-toplevel) || exit 3
cd "$root" || exit 3
export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=diff.renameLimit GIT_CONFIG_VALUE_0=20000
export GOFLAGS=-mod=readonly
PATH="$PATH:$(go env GOPATH 2>/dev/null)/bin"

default_base_ref() {
  if [ "$tier" = ci ]; then echo origin/main; return; fi
  git remote get-url gitea >/dev/null 2>&1 && git rev-parse --verify --quiet gitea/main >/dev/null && echo gitea/main || echo origin/main
}

if [ "$tier" = commit ]; then
  base_ref=HEAD
  base=$(git rev-parse --verify --quiet HEAD) || { echo "run: no HEAD commit to compare the staged changes with"; exit 3; }
elif [ "$tier" = ci ] && [ "${GITHUB_REF:-}" = refs/heads/main ] && [ $# = 0 ]; then
  before=${BEFORE:-}
  if [ -n "${before//0/}" ] && git rev-parse --verify --quiet "$before^{commit}" >/dev/null; then
    base_ref=$before
  else
    base_ref=$(git rev-parse --verify --quiet HEAD~1) || { echo "run: there is no commit before this push to main, so nothing was checked"; exit 2; }
  fi
  base=$(git merge-base "$base_ref" HEAD) || exit 3
else
  base_ref=${1:-$(default_base_ref)}
  base=$(git merge-base "$base_ref" HEAD) || { echo "run: no merge base with $base_ref. Fetch it with: git fetch ${base_ref%%/*} ${base_ref#*/}"; exit 3; }
fi
export CHECK_ROOT=$root CHECK_TIER=$tier CHECK_BASE=$base CHECK_BASE_REF=$base_ref

shared_by_checks=(scripts/check/run.sh scripts/check/lib.sh scripts/check/ci-precheck.sh scripts/check/affected-tests.sh scripts/check/vitest-affected.sh scripts/check/go-tool.sh scripts/check/mise-run.sh scripts/check/check-files.sh apps/api/scripts/affected-packages.sh scripts/runner .github/workflows/pr-checks.yml)
changed_files=()
runs_everything=
if [ "${GITHUB_REF:-}" = refs/heads/main ]; then
  runs_everything="main runs everything"
elif shared_changed=$(git diff --name-only "$base" -- "${shared_by_checks[@]}"); then
  [ -z "$shared_changed" ] || runs_everything="${shared_changed%%$'\n'*} changed, and it decides how checks run"
  mapfile -t changed_files < <(git -c core.quotePath=false diff --name-only --no-renames "$base")
else
  runs_everything="git diff against $base failed, so the change is unknown"
fi

changed_file_of() {
  local file=${1#"$root"/} changed text
  text=$(<"$1")
  for changed in ${changed_files[@]+"${changed_files[@]}"}; do
    if [ "$changed" = "$file" ] || [[ $text == *"$changed"* || $text == *"${changed#"${file%/checks/*}/"}"* ]]; then
      echo "$changed"
      return 0
    fi
  done
}

budget=$(awk -v tier="$tier" '$1 == tier { print $2 }' "$here/budgets")
case $budget in '' | *[!0-9]*) echo "run: scripts/check/budgets has no whole-seconds budget for the $tier tier"; exit 3 ;; esac

cpus=$(nproc 2>/dev/null || echo 1)
jobs_max=${CHECK_JOBS:-$cpus}
case $jobs_max in '' | *[!0-9]*) jobs_max=$cpus ;; esac
{ [ "$jobs_max" -ge 1 ] && [ "$jobs_max" -le "$cpus" ]; } || jobs_max=$cpus
command -v flock >/dev/null 2>&1 || jobs_max=1

cache_dir=${CHECK_CACHE_DIR:-${HOME:-/nonexistent}/.cache/altune-check}
cache_days=14
cache_on=$use_cache
[ "${CHECK_NO_CACHE:-}" != 1 ] || cache_on=0
failure_log=$cache_dir/failures.tsv

work=$(mktemp -d) || exit 3
failed=0
missing=0
fail_summaries=()
current_step=start
finished=0
abort_rc=
job_name=()
job_pid=()
job_done=()
next_flush=0
running=0

record_fail() {
  local name=$1 rc=$2 text=$3 first
  first=$(printf '%s\n' "$text" | sed -E 's/\x1b\[[0-9;]*m//g' | grep -v '^[[:space:]]*$' | head -n 3 | sed 's/^[[:space:]]*/    /')
  [ -n "$first" ] || first="    (no output; exit $rc)"
  fail_summaries+=("FAIL $name (exit $rc):"$'\n'"$first")
}

announce_abort() {
  local rc=${abort_rc:-$?}
  [ $finished = 1 ] && return
  [ "$rc" = 0 ] && return
  echo "run: stopped early with exit $rc during: $current_step"
  [ ${#fail_summaries[@]} -eq 0 ] || printf '%s\n' "${fail_summaries[@]}"
  echo "FAIL run itself (exit $rc): died during $current_step"
}

stop_tree() {
  local child
  for child in $(ps -o pid= --ppid "$1" 2>/dev/null); do stop_tree "$child"; done
  kill "$1" 2>/dev/null || true
}

stop_jobs() {
  local i unfinished=()
  for ((i = next_flush; i < ${#job_pid[@]}; i++)); do
    if [ -n "${job_done[$i]:-}" ]; then
      cat "$work/$i.out"
    else
      unfinished+=("${job_name[$i]}")
      ! kill -0 "${job_pid[$i]}" 2>/dev/null || stop_tree "${job_pid[$i]}"
    fi
  done
  [ ${#unfinished[@]} -eq 0 ] || printf 'still running when stopped: %s\n' "${unfinished[@]}"
  rm -rf "$work"
}

stop_everything() {
  local exit_rc=$?
  stop_jobs
  abort_rc=${abort_rc:-$exit_rc}
  announce_abort
}

trap stop_everything EXIT
trap 'abort_rc=129; exit 129' HUP
trap 'abort_rc=130; exit 130' INT
trap 'abort_rc=143; exit 143' TERM

cache_toolchain=
if [ $cache_on = 1 ]; then
  mkdir -p "$cache_dir" 2>/dev/null || cache_on=0
fi
if [ $cache_on = 1 ]; then
  export CHECK_CACHE_DIR=$cache_dir
  git status --porcelain=v1 --no-renames -uall -z >"$work/dirty"
  cache_toolchain=$( { go version; golangci-lint --version; node --version; jq --version; } 2>/dev/null)
fi

cache_dirty() {
  local p=$1 entry
  while IFS= read -r -d '' entry; do
    entry=${entry:3}
    if [ "$p" = . ] || [ "$entry" = "$p" ] || [[ $entry == "$p"/* ]]; then return 0; fi
  done <"$work/dirty"
  return 1
}

shell_fingerprint() {
  local set entry
  set=$({ git ls-files -z -- '*.sh'; git grep -lzIE '^#!.*sh' HEAD -- . | sed -z 's/^HEAD://'; } | tr '\0' '\n' | sort -u)
  while IFS= read -r -d '' entry; do
    entry=${entry:3}
    case $entry in *.sh) return 1 ;; esac
    grep -qxF -- "$entry" <<<"$set" && return 1
  done <"$work/dirty"
  tr '\n' '\0' <<<"$set" | xargs -0 git ls-tree -r HEAD -- | sha256sum | cut -d' ' -f1
}

cache_key() {
  local file=$1 p fp parts=()
  [ $cache_on = 1 ] && [ -n "$inputs" ] || return 1
  for p in $inputs; do
    case $p in
      @daily) parts+=("day=$(date -u +%F)"); continue ;;
      @head) [ ! -s "$work/dirty" ] || return 1; parts+=("head=$(git rev-parse --verify --quiet HEAD)"); continue ;;
      @shell) fp=$(shell_fingerprint) || return 1; parts+=("shell=$fp"); continue ;;
    esac
    if cache_dirty "$p"; then return 1; fi
    if [ "$p" = . ]; then fp=$(git rev-parse --verify --quiet 'HEAD^{tree}') || return 1; else fp=$(git rev-parse --verify --quiet "HEAD:$p") || return 1; fi
    parts+=("$p=$fp")
  done
  [ -z "$base_key" ] || parts+=("base=$base" "baseref=$(git rev-parse --verify --quiet "$base_ref")")
  [ "${2:-}" != affected ] || parts+=("affected since=$base")
  { printf '%s\n' "v1" "$(git hash-object "$file")" "$(git hash-object "$here/lib.sh")" "${parts[@]}" "$cache_toolchain"; } | sha256sum | cut -d' ' -f1
}

cache_hit() {
  [ -f "$cache_dir/$1" ] && [ -z "$(find "$cache_dir/$1" -mtime +"$cache_days" 2>/dev/null)" ]
}

cache_store() {
  local tmp="$cache_dir/.$1.$$"
  { date -u +"passed at %Y-%m-%dT%H:%M:%SZ" >"$tmp" && mv -f "$tmp" "$cache_dir/$1"; } 2>/dev/null \
    || { rm -f "$tmp"; echo "run: could not record the pass in $cache_dir, so this check reruns next time"; }
}

log_tail() {
  local log=$1 total tail_lines=60 max_marked=40
  total=$(awk 'END { print NR }' "$log")
  awk -v last=$((total - tail_lines)) -v cap="$max_marked" '
    NR > last { exit }
    /✘|error:|failed|Fatal error|signal|FAIL/ { print; if (++n == cap) exit }
  ' "$log"
  tail -n "$tail_lines" "$log"
}

run_job() {
  local id=$1 file=$2 key=$3 locks_wanted=$4 name=$5 res lockfd start rc secs log
  log=$work/$id.log
  failed=0
  missing=0
  fail_summaries=()
  for res in $locks_wanted; do
    exec {lockfd}>"$work/lock.$res"
    flock "$lockfd"
  done
  if [ -n "$key" ] && cache_hit "$key"; then
    echo "ok    $name (cached: its inputs are unchanged since it last passed)"
    printf '0' >"$work/$id.failed"
    return
  fi
  start=$SECONDS
  bash "$file" >"$log" 2>&1
  rc=$?
  secs=$((SECONDS - start))
  printf '%s\t%s\n' "$secs" "$name" >"$work/$id.secs"
  case $rc in
    0)
      echo "ok    $name (${secs}s)"
      sed -n 's/^selected: /      selected: /p' "$log"
      [ -z "$key" ] || cache_store "$key"
      ;;
    3)
      echo "SKIP  $name: could not run"
      log_tail "$log" | sed 's/^/      /'
      missing=1
      ;;
    *)
      echo "FAIL  $name   (${secs}s, exit $rc: CHECK_ROOT=$root${CHECK_PROJECT:+ CHECK_PROJECT=$CHECK_PROJECT} bash ${file#"$root"/})"
      log_tail "$log" | sed 's/^/      /'
      record_fail "$name" "$rc" "$(log_tail "$log")"
      { mkdir -p "$cache_dir" && printf '%s\t%s\t%s\n' "$(date -u +%FT%TZ)" "$tier" "$name" >>"$failure_log"; } 2>/dev/null \
        || echo "run: could not record this failure in $failure_log, so it is not counted"
      failed=1
      ;;
  esac
  [ ${#fail_summaries[@]} -eq 0 ] || printf '%s\0' "${fail_summaries[@]}" >"$work/$id.summaries"
  [ "$missing" = 0 ] || : >"$work/$id.missing"
  printf '%s' "$failed" >"$work/$id.failed"
}

flush_ready() {
  local id summary
  while [ "$next_flush" -lt "${#job_pid[@]}" ] && [ -n "${job_done[$next_flush]:-}" ]; do
    id=$next_flush
    cat "$work/$id.out"
    if [ ! -f "$work/$id.failed" ]; then
      failed=1
      echo "FAIL  ${job_name[$id]} ended before it finished"
      record_fail "${job_name[$id]}" 1 "it ended before it finished"
    else
      [ "$(cat "$work/$id.failed")" = 1 ] && failed=1
      [ ! -f "$work/$id.missing" ] || missing=1
      if [ -f "$work/$id.summaries" ]; then
        while IFS= read -r -d '' summary; do fail_summaries+=("$summary"); done <"$work/$id.summaries"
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
  [ ${#names[@]} -gt 0 ] || { current_step="between checks"; return; }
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

say() {
  local id=${#job_pid[@]}
  job_name[id]=note
  job_pid[id]=0
  job_done[id]=1
  printf '%s\n' "$*" >"$work/$id.out"
  printf '0' >"$work/$id.failed"
  flush_ready
}

declare -A deps_env=() deps_rc=()
link_deps() {
  if [ -z "${deps_rc[$1]:-}" ]; then
    deps_rc[$1]=0
    deps_env[$1]=$(bash "$root/scripts/runner/worktree-deps.sh" "$1") || deps_rc[$1]=1
  fi
  [ "${deps_rc[$1]}" = 0 ] || return 1
  eval "${deps_env[$1]}"
}

enqueue() {
  local file=$1 key locks_sorted id changed
  key=$(cache_key "$file") || key=
  CHECK_AFFECTED_SINCE=all
  CHECK_AFFECTED_WHY=$runs_everything
  if [ -n "$narrowed" ] && [ -z "$runs_everything" ]; then
    changed=$(changed_file_of "$file")
    if [ -n "$changed" ]; then
      CHECK_AFFECTED_WHY="$changed changed, and this check runs it"
    elif [ -z "$key" ] || ! cache_hit "$key"; then
      CHECK_AFFECTED_SINCE=$base
      [ -z "$key" ] || key=$(cache_key "$file" affected) || key=
    fi
  fi
  export CHECK_AFFECTED_SINCE CHECK_AFFECTED_WHY
  locks_sorted=$(tr ' ' '\n' <<<"$locks" | sort -u | tr '\n' ' ')
  if [ -n "$alone" ]; then drain; fi
  while [ $running -ge "$jobs_max" ]; do reap_one; done
  id=${#job_pid[@]}
  job_name[id]=$name
  run_job "$id" "$file" "$key" "$locks_sorted" "$name" >"$work/$id.out" 2>&1 &
  job_pid[id]=$!
  running=$((running + 1))
  if [ -n "$alone" ]; then drain; fi
}

check_list=$(bash "$here/check-files.sh" "$root") || { echo "run: could not list the checks"; exit 3; }
mapfile -t check_rows <<<"$check_list"

declare -A shard_keep=()
if [ "$shard_count" -gt 0 ]; then
  shard_load=()
  for ((i = 0; i < shard_count; i++)); do shard_load[i]=0; done
  while read -r weight file; do
    pick=0
    for ((i = 1; i < shard_count; i++)); do
      [ "${shard_load[i]}" -ge "${shard_load[pick]}" ] || pick=$i
    done
    shard_load[pick]=$((shard_load[pick] + weight))
    [ "$pick" != $((shard_index - 1)) ] || shard_keep[$file]=1
  done < <(
    for row in "${check_rows[@]}"; do
      id=${row%%$'\t'*}
      file=$root/${row#*$'\t'}
      file_tiers=$(sed -n 's/^export tiers="\(.*\)"$/\1/p' "$file")
      [[ " $file_tiers " == *" $tier "* ]] || continue
      weight=$(awk -v key="$id" '$1 == key { print $2 }' "$here/timings" 2>/dev/null)
      case $weight in '' | *[!0-9]*) weight=10 ;; esac
      printf '%s %s\n' "$weight" "$file"
    done | sort -k1,1nr -k2,2
  )
  if [ "$list_reqs" = 0 ]; then
    echo "run: shard $shard_index of $shard_count, ${#shard_keep[@]} checks"
  fi
fi

if [ "$list_reqs" = 1 ]; then
  finished=1
  for row in "${check_rows[@]}"; do
    id=${row%%$'\t'*}
    file=$root/${row#*$'\t'}
    name='' tiers='' inputs='' needs='' locks='' deps='' base_key='' alone=''
    eval "$(grep -E '^export (name|tiers|inputs|needs|locks|deps|base_key|alone)=' "$file")"
    [[ " $tiers " == *" $tier "* ]] || continue
    [ "$shard_count" = 0 ] || [ -n "${shard_keep[$file]:-}" ] || continue
    printf 'check:%s\n' "$id"
    for tool in $needs; do printf 'needs:%s\n' "$tool"; done
    for dir in $deps; do printf 'deps:%s\n' "$dir"; done
  done | sort -u
  exit 0
fi

selected=0
for row in "${check_rows[@]}"; do
  file=$root/${row#*$'\t'}
  name='' tiers='' inputs='' needs='' locks='' deps='' base_key='' alone='' narrowed=''
  eval "$(grep -E '^export (name|tiers|inputs|needs|locks|deps|base_key|alone|narrowed)=' "$file")"
  if [ -z "$name" ] || [ -z "$tiers" ]; then
    say "FAIL  ${file#"$root"/}: the header must set name= and tiers="
    failed=1
    continue
  fi
  [[ " $tiers " == *" $tier "* ]] || continue
  [ "$shard_count" = 0 ] || [ -n "${shard_keep[$file]:-}" ] || continue
  selected=$((selected + 1))
  skip=
  for tool in $needs; do
    command -v "$tool" >/dev/null 2>&1 || { skip="$tool not installed"; break; }
  done
  if [ -z "$skip" ]; then
    for dir in $deps; do
      link_deps "$dir" || { skip="no node_modules in $dir here or in the main checkout"; break; }
    done
  fi
  if [ -n "$skip" ]; then
    say "SKIP  $name: $skip"
    missing=1
    continue
  fi
  case ${row#*$'\t'} in
    scripts/*) CHECK_PROJECT= ;;
    *) CHECK_PROJECT=${row#*$'\t'}; CHECK_PROJECT=${CHECK_PROJECT%/checks/*} ;;
  esac
  export CHECK_PROJECT
  enqueue "$file"
done

drain
finished=1
[ $cache_on = 0 ] || find "$cache_dir" -maxdepth 1 -type f -mtime +"$cache_days" -delete 2>/dev/null
if [ $failed = 1 ]; then
  echo "run: red. Fix the FAIL lines, then rerun: bash scripts/check/run.sh $tier${shard:+ --shard $shard}${base_ref:+ $base_ref}"
  printf '%s\n' "${fail_summaries[@]}"
  exit 1
fi
[ $missing = 1 ] && { echo "run: incomplete, see SKIP lines"; exit 3; }
echo "run: $tier green, $selected checks in ${SECONDS}s (budget ${budget}s)"
if [ "$SECONDS" -gt "$budget" ]; then
  echo "run: OVER BUDGET: the $tier tier took ${SECONDS}s and its budget is ${budget}s (scripts/check/budgets). Make the slowest check faster or move it to a slower tier (its tiers= line in its checks/ folder). When one shard ran far longer than the others, the weights in scripts/check/timings are stale: refresh them with scripts/check/timings-from-log.sh from the logs of recent runs. The slowest this run:"
  cat "$work"/*.secs 2>/dev/null | sort -t "$(printf '\t')" -k1,1nr | head -n 3 | awk -F '\t' '{ printf "  %ss  %s\n", $1, $2 }'
  [ "${CHECK_BUDGET:-}" != enforce ] || exit 1
fi
