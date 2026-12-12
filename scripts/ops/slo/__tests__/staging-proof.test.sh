#!/usr/bin/env bash
set -uo pipefail

HERE=$(cd "$(dirname "$0")/.." && pwd)
FIXTURES="$HERE/__tests__/fixtures"
FAILURES=0
CASES=0
WORK=$(mktemp -d)
FAKE_PID=
trap 'stop_fake; rm -rf "$WORK"' EXIT

mkdir -p "$WORK/bin"
for tool in curl node; do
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
    coproc FAKE { exec node "$HERE/__tests__/fake-api.mjs" "${1-$FIXTURES/journeys.json}" "${2-$FIXTURES/catalog.json}"; }
    read -r PORT <&"${FAKE[0]}"
    export SLO_PROOF_STAGING_URL="http://127.0.0.1:$PORT"
}

stop_fake() {
    if [ -n "${FAKE_PID-}" ]; then
        kill "$FAKE_PID" 2>/dev/null
        wait "$FAKE_PID" 2>/dev/null
        FAKE_PID=
    fi
}

control() {
    curl -s -o /dev/null "$SLO_PROOF_STAGING_URL/__$1"
}

proof() {
    OUT=$(env \
        PATH="${STUB_BIN:+$STUB_BIN:}$PATH" STUB_LOG="${STUB_LOG-}" SLO_PROOF_STAGING_URL="${URL_OVERRIDE-${SLO_PROOF_STAGING_URL-}}" \
        SLO_PROOF_SENDER_EMAIL="${SENDER_EMAIL-sender@x}" SLO_PROOF_SENDER_PASSWORD="${SENDER_PASSWORD-pw}" \
        SLO_PROOF_OBSERVE_EMAIL="${OBSERVE_EMAIL-observe@x}" SLO_PROOF_OBSERVE_PASSWORD="${OBSERVE_PASSWORD-pw}" \
        SLO_PROOF_STATE="$WORK/state.json" SLO_PROOF_JOURNEYS="${JOURNEYS_OVERRIDE-$FIXTURES/journeys.json}" SLO_PROOF_CATALOG="${CATALOG_OVERRIDE-$FIXTURES/catalog.json}" \
        bash "$HERE/staging-proof.sh" "$@" 2>&1)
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
    STUB_BIN="$WORK/bin" STUB_LOG="$WORK/calls.log" proof "$@"
    expect 2 "refusing"
    [ ! -s "$WORK/calls.log" ] || fail "a tool ran before the refusal: $(cat "$WORK/calls.log")"
}

refuse_case "prod tier is refused" prod
refuse_case "prod tier is refused whatever its case" PROD
refuse_case "production tier is refused" production
refuse_case "send on prod is refused" send prod
refuse_case "verify on prod is refused" verify prod
refuse_case "settled on prod is refused" settled prod 1

begin "a prod URL override is refused even on the staging tier"
: >"$WORK/calls.log"
STUB_BIN="$WORK/bin" STUB_LOG="$WORK/calls.log" URL_OVERRIDE=https://altune.app proof staging
expect 2 "refusing https://altune.app"
[ ! -s "$WORK/calls.log" ] || fail "a tool ran before the refusal: $(cat "$WORK/calls.log")"

begin "an unknown tier is a usage error"
proof qa
expect 2 "unknown tier 'qa'"

begin "a missing observe password fails by name and prints no secret"
OBSERVE_PASSWORD='' proof staging
expect 2 "SLO_PROOF_OBSERVE_PASSWORD is not set"

start_fake

begin "send then verify before the rollup says to try again"
proof staging
expect 3 "sent: 3 SLO journeys" "open_client_events=5" "WAIT  search-fixture-live" "WAIT  play-fixture-live" "WAIT  signin-fixture-live" "have not counted the journeys yet"
grep -qF "ok  account-fixture-planned: pending-events" <<<"$OUT" || fail "the planned SLO was not asserted pending: $OUT"

begin "verify passes once the rollup counted a good and a bad journey on both channels"
control rollup
proof verify staging
expect 0 "ok  search-fixture-live: +2 total, +1 good, +1 bad" "ok  play-fixture-live: +2 total, +1 good, +1 bad" "ok  signin-fixture-live: +2 total, +1 good, +1 bad" "ok  channel search_events: 1 driven" "ok  channel client_events: 2 driven" "ok  channel open_client_events: 1 driven" "ok  account-fixture-planned: pending-events" "proven"

begin "both event channels received events as platform synthetic"
received=$(curl -s "$SLO_PROOF_STAGING_URL/__received")
[ "$(jq '[.[] | select(.table == "search_events")] | length' <<<"$received")" = 2 ] || fail "search_events did not get one good and one bad: $received"
[ "$(jq '[.[] | select(.table == "client_events")] | length' <<<"$received")" -ge 5 ] || fail "client_events did not get both journeys and the probe: $received"
[ "$(jq '[.[] | select(.type == "oauth_started")] | length' <<<"$received")" = 0 ] || fail "a planned event was sent: $received"

