#!/usr/bin/env bash
set -euo pipefail

usage="usage: coverage-report.sh staging   reads GET /observe/telemetry/coverage as the operator and prints, per platform (web, ios, synthetic, server, other), the events seen in the window on each channel (client_events, search_events, open_client_events) and the refusals by reason, then the query time the server measured and the round trip; read-only, it sends no event and writes nothing; env SLO_PROOF_OBSERVE_EMAIL, SLO_PROOF_OBSERVE_PASSWORD (the staging OVERSEER_PRINCIPAL_ID user, the same one staging-proof.sh reads with), COVERAGE_WINDOW_HOURS (1 to 168, default 24), COVERAGE_STAGING_URL; this script refuses prod; exit 0 report printed, 1 the read failed or the answer was unreadable, 2 usage or refused tier or missing input"

allowed_host='^(https://staging\.altune\.app|https?://(127\.0\.0\.1|localhost)(:[0-9]+)?)$'
platforms='["web","ios","synthetic","server","other"]'
channels='["client_events","search_events","open_client_events"]'
reasons='["invalid","unauthorized","too_large","rate_limited","unavailable","rejected"]'

die() {
    echo "coverage-report: $1" >&2
    exit "${2:-2}"
}

[ $# -eq 1 ] || die "$usage"
tier_lower=$(printf '%s' "$1" | tr '[:upper:]' '[:lower:]')
case $tier_lower in
    staging) ;;
    prod | production | live | main) die "refusing tier '$1': the coverage report reads an operator route and prod is not part of this proof; it runs on staging only" ;;
    *) die "unknown tier '$1': the only tier is staging" ;;
esac

base=${COVERAGE_STAGING_URL:-https://staging.altune.app}
base=${base%/}
[[ $base =~ $allowed_host ]] || die "refusing ${base}: the target must be staging.altune.app over https (or a loopback address for the self-test)"

window=${COVERAGE_WINDOW_HOURS:-24}
if ! [[ $window =~ ^[0-9]+$ ]] || [ "$window" -lt 1 ] || [ "$window" -gt 168 ]; then
    die "COVERAGE_WINDOW_HOURS must be a whole number from 1 to 168, got '${window}'"
fi

for name in curl jq; do
    command -v "$name" >/dev/null || die "$name is not installed"
done

for name in SLO_PROOF_OBSERVE_EMAIL SLO_PROOF_OBSERVE_PASSWORD; do
    [ -n "${!name:-}" ] || die "secret ${name} is not set"
done

signin() {
    local body code
    body=$(mktemp)
    code=$(jq -n --arg email "$SLO_PROOF_OBSERVE_EMAIL" --arg password "$SLO_PROOF_OBSERVE_PASSWORD" '{email: $email, password: $password}' |
        curl -s -o "$body" -w '%{http_code}' --max-time 20 -X POST -H 'Content-Type: application/json' \
            --data-binary @- "${base}/auth/v1/token?grant_type=password") || code=000
    if [ "$code" != 200 ]; then
        rm -f "$body"
        die "sign-in failed (HTTP ${code}) for the observe account" 1
    fi
    jq -er '.access_token | select(length > 0)' "$body" || {
        rm -f "$body"
        die "sign-in answered 200 without an access_token" 1
    }
    rm -f "$body"
}

fetch() {
    local token=$1 body timing code seconds
    body=$(mktemp)
    timing=$(curl -s -o "$body" -w '%{http_code} %{time_total}' --max-time 30 --retry 2 -H @- \
        "${base}/observe/telemetry/coverage?window_hours=${window}" <<<"Authorization: Bearer ${token}") || timing="000 0"
    code=${timing%% *}
    seconds=${timing##* }
    if [ "$code" != 200 ]; then
        rm -f "$body"
        die "GET /observe/telemetry/coverage answered HTTP ${code}; the observe account must be the tier's OVERSEER_PRINCIPAL_ID user and the release must carry the route" 1
    fi
    jq -ce --argjson platforms "$platforms" --argjson channels "$channels" --argjson reasons "$reasons" --arg seconds "$seconds" '
        select(
            (.window_hours | type) == "number"
            and (.query_ms | type) == "number"
            and ([.platforms[].platform] == $platforms)
            and all(.platforms[]; ([.channels[].channel] == $channels) and (.refusals | keys | sort) == ($reasons | sort))
        ) | . + {round_trip_ms: (($seconds | tonumber) * 1000 | round)}' "$body" || {
        rm -f "$body"
        die "GET /observe/telemetry/coverage answered 200 with an unreadable body" 1
    }
    rm -f "$body"
}

render() {
    jq -r '
        "coverage staging: window \(.window_hours) h, since \(.since), until \(.until)",
        (.platforms[] |
            "platform \(.platform): \(.events_total) event(s), \(.refusals_total) refusal(s)",
            (.channels[] | "  \(.channel): \(.events) event(s), \(.event_types) type(s)"),
            "  refusals: \(.refusals | to_entries | map("\(.key)=\(.value)") | join(" "))"),
        "query time: \(.query_ms) ms on the server, \(.round_trip_ms) ms round trip"'
}

token=$(signin)
report=$(fetch "$token")
render <<<"$report"
