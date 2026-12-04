#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")/../.." || exit
. deploy/prod_host.sh

USAGE="usage: gotrue-check.sh <staging|prod> [base-url]"
if [ $# -lt 1 ] || [ $# -gt 2 ]; then
    echo "$USAGE" >&2
    exit 2
fi
TIER=$1
case "$TIER" in
    staging) DEFAULT_URL=https://staging.altune.app CORS_ORIGIN=https://altune-staging.duckdns.org ;;
    prod) DEFAULT_URL=https://altune.app CORS_ORIGIN=https://altune.duckdns.org ;;
    *) echo "$USAGE" >&2; exit 2 ;;
esac
BASE_URL=${2:-${GOTRUE_CHECK_URL:-$DEFAULT_URL}}
BASE_URL=${BASE_URL%/}
AUTH_URL="$BASE_URL/auth/v1"
GOTRUE_CONTAINER="${GOTRUE_CONTAINER:-altune-$TIER-gotrue}"
WANT_INACTIVITY_TIMEOUT=2160h
FAILED=0

command -v curl >/dev/null || { log "FAILED: curl not found on PATH"; exit 1; }
command -v jq >/dev/null || { log "FAILED: jq not found on PATH"; exit 1; }

fetch() {
    curl -fsS --max-time 15 --retry 3 --retry-delay 2 "$AUTH_URL$1"
}

expect_value() {
    local label=$1 want=$2 got=$3
    if [ "$got" = "$want" ]; then
        log "ok: $label"
    else
        log "FAILED: $label (got '$got', want '$want')"
        FAILED=1
    fi
}

check_health() {
    local body
    if ! body=$(fetch /health); then
        log "FAILED: GET $AUTH_URL/health did not answer 200"
        FAILED=1
        return
    fi
    expect_value "/health names GoTrue" GoTrue "$(jq -r '.name // empty' <<<"$body")"
}

check_settings() {
    local body
    if ! body=$(fetch /settings); then
        log "FAILED: GET $AUTH_URL/settings did not answer 200"
        FAILED=1
        return
    fi
    expect_value "sign-up is disabled" true "$(jq -r '.disable_signup' <<<"$body")"
    expect_value "Google sign-in is on" true "$(jq -r '.external.google' <<<"$body")"
    expect_value "email sign-in is on" true "$(jq -r '.external.email' <<<"$body")"
    expect_value "autoconfirm is off" false "$(jq -r '.mailer_autoconfirm' <<<"$body")"
    expect_value "phone sign-in is off" false "$(jq -r '.external.phone' <<<"$body")"
    expect_value "anonymous sign-in is off" false "$(jq -r '.external.anonymous_users' <<<"$body")"
}

check_jwks() {
    local body
    if ! body=$(fetch /.well-known/jwks.json); then
        log "FAILED: GET $AUTH_URL/.well-known/jwks.json did not answer 200"
        FAILED=1
        return
    fi
    expect_value "JWKS holds ES256 keys only, at least one" ok \
        "$(jq -r 'if (.keys | length) >= 1 and all(.keys[]; .alg == "ES256") then "ok" else "bad" end' <<<"$body")"
    expect_value "JWKS carries no private key material" 0 "$(jq -r '[.keys[] | select(has("d"))] | length' <<<"$body")"
}

check_cors() {
    local headers
    if ! headers=$(curl -sS --max-time 15 --retry 3 --retry-delay 2 -o /dev/null -D - -X OPTIONS "$AUTH_URL/token" \
        -H "Origin: $CORS_ORIGIN" -H 'Access-Control-Request-Method: POST' \
        -H 'Access-Control-Request-Headers: apikey,authorization,content-type,x-client-info'); then
        log "FAILED: the CORS preflight to $AUTH_URL/token did not complete"
        FAILED=1
        return
    fi
    expect_value "a preflight from $CORS_ORIGIN may send the apikey header" 1 \
        "$(printf '%s' "$headers" | tr -d '\r' | grep -i '^access-control-allow-headers:' | grep -ic apikey)"
}

check_admin_hidden() {
    local status
    status=$(curl -sS --max-time 15 --retry 3 --retry-delay 2 -o /dev/null -w '%{http_code}' "$AUTH_URL/admin/users") || status=unreachable
    expect_value "the admin API answers 404 at the edge" 404 "$status"
}

check_sessions() {
    local state inactivity timebox
    state=$(docker inspect -f '{{.State.Status}}' "$GOTRUE_CONTAINER" 2>/dev/null || true)
    if [ "$state" != running ]; then
        log "skipped: $GOTRUE_CONTAINER is not running on this host, so the session limits (not shown by /settings) were not read"
        return
    fi
    inactivity=$(docker exec "$GOTRUE_CONTAINER" printenv GOTRUE_SESSIONS_INACTIVITY_TIMEOUT 2>/dev/null || true)
    timebox=$(docker exec "$GOTRUE_CONTAINER" printenv GOTRUE_SESSIONS_TIMEBOX 2>/dev/null || true)
    expect_value "sessions end after $WANT_INACTIVITY_TIMEOUT idle" "$WANT_INACTIVITY_TIMEOUT" "$inactivity"
    expect_value "no total session cap is set" "" "$timebox"
}

check_health
check_settings
check_jwks
check_cors
check_admin_hidden
check_sessions
[ "$FAILED" = 0 ] || { log "FAILED: gotrue check on $TIER ($AUTH_URL)"; exit 1; }
log "gotrue check passed on $TIER ($AUTH_URL)"
