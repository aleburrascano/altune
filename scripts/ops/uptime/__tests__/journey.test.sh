#!/usr/bin/env bash


set -uo pipefail

HERE=$(cd "$(dirname "$0")/.." && pwd)
FAILURES=0
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

PASSWORD='s3cret-"probe"-pw'
TOKEN='eyJ.probe-access-token.sig'
SIGNIN_BODY="{\"access_token\":\"$TOKEN\"}"
RESULTS_BODY='{"search_id":"5ea2c41d-0000-4000-8000-000000000001","query":"Bohemian Rhapsody","top_result":{"kind":"track","title":"Bohemian Rhapsody"},"sections":[]}'
EMPTY_BODY='{"search_id":"5ea2c41d-0000-4000-8000-000000000001","query":"Bohemian Rhapsody","sections":[]}'

mkdir -p "$WORK/bin"
cat >"$WORK/bin/curl" <<'EOF'
#!/usr/bin/env bash
out=
url=${*: -1}
echo "$*" >>"$STUB_DIR/argv.log"
while [ $# -gt 0 ]; do
    case "$1" in -o) out=$2; shift ;; esac
    shift
done
{ echo "ARGV $url"; cat; echo; } >>"$STUB_DIR/requests.log"
case "$url" in
    */auth/v1/token*) code=$STUB_SIGNIN_CODE body=$STUB_SIGNIN_BODY ;;
    */v1/search\?*) code=$STUB_SEARCH_CODE body=$STUB_SEARCH_BODY ;;
    *) code=404 body= ;;
esac
[ "$code" = "000" ] && { printf '000'; exit 7; }
printf '%s' "$body" >"$out"
printf '%s' "$code"
exit "${STUB_CURL_EXIT:-0}"
EOF
chmod +x "$WORK/bin/curl"

fail() {
    printf 'FAIL: %s\n      %s\n' "$CASE" "$1"
    FAILURES=$((FAILURES + 1))
}

run_probe() {
    : >"$WORK/requests.log"
    : >"$WORK/argv.log"
    env PATH="$WORK/bin:$PATH" STUB_DIR="$WORK" STUB_CURL_EXIT="${STUB_CURL_EXIT:-0}" \
        UPTIME_HEALTH_URL="${UPTIME_HEALTH_URL-https://api.example/health}" \
        UPTIME_AUTH_URL="${UPTIME_AUTH_URL-https://auth.example}" \
        UPTIME_PROBE_EMAIL="${UPTIME_PROBE_EMAIL-uptime-probe@altune.invalid}" \
        UPTIME_PROBE_PASSWORD="${UPTIME_PROBE_PASSWORD-$PASSWORD}" \
        STUB_SIGNIN_CODE="${STUB_SIGNIN_CODE:-200}" \
        STUB_SIGNIN_BODY="${STUB_SIGNIN_BODY-$SIGNIN_BODY}" \
        STUB_SEARCH_CODE="${STUB_SEARCH_CODE:-200}" \
        STUB_SEARCH_BODY="${STUB_SEARCH_BODY-$RESULTS_BODY}" \
        bash "$HERE/journey.sh" >"$WORK/out.log" 2>&1
    RC=$?
    unset STUB_CURL_EXIT UPTIME_HEALTH_URL UPTIME_AUTH_URL \
        UPTIME_PROBE_EMAIL UPTIME_PROBE_PASSWORD \
        STUB_SIGNIN_CODE STUB_SIGNIN_BODY STUB_SEARCH_CODE STUB_SEARCH_BODY
}

expect_rc() {
    [ "$RC" = "$1" ] || fail "expected exit $1, got $RC ($(tail -1 "$WORK/out.log"))"
}

expect_out() {
    grep -qF -- "$1" "$WORK/out.log" || fail "expected output to mention '$1', got: $(cat "$WORK/out.log")"
}

expect_no_secrets_printed() {
    ! grep -qF -- "$PASSWORD" "$WORK/out.log" || fail "the probe password was printed"
    ! grep -qF -- "$TOKEN" "$WORK/out.log" || fail "the access token was printed"
    ! grep -qF -e "$PASSWORD" -e "$TOKEN" "$WORK/argv.log" ||
        fail "a secret was passed to curl on argv"
}

expect_request() {
    grep -qF -- "$1" "$WORK/requests.log" || fail "expected a request carrying '$1'"
}

