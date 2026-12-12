#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
root=$(cd ../.. && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

readers="apps/ios/build apps/web/test shared-cases case-event-ids"

repo=$work/repo
git init -qb main "$repo"
g() { git -C "$repo" -c user.email=t@example.com -c user.name=t -c commit.gpgsign=false "$@"; }

file_of() { bash "$root/scripts/check/check-files.sh" "$root" | awk -F '\t' -v id="$1" '$1 == id { print $2 }'; }
inputs_of() { sed -n 's/^export inputs="\(.*\)"$/\1/p' "$root/$(file_of "$1")"; }

for name in $readers; do
  [ -n "$(file_of "$name")" ] || { fail "$name: no such check"; continue; }
  inputs=$(inputs_of "$name")
  [ -n "$inputs" ] || { fail "$name: declares no inputs, so it is never cached and the test proves nothing"; continue; }
  rm -rf "$repo"
  git init -qb main "$repo"
  mkdir -p "$repo/spec/cases/play"
  printf '%s\n' '{"a":1}' >"$repo/spec/cases/play/queue.json"
  for path in $inputs; do
    case $path in
      @*|.) ;;
      *) mkdir -p "$repo/$path"; printf '%s\n' x >"$repo/$path/keep" ;;
    esac
  done
  g add -A
  g commit -qm base
  printf '%s\n' '{"a":2}' >"$repo/spec/cases/play/queue.json"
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
  [ "$changed" = 1 ] || fail "$name: a change to a spec/cases file leaves every input unchanged, so a cached pass is reused (inputs: $inputs)"
done

[ "$failures" = 0 ] || { echo "case-file-inputs tests: $failures failed"; exit 1; }
echo "case-file-inputs tests ok"
