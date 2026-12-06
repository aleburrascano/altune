#!/usr/bin/env bash
set -euo pipefail
usage="usage: move-client.sh   run inside a checkout on a clean tree: moves the Expo client folder to apps/ios and rewrites every path that names the old place (workflows, scripts, hooks, docs, the paths inside the client that leave its folder); it leaves the result staged and does nothing on a tree that is already moved"
[ $# = 0 ] || { echo "$usage" >&2; exit 2; }

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
root=$(git rev-parse --show-toplevel 2>/dev/null) || { echo "move-client: not inside a git checkout, so nothing was moved" >&2; exit 2; }
cd "$root"

old_dir=client
new_dir=apps/ios
dated_docs=docs/design-review
fixture_only=scripts/check/__tests__/test-home.test.sh
dated_golden=apps/api/shared/music/testdata/identity_old_client_golden.json

die() {
  echo "move-client: $*" >&2
  exit 1
}

skip=(":!$dated_docs" ":!scripts/codemod" ":!$fixture_only" ":!$dated_golden" ':!*package-lock.json' ':!pnpm-lock.yaml')
stale_re='(^|[^A-Za-z0-9_./$~-])client/|(^|[^A-Za-z0-9_.$~-])client\\/|working-directory: client$|deps\.sh"? client|deps=\. client\$|--prefix client|changed_files client|(^| )cd client( |$)|(inputs|deps)="([^"]* )?client[ "]'

stale_files() {
  git grep -lIE -e "$stale_re" -- . "${skip[@]}" || true
}

if [ ! -d "$old_dir" ] && [ -z "$(stale_files)" ]; then
  echo "move-client: already moved, nothing to do"
  exit 0
fi

[ -z "$(git status --porcelain)" ] || die "the working tree is not clean; commit or stash first so the move is the only change: $(git status --porcelain | head -5 | tr '\n' ';')"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/rewrite" "$here/rewrite-client-paths.go"

if [ -d "$old_dir" ]; then
  [ ! -e "$new_dir" ] || die "$new_dir already exists next to $old_dir; resolve by hand"
  mkdir -p "$(dirname "$new_dir")"
  git mv "$old_dir" "$new_dir"
fi

{ git grep -lIz -e '' -- . "${skip[@]}" || true; } | xargs -0 -r "$tmp/rewrite" >"$tmp/changed"

mapfile -t go_changed < <(grep '\.go$' "$tmp/changed" || true)
if [ "${#go_changed[@]}" -gt 0 ]; then
  gofmt -w "${go_changed[@]}"
fi

git add -A

left=$(stale_files)
[ -z "$left" ] || die "paths that name the old place remain; teach rewrite-client-paths.go or fix them by hand:
$(git grep -nIE -e "$stale_re" -- . "${skip[@]}" | head -20)"

echo "move-client: moved $old_dir to $new_dir; rewrote $(wc -l <"$tmp/changed") files; staged, not committed"
