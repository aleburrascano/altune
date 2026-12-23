#!/usr/bin/env bash
set -uo pipefail

usage="usage: bash scripts/check/check-file.sh [--tier edit|commit] <path>...
       bash scripts/check/check-file.sh [--tier edit|commit] --files-from <list-file>   one path per line, for lists too long for argv
Runs this repo's per-file checks on changed files, each tool once over all the files it applies to.
--tier edit (the default, what the editor hook runs after every edit; budget 1 second): gofumpt format (golangci-lint fmt) per Go module, failing a new file that is unformatted or a file that was formatted at HEAD and no longer is, lintnames, lintcomments, biome format per JS project, ast-grep, and biome lint on dashboard files.
--tier commit (what the commit tier runs on the staged files): the edit checks plus the strict golangci-lint on lines changed since HEAD (or go vet in a module with no strict config) and eslint per JS project.
Exit 0: clean, or nothing to check for these files (no output).
Exit 1: a file fails a check (findings on stderr, naming the files).
Exit 2: usage error, a missing file, or a file outside this checkout.
Exit 3: a check could not run because a tool or dependency is missing (stderr says which).
Each run past the argument checks appends one line to \$CHECK_FILE_TIME_LOG (default ~/.cache/altune-check/check-file-times.tsv): start epoch, tier, seconds, exit code, file count. About one run in 256 (\$CHECK_FILE_TIME_LOG_TRIM_EVERY) cuts a log past 20000 lines to its last 10000. Read the trend with: awk -F'\t' '\$2 == \"edit\"' <log> | sort -t\$'\t' -k3,3n"

started=$EPOCHREALTIME
tier=edit
if [ "${1:-}" = --tier ]; then
  case ${2:-} in
    edit | commit) tier=$2 ;;
    *) echo "$usage" >&2; exit 2 ;;
  esac
  shift 2
fi

