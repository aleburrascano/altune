#!/usr/bin/env bash
set -euo pipefail
usage="usage: affected-packages.sh [--tests] BASE_REF | --verify READS_DIR   prints the import paths of the apps/api packages that the files changed since the merge base with BASE_REF can affect, one per line, and on stderr how many and why. A changed .go or embedded file selects its package and every package that imports it, tests included. --tests also selects the packages whose tests read a changed file without importing it, from apps/api/scripts/test-reads (an importers-of line selects the packages whose test binary holds the named package), and the package that owns the testdata folder of a changed data file; with it, a change to the target of a link in git counts as a change to the link too. Every package is printed on main (GITHUB_REF=refs/heads/main), for BASE_REF 'all', when the diff cannot be computed, and for a change that neither the imports nor test-reads can place (go.mod, go.sum, a removed package, the linter rules without --tests, and with --tests any other file under apps/api and any file test-reads marks all-unless-named that no other line places). --verify reads the files each test binary opened, as log-test-reads.sh left them under READS_DIR, and fails on every one whose change would not select that package; for a folder of Go files a test listed, it also judges a file added there, a package added there when the test listed the folders inside too, and in any folder a test listed, a file added there of a type that test opened in it. It also fails on a package that runs the go command (build, list, run, test or vet) and that test-reads does not name, as a log cannot show what that reads. Exit 1 on such a file, 2 on a bad call, 3 when go cannot list the packages"
mode=changed
case ${1:-} in
  --tests | --verify) mode=${1#--}; shift ;;
esac
[ $# = 1 ] && [ -n "$1" ] || { echo "$usage" >&2; exit 2; }
target=$1

here=$(cd "$(dirname "$0")" && pwd)
test_reads=$here/test-reads
[ -f "$test_reads" ] || { echo "affected-packages: $test_reads is missing" >&2; exit 3; }
cd "$here/.."
repo=$(cd ../.. && pwd)

module=$(go list -m) && all=$(go list ./...) && [ -n "$all" ] ||
  { echo "affected-packages: go list could not list the packages" >&2; exit 3; }
total=$(wc -l <<<"$all")

every_package() {
  echo "selected: all $total Go packages: $1" >&2
  echo "$all"
  exit 0
}

changed=
if [ "$mode" != verify ]; then
  [ "${GITHUB_REF:-}" != refs/heads/main ] || every_package "main runs everything"
  [ "$target" != all ] || every_package "${CHECK_AFFECTED_WHY:-the caller asked for everything}"
  changed=$(git -C "$repo" -c core.quotePath=false diff --name-only --no-renames --merge-base "$target" --) ||
    every_package "git diff against $target failed, so the change is unknown"
fi

go_list_format='{{range .Imports}}import {{$.ImportPath}} {{.}}
{{end}}{{range .TestImports}}test {{$.ImportPath}} {{.}}
{{end}}{{range .XTestImports}}test {{$.ImportPath}} {{.}}
{{end}}{{range .EmbedFiles}}embed {{$.ImportPath}} {{.}}
{{end}}{{range .TestEmbedFiles}}embed {{$.ImportPath}} {{.}}
{{end}}{{range .XTestEmbedFiles}}embed {{$.ImportPath}} {{.}}
{{end}}'
graph=$(go list -f "$go_list_format" ./...) ||
  { echo "affected-packages: go list could not read the imports" >&2; exit 3; }

declare -A is_package=() embedded_by=()
while IFS= read -r package; do is_package[$package]=1; done <<<"$all"
while read -r kind package file; do
  [ "$kind" != embed ] || embedded_by["apps/api${package#"$module"}/$file"]=$package
done <<<"$graph"

importers_of='importers-of '
patterns=()
readers=()
while read -r pattern reader; do
  [ -n "$pattern" ] || continue
  case $reader in
    all | none | all-unless-named) ;;
    "$importers_of"*) [ -n "${is_package[$module${reader#"$importers_of".}]:-}" ] || { echo "affected-packages: test-reads names ${reader#"$importers_of"}, which is not a package" >&2; exit 3; } ;;
    *) [ -n "${is_package[$module${reader#.}]:-}" ] || { echo "affected-packages: test-reads names $reader, which is not a package" >&2; exit 3; } ;;
  esac
  patterns+=("$pattern")
  readers+=("$reader")
