#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
checks=$PWD/checks
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

# The tests of these checks read packages/test-cases, so changing a case file must make the
# runner rerun them instead of serving a cached pass (the cache key is the tree hash of each input).
readers="swift-build web-test shared-cases"

repo=$work/repo
git init -qb main "$repo"
g() { git -C "$repo" -c user.email=t@example.com -c user.name=t -c commit.gpgsign=false "$@"; }

inputs_of() { sed -n 's/^export inputs="\(.*\)"$/\1/p' "$checks/$1.sh"; }

for name in $readers; do
  [ -f "$checks/$name.sh" ] || { fail "$name: no such check"; continue; }
  inputs=$(inputs_of "$name")
  [ -n "$inputs" ] || { fail "$name: declares no inputs, so it is never cached and the test proves nothing"; continue; }
  rm -rf "$repo"
  git init -qb main "$repo"
  mkdir -p "$repo/packages/test-cases/play"
  printf '%s\n' '{"a":1}' >"$repo/packages/test-cases/play/queue.json"
  for path in $inputs; do
    case $path in
      @*|.) ;;
      *) mkdir -p "$repo/$path"; printf '%s\n' x >"$repo/$path/keep" ;;
    esac
  done
  g add -A
  g commit -qm base
  printf '%s\n' '{"a":2}' >"$repo/packages/test-cases/play/queue.json"
  g commit -qam "change a case file"

  changed=0
  for path in $inputs; do
    case $path in
      @head) spec_before=HEAD~1; spec_after=HEAD ;;
      @*) continue ;;
      .) spec_before='HEAD~1^{tree}'; spec_after='HEAD^{tree}' ;;
      *) spec_before="HEAD~1:$path"; spec_after="HEAD:$path" ;;
    esac
    [ "$(g rev-parse "$spec_before" 2>/dev/null)" = "$(g rev-parse "$spec_after" 2>/dev/null)" ] || changed=1
  done
  [ "$changed" = 1 ] || fail "$name: a change to a packages/test-cases file leaves every input unchanged, so a cached pass is reused (inputs: $inputs)"
done

[ "$failures" = 0 ] || { echo "case-file-inputs tests: $failures failed"; exit 1; }
echo "case-file-inputs tests ok"
