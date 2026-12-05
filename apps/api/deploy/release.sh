#!/usr/bin/env bash

set -euo pipefail

USAGE='usage: release.sh staging <sha> | release.sh prod <sha> <public-url>'
ALTUNE_DIR="${ALTUNE_DIR:-$HOME/altune}"
LOCK_FILE="${LOCK_FILE:-$HOME/.altune-staging.lock}"
LOCK_TIMEOUT="${LOCK_TIMEOUT:-600}"

die() {
    printf '[release] %s\n' "$*" >&2
    exit 1
}

adopt_vm_state() {
    local old_name=go-api
    local old="$ALTUNE_DIR/services/$old_name" new="$ALTUNE_DIR/apps/api" f
    [ -d "$old" ] || return 0
    for f in .env.production .env.staging .env.migrate.production .env.migrate.staging deploy/caddy/upstream.conf; do
        [ -f "$old/$f" ] || continue
        if [ ! -e "$new/$f" ]; then
            mkdir -p "$(dirname "$new/$f")"
            mv "$old/$f" "$new/$f"
            printf '[release] moved %s into apps/api\n' "$f" >&2
        elif cmp -s "$old/$f" "$new/$f"; then
            rm "$old/$f"
        else
            die "$f exists in both $old and $new and they differ; keep the right one in $new, delete the other, then release again"
        fi
    done
    if [ -f "$old/caddy/upstream.conf" ] && [ ! -e "$new/deploy/caddy/upstream.conf" ] && [ ! -e "$new/caddy/upstream.conf" ]; then
        mkdir -p "$new/caddy"
        mv "$old/caddy/upstream.conf" "$new/caddy/upstream.conf"
    fi
}

require_live_colour_file() {
    local running file="" colour
    running=$(docker ps --format '{{.Names}}')
    grep -qE '^altune-go-api-(blue|green)$' <<<"$running" || return 0
    [ ! -f deploy/caddy/upstream.conf ] || file=deploy/caddy/upstream.conf
    [ -n "$file" ] || [ ! -f caddy/upstream.conf ] || file=caddy/upstream.conf
    [ -n "$file" ] || die "prod runs a colour but $PWD/deploy/caddy/upstream.conf is missing, so blue-green would guess which one is live; restore that untracked file from the folder the checkout used before, then release again"
    colour=$(sed -n 's/.*altune-go-api-\(blue\|green\):8000.*/\1/p' "$file" | head -1)
    [ -n "$colour" ] || return 0
    grep -qx "altune-go-api-$colour" <<<"$running" || die "$PWD/$file names $colour but that colour is not running, so the file is stale; put the live colour's upstream line in it, then release again"
}

main() {
    local tier=${1:-} sha=${2:-} url=${3:-}
    case "$tier" in
        staging) ;;
        prod) [ -n "$url" ] || die "prod needs a public url; $USAGE" ;;
        *) die "unknown tier '$tier'; $USAGE" ;;
    esac
    [[ "$sha" =~ ^[0-9a-f]{40}$ ]] || die "sha '$sha' is not a 40 char lowercase hex commit; $USAGE"

    exec 9>"$LOCK_FILE"
    flock -w "$LOCK_TIMEOUT" 9 || die "timed out waiting for $LOCK_FILE"
    git -C "$ALTUNE_DIR" fetch --prune origin
    git -C "$ALTUNE_DIR" checkout main
    git -C "$ALTUNE_DIR" reset --hard "$sha"
    cd "$ALTUNE_DIR/apps/api" || die "the checkout at $sha has no apps/api to release from"
    adopt_vm_state

    [ "$tier" != prod ] || require_live_colour_file

    if [ "$tier" = staging ]; then
        bash deploy/staging.sh
    else
        bash deploy/prod-migrate.sh
        bash deploy/blue-green.sh
        bash deploy/overseer.sh
        SMOKE_GOAPI_CONTAINER="altune-go-api-$(. deploy/prod_host.sh && active_color)" \
            bash deploy/smoke.sh "$url" altune-overseer "$sha"
    fi
    docker image prune -f
}

main "$@"
