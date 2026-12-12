#!/usr/bin/env bash
set -euo pipefail

usage="usage: staging-proof.sh [send|verify] staging | settled staging <sync-finished-ms>   sends one good and one bad journey per SLO whose events are all live (search_events, client_events and the signed-out open_client_events) through the real event routes as platform 'synthetic', then reads /observe/slos to show each SLO counted them; with no mode it runs send then verify; send records the counts it started from in the state file, verify checks them against /observe/slos (every driven SLO gained a good and a bad instance, every SLO the spec holds, by a planned event or a hold reason, reads pending-events, and an SLO a live server-only event feeds is neither sent nor asserted), settled checks that no event-fed SLO total (route SLOs and server-fed SLOs excluded) moved since a passing verify, once a rollup has run after the given sync end time (exit 3 until then), which is how a staging-sync run is shown not to count copied prod rows; env SLO_PROOF_SENDER_EMAIL, SLO_PROOF_SENDER_PASSWORD, SLO_PROOF_OBSERVE_EMAIL, SLO_PROOF_OBSERVE_PASSWORD, SLO_PROOF_STATE; this script refuses prod; exit 0 proven, 1 an assertion failed, 2 usage or refused tier or missing input, 3 the evaluator has not counted the journeys yet (rollups run hourly): run verify again later"

here=$(cd "$(dirname "$0")" && pwd)
sender="$here/synthetic-sender.mjs"
state=${SLO_PROOF_STATE:-${XDG_STATE_HOME:-$HOME/.local/state}/altune/slo-proof-staging.json}
allowed_host='^https?://(staging\.altune\.app|127\.0\.0\.1|localhost)(:[0-9]+)?$'

die() {
    echo "staging-proof: $1" >&2
    exit "${2:-2}"
}

case $# in
    1) mode=all tier=$1 sync_done= ;;
    2) mode=$1 tier=$2 sync_done= ;;
    3) mode=$1 tier=$2 sync_done=$3 ;;
    *) die "$usage" ;;
esac
case $mode in all | send | verify | settled) ;; *) die "$usage" ;; esac
[ "$mode" != settled ] || [[ $sync_done =~ ^[0-9]+$ ]] || die "settled needs the epoch milliseconds when the staging-sync finished: staging-proof.sh settled staging <sync-finished-ms>"
[ "$mode" = settled ] || [ -z "$sync_done" ] || die "$usage"

tier_lower=$(printf '%s' "$tier" | tr '[:upper:]' '[:lower:]')
case $tier_lower in
    staging) ;;
    prod | production | live | main) die "refusing tier '$tier': this proof sends synthetic events and prod has real users; it runs on staging only" ;;
    *) die "unknown tier '$tier': the only tier is staging" ;;
esac

