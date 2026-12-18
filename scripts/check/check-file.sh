#!/usr/bin/env bash
set -uo pipefail

usage="usage: bash scripts/check/check-file.sh [--tier edit|commit] <path>...
       bash scripts/check/check-file.sh [--tier edit|commit] --files-from <list-file>   one path per line, for lists too long for argv
Runs this repo's per-file checks on changed files, each tool once over all the files it applies to.
--tier edit (the default, what the editor hook runs after every edit; budget 1 second): gofumpt format (golangci-lint fmt) per Go module, lintnames, lintcomments, biome format per JS project, ast-grep, and biome lint on dashboard files.
--tier commit (what the commit tier runs on the staged files): the edit checks plus the strict golangci-lint on lines changed since HEAD (or go vet in a module with no strict config) and eslint per JS project.
Exit 0: clean, or nothing to check for these files (no output).
Exit 1: a file fails a check (findings on stderr, naming the files).
Exit 2: usage error, a missing file, or a file outside this checkout.
Exit 3: a check could not run because a tool or dependency is missing (stderr says which).
Each run past the argument checks appends one line to \$CHECK_FILE_TIME_LOG (default ~/.cache/altune-check/check-file-times.tsv): start epoch, tier, seconds, exit code, file count. Read the trend with: awk -F'\t' '\$2 == \"edit\"' <log> | sort -t\$'\t' -k3,3n"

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

formatted_at_head() {
  local module=$1 file=$2 before
  before=$(git show "HEAD:./$file" 2>/dev/null) || return 1
  cmp -s <(printf '%s\n' "$before") <(printf '%s\n' "$before" | (cd "$module" && golangci-lint fmt --config .golangci.strict.yml --stdin 2>/dev/null))
}

go_format() {
  local module=$1 file out unformatted=()
  shift
  bash "$root/scripts/runner/require-golangci.sh" 2>&1 || return 3
  (cd "$module" && golangci-lint fmt --config .golangci.strict.yml --diff "${@#"$module"/}" >/dev/null 2>&1) && return 0
  for file in "$@"; do
    out=$(cd "$module" && golangci-lint fmt --config .golangci.strict.yml --diff "${file#"$module"/}" 2>&1) && continue
    formatted_at_head "$module" "$file" || continue
    unformatted+=("$file")
    echo "$file: not formatted as gofumpt wants:"
    printf '%s\n' "$out" | head -n 40
  done
  [ ${#unformatted[@]} -gt 0 ] || return 0
  echo "Fix: (cd $module && golangci-lint fmt --config .golangci.strict.yml ${unformatted[*]#"$module"/})"
  return 1
}

go_gofmt() {
  local out
  out=$(gofmt -l "$@" 2>&1)
  [ -z "$out" ] || { printf '%s\n' "$out"; echo "Fix: gofmt -w $*"; return 1; }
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
dashboard_files=()
for rel in "${rels[@]}"; do
  case $rel in
    *.go)
      go_tool_ignores "$rel" && continue
      nearest_dir_with "$rel" go.mod || continue
      module_files[$nearest]+="$rel"$'\n'
      go_files+=("$rel")
      ;;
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
        launch "gofmt" "" "${module_files[$module]}" go_gofmt "${module_rels[@]}"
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
if [ ${#js_files[@]} -gt 0 ] && [ -f "$root/sgconfig.yml" ]; then
  launch "ast-grep" "" "$(printf '%s\n' "${js_files[@]}")" ast_grep_check "${js_files[@]}"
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
