#!/usr/bin/env bash
set -uo pipefail

HERE=$(cd "$(dirname "$0")/.." && pwd)
FAILURES=0
CASES=0
WORK=$(mktemp -d)
FAKE_PID=
trap 'stop_fake; rm -rf "$WORK"' EXIT

mkdir -p "$WORK/bin"
for tool in curl jq; do
    cat >"$WORK/bin/$tool" <<'EOF'
#!/usr/bin/env bash
echo "$(basename "$0") $*" >>"$STUB_LOG"
exit 99
EOF
    chmod +x "$WORK/bin/$tool"
done

fail() {
    printf 'FAIL: %s\n      %s\n' "$CASE" "$1"
    FAILURES=$((FAILURES + 1))
}

begin() {
    CASE=$1
    CASES=$((CASES + 1))
}

start_fake() {
    coproc FAKE { exec node "$HERE/__tests__/fake-api.mjs"; }
    read -r PORT <&"${FAKE[0]}"
    BASE="http://127.0.0.1:$PORT"
}

stop_fake() {
    if [ -n "$FAKE_PID" ]; then
        kill "$FAKE_PID" 2>/dev/null
        wait "$FAKE_PID" 2>/dev/null
        FAKE_PID=
    fi
}

control() {
    curl -s -o /dev/null "$BASE/__$1"
}

report() {
    OUT=$(env \
        PATH="${STUB_BIN:+$STUB_BIN:}$PATH" STUB_LOG="${STUB_LOG-}" COVERAGE_STAGING_URL="${URL_OVERRIDE-${BASE-}}" \
        COVERAGE_WINDOW_HOURS="${WINDOW-}" \
        SLO_PROOF_OBSERVE_EMAIL="${OBSERVE_EMAIL-observe@x}" SLO_PROOF_OBSERVE_PASSWORD="${OBSERVE_PASSWORD-pw}" \
        bash "$HERE/coverage-report.sh" "$@" 2>&1)
    RC=$?
}

expect() {
    local want=$1
    shift
    [ "$RC" = "$want" ] || fail "want exit $want, got $RC: $OUT"
    for needle in "$@"; do
        grep -qF -- "$needle" <<<"$OUT" || fail "output lacks '$needle': $OUT"
    done
}

refuse_case() {
    local label=$1
    shift
    begin "$label"
    : >"$WORK/calls.log"
    STUB_BIN="$WORK/bin" STUB_LOG="$WORK/calls.log" report "$@"
    expect 2 "refusing"
    [ ! -s "$WORK/calls.log" ] || fail "a tool ran before the refusal: $(cat "$WORK/calls.log")"
}

refuse_case "prod tier is refused" prod
refuse_case "prod tier is refused whatever its case" PROD
refuse_case "production tier is refused" production
refuse_case "main tier is refused" main

begin "a prod URL override is refused even on the staging tier"
: >"$WORK/calls.log"
STUB_BIN="$WORK/bin" STUB_LOG="$WORK/calls.log" URL_OVERRIDE=https://altune.app report staging
expect 2 "refusing https://altune.app"
[ ! -s "$WORK/calls.log" ] || fail "a tool ran before the refusal: $(cat "$WORK/calls.log")"

begin "plain http to the staging host is refused so the password never travels in clear"
URL_OVERRIDE=http://staging.altune.app report staging
expect 2 "refusing http://staging.altune.app"

begin "the old staging host is refused as a target"
URL_OVERRIDE=https://altune-staging.duckdns.org report staging
expect 2 "refusing https://altune-staging.duckdns.org"

begin "an unknown tier is a usage error"
report qa
expect 2 "unknown tier 'qa'"

begin "no tier is a usage error"
report
expect 2 "usage: coverage-report.sh staging"

begin "a missing observe password fails by name"
OBSERVE_PASSWORD='' report staging
expect 2 "SLO_PROOF_OBSERVE_PASSWORD is not set"

begin "a missing observe email fails by name"
OBSERVE_EMAIL='' report staging
expect 2 "SLO_PROOF_OBSERVE_EMAIL is not set"

begin "a window outside 1 to 168 is a usage error"
WINDOW=169 report staging
expect 2 "COVERAGE_WINDOW_HOURS must be a whole number from 1 to 168"

start_fake

begin "one normal report lists every platform, channel and refusal reason"
report staging
expect 0 \
    "coverage staging: window 24 h, since 2026-12-11T10:00:00Z, until 2026-12-12T10:00:00Z" \
    "platform web: 19 event(s), 9 refusal(s)" \
    "  client_events: 12 event(s), 5 type(s)" \
    "  open_client_events: 3 event(s), 1 type(s)" \
    "  refusals: invalid=2 unauthorized=0 too_large=0 rate_limited=7 unavailable=0 rejected=0" \
    "platform ios: 11 event(s), 1 refusal(s)" \
    "platform synthetic: 26 event(s), 0 refusal(s)" \
    "platform server: 6 event(s), 0 refusal(s)" \
    "platform other: 0 event(s), 3 refusal(s)" \
    "query time: 17 ms on the server,"
grep -qE 'ms round trip$' <<<"$OUT" || fail "the round trip is missing: $OUT"
grep -qF -- "tok-" <<<"$OUT" && fail "a token reached the output: $OUT"

begin "the report only reads: the one write is the sign-in"
seen=$(curl -s "$BASE/__seen")
[ "$(jq -r '[.[] | select(startswith("POST") and (endswith("/auth/v1/token") | not))] | length' <<<"$seen")" = 0 ] || fail "a write other than the sign-in reached the server: $seen"
[ "$(jq -r '[.[] | select(. == "GET /observe/telemetry/coverage")] | length' <<<"$seen")" = 1 ] || fail "the coverage route was not read exactly once: $seen"

begin "the window is sent as asked"
WINDOW=48 report staging
expect 0 "window 48 h"

begin "wrong credentials fail the sign-in without printing the password"
OBSERVE_PASSWORD=wrong-secret-value report staging
expect 1 "sign-in failed (HTTP 400) for the observe account"
grep -qF -- "wrong-secret-value" <<<"$OUT" && fail "the password reached the output: $OUT"

begin "an account that is not the operator is refused by the route"
OBSERVE_EMAIL=someone@x report staging
expect 1 "answered HTTP 403"

begin "a server error fails the report"
control "flag?key=status&value=500"
report staging
expect 1 "answered HTTP 500"
control "flag?key=status&value="

begin "an unreadable body fails the report"
control "flag?key=shape&value=broken"
report staging
expect 1 "answered 200 with an unreadable body"

stop_fake

printf '%s cases, %s failed\n' "$CASES" "$FAILURES"
[ "$FAILURES" = 0 ]