base=${SLO_PROOF_STAGING_URL:-https://staging.altune.app}
base=${base%/}
[[ $base =~ $allowed_host ]] || die "refusing ${base}: the target must be staging.altune.app (or a loopback address for the self-test)"

for name in curl jq node; do
    command -v "$name" >/dev/null || die "$name is not installed"
done

need() {
    for name in "$@"; do
        [ -n "${!name:-}" ] || die "secret ${name} is not set"
    done
}

signin() {
    local email=$1 password=$2 body code
    body=$(mktemp)
    code=$(jq -n --arg email "$email" --arg password "$password" '{email: $email, password: $password}' |
        curl -s -o "$body" -w '%{http_code}' --max-time 20 -X POST -H 'Content-Type: application/json' \
            --data-binary @- "${base}/auth/v1/token?grant_type=password") || code=000
    if [ "$code" != 200 ]; then
        rm -f "$body"
        die "sign-in failed (HTTP ${code}) for a proof account" 1
    fi
    jq -er '.access_token | select(length > 0)' "$body" || {
        rm -f "$body"
        die "sign-in answered 200 without an access_token" 1
    }
    rm -f "$body"
}

observe() {
    local token=$1 body code
    body=$(mktemp)
    code=$(curl -s -o "$body" -w '%{http_code}' --max-time 30 --retry 2 -H @- "${base}/observe/slos" <<<"Authorization: Bearer ${token}") || code=000
    if [ "$code" != 200 ]; then
        rm -f "$body"
        die "GET /observe/slos answered HTTP ${code}; the observe account must be the tier's OVERSEER_PRINCIPAL_ID user and SLO_EVAL must be on" 1
    fi
    jq -ce 'select((.slos | type) == "array")' "$body" || {
        rm -f "$body"
        die "GET /observe/slos answered 200 with an unreadable body" 1
    }
    rm -f "$body"
}

counts_of() {
    jq -c '[.slos[] | {key: .name, value: {good, total}}] | from_entries'
}

do_send() {
    need SLO_PROOF_SENDER_EMAIL SLO_PROOF_SENDER_PASSWORD SLO_PROOF_OBSERVE_EMAIL SLO_PROOF_OBSERVE_PASSWORD
    local observe_token sender_token before run
    observe_token=$(signin "$SLO_PROOF_OBSERVE_EMAIL" "$SLO_PROOF_OBSERVE_PASSWORD")
    sender_token=$(signin "$SLO_PROOF_SENDER_EMAIL" "$SLO_PROOF_SENDER_PASSWORD")
    before=$(observe "$observe_token" | counts_of)
    run=$(SLO_PROOF_SENDER_TOKEN=$sender_token node "$sender" send "$base")
    mkdir -p "$(dirname "$state")"
    jq -n --argjson run "$run" --argjson before "$before" '$run + {before: $before}' >"$state.tmp"
    mv "$state.tmp" "$state"
    jq -r '"sent: \(.driven | length) SLO journeys (good and bad), events by channel \(.sent | to_entries | map("\(.key)=\(.value)") | join(" "))"' "$state"
}

do_verify() {
    need SLO_PROOF_OBSERVE_EMAIL SLO_PROOF_OBSERVE_PASSWORD
    [ -f "$state" ] || die "no state at $state: run 'staging-proof.sh send staging' first"
    local now plan verdicts failed waiting
    now=$(observe "$(signin "$SLO_PROOF_OBSERVE_EMAIL" "$SLO_PROOF_OBSERVE_PASSWORD")")
    plan=$(node "$sender" plan)
    verdicts=$(jq -rn --slurpfile state "$state" --argjson now "$now" --argjson plan "$plan" '
        ($state[0]) as $s
        | ($now.slos | map({key: .name, value: .}) | from_entries) as $cur
        | ($s.driven[] | .name as $n | $cur[$n] as $c
            | if $c == null then "FAIL\t\($n): missing from /observe/slos"
              elif ($c.status | IN("ok", "burning") | not) then "FAIL\t\($n): status \($c.status), want ok or burning"
              else (($s.before[$n] // {good: 0, total: 0}) as $b
                | ($c.total - $b.total) as $dt | ($c.good - $b.good) as $dg
                | if $dt >= 2 and $dg >= 1 and ($dt - $dg) >= 1
                  then "ok\t\($n): +\($dt) total, +\($dg) good, +\($dt - $dg) bad"
                  else "WAIT\t\($n): +\($dt) total and +\($dg) good so far, want +2 with one good and one bad" end)
              end),
          ($plan.pending[] | . as $n | $cur[$n] as $c
            | if $c == null then "FAIL\t\($n): missing from /observe/slos"
              elif $c.status == "pending-events" then "ok\t\($n): pending-events"
              else "FAIL\t\($n): status \($c.status), want pending-events because an event is planned" end),
          ($s.driven | map(.tables[]) | group_by(.) | map("ok\tchannel \(.[0]): \(length) driven SLO(s) counted") | .[]),
          ($s.sent | to_entries[] | "ok\tchannel \(.key): \(.value) event(s) accepted by the server at send")
    ')
    failed=$(grep -c '^FAIL' <<<"$verdicts" || true)
    waiting=$(grep -c '^WAIT' <<<"$verdicts" || true)
    printf '%s\n' "${verdicts//$'\t'/  }"
    if [ "$failed" -gt 0 ]; then
        die "$failed assertion(s) failed" 1
    fi
    if [ "$waiting" -gt 0 ]; then
        die "$waiting SLO(s) have not counted the journeys yet; the evaluator rolls up hourly, so run 'staging-proof.sh verify staging' again after the next rollup" 3
    fi
    jq --argjson now "$now" '. + {after: ($now | [.slos[] | {key: .name, value: {good, total}}] | from_entries)}' "$state" >"$state.tmp"
    mv "$state.tmp" "$state"
    echo "proven: every driven SLO counted its good and bad journey, every planned SLO reads pending-events"
}

do_settled() {
    need SLO_PROOF_OBSERVE_EMAIL SLO_PROOF_OBSERVE_PASSWORD
    [ -f "$state" ] || die "no state at $state: run send and a passing verify first"
    jq -e 'has("after")' "$state" >/dev/null || die "state at $state has no passing verify: run 'staging-proof.sh verify staging' until it passes"
    local full rolled now plan moved
    full=$(observe "$(signin "$SLO_PROOF_OBSERVE_EMAIL" "$SLO_PROOF_OBSERVE_PASSWORD")")
    rolled=$(jq -er '.last_rollup_ms | numbers' <<<"$full") || die "GET /observe/slos has no numeric last_rollup_ms, so a rollup after the sync cannot be shown" 1
    if [ "$rolled" -lt "$sync_done" ]; then
        die "the last rollup (${rolled} ms) is older than the sync (${sync_done} ms), so the totals have not been recounted since it; run settled again after the next hourly rollup" 3
    fi
    now=$(counts_of <<<"$full")
    plan=$(node "$sender" plan)
    moved=$(jq -rn --slurpfile state "$state" --argjson now "$now" --argjson plan "$plan" '
        $state[0].after as $a | (($plan.driven | map(.name)) + $plan.pending) as $fed
        | $now | to_entries[]
        | select(.key as $k | $fed | index($k))
        | select(.value.total !=($a[.key].total // 0) or .value.good != ($a[.key].good // 0))
        | "\(.key): total \($a[.key].total // 0) -> \(.value.total), good \($a[.key].good // 0) -> \(.value.good)"')
    if [ -n "$moved" ]; then
        echo "$moved" >&2
        die "SLO totals moved with no proof run in between: copied prod rows must not count on staging (staging-sync), so either a query lacks the synced_from_prod guard, or real traffic landed, or a UTC day passed and the 28-day window dropped its oldest day; rerun verify to re-baseline if it was traffic or the window" 1
    fi
    echo "settled: no SLO total moved since the passing verify"
}

case $mode in
    send) do_send ;;
    verify) do_verify ;;
    settled) do_settled ;;
    all)
        do_send
        do_verify
        ;;
esac
