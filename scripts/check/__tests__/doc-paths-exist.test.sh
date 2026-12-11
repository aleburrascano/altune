#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/doc-paths-exist.mjs
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

commit() {
  git -C "$1" add -A
  git -C "$1" -c user.name=test -c user.email=test@example.invalid -c commit.gpgsign=false commit -q -m "$2"
}

new_repo() {
  local repo=$work/$1
  mkdir -p "$repo/apps/api" "$repo/scripts/check" "$repo/docs"
  git -C "$repo" init -q
  printf '%s\n' 'package main' >"$repo/apps/api/main.go"
  printf '%s\n' '#!/usr/bin/env bash' >"$repo/scripts/check/run.sh"
  printf '%s\n' 'Guide.' >"$repo/docs/guide.md"
  commit "$repo" base
  echo "$repo"
}

run_in() {
  (cd "$1" && node "$script" 2>&1)
}

expect() {
  local want=$1 desc=$2 repo=$3 pattern=$4 out code=0
  out=$(run_in "$repo") || code=$?
  [ "$code" = "$want" ] || { fail "$desc: want exit $want, got $code: $out"; return; }
  [ -z "$pattern" ] || grep -qF -- "$pattern" <<<"$out" || fail "$desc: output lacks '$pattern': $out"
}

repo=$(new_repo clean)
printf '%s\n' \
  "Real: \`apps/api/main.go\`, \`apps/api/main.go:3\`, and \`scripts/check/run.sh commit\`." \
  "Folder: \`apps/api/\`. Plain names such as \`main.go\` are not checked." \
  'Link: [guide](docs/guide.md), [anchor](#top), [web](https://example.com/apps/x.go).' \
  "Glob \`apps/*/main.go\`, placeholder \`apps/<name>/main.go\`, home \`~/apps/x.sh\`." \
  '```text' \
  'apps/gone/missing.go' \
  '```' >"$repo/README.md"
commit "$repo" "docs"
expect 0 "a doc whose paths all exist, with skipped forms, passes" "$repo" "all exist in the tree"

repo=$(new_repo backtick)
printf '%s\n' "ok \`apps/api/main.go\`" "dead \`apps/api/gone.go\`" >"$repo/README.md"
commit "$repo" "docs"
expect 1 "a backticked path that is not in the tree fails" "$repo" "README.md:2 names apps/api/gone.go"
expect 1 "the failure names the fix" "$repo" "git log --follow --name-only -- <old path>"

repo=$(new_repo directory)
printf '%s\n' "Gone: \`scripts/gone/\`." >"$repo/README.md"
commit "$repo" "docs"
expect 1 "a directory path that is not in the tree fails" "$repo" "names scripts/gone/"

repo=$(new_repo link)
printf '%s\n' '[missing](docs/missing.md)' >"$repo/README.md"
commit "$repo" "docs"
expect 1 "a link to a missing repo file fails" "$repo" "README.md:1 names docs/missing.md"

repo=$(new_repo doc-relative)
printf '%s\n' '[bad](apps/api/main.go)' >"$repo/docs/guide.md"
commit "$repo" "docs"
expect 1 "a link resolves against its own folder, so a root path written as a link fails" "$repo" "docs/guide.md:1 names apps/api/main.go"

repo=$(new_repo spec-present)
mkdir -p "$repo/spec/cases"
printf '%s\n' '{}' >"$repo/spec/cases/queue.json"
printf '%s\n' "Cases: \`spec/cases/queue.json\`." >"$repo/README.md"
commit "$repo" "docs"
expect 0 "a spec path that is in the tree passes" "$repo" "all exist in the tree"

repo=$(new_repo spec-missing)
printf '%s\n' "Gone: \`spec/cases/gone.json\`." >"$repo/README.md"
commit "$repo" "docs"
expect 1 "a spec path that is not in the tree fails" "$repo" "README.md:1 names spec/cases/gone.json"

repo=$(new_repo untracked)
printf '%s\n' 'package main' >"$repo/apps/api/untracked.go"
printf '%s\n' "Local only: \`apps/api/untracked.go\`." >"$repo/README.md"
git -C "$repo" add README.md
git -C "$repo" -c user.name=test -c user.email=test@example.invalid -c commit.gpgsign=false commit -q -m docs
expect 1 "a path on disk but not tracked counts as missing" "$repo" "names apps/api/untracked.go"

repo=$(new_repo untracked-doc)
printf '%s\n' "Dead \`apps/api/gone.go\`." >"$repo/notes.md"
expect 0 "an untracked markdown file is not checked" "$repo" "all exist in the tree"

[ "$failures" = 0 ] && echo "doc-paths-exist.test.sh: all cases pass"
exit "$failures"