paths=()
if [ "${1:-}" = --files-from ]; then
  { [ $# -eq 2 ] && [ -f "$2" ]; } || { echo "$usage" >&2; exit 2; }
  mapfile -t paths <"$2"
else
  paths=("$@")
fi
[ ${#paths[@]} -ge 1 ] || { echo "$usage" >&2; exit 2; }

missing_file=0
for path in "${paths[@]}"; do
  [ -n "$path" ] || { echo "$usage" >&2; exit 2; }
  [ -f "$path" ] || { echo "check-file: $path: no such file" >&2; missing_file=1; }
done
[ $missing_file = 0 ] || exit 2

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd -P) || exit 3
mapfile -t absolute < <(printf '%s\n' "${paths[@]}" | xargs -d '\n' realpath --) || exit 2
[ ${#absolute[@]} -eq ${#paths[@]} ] || { echo "check-file: could not resolve every path" >&2; exit 2; }

declare -A nested_checkout=() seen_rel=()
rels=()
for i in "${!absolute[@]}"; do
  abs=${absolute[$i]}
  case $abs in
    "$root"/*) ;;
    *) echo "check-file: ${paths[$i]} is outside this checkout ($root)" >&2; exit 2 ;;
  esac
  dir=${abs%/*}
  if [ -z "${nested_checkout[$dir]:-}" ]; then
    nested_checkout[$dir]=no
    candidate=$dir
    while [ "$candidate" != "$root" ]; do
      [ ! -e "$candidate/.git" ] || { nested_checkout[$dir]=yes; break; }
      candidate=${candidate%/*}
    done
  fi
  [ "${nested_checkout[$dir]}" = no ] \
    || { echo "check-file: ${paths[$i]} belongs to another checkout; run that checkout's scripts/check/check-file.sh" >&2; exit 2; }
  rel=${abs#"$root"/}
  [ -z "${seen_rel[$rel]:-}" ] || continue
  seen_rel[$rel]=1
  rels+=("$rel")
done

cd "$root" || exit 3
export GOFLAGS=-mod=readonly

go_api=apps/api
work=$(mktemp -d) || exit 3
time_log=${CHECK_FILE_TIME_LOG:-${HOME:-/nonexistent}/.cache/altune-check/check-file-times.tsv}
log_run_time_and_clean_up() {
  local code=$? ended=$EPOCHREALTIME micros
  rm -rf "$work"
  micros=$((10#${ended//[.,]/} - 10#${started//[.,]/}))
  [ -d "${time_log%/*}" ] || mkdir -p "${time_log%/*}" 2>/dev/null
  printf '%s\t%s\t%d.%03d\t%s\t%s\n' "${started%%[.,]*}" "$tier" $((micros / 1000000)) $((micros / 1000 % 1000)) "$code" "${#rels[@]}" 2>/dev/null >>"$time_log"
  [ $((RANDOM % ${CHECK_FILE_TIME_LOG_TRIM_EVERY:-256})) != 0 ] || trim_time_log
}

time_log_keep=10000
trim_time_log() {
  local lines kept
  lines=$(wc -l <"$time_log" 2>/dev/null) || return 0
  [ "$lines" -gt $((time_log_keep * 2)) ] || return 0
  kept=$(mktemp "$time_log.XXXXXX" 2>/dev/null) || return 0
  if tail -n "$time_log_keep" "$time_log" >"$kept"; then mv -f "$kept" "$time_log"; else rm -f "$kept"; fi
}
trap log_run_time_and_clean_up EXIT

declare -A nearest_memo=()
nearest=
nearest_dir_with() {
  local file=$1 dir key name d
  shift
  dir=${file%/*}
  [ "$dir" != "$file" ] || dir=.
  key="$dir|$*"
  if [ -z "${nearest_memo[$key]:-}" ]; then
    nearest_memo[$key]=-
    d=$dir
    while [ "$d" != . ]; do
      for name in "$@"; do
        [ -f "$d/$name" ] && { nearest_memo[$key]=$d; break 2; }
      done
      if [[ $d == */* ]]; then d=${d%/*}; else d=.; fi
    done
  fi
  nearest=${nearest_memo[$key]}
  [ "$nearest" != - ]
}

ignored_go_dirs='(^|/)(testdata|vendor|[._][^/]*)/'
go_tool_ignores() {
  [[ $1 =~ $ignored_go_dirs ]]
}

missing() {
  echo "$1 is not installed or not on PATH. $2"
  return 3
}

strip_root() {
  local line
  while IFS= read -r line || [ -n "$line" ]; do printf '%s\n' "${line//"$root/"/}"; done
}

prefix_module() {
  local module=$1 line
  while IFS= read -r line || [ -n "$line" ]; do
    if [[ $line =~ ^(\./)?[^:[:space:]]+\.go: ]]; then line="$module/${line#./}"; fi
    printf '%s\n' "$line"
  done
}

max_listed=20
list_files() {
  local shown=("${@:1:max_listed}") joined
  joined=$(printf '%s, ' "${shown[@]}")
  joined=${joined%, }
  [ $# -le "$max_listed" ] || joined="$joined and $(($# - max_listed)) more"
  printf '%s' "$joined"
}

culprits() {
  local out=$1 prefix=$2 line key file
  shift 2
  local -A hit=()
  local named=()
  while IFS= read -r line || [ -n "$line" ]; do
    key=${line%%:*}
    key=${key#"${key%%[! ]*}"}
    [ -z "$key" ] || hit[$key]=1
  done <"$out"
  for file in "$@"; do
    [ -z "${hit[${file#"$prefix"}]:-}" ] || named+=("$file")
  done
  [ ${#named[@]} -gt 0 ] || named=("$@")
  list_files "${named[@]}"
}

comment_hint="Comments are banned; say it in a name, a type or a test."

strict_lint() {
  local module=$1 with_tests=$2 mode=$3 cache pkg
  shift 3
  local flags=() targets=()
  [ "$mode" != fast ] || flags=(--fast-only)
  for pkg in "$@"; do targets+=("./$pkg/"); done
  cache=$(bash "$root/scripts/runner/golangci-cache.sh" "$root") || return 3
  (cd "$module" && GOLANGCI_LINT_CACHE="$cache" golangci-lint run \
    --config .golangci.strict.yml --new-from-rev=HEAD --tests="$with_tests" "${flags[@]}" \
    --allow-parallel-runners --show-stats=false --path-prefix "$module" "${targets[@]}")
}

go_lint() {
  local module=$1 with_tests=$2 out rc=0
  shift 2
  bash "$root/scripts/runner/require-golangci.sh" 2>&1 || return 3
  out=$(strict_lint "$module" "$with_tests" full "$@" 2>&1) || rc=$?
  if grep -q '(typecheck)$' <<<"$out"; then
    rc=0
    out=$(strict_lint "$module" "$with_tests" fast "$@" 2>&1) || rc=$?
  fi
  [ -z "$out" ] || printf '%s\n' "$out"
  [ "$rc" = 0 ] || return 1
}

listed=()
format_diff=
format_module=
list_gofumpt_unformatted() {
  local dir=$1 base=$2 out err rc=0 line
  shift 2
  listed=()
  format_diff=
  err=$(mktemp "$work/fmt-err.XXXXXX") || return 3
  out=$(cd "$dir" && golangci-lint fmt --config "$root/$format_module/.golangci.strict.yml" --diff "$@" 2>"$err") || rc=$?
  case $rc in
    0) return 0 ;;
    1) ;;
    *) echo "golangci-lint fmt exited $rc, so the format was not checked: $(head -c 2000 "$err")"; return 3 ;;
  esac
  while IFS= read -r line; do
    [[ $line == '+++ '* ]] && listed+=("${line#'+++ '"$base"/}")
  done <<<"$out"
  [ ${#listed[@]} -gt 0 ] || { echo "golangci-lint fmt exited 1 but named no unformatted file, so the format was not checked: $(head -c 2000 "$err")"; return 3; }
  format_diff=$out
}

list_gofmt_unformatted() {
  local dir=$1 base=$2 out rc=0 line
  shift 2
  listed=()
  format_diff=
  out=$(cd "$dir" && gofmt -l "$@" 2>&1) || rc=$?
  [ "$rc" = 0 ] || { printf '%s\n' "${out//"$base/"/}"; return 1; }
  while IFS= read -r line; do
    [ -z "$line" ] || listed+=("${line#"$base"/}")
  done <<<"$out"
}

head_copy=
copy_from_head() {
  local module=$1 at_head=()
  shift
  head_copy=$(mktemp -d "$work/head.XXXXXX") || return 3
  mapfile -d '' -t at_head < <(git ls-tree -r -z --name-only HEAD -- "$@" "$module/go.mod")
  [ ${#at_head[@]} -gt 0 ] || return 0
  git archive HEAD -- "${at_head[@]}" | tar -x -C "$head_copy" || { echo "could not read the HEAD copies of $*"; return 3; }
}

max_diff_lines=60
print_diff_of() {
  local diff=$1 line file pending=() keep=0 printed=0
  shift
  local -A wanted=()
  for file in "$@"; do wanted[$file]=1; done
  while IFS= read -r line && [ $printed -lt $max_diff_lines ]; do
    line=${line//"$root/"/}
    case $line in
      'diff '* | '--- '*) pending+=("$line"); continue ;;
      '+++ '*)
        file=${line#'+++ '}
        keep=0
        [ -z "${wanted[$file]:-}" ] || keep=1
        [ $keep = 0 ] || { printf '%s\n' "${pending[@]}"; printed=$((printed + ${#pending[@]})); }
        pending=()
        ;;
    esac
    [ $keep = 0 ] || { printf '%s\n' "$line"; printed=$((printed + 1)); }
  done <<<"$diff"
}

new_format_findings() {
  local formatter=$1 lister=$2 module=$3 file now=() at_head=() new=() now_diff fix
  shift 3
  format_module=$module
  "$lister" "$root" "$root" "${@/#/$root/}" || return
  [ ${#listed[@]} -gt 0 ] || return 0
  now=("${listed[@]}")
  now_diff=$format_diff
  copy_from_head "$module" "${now[@]}" || return 3
  for file in "${now[@]}"; do
    [ ! -f "$head_copy/$file" ] || at_head+=("$file")
  done
  local -A was_unformatted=()
  if [ ${#at_head[@]} -gt 0 ]; then
    "$lister" "$head_copy/$module" "$head_copy" "${at_head[@]/#/$head_copy/}" >/dev/null
    case $? in 0 | 1) ;; *) return 3 ;; esac
    for file in "${listed[@]}"; do was_unformatted[$file]=1; done
  fi
  for file in "${now[@]}"; do
    [ -n "${was_unformatted[$file]:-}" ] || new+=("$file")
  done
  [ ${#new[@]} -gt 0 ] || return 0
  for file in "${new[@]}"; do echo "$file: not formatted as $formatter wants"; done
  [ -z "$now_diff" ] || print_diff_of "$now_diff" "${new[@]}"
  case $lister in
    list_gofumpt_unformatted) fix="(cd $module && golangci-lint fmt --config .golangci.strict.yml ${new[*]#"$module"/})" ;;
    *) fix="gofmt -w ${new[*]}" ;;
  esac
  echo "Fix: $fix"
  return 1
}

go_format() {
  bash "$root/scripts/runner/require-golangci.sh" 2>&1 || return 3
  new_format_findings gofumpt list_gofumpt_unformatted "$@"
}

go_gofmt() {
  new_format_findings gofmt list_gofmt_unformatted "$@"
}

go_vet() {
  local module=$1 pkg targets=()
  shift
  for pkg in "$@"; do targets+=("./$pkg/"); done
  (cd "$module" && go vet "${targets[@]}") 2>&1 | prefix_module "$module" | strip_root
  [ "${PIPESTATUS[0]}" = 0 ] || return 1
}

comment_check() {
  local bin='' rc=0
  if [ -f "$root/scripts/check/go-tool.sh" ]; then
    bin=$(CHECK_ROOT="$root" bash "$root/scripts/check/go-tool.sh" lintcomments 2>/dev/null || true)
  fi
  if [ -n "$bin" ] && [ -x "$bin" ]; then
    printf '%s\0' "$@" | xargs -0 "$bin" --all 2>&1 | strip_root | grep -vE '^(comment violations: 0|exit status [0-9]+)$'
    rc=${PIPESTATUS[1]}
  else
    printf '%s\0' "$@" | xargs -0 go -C "$go_api" run ./scripts/lintcomments --all 2>&1 | strip_root | grep -vE '^(comment violations: 0|exit status [0-9]+)$'
    rc=${PIPESTATUS[1]}
  fi
  [ "$rc" = 0 ] || { echo "$comment_hint"; return 1; }
}

name_check() {
  local out rc=0 patterns="$work/name-patterns" bin=''
  if [ -f "$root/scripts/check/go-tool.sh" ]; then
    bin=$(CHECK_ROOT="$root" bash "$root/scripts/check/go-tool.sh" lintnames 2>/dev/null || true)
  fi
  if [ -n "$bin" ] && [ -x "$bin" ]; then
    out=$(cd "$go_api" && "$bin" HEAD 2>&1) || rc=$?
  else
    out=$(go -C "$go_api" run ./scripts/lintnames HEAD 2>&1) || rc=$?
  fi
  if [ "$rc" -gt 1 ]; then
    printf '%s\n' "$out" | strip_root
    return 1
  fi
  printf '  %s:\n' "${@#"$go_api"/}" >"$patterns"
  out=$(grep -F -f "$patterns" <<<"$out" | grep -F "vague identifier" || true)
  [ -z "$out" ] || { printf '%s\n' "$out"; return 1; }
}

js_check() {
  local check=$1 project=$2 list=$3
  command -v node >/dev/null || missing node "Install the Node version in .nvmrc." || return
  [ -d "$project/node_modules" ] || { echo "$project/node_modules is missing. Run: bash scripts/runner/worktree-deps.sh $project"; return 3; }
  node scripts/check/check-file.mjs "$check" "$project" --files-from "$list" 2>&1
}

pids=()
names=()
prefixes=()
job_files=()
run_job() {
  local kind=$1
  shift
  case $kind in
    go_lint) go_lint "$@" ;;
    go_vet) go_vet "$@" ;;
    go_format) go_format "$@" ;;
    go_gofmt) go_gofmt "$@" ;;
    comment_check) comment_check "$@" ;;
    name_check) name_check "$@" ;;
    js_check) js_check "$@" ;;
    ast_grep_check) ast_grep_check "$@" ;;
    biome_lint_check) biome_lint_check "$@" ;;
  esac
}

launch() {
  local name=$1 prefix=$2 files=$3
  shift 3
  names+=("$name")
  prefixes+=("$prefix")
  job_files+=("${files%$'\n'}")
  run_job "$@" >"$work/${#names[@]}.out" &
  pids+=($!)
}

declare -A module_files=() project_files=()
go_files=()
js_files=()
swift_files=()
dashboard_files=()
for rel in "${rels[@]}"; do
  case $rel in
    *.go)
      go_tool_ignores "$rel" && continue
      nearest_dir_with "$rel" go.mod || continue
      module_files[$nearest]+="$rel"$'\n'
      go_files+=("$rel")
      ;;
    *.swift) swift_files+=("$rel") ;;
    *.ts | *.tsx | *.js | *.jsx | *.mjs | *.cjs)
      js_files+=("$rel")
      case $rel in
        apps/dashboard/src/*) dashboard_files+=("$rel") ;;
      esac
      nearest_dir_with "$rel" eslint.config.js eslint.config.mjs eslint.config.cjs eslint.config.ts || continue
      project_files[$nearest]+="$rel"$'\n'
      ;;
  esac
done

if [ ${#go_files[@]} -gt 0 ]; then
  if ! command -v go >/dev/null; then
    missing go "Install the Go version in $go_api/go.mod." >"$work/go.out"
  else
    name_files=()
    for module in "${!module_files[@]}"; do
      mapfile -t module_rels <<<"${module_files[$module]%$'\n'}"
      declare -A package_seen=()
      packages=()
      with_tests=false
      for rel in "${module_rels[@]}"; do
        package=${rel#"$module"/}
        if [[ $package == */* ]]; then package=${package%/*}; else package=.; fi
        [ -n "${package_seen[$package]:-}" ] || { package_seen[$package]=1; packages+=("$package"); }
        case $rel in
          *_test.go) with_tests=true ;;
          "$go_api"/*) [ ! -f "$module/.golangci.strict.yml" ] || name_files+=("$rel") ;;
        esac
      done
      unset package_seen
      if [ "$tier" = edit ] && [ -f "$module/.golangci.strict.yml" ]; then
        launch "gofumpt format (golangci-lint fmt)" "" "${module_files[$module]}" go_format "$module" "${module_rels[@]}"
      elif [ "$tier" = edit ]; then
        launch "gofmt" "" "${module_files[$module]}" go_gofmt "$module" "${module_rels[@]}"
      elif [ -f "$module/.golangci.strict.yml" ]; then
        launch "golangci-lint (every strict linter, lines changed since HEAD)" "" "${module_files[$module]}" go_lint "$module" "$with_tests" "${packages[@]}"
      else
        launch "go vet" "" "${module_files[$module]}" go_vet "$module" "${packages[@]}"
      fi
    done
    if [ ${#name_files[@]} -gt 0 ]; then
      launch "no new vague names" "$go_api/" "$(printf '%s\n' "${name_files[@]}")" name_check "${name_files[@]}"
    fi
    absolute_go=("${go_files[@]/#/$root/}")
    launch "no comments" "" "$(printf '%s\n' "${go_files[@]}")" comment_check "${absolute_go[@]}"
  fi
fi

ast_grep_check() {
  bash "$root/scripts/check/mise-run.sh" ast-grep scan -c "$root/sgconfig.yml" "$@"
}

biome_lint_check() {
  bash "$root/scripts/check/mise-run.sh" biome lint --error-on-warnings "$@"
}

for project in "${!project_files[@]}"; do
  list="$work/js-${#names[@]}.txt"
  printf '%s' "${project_files[$project]}" >"$list"
  [ "$tier" = edit ] || launch "eslint" "" "${project_files[$project]}" js_check eslint "$project" "$list"
  launch "biome format" "" "${project_files[$project]}" js_check prettier "$project" "$list"
done
ast_grep_files=("${js_files[@]}" "${swift_files[@]}")
if [ ${#ast_grep_files[@]} -gt 0 ] && [ -f "$root/sgconfig.yml" ]; then
  launch "ast-grep" "" "$(printf '%s\n' "${ast_grep_files[@]}")" ast_grep_check "${ast_grep_files[@]}"
fi
if [ ${#dashboard_files[@]} -gt 0 ]; then
  launch "biome lint" "" "$(printf '%s\n' "${dashboard_files[@]}")" biome_lint_check "${dashboard_files[@]}"
fi

failed=0
missing_tool=0
for i in "${!pids[@]}"; do
  wait "${pids[$i]}"
  rc=$?
  out="$work/$((i + 1)).out"
  mapfile -t checked <<<"${job_files[$i]}"
  case $rc in
    0) ;;
    3) missing_tool=1; echo "check-file: could not run ${names[$i]} on $(list_files "${checked[@]}"): $(cat "$out")" >&2 ;;
    *) failed=1; { echo "check-file: $(culprits "$out" "${prefixes[$i]}" "${checked[@]}") fails ${names[$i]}:"; cat "$out"; } >&2 ;;
  esac
done
[ -s "$work/go.out" ] && { missing_tool=1; echo "check-file: could not check $(list_files "${go_files[@]}"): $(cat "$work/go.out")" >&2; }
[ $failed = 0 ] || exit 1
[ $missing_tool = 0 ] || exit 3
