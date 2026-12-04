#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")/../.." || exit
. deploy/prod_host.sh
. deploy/ops/pg-lib.sh

USAGE="usage: gotrue-up.sh <staging|prod|keygen>"
[ $# -eq 1 ] || { echo "$USAGE" >&2; exit 2; }
TIER=$1
[ "$TIER" = keygen ] || require_tier "$TIER"

GOTRUE_SECRETS_DIR="${GOTRUE_SECRETS_DIR:-$HOME/altune-gotrue}"
GOTRUE_CONTAINER="${GOTRUE_CONTAINER:-altune-$TIER-gotrue}"
HEALTH_TIMEOUT="${GOTRUE_HEALTH_TIMEOUT:-120}"
ENV_FILE_PATH="$GOTRUE_SECRETS_DIR/$TIER.env"
TEMPLATE=deploy/gotrue/$TIER.env.example
ROLE_SQL=deploy/gotrue/auth-role.sql
AUTH_ROLE="altune_${TIER}_auth"
OWNER_ROLE="altune_${TIER}_owner"
DATABASE="altune_${TIER}"
case "$TIER" in
    staging) COMPOSE_PROJECT_NAME=auth ;;
    *) COMPOSE_PROJECT_NAME="auth-$TIER" ;;
esac
GOTRUE_TIER=$TIER
export GOTRUE_SECRETS_DIR GOTRUE_CONTAINER GOTRUE_TIER COMPOSE_PROJECT_NAME

mode_of() {
    stat -c %a "$1"
}

base64url_of_slice() {
    local der_b64=$1 skip=$2 count=$3
    printf '%s' "$der_b64" | base64 -d | dd bs=1 skip="$skip" count="$count" 2>/dev/null | base64 -w0 | tr '+/' '-_' | tr -d '='
}

new_signing_jwk() {
    local der_b64 size
    der_b64=$(openssl ecparam -name prime256v1 -genkey -noout -outform DER | base64 -w0)
    size=$(printf '%s' "$der_b64" | base64 -d | wc -c)
    if [ "$size" != 121 ]; then
        log "FAILED: the generated P-256 key is $size bytes, expected 121"
        exit 1
    fi
    printf '[{"kty":"EC","crv":"P-256","alg":"ES256","key_ops":["sign","verify"],"kid":"%s","d":"%s","x":"%s","y":"%s"}]' \
        "$(openssl rand -hex 16)" \
        "$(base64url_of_slice "$der_b64" 7 32)" \
        "$(base64url_of_slice "$der_b64" 57 32)" \
        "$(base64url_of_slice "$der_b64" 89 32)"
}

ensure_secrets_dir() {
    if [ ! -d "$GOTRUE_SECRETS_DIR" ]; then
        (umask 077 && mkdir -p "$GOTRUE_SECRETS_DIR")
        log "created $GOTRUE_SECRETS_DIR (mode 700)"
    fi
    if [ "$(mode_of "$GOTRUE_SECRETS_DIR")" != 700 ]; then
        log "FAILED: $GOTRUE_SECRETS_DIR must be a directory with mode 700"
        exit 1
    fi
}

fill_generated() {
    local file=$1 key=$2 value=$3 tmp
    tmp=$(umask 077 && mktemp "$file.XXXXXX")
    KEY=$key VALUE=$value awk '
        index($0, ENVIRON["KEY"] "=__GENERATED__") == 1 { print ENVIRON["KEY"] "=" ENVIRON["VALUE"]; next }
        { print }
    ' "$file" >"$tmp"
    mv "$tmp" "$file"
}

ensure_env_file() {
    if [ -f "$ENV_FILE_PATH" ]; then
        return 0
    fi
    [ -f "$TEMPLATE" ] || { log "FAILED: $TEMPLATE not found"; exit 1; }
    (umask 077 && cp "$TEMPLATE" "$ENV_FILE_PATH")
    fill_generated "$ENV_FILE_PATH" DATABASE_URL \
        "postgresql://$AUTH_ROLE:$(openssl rand -hex 24)@$PG_HOST:5432/$DATABASE?sslmode=require"
    fill_generated "$ENV_FILE_PATH" GOTRUE_JWT_SECRET "$(openssl rand -hex 32)"
    fill_generated "$ENV_FILE_PATH" GOTRUE_JWT_KEYS "$(new_signing_jwk)"
    log "created $ENV_FILE_PATH (mode 600) from $TEMPLATE with a new signing key; fill each __SET_ON_VM__ value in it"
}

