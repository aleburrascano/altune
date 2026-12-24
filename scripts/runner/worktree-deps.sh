#!/usr/bin/env bash
set -uo pipefail

log() { echo "worktree-deps: $*" >&2; }

root=$(git rev-parse --show-toplevel 2>/dev/null) || { log "run inside the altune checkout or one of its worktrees"; exit 3; }
cd "$root" || exit 3

wanted_node_major() {
  local v
  v=$(tr -d '[:space:]vV' <.nvmrc 2>/dev/null)
  v=${v%%.*}
  if [[ $v =~ ^[0-9]+$ ]]; then echo "$v"; else echo 22; fi
}

node_major_version() {
  "$1" -e 'console.log(process.versions.node.split(".")[0])' 2>/dev/null
}

path_node_major() {
  command -v node >/dev/null 2>&1 || return 1
  node_major_version node
}

path_wanted_node_bin() {
  local bin
  while read -r bin; do
    [ "$(node_major_version "$bin")" = "$want_major" ] && { dirname "$bin"; return 0; }
  done < <(type -ap node)
  return 1
}

nvm_node_bin() {
  local best
  best=$(printf '%s\n' "$HOME"/.nvm/versions/node/v*/ | while read -r d; do
    [ -x "${d}bin/node" ] || continue
    local v=${d%/}
    v=${v##*/v}
    "$1" "${v%%.*}" && echo "${d%/}"
  done | sort -V | tail -1)
  [ -n "$best" ] || return 1
  echo "$best/bin"
}

is_wanted() { [ "$1" = "$want_major" ] 2>/dev/null; }
is_newer() { [ "$1" -gt "$want_major" ] 2>/dev/null; }

find_node_bin() {
  local major
  major=$(path_node_major)
  if is_wanted "$major"; then
    dirname "$(command -v node)"
  elif path_wanted_node_bin; then
    :
  elif nvm_node_bin is_wanted; then
    :
  elif is_newer "$major"; then
    log "Node $want_major (.nvmrc) not found; falling back to Node $major on PATH, where the tests may fail (nvm install $want_major)"
    dirname "$(command -v node)"
  elif nvm_node_bin is_newer; then
    log "Node $want_major (.nvmrc) not found; falling back to a newer Node under ~/.nvm, where the tests may fail (nvm install $want_major)"
  else
    return 1
  fi
}

all_paths_under() {
  FOLDER="$1/" awk 'index($0, ENVIRON["FOLDER"]) != 1 { outside = 1 } END { exit outside }'
}

links_stay_inside() {
  local folder
  folder=$(cd "$1" && pwd -P) || return 1
  [ -z "$(find "$folder" -type l -lname '/*' -print -quit)" ] || return 1
  find "$folder" -type l -print0 | xargs -0 -r readlink -e | all_paths_under "$folder" || return 1
  find "$folder" -type l -printf '%h/%l\0' | xargs -0 -r realpath -ms | all_paths_under "$folder"
}

node_modules_is_intact() {
  if [ -e "$1/node_modules/.modules.yaml" ]; then
    log "$1/node_modules was written by pnpm, so its versions may differ from package-lock.json"
    return 1
  fi
  links_stay_inside "$1/node_modules" && return 0
  log "$1/node_modules has a link that is broken, absolute or goes through another folder"
  return 1
}

node_modules_matches_lockfile() {
  node_modules_is_intact "$1" || return 1
  if [ -f "$1/node_modules/.package-lock.json" ] && cmp -s "$1/package-lock.json" "$1/node_modules/.package-lock.json"; then
    return 0
  fi
  (cd "$1" && npm ls --depth=0) >/dev/null 2>&1
}

lockfile_same_as_main() { cmp -s "$1/package-lock.json" "$main_tree/$1/package-lock.json"; }

borrow_node_modules() {
  local shared=$main_tree/$1/node_modules own=$1/node_modules staging
  staging=$(mktemp -d "$1/.deps.XXXXXX") || return 1
  if ! cp -al "$shared/." "$staging/node_modules" ||
    ! find "$staging/node_modules" -mindepth 1 -maxdepth 1 -name '.*' -type d ! -name .bin -exec rm -rf {} + ||
    ! find "$shared" -mindepth 1 -maxdepth 1 -name '.*' -type f -exec cp -p --remove-destination -t "$staging/node_modules" {} +; then
    rm -rf "$staging"
    return 1
  fi
  if [ -e "$own" ] || [ -L "$own" ]; then
    mkdir "$staging/replaced" && mv -t "$staging/replaced" "$own"
  fi
  mv -T "$staging/node_modules" "$own"
  rm -rf "$staging"
  is_own_folder "$own"
}

want_major=$(wanted_node_major)
node_bin=$(find_node_bin) || { log "Node >= $want_major not found on PATH or under ~/.nvm; .nvmrc wants $want_major: nvm install $want_major"; exit 3; }
export PATH="$node_bin:$PATH"
echo "export PATH=$node_bin:\$PATH"

main_tree=$(git worktree list --porcelain 2>/dev/null | awk '/^worktree /{print $2; exit}')

[ $# -eq 0 ] && set -- . apps/dashboard packages/design-tokens apps/web

borrow_allowed() {
  [ -n "$main_tree" ] && [ "$(cd "$main_tree" && pwd -P)" != "$(pwd -P)" ]
}

is_own_folder() { [ -d "$1" ] && ! { [ -L "$1" ] && borrow_allowed; }; }

for dir in "$@"; do
  if [ -f "$dir/pnpm-lock.yaml" ] && [ ! -f "$dir/package-lock.json" ]; then
    if [ -f "$dir/node_modules/.altune-pnpm-lock" ] && cmp -s "$dir/pnpm-lock.yaml" "$dir/node_modules/.altune-pnpm-lock"; then
      log "$dir: pnpm node_modules already complete"
      continue
    fi
    (cd "$dir" && COREPACK_ENABLE_DOWNLOAD_PROMPT=0 corepack pnpm install --frozen-lockfile --prefer-offline --ignore-scripts --reporter=silent) 1>&2 || { log "$dir: pnpm install failed"; exit 1; }
    [ ! -d "$dir/node_modules" ] || cp -f "$dir/pnpm-lock.yaml" "$dir/node_modules/.altune-pnpm-lock" 2>/dev/null || true
    continue
  fi
  [ -f "$dir/package-lock.json" ] || continue
  if is_own_folder "$dir/node_modules" && node_modules_matches_lockfile "$dir"; then
    log "$dir: node_modules already complete"
    continue
  fi
  if borrow_allowed && [ -d "$main_tree/$dir/node_modules" ] && lockfile_same_as_main "$dir" && node_modules_matches_lockfile "$main_tree/$dir"; then
    log "$dir: borrowing node_modules from $main_tree/$dir"
    borrow_node_modules "$dir" && continue
    log "$dir: could not hard-link node_modules from $main_tree/$dir"
  fi
  [ -L "$dir/node_modules" ] && rm "$dir/node_modules"
  log "$dir: running npm ci --ignore-scripts"
  if ! (cd "$dir" && npm ci --ignore-scripts --prefer-offline --no-audit --no-fund) 1>&2; then
    log "$dir: npm ci failed"
    exit 1
  fi
done