CASE="a 200 search with results passes, signed in as the probe account"
run_probe
expect_rc 0
expect_out "search 200 with 1 results"
expect_request "ARGV https://auth.example/auth/v1/token?grant_type=password"
expect_request '"password": "s3cret-\"probe\"-pw"'
expect_request "ARGV https://api.example/v1/search?q=Bohemian%20Rhapsody"
expect_request "Authorization: Bearer $TOKEN"
expect_no_secrets_printed
grep -qF "/v1/discovery" "$WORK/requests.log" && fail "asked the old discovery route"

CASE="the top result and every section's items are counted"
STUB_SEARCH_BODY='{"search_id":"5ea2c41d-0000-4000-8000-000000000001","query":"Bohemian Rhapsody","top_result":{"kind":"track"},"sections":[{"kind":"track","items":[{"kind":"track"},{"kind":"track"}],"has_more":false},{"kind":"artist","items":[{"kind":"artist"}],"has_more":false}]}' run_probe
expect_rc 0
expect_out "search 200 with 4 results"

CASE="sections with items and no top result still pass"
STUB_SEARCH_BODY='{"search_id":"5ea2c41d-0000-4000-8000-000000000001","query":"Bohemian Rhapsody","sections":[{"kind":"track","items":[{"kind":"track"}],"has_more":false}]}' run_probe
expect_rc 0
expect_out "search 200 with 1 results"

CASE="a rejected sign-in fails at the sign-in stage and never searches"
STUB_SIGNIN_CODE=400 STUB_SIGNIN_BODY='{"error":"invalid_grant"}' run_probe
expect_rc 1
expect_out "::error::find-music journey probe: sign-in failed (HTTP 400)"
grep -qF "/v1/search" "$WORK/requests.log" && fail "searched after a failed sign-in"
expect_no_secrets_printed

CASE="an unreachable auth server fails at the sign-in stage"
STUB_SIGNIN_CODE=000 run_probe
expect_rc 1
expect_out "sign-in failed (HTTP 000)"

CASE="a 200 sign-in without an access_token fails at the sign-in stage"
STUB_SIGNIN_BODY='{"user":{}}' run_probe
expect_rc 1
expect_out "sign-in answered 200 without an access_token"

CASE="a 200 sign-in with an empty access_token fails at the sign-in stage"
STUB_SIGNIN_BODY='{"access_token":""}' run_probe
expect_rc 1
expect_out "::error::find-music journey probe: sign-in answered 200 without an access_token"
grep -qF "/v1/search" "$WORK/requests.log" && fail "searched with an empty access_token"

CASE="a non-200 search fails at the search stage, naming the API's code"
STUB_SEARCH_CODE=503 STUB_SEARCH_BODY='{"code":"all_providers_failed"}' run_probe
expect_rc 1
expect_out "::error::find-music journey probe: search failed (HTTP 503, all_providers_failed)"
expect_no_secrets_printed

CASE="a rejected token (401) fails at the search stage"
STUB_SEARCH_CODE=401 STUB_SEARCH_BODY='not json' run_probe
expect_rc 1
expect_out "search failed (HTTP 401)"

CASE="a sign-in that timed out after its 200 status line fails"
STUB_CURL_EXIT=28 run_probe
expect_rc 1
expect_out "sign-in failed (HTTP 000)"

CASE="a 200 search with zero results fails"
STUB_SEARCH_BODY="$EMPTY_BODY" run_probe
expect_rc 1
expect_out "::error::find-music journey probe: search answered 200 with zero results"

CASE="a 200 search with an unreadable body fails"
STUB_SEARCH_BODY='<html>bad gateway</html>' run_probe
expect_rc 1
expect_out "search answered 200 with an unreadable body"

for secret in UPTIME_HEALTH_URL UPTIME_AUTH_URL \
    UPTIME_PROBE_EMAIL UPTIME_PROBE_PASSWORD; do
    CASE="an unset ${secret} fails naming it, before any request"
    declare "$secret="
    run_probe
    expect_rc 1
    expect_out "::error::find-music journey probe: secret ${secret} is not set"
    [ -s "$WORK/requests.log" ] && fail "made a request with ${secret} unset"
done

CASE="health.sh fails with ::error:: when HEALTH_URL is unset"
HEALTH_URL='' PATH="$WORK/bin:$PATH" bash "$HERE/health.sh" >"$WORK/out.log" 2>&1
RC=$?
expect_rc 1
expect_out "::error::UPTIME_HEALTH_URL"


