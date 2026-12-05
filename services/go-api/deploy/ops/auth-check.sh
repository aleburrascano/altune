#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")/../.." || exit
. deploy/prod_host.sh

USAGE="usage: auth-check.sh <staging|prod> [base-url]"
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
BASE_URL=${2:-${AUTH_CHECK_URL:-$DEFAULT_URL}}
BASE_URL=${BASE_URL%/}
AUTH_URL="$BASE_URL/auth/v1"
FAILED=0

command -v curl >/dev/null || { log "FAILED: curl not found on PATH"; exit 1; }
command -v jq >/dev/null || { log "FAILED: jq not found on PATH"; exit 1; }

expect_value() {
    local label=$1 want=$2 got=$3
    if [ "$got" = "$want" ]; then
        log "ok: $label"
    else
        log "FAILED: $label (got '$got', want '$want')"
        FAILED=1
    fi
}

check_jwks() {
    local body
    if ! body=$(curl -fsS --max-time 15 --retry 3 --retry-delay 2 "$AUTH_URL/.well-known/jwks.json"); then
        log "FAILED: GET $AUTH_URL/.well-known/jwks.json did not answer 200"
        FAILED=1
        return
    fi
    expect_value "JWKS holds ES256 keys only, at least one" ok \
        "$(jq -r 'if (.keys | length) >= 1 and all(.keys[]; .alg == "ES256") then "ok" else "bad" end' <<<"$body")"
    expect_value "JWKS carries no private key material" 0 "$(jq -r '[.keys[] | select(has("d"))] | length' <<<"$body")"
}

check_error_shape() {
    local body
    body=$(curl -sS --max-time 15 --retry 3 --retry-delay 2 -X POST "$AUTH_URL/token?grant_type=bogus" \
        -H 'Content-Type: application/json' --data '{}') || body='{}'
    expect_value "an unsupported grant answers the client error shape" 'invalid_credentials 400' \
        "$(jq -r '"\(.error_code) \(.code)"' <<<"$body")"
}

check_bearer_required() {
    local body
    body=$(curl -sS --max-time 15 --retry 3 --retry-delay 2 "$AUTH_URL/user") || body='{}'
    expect_value "GET /user without a token answers no_authorization" no_authorization "$(jq -r '.error_code // empty' <<<"$body")"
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

check_jwks
check_error_shape
check_bearer_required
check_cors
check_admin_hidden
[ "$FAILED" = 0 ] || { log "FAILED: auth check on $TIER ($AUTH_URL)"; exit 1; }
log "auth check passed on $TIER ($AUTH_URL)"