begin "the open channel gets the signed-out journey and its probe as platform web, with no token and UUID ids"
[ "$(jq '[.[] | select(.table == "open_client_events" and .type == "signin_submitted")] | length' <<<"$received")" = 2 ] || fail "open_client_events did not get one good and one bad signed-out start: $received"
[ "$(jq '[.[] | select(.table == "open_client_events" and .type == "screen_view")] | length' <<<"$received")" = 1 ] || fail "open_client_events did not get its probe: $received"
[ "$(jq '[.[] | select(.table == "open_client_events" and (.platform != "web" or .token))] | length' <<<"$received")" = 0 ] || fail "an open event carried the synthetic platform or a token: $received"
[ "$(jq '[.[] | select(.table != "open_client_events" and .token == false)] | length' <<<"$received")" = 0 ] || fail "a signed-in event went without a token: $received"

begin "an event the catalog makes signed-out by its payload goes to the open route, never to the signed-in one"
[ "$(jq '[.[] | select(.table == "open_client_events" and .type == "failure_shown")] | length' <<<"$received")" = 2 ] || fail "failure_shown with a sign-in area did not reach the open route as one good and one bad: $received"
[ "$(jq '[.[] | select(.table != "open_client_events" and .type == "failure_shown")] | length' <<<"$received")" = 0 ] || fail "failure_shown with a sign-in area was sent with a session: $received"

begin "an event only the server sends is never posted, and its SLO is listed as server-driven"
[ "$(jq '[.[] | select(.type == "grade_written")] | length' <<<"$received")" = 0 ] || fail "a server-only event was posted by the sender: $received"
plan=$(SLO_PROOF_JOURNEYS="$FIXTURES/journeys.json" SLO_PROOF_CATALOG="$FIXTURES/catalog.json" node "$HERE/synthetic-sender.mjs" plan)
[ "$(jq -c '.server' <<<"$plan")" = '["server-fixture-live"]' ] || fail "the plan does not list the server-driven SLO: $plan"
[ "$(jq '[.driven[].name | select(. == "server-fixture-live")] | length' <<<"$plan")" = 0 ] || fail "a server-driven SLO is in the driven list: $plan"

begin "an SLO the spec holds with a reason is not driven and must read pending-events"
[ "$(jq -c '[.pending[] | select(. == "held-fixture-live")]' <<<"$plan")" = '["held-fixture-live"]' ] || fail "the held SLO is not in the pending list: $plan"
[ "$(jq '[.driven[].name | select(. == "held-fixture-live")] | length' <<<"$plan")" = 0 ] || fail "a held SLO is in the driven list: $plan"
proof verify staging
expect 0 "ok  held-fixture-live: pending-events"

begin "settled passes when nothing moved"
proof settled staging 1
expect 0 "settled: no SLO total moved"

begin "settled ignores a route SLO whose total moved with every request"
control route
control rollup
proof settled staging 1
expect 0 "settled: no SLO total moved"

begin "settled without the sync end time is a usage error"
proof settled staging
expect 2 "settled needs the epoch milliseconds"

begin "settled does not pass before a rollup recounted after the sync"
sync_done=$(date +%s%3N)
control "copy?slo=search-fixture-live"
proof settled staging "$sync_done"
expect 3 "older than the sync"

begin "settled fails when copied rows moved a total"
control rollup
proof settled staging "$sync_done"
expect 1 "search-fixture-live: total 2 -> 3" "synced_from_prod"

begin "verify fails when a driven SLO reports a stale evaluator"
control "flag?key=stale&value=play-fixture-live"
proof verify staging
expect 1 "FAIL  play-fixture-live: status stale"

begin "verify fails when a planned SLO claims data"
control "flag?key=stale&value="
control "flag?key=pendingok&value=1"
proof verify staging
expect 1 "FAIL  account-fixture-planned: status ok, want pending-events"
control "flag?key=pendingok&value=0"

begin "the observe account without the principal fails on the 403"
OBSERVE_EMAIL=sender@x proof verify staging
expect 1 "HTTP 403"

begin "a wrong password fails and does not echo it"
OBSERVE_PASSWORD='not-the-password-123' proof verify staging
expect 1 "sign-in failed (HTTP 400)"
grep -qF 'not-the-password-123' <<<"$OUT" && fail "the password was printed: $OUT"

begin "a server refusing the events fails loudly and names the event"
control "flag?key=refuse&value=1"
proof send staging
expect 1 "refused results_shown"
control "flag?key=refuse&value=0"

