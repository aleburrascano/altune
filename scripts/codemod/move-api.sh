#!/usr/bin/env bash
set -euo pipefail
usage="usage: move-api.sh   run inside a checkout on a clean tree: moves the Go API folder to apps/api, drops its outer internal/ so features sit at apps/api/<feature>, renames the Go module to altune/api and rewrites every path and import that names the old places; it leaves the result staged and does nothing on a tree that is already moved (#4058)"
[ $# = 0 ] || { echo "$usage" >&2; exit 2; }

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
root=$(git rev-parse --show-toplevel 2>/dev/null) || { echo "move-api: not inside a git checkout, so nothing was moved" >&2; exit 2; }
cd "$root"

old_name=go-api
old_dir=services/$old_name
new_dir=apps/api
dated_docs=docs/design-review

die() {
  echo "move-api: $*" >&2
  exit 1
}

stale_files() {
  git grep -lI -e "services/$old_name" -e "altune/$old_name" -- . ":!$dated_docs" ":!scripts/codemod" || true
}

if [ ! -d "$old_dir" ] && [ -z "$(stale_files)" ]; then
  echo "move-api: already moved, nothing to do"
  exit 0
fi

[ -z "$(git status --porcelain)" ] || die "the working tree is not clean; commit or stash first so the move is the only change: $(git status --porcelain | head -5 | tr '\n' ';')"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/rewrite" "$here/rewrite-paths.go"

modules=
if [ -d "$old_dir" ]; then
  [ ! -e "$new_dir" ] || die "$new_dir already exists next to $old_dir; resolve by hand"
  extra=$(git ls-files services | grep -v "^$old_dir/" || true)
  [ -z "$extra" ] || die "services/ holds more than $old_name, so it cannot be removed: $(echo "$extra" | head -3 | tr '\n' ' ')"
  [ -z "$(find "$old_dir/internal" -maxdepth 1 -name '*.go')" ] || die "$old_dir/internal holds Go files of its own; they have no module to move to"

  mapfile -t module_dirs < <(find "$old_dir/internal" -mindepth 1 -maxdepth 1 -type d -printf '%f\n' | sort)
  [ "${#module_dirs[@]}" -gt 0 ] || die "$old_dir/internal holds no module folders"
  for name in "${module_dirs[@]}"; do
    [ ! -e "$old_dir/$name" ] || die "$old_dir/$name exists, so $old_dir/internal/$name cannot move up beside it"
  done
  modules=$(IFS=,; echo "${module_dirs[*]}")

  mkdir -p apps
  git mv "$old_dir" "$new_dir"
  for name in "${module_dirs[@]}"; do
    git mv "$new_dir/internal/$name" "$new_dir/$name"
  done
  git mv "$new_dir/internal/CLAUDE.md" "$new_dir/CLAUDE.md"
  git rm -qf "$new_dir/internal/README.md"
  [ ! -d "$new_dir/internal" ] || rmdir "$new_dir/internal" || die "$new_dir/internal still holds files after the move: $(find "$new_dir/internal" -mindepth 1 -maxdepth 1 | head -5 | tr '\n' ' ')"
  [ ! -d services ] || rmdir services || die "services/ still holds files after the move"
fi

mapfile -d '' go_files < <(git ls-files -z '*.go' ":!$dated_docs" ":!scripts/codemod")
: >"$tmp/go.changed"
[ "${#go_files[@]}" = 0 ] || printf '%s\0' "${go_files[@]}" | xargs -0 "$tmp/rewrite" -mode go -modules "$modules" >"$tmp/go.changed"

in_scope=(apps/api docs .claude scripts .github .gitea README.md)
{ git grep -lIz -e '' -- "${in_scope[@]}" ":!$dated_docs" ':!*.go' ":!scripts/codemod" || true; } | xargs -0 -r "$tmp/rewrite" -mode text -modules "$modules" >"$tmp/scope.changed"
excluded=()
for path in "${in_scope[@]}"; do excluded+=(":!$path"); done
{ git grep -lIz -e '' -- . "${excluded[@]}" ":!$dated_docs" ':!*.go' || true; } | xargs -0 -r "$tmp/rewrite" -mode text >"$tmp/rest.changed"

git add -A

left=$(git grep -nI -e "services/$old_name" -e "altune/$old_name" -- . ":!$dated_docs" ":!scripts/codemod" || true)
[ -z "$left" ] || die "paths that name the old places remain; teach rewrite-paths.go or fix them by hand:
$(echo "$left" | head -20)"

(cd "$new_dir" && go build ./...) || die "go build ./... fails in $new_dir after the rewrite"

echo "move-api: moved $old_dir to $new_dir; rewrote $(wc -l <"$tmp/go.changed") Go files and $(cat "$tmp/scope.changed" "$tmp/rest.changed" | wc -l) other files; staged, not committed"