done <"$test_reads"

placed_in=()
placed_readers=()
placed_importers=()
placed_everywhere=

matches() {
  local file=$1 pattern=$2 part regex wanted=1
  while [ -n "$pattern" ]; do
    part=${pattern%%!*}
    regex=${part//./\\.}
    regex="^${regex//\*/.*}$"
    if [[ $file =~ $regex ]]; then [ "$wanted" = 1 ] || return 1; else [ "$wanted" = 0 ] || return 1; fi
    wanted=0
    [[ $pattern == *!* ]] || return 0
    pattern=${pattern#*!}
  done
}

links=()
link_targets=()
read_links() {
  local link at target folder root hops most_hops=40
  root=$(cd "$repo" && pwd -P)
  while IFS= read -r link; do
    at=$link
    for ((hops = 0; hops < most_hops; hops++)); do
      [ -L "$repo/$at" ] || break
      target=$(readlink "$repo/$at")
      folder=$(cd "$repo/$(dirname "$at")" 2>/dev/null && cd "$(dirname "$target")" 2>/dev/null && pwd -P) ||
        { [ "$mode" = verify ] || every_package "the link $at leads to a folder that is gone"; break; }
      at=$folder/$(basename "$target")
      at=${at#"$root/"}
      links+=("$link")
      link_targets+=("$at")
      [ "$at" != "$link" ] || break
    done
  done < <(git -C "$repo" -c core.quotePath=false ls-files -s | awk -F '\t' '/^120000 / { print $2 }')
}

place() {
  local file=$1 i
  placed_in=()
  placed_readers=()
  placed_importers=()
  placed_everywhere=
  place_path "$file"
  for i in "${!links[@]}"; do
    if [ "$file" = "${link_targets[$i]}" ]; then
      place_path "${links[$i]}"
    elif [[ $file == "${link_targets[$i]}"/* ]]; then
      place_path "${links[$i]}${file#"${link_targets[$i]}"}"
    fi
  done
}

place_path() {
  local file=$1 package i placed=0 fallback=0
  case $file in
    apps/api/go.mod | apps/api/go.sum) placed_everywhere="$file changed" ;;
    apps/api/_rules/* | apps/api/.golangci*) [ "$mode" != changed ] || placed_everywhere="$file changed, and it decides what the linters report" ;;
  esac
  if [ -n "${embedded_by[$file]:-}" ]; then
    placed_in+=("${embedded_by[$file]}")
    placed=1
  elif [[ $file == apps/api/*.go && $file != */testdata/* ]]; then
    package=$(dirname "$file")
    package=$module${package#apps/api}
    if [ -n "${is_package[$package]:-}" ]; then placed_in+=("$package"); else placed_everywhere="$file changed, and its folder is not a package now"; fi
    placed=1
  fi
  [ "$mode" != changed ] || return 0
  for i in "${!patterns[@]}"; do
    matches "$file" "${patterns[$i]}" || continue
    case ${readers[$i]} in
      all) placed_everywhere="$file changed, and test-reads says any test may use it" ;;
      all-unless-named) fallback=1; continue ;;
      none) ;;
      "$importers_of"*) package=${readers[$i]#"$importers_of".}; placed_importers+=("$module$package") ;;
      *) placed_readers+=("$module${readers[$i]#.}") ;;
    esac
    if [[ ${readers[$i]} != none && (${patterns[$i]} == \** || ${patterns[$i]} == 'apps/api/*') ]]; then continue; fi
    if [[ $file == */testdata/* && ${patterns[$i]} != */testdata/* ]]; then continue; fi
    placed=1
  done
  if [[ $file == apps/api/*/testdata/* && $file != *.go ]]; then
    package=$module/${file#apps/api/}
    package=${package%%/testdata/*}
    if [ -n "${is_package[$package]:-}" ]; then placed_readers+=("$package"); placed=1; fi
  fi
  if [ "$placed" = 0 ] && [ -z "$placed_everywhere" ] && { [ "$fallback" = 1 ] || [[ $file == apps/api/* ]]; }; then
    placed_everywhere="$file changed, and neither the imports nor test-reads say which tests use it"
  fi
}

reaching=$(cat <<'AWK'
  function reach(pkg, into, tests_pass_on,    k, count, users) {
    if ((into, tests_pass_on, pkg) in passed_on) return
    passed_on[into, tests_pass_on, pkg] = 1
    reached[into, pkg] = 1
    count = split(test_importers[pkg], users, " ")
    for (k = 1; k <= count; k++)
      if (tests_pass_on) reach(users[k], into, tests_pass_on)
      else reached[into, users[k]] = 1
    count = split(importers[pkg], users, " ")
    for (k = 1; k <= count; k++) reach(users[k], into, tests_pass_on)
  }
  $1 == "import" { importers[$3] = importers[$3] " " $2 }
  $1 == "test" { test_importers[$3] = test_importers[$3] " " $2 }
AWK
)

opened_files() {
  (cd "$target" && find . -name reads -type f) | while IFS= read -r log; do
    folder=${log#.}
    folder=${folder%/reads}
    awk -v folder="$folder" -v repo="$repo/" -v module="$module" '
      function resolve(path,    parts, count, k, out, depth) {
        if (path !~ /^\//) path = cwd "/" path
        count = split(path, parts, "/")
        depth = 0
        for (k = 1; k <= count; k++) {
          if (parts[k] == "" || parts[k] == ".") continue
          if (parts[k] == "..") { if (depth > 0) depth--; continue }
          out[++depth] = parts[k]
        }
        path = ""
        for (k = 1; k <= depth; k++) path = path "/" out[k]
        return path
      }
      BEGIN { cwd = folder; package = module substr(folder, length(repo "apps/api") + 1) }
      $1 == "chdir" { cwd = resolve(substr($0, 7)) }
      $1 == "open" {
        path = resolve(substr($0, 6))
        if (index(path, repo) == 1) print package "\t" substr(path, length(repo) + 1)
      }' "$target/$log"
  done | sort -u
}

with_link_targets() {
  local i
  awk -F '\t' '
    input == "links" { link[++count] = $1; target[count] = $2; next }
    { print }
    {
      for (k = 1; k <= count; k++)
        if ($2 == link[k] || index($2, link[k] "/") == 1) print $1 "\t" target[k] substr($2, length(link[k]) + 1)
    }' input=links <(for i in "${!links[@]}"; do printf '%s\t%s\n' "${links[$i]}" "${link_targets[$i]}"; done) input=reads -
}

new_package=a_package_added_later

with_files_added_later() {
  awk -F '\t' -v new="$new_package" '
    function parent(path) { return path ~ /\// ? substr(path, 1, match(path, /\/[^\/]*$/) - 1) : "" }
    NR == FNR { tracked[$0] = 1; if ($0 ~ /\.go$/) go_folder[parent($0)] = 1; next }
    $2 in tracked { print }
    $2 in go_folder { print $1 "\t" $2 "/a_file_added_later.go" }
    { listed[$1, $2] = 1; package[NR] = $1; path[NR] = $2 }
    END {
      for (row in path) {
        above = parent(path[row])
        if (path[row] in tracked && (package[row], above) in listed && match(path[row], /\.[^.\/]+$/)) print package[row] "\t" above "/a_file_added_later" substr(path[row], RSTART)
        if (path[row] in go_folder && (package[row], above) in listed) print package[row] "\t" above "/" new "/new.go"
      }
    }' "$1" "$2" | sort -u
}

refuse_unnamed_go_commands() {
  local file package
  while IFS= read -r file; do
    [ -n "$file" ] || continue
    package=.${file#apps/api}
    package=${package%/*}
    ! printf '%s\n' "${readers[@]}" | grep -xF -- "$package" >/dev/null || continue
    echo "affected-packages: $file runs the go command, and the files that reads are in no log. Name the files it depends on and $package in apps/api/scripts/test-reads" >&2
    exit 1
  done < <(git -C "$repo" grep -lE '"go", "(build|list|run|test|vet)"' -- 'apps/api/*.go' || true)
}

verify() {
  local opened file package missed logs elsewhere
  logs=$(cd "$target" 2>/dev/null && find . -name reads -type f)
  [ -n "$logs" ] || { echo "affected-packages: $target holds no log of a test, so nothing was verified" >&2; exit 2; }
  elsewhere=$(awk -v here=".$repo/apps/api/" 'index($0, here) != 1 { print; exit }' <<<"$logs")
  [ -z "$elsewhere" ] || { echo "affected-packages: $elsewhere is the log of a test in another checkout, so nothing was verified" >&2; exit 2; }
  refuse_unnamed_go_commands
  opened=$(with_files_added_later <(git -C "$repo" -c core.quotePath=false ls-files) <(opened_files | with_link_targets))
  if [ -z "$opened" ]; then
    echo "affected-packages: these tests opened no tracked file, so there is nothing to select them by"
    return 0
  fi
  missed=$(
    {
      echo "$graph"
      while IFS= read -r file; do
        [ -n "$file" ] || continue
        place "$file"
        [ -z "$placed_everywhere" ] || [[ $file == */$new_package/* ]] || echo "everywhere $file"
        for package in ${placed_in[@]+"${placed_in[@]}"}; do echo "in $package $file"; done
        for package in ${placed_importers[@]+"${placed_importers[@]}"}; do echo "through $package $file"; done
        for package in ${placed_readers[@]+"${placed_readers[@]}"}; do echo "reader $package $file"; done
      done < <(cut -f2 <<<"$opened" | sort -u)
      sed 's/^/opened /; s/\t/ /' <<<"$opened"
    } | awk "$reaching"'
      $1 == "everywhere" { everywhere[substr($0, 12)] = 1 }
      $1 == "in" || $1 == "through" { file = substr($0, length($1 $2) + 3); homes[file] = homes[file] " " $1 ":" $2 }
      $1 == "reader" { reads[$2, substr($0, length($1 $2) + 3)] = 1 }
      $1 == "opened" {
        file = substr($0, length($1 $2) + 3)
        if (file in everywhere || ($2, file) in reads) next
        count = split(homes[file], home, " ")
        for (k = 1; k <= count; k++) {
          split(home[k], how, ":")
          reach(how[2], home[k], how[1] == "in")
          if ((home[k], $2) in reached) next
        }
        print $2 " opened " file
      }'
  )
  if [ -n "$missed" ]; then
    echo "$missed" >&2
    echo "affected-packages: each test above opens a file whose change would not select its package on a pull request. Name the file's pattern and the package in apps/api/scripts/test-reads" >&2
    exit 1
  fi
  echo "affected-packages: every tracked file the tests opened selects the package that opened it ($(wc -l <<<"$opened") reads)"
}

[ "$mode" = changed ] || read_links
if [ "$mode" = verify ]; then
  verify
  exit 0
fi

seeds=()
importers=()
read_by=()
while IFS= read -r file; do
  [ -n "$file" ] || continue
  place "$file"
  [ -z "$placed_everywhere" ] || every_package "$placed_everywhere"
  seeds+=(${placed_in[@]+"${placed_in[@]}"})
  importers+=(${placed_importers[@]+"${placed_importers[@]}"})
  read_by+=(${placed_readers[@]+"${placed_readers[@]}"})
done <<<"$changed"

selected=$(
  {
    echo "$graph"
    [ ${#seeds[@]} = 0 ] || printf 'seed %s\n' "${seeds[@]}"
    [ ${#importers[@]} = 0 ] || printf 'through %s\n' "${importers[@]}"
    [ ${#read_by[@]} = 0 ] || printf 'reader %s\n' "${read_by[@]}"
  } | awk "$reaching"'
    $1 == "seed" { reach($2, "selected", 1) }
    $1 == "through" { reach($2, "selected", 0) }
    $1 == "reader" { reached["selected", $2] = 1 }
    END { for (pair in reached) { split(pair, part, SUBSEP); print part[2] } }' | sort
)
count=0
[ -z "$selected" ] || count=$(wc -l <<<"$selected")
short_names() { [ $# = 0 ] || printf '%s\n' "$@" | sort -u | sed "s|^$module|.|" | paste -sd' '; }
changed_in=$(short_names ${seeds[@]+"${seeds[@]}"})
through=$(short_names ${importers[@]+"${importers[@]}"})
also=$(short_names ${read_by[@]+"${read_by[@]}"})
echo "selected: $count of $total Go packages since $target. Changed: ${changed_in:-none}${changed_in:+, with every package that imports them}.${through:+ Read by $through, so with every package whose tests hold it.}${also:+ Their tests read a changed file: $also.}" >&2
[ -z "$selected" ] || echo "$selected"