rate_limit_case() {
    local label=$1 header=$2 before after limited_before limited_after
    begin "$label"
    before=$(curl -s "$SLO_PROOF_STAGING_URL/__received" | jq '[.[] | select(.table == "open_client_events")] | length')
    limited_before=$(curl -s "$SLO_PROOF_STAGING_URL/__limited" | jq .limited)
    control "flag?key=retryafter&value=$header"
    control "flag?key=limit&value=4"
    proof send staging
    expect 0 "sent: 3 SLO journeys"
    after=$(curl -s "$SLO_PROOF_STAGING_URL/__received" | jq '[.[] | select(.table == "open_client_events")] | length')
    limited_after=$(curl -s "$SLO_PROOF_STAGING_URL/__limited" | jq .limited)
    [ "$((limited_after - limited_before))" = 4 ] || fail "the fake did not rate limit four times, more than the attempts: $limited_before then $limited_after"
    [ "$((after - before))" = 5 ] || fail "each open event must arrive exactly once after the wait, got $((after - before)) new: $OUT"
    control "flag?key=retryafter&value=header"
}

rate_limit_case "a 429 on the open route is waited out by its Retry-After and no event is lost or doubled" header
rate_limit_case "a 429 with no Retry-After is waited out for a second and no event is lost or doubled" none

begin "a channel over its per-minute budget is paced, not refused, and every event still arrives once"
before=$(curl -s "$SLO_PROOF_STAGING_URL/__received" | jq '[.[] | select(.table == "client_events")] | length')
started=$(date +%s%3N)
SLO_PROOF_CHANNEL_BUDGET=3 SLO_PROOF_BUDGET_WINDOW_MS=3000 proof send staging
elapsed=$(($(date +%s%3N) - started))
expect 0 "sent: 3 SLO journeys"
after=$(curl -s "$SLO_PROOF_STAGING_URL/__received" | jq '[.[] | select(.table == "client_events")] | length')
sent=$(jq -r '.sent.client_events' "$WORK/state.json")
[ "$((after - before))" = "$sent" ] || fail "every client event must arrive exactly once, sent $sent and got $((after - before))"
[ "$sent" -gt 3 ] || fail "the fixture must send more client events than the budget of 3, sent $sent"
[ "$elapsed" -ge 1000 ] || fail "a send over its budget finished in ${elapsed} ms, so it was not paced"

begin "a budget that is not a positive whole number is a usage error"
SLO_PROOF_CHANNEL_BUDGET=0 proof send staging
expect 2 "SLO_PROOF_CHANNEL_BUDGET must be a positive whole number, got '0'"

begin "verify without a send names the missing state"
rm -f "$WORK/state.json"
proof verify staging
expect 2 "run 'staging-proof.sh send staging' first"

stop_fake

REPO=$(cd "$HERE/../../.." && pwd)
OPEN_LIMITS="$REPO/apps/api/platform/monitoring/internal/domain/open_client_event.go"
CLIENT_LIMITS="$REPO/apps/api/platform/monitoring/internal/adapters/handler/client_events.go"
SEARCH_LIMITS="$REPO/apps/api/search/internal/adapters/handler/search_rate_limit.go"
limit_of() {
    local value
    value=$(sed -nE "s/^[[:space:]]*$2[[:space:]]*[:=]+[[:space:]]*([0-9]+),?$/\1/p" "$1" | head -n 1)
    [ -n "$value" ] || {
        printf 'FAIL: could not read %s from %s\n' "$2" "$1"
        exit 1
    }
    echo "$value"
}
SCALE_MS=1500
ENFORCE=$(jq -nc --argjson ms "$SCALE_MS" \
    --argjson open "$(limit_of "$OPEN_LIMITS" ClientPerMinute)" --argjson openburst "$(limit_of "$OPEN_LIMITS" ClientBurst)" \
    --argjson client "$(limit_of "$CLIENT_LIMITS" defaultClientEventBudget)" \
    --argjson search "$(limit_of "$SEARCH_LIMITS" eventsPerMinute)" \
    '{windowMs: $ms, limits: {open_client_events: {perWindow: $open, burst: $openburst}, client_events: {perWindow: $client, burst: $client}, search_events: {perWindow: $search, burst: $search}}}')

begin "a full proof run stays inside every route's own limit, so no event is refused"
FAKE_ENFORCE=$ENFORCE start_fake "$REPO/apps/api/platform/monitoring/internal/adapters/persistence/testdata/slo_synth.generated.json" "$REPO/spec/events/catalog.json"
JOURNEYS_OVERRIDE="$REPO/apps/api/platform/monitoring/internal/adapters/persistence/testdata/slo_synth.generated.json" \
    CATALOG_OVERRIDE="$REPO/spec/events/catalog.json" SLO_PROOF_BUDGET_WINDOW_MS=$SCALE_MS proof send staging
expect 0 "sent:"
open_sent=$(jq -r '.sent.open_client_events' "$WORK/state.json")
burst=$(limit_of "$OPEN_LIMITS" ClientBurst)
[ "$open_sent" -gt "$burst" ] || fail "the real journeys must send more open events than the route's burst of $burst to prove the pacing, sent $open_sent"
refused=$(curl -s "$SLO_PROOF_STAGING_URL/__limited" | jq .limited)
[ "$refused" = 0 ] || fail "the sender went over a route's limit $refused time(s), each one a refusal in the coverage report"

stop_fake

printf '%s cases, %s failed\n' "$CASES" "$FAILURES"
[ "$FAILURES" = 0 ]