for secret in UPTIME_HEALTH_URL UPTIME_AUTH_URL \
    UPTIME_PROBE_EMAIL UPTIME_PROBE_PASSWORD; do
    CASE="a secret absent from the environment (${secret}) fails naming it, before any request"
    : >"$WORK/requests.log"
    other_secrets=()
    for s in UPTIME_HEALTH_URL=https://api.example/health \
        UPTIME_AUTH_URL=https://auth.example \
        UPTIME_PROBE_EMAIL=uptime-probe@altune.invalid \
        UPTIME_PROBE_PASSWORD=pw; do
        [ "${s%%=*}" = "$secret" ] || other_secrets+=("$s")
    done
    env -u "$secret" PATH="$WORK/bin:$PATH" STUB_DIR="$WORK" \
        STUB_SIGNIN_CODE=200 STUB_SIGNIN_BODY="$SIGNIN_BODY" \
        STUB_SEARCH_CODE=200 STUB_SEARCH_BODY="$RESULTS_BODY" \
        "${other_secrets[@]}" \
        bash "$HERE/journey.sh" >"$WORK/out.log" 2>&1
    RC=$?
    expect_rc 1
    expect_out "::error::find-music journey probe: secret ${secret} is not set"
    [ -s "$WORK/requests.log" ] && fail "made a request with ${secret} absent"
done

CASE="the sign-in sends no apikey header"
run_probe
expect_rc 0
! grep -qiF 'apikey' "$WORK/requests.log" "$WORK/argv.log" ||
    fail "the sign-in carried an apikey header"

CASE="the sign-in body names the probe account's email"
run_probe
expect_rc 0
grep -qE '"email": ?"uptime-probe@altune.invalid"' "$WORK/requests.log" ||
    fail "the sign-in body did not carry the probe email"

CASE="a password with a backslash is sent JSON-escaped"
UPTIME_PROBE_PASSWORD='back\slash' run_probe
expect_rc 0
grep -qE '"password": ?"back\\\\slash"' "$WORK/requests.log" ||
    fail "the password was not JSON-escaped in the sign-in body: $(cat "$WORK/requests.log")"

CASE="the API base keeps a path prefix in front of /health"
UPTIME_HEALTH_URL='https://gw.example/api/health' run_probe
expect_rc 0
expect_request "ARGV https://gw.example/api/v1/search?q=Bohemian%20Rhapsody"

CASE="a 200 search with null sections fails"
STUB_SEARCH_BODY='{"search_id":"5ea2c41d-0000-4000-8000-000000000001","sections":null}' run_probe
expect_rc 1
expect_out "::error::"

CASE="a 200 search body without a sections field fails"
STUB_SEARCH_BODY='{"search_id":"5ea2c41d-0000-4000-8000-000000000001","top_result":{"kind":"track"}}' run_probe
expect_rc 1
expect_out "::error::"

CASE="a 200 search whose sections is a string fails"
STUB_SEARCH_BODY='{"search_id":"5ea2c41d-0000-4000-8000-000000000001","sections":"Bohemian Rhapsody"}' run_probe
expect_rc 1
expect_out "::error::find-music journey probe: search answered 200 with an unreadable body"

CASE="a 200 search whose sections is an object fails"
STUB_SEARCH_BODY='{"search_id":"5ea2c41d-0000-4000-8000-000000000001","sections":{"kind":"track"}}' run_probe
expect_rc 1
expect_out "::error::find-music journey probe: search answered 200 with an unreadable body"

for stage in "401 search" "zero results" "unreadable search" "sign-in timeout" "no token"; do
    CASE="the ${stage} failure prints neither the password nor the token"
    case "$stage" in
        "401 search") STUB_SEARCH_CODE=401 STUB_SEARCH_BODY='{"code":"unauthorized"}' run_probe ;;
        "zero results") STUB_SEARCH_BODY="$EMPTY_BODY" run_probe ;;
        "unreadable search") STUB_SEARCH_BODY='<html>bad gateway</html>' run_probe ;;
        "sign-in timeout") STUB_CURL_EXIT=28 run_probe ;;
        "no token") STUB_SIGNIN_BODY='{"user":{}}' run_probe ;;
    esac
    expect_rc 1
    expect_no_secrets_printed
done

if [ "$FAILURES" -gt 0 ]; then
    printf '\n%d uptime-journey check(s) failed\n' "$FAILURES"
    exit 1
fi
printf 'uptime-journey: all checks passed\n'