env_value() {
    sed -n "s/^$1=//p" "$ENV_FILE_PATH" | head -1
}

require_tls_for_prod() {
    [ "$TIER" = prod ] || return 0
    grep -q '^DATABASE_URL=.*sslmode=disable' "$ENV_FILE_PATH" || return 0
    local tmp
    tmp=$(umask 077 && mktemp "$ENV_FILE_PATH.XXXXXX")
    sed -E '/^DATABASE_URL=/ s/sslmode=disable/sslmode=require/' "$ENV_FILE_PATH" >"$tmp"
    chmod --reference="$ENV_FILE_PATH" "$tmp"
    mv "$tmp" "$ENV_FILE_PATH"
    log "DATABASE_URL in $ENV_FILE_PATH now says sslmode=require (it said disable, which the prod roles refuse)"
}

check_env_file() {
    local missing=0 line key
    if [ "$(mode_of "$ENV_FILE_PATH")" != 600 ]; then
        log "FAILED: $ENV_FILE_PATH must be mode 600"
        exit 1
    fi
    while IFS= read -r line; do
        key=${line%%=*}
        log "FAILED: $key in $ENV_FILE_PATH still holds a placeholder"
        missing=1
    done < <(grep -E '^[A-Za-z_][A-Za-z0-9_]*=__(SET_ON_VM|GENERATED)__' "$ENV_FILE_PATH" || true)
    for key in DATABASE_URL GOTRUE_JWT_KEYS GOTRUE_JWT_SECRET GOTRUE_EXTERNAL_GOOGLE_SECRET API_EXTERNAL_URL; do
        if [ -z "$(env_value "$key")" ]; then
            log "FAILED: $key is empty in $ENV_FILE_PATH"
            missing=1
        fi
    done
    if [ -n "$(env_value GOTRUE_SMTP_HOST)" ] && [ -z "$(env_value GOTRUE_SMTP_PASS)" ]; then
        log "FAILED: GOTRUE_SMTP_HOST is set in $ENV_FILE_PATH but GOTRUE_SMTP_PASS is empty"
        missing=1
    fi
    [ "$missing" = 0 ] || exit 1
}

database_password() {
    env_value DATABASE_URL | sed -nE 's#^[a-z]+://[^:]+:([^@]+)@.*#\1#p'
}

apply_database_role() {
    local password
    password=$(database_password)
    if [ -z "$password" ]; then
        log "FAILED: DATABASE_URL in $ENV_FILE_PATH holds no password"
        exit 1
    fi
    {
        printf 'SET standard_conforming_strings = on;\n'
        printf "SELECT set_config('altune.auth_role', '%s', false), set_config('altune.owner_role', '%s', false), set_config('altune.auth_password', '%s', false);\n" \
            "${AUTH_ROLE//\'/\'\'}" "${OWNER_ROLE//\'/\'\'}" "${password//\'/\'\'}"
        cat "$ROLE_SQL"
    } | pg_psql -d "$DATABASE" >/dev/null
    log "$AUTH_ROLE owns the auth schema in $DATABASE and $OWNER_ROLE can read it"
}

wait_gotrue_healthy() {
    local deadline=$((SECONDS + HEALTH_TIMEOUT)) health
    while [ "$SECONDS" -lt "$deadline" ]; do
        health=$(docker inspect -f '{{.State.Health.Status}}' "$GOTRUE_CONTAINER" 2>/dev/null || true)
        [ "$health" = healthy ] && return 0
        sleep 2
    done
    log "FAILED: $GOTRUE_CONTAINER not healthy after ${HEALTH_TIMEOUT}s"
    docker logs --tail 40 "$GOTRUE_CONTAINER" >&2 || true
    exit 1
}

require_command openssl
if [ "$TIER" = keygen ]; then
    new_signing_jwk
    printf '\n'
    exit 0
fi
require_command docker
ensure_secrets_dir
require_pg_running
ensure_env_file
require_tls_for_prod
check_env_file
apply_database_role
use_compose_file deploy/compose.gotrue.yml
log "starting $GOTRUE_CONTAINER"
compose up -d --force-recreate
wait_gotrue_healthy
log "$GOTRUE_CONTAINER is healthy; run deploy/ops/gotrue-check.sh $TIER"
