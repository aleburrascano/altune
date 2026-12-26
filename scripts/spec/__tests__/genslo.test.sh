#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/genslo.mjs
fixture=$PWD/__tests__/fixtures/slo
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0
generated=apps/api/platform/monitoring/internal/core/slo_definitions.generated.go
indent='              '

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

tree() {
  local root
  root=$(mktemp -d "$work/t.XXXXXX")
  cp -r "$fixture/spec" "$root/spec"
  echo "$root"
}

mutate() {
  local file=$1 from=$2 to=$3
  node -e '
    const fs = require("node:fs");
    const [file, from, to] = process.argv.slice(1);
    const text = fs.readFileSync(file, "utf8");
    if (!text.includes(from)) process.exit(3);
    fs.writeFileSync(file, text.replace(from, () => to));
  ' "$file" "$from" "$to" || fail "test setup: '$from' is not in $file"
}

expect() {
  local want=$1 desc=$2 pattern=$3
  shift 3
  local out code=0
  out=$(node "$script" "$@" 2>&1) || code=$?
  [ "$code" = "$want" ] || { fail "$desc: want exit $want, got $code: $out"; return; }
  [ -z "$pattern" ] || grep -qF -- "$pattern" <<<"$out" || fail "$desc: output lacks '$pattern': $out"
}

root=$(tree)
expect 0 "a valid tree is generated" "wrote $generated" "$root"
expect 0 "a second generation finds the file current" "was already current" "$root"
expect 0 "--check passes on a fresh file" "13 SLOs and 8 queries" --check "$root"
file=$root/$generated
journeys=$root/apps/api/platform/monitoring/internal/adapters/persistence/testdata/slo_synth.generated.json
[ -s "$journeys" ] || fail "the generated journeys file is missing or empty"
printf '%s\n' '{}' >"$journeys"
expect 1 "--check fails on edited journeys" "slo_synth.generated.json differs from a fresh generation" --check "$root"
expect 0 "a generation rewrites the journeys file" "wrote apps/api/platform/monitoring/internal/adapters/persistence/testdata/slo_synth.generated.json" "$root"

printf '%s\n' "package core" >"$file"
expect 1 "--check fails on an edited file" "differs from a fresh generation" --check "$root"
rm "$file"
expect 1 "--check fails on a missing file" "differs from a fresh generation" --check "$root"
expect 0 "a generation after deleting the file writes it again" "wrote $generated" "$root"

if grep -qE '^\s*//|/\*' "$file"; then fail "the generated file holds a comment"; fi
grep -qF "'o''k'" "$file" || fail "an enum value with a quote was not doubled in the SQL"
grep -qF "interval '35000 milliseconds'" "$file" || fail "the grace of a query is not its largest limit plus 30 s"
grep -qF "interval '90000 milliseconds'" "$file" || fail "the grace of a query with another limit is not that limit plus 30 s"
grep -qF "GraceMillis: 35000}" "$file" || fail "a timed query does not carry its grace as GraceMillis"
grep -qF "GraceMillis: 0}" "$file" || fail "a query on one event does not carry a zero grace"
grep -qF "((s.payload->>'offline')::boolean = false) AND (e.payload IS NULL OR ((e.payload->>'ready')::boolean = true))" "$file" || fail "a start-side total predicate, or an end-side one that must still count an unanswered start, is not rendered as expected"
grep -qF 'Pending: []string{"download_queued", "download_done"}' "$file" || fail "an SLO on planned events is not marked pending"
grep -qF 'Name: "play-start-fast", Feature: "play", Tier: "headline", Shape: "timed", Target: 0.95, WindowDays: 28, Policy: "default"' "$file" || fail "a headline SLO lost its fields"
grep -qF 'WindowDays: 7' "$file" || fail "a one week window is not 7 days"
grep -qF 'Name: "default", Threshold: 14.4, LongSeconds: 3600, ShortSeconds: 300, MinTotal: 20, MinBad: 3' "$file" || fail "the alert thresholds are not read from _global.yaml"
grep -qF 'Shape: "route", Target: 0.99, WindowDays: 28, Policy: "", Events: nil, Pending: nil, Route: "POST /auth/v1/token", RouteNotStatus: 429, RouteNotRejectReason: ""' "$file" || fail "a route SLO is not carried with its route and its status rule"
grep -qF "FROM search_events s LEFT JOIN LATERAL (SELECT x.payload FROM search_events x" "$file" || fail "a discovery pair is not read from search_events on both sides"
signed_and_open="FROM client_events UNION ALL SELECT id, NULL::uuid AS user_id, event_type, event_id, correlation_id, payload, occurred_at, platform, app_version, false AS synced_from_prod FROM open_client_events) x WHERE (x.user_id IS NULL OR x.user_id = s.user_id) AND"
grep -qF "FROM search_events s LEFT JOIN LATERAL (SELECT x.payload FROM (SELECT id, user_id, event_type" "$file" || fail "a pair that starts in the discovery channel and ends in the operational one does not read the end from the signed-in and signed-out events"
grep -qF "$signed_and_open" "$file" || fail "a pair that starts in the discovery channel does not join a user-less operational end by correlation id alone"
grep -qF "FROM open_client_events) s LEFT JOIN LATERAL (SELECT x.payload FROM (SELECT id, user_id, event_type" "$file" || fail "an operational pair does not read both sides from the signed-in and signed-out events"
grep -qF "WHERE (s.user_id IS NULL OR x.user_id IS NULL OR x.user_id = s.user_id) AND" "$file" || fail "a user-less start or end is not joined to its other side by correlation id alone"
grep -qE "FROM client_events [sxe] " "$file" && fail "a query reads client_events directly, so a signed-out event is invisible to it"
grep -qF "NOT s.synced_from_prod" "$file" || fail "a query counts rows copied from prod"
grep -qF "NOT x.synced_from_prod" "$file" || fail "a query matches an end row copied from prod"
grep -qF "FROM search_events e WHERE e.event_type = " "$file" || fail "a single discovery event is not read from search_events"
fast=$(grep -o 'Name: "play-start-fast".*Query: "q[0-9]*"' "$file" | grep -o 'Query: "q[0-9]*"')
slow=$(grep -o 'Name: "play-start-tail".*Query: "q[0-9]*"' "$file" | grep -o 'Query: "q[0-9]*"')
if [ -z "$fast" ] || [ "$fast" != "$slow" ]; then fail "two SLOs on one pair with one total filter did not share a query ($fast, $slow)"; fi
[ "$(grep -c '{ID: "q' "$file")" = 8 ] || fail "the 12 event SLOs should make 8 queries"
grep -qF 'Name: "search-pick-first", Feature: "search", Tier: "diagnostic", Shape: "verdict"' "$file" || fail "a per-search SLO is not of the verdict shape"
grep -qF 'Events: []string{"pick_made", "search_left"}' "$file" || fail "a per-search SLO does not list both its events"
grep -qF "FROM (SELECT DISTINCT ON (e.user_id, e.search_id) e.event_type, e.payload, e.platform, e.app_version FROM search_events e WHERE e.search_id IS NOT NULL AND NOT e.synced_from_prod" "$file" || fail "a per-search query does not keep one row per search from search_events"
grep -qF "AND ((e.event_type = 'pick_made' AND TRUE) OR (e.event_type = 'search_left' AND ((e.payload->>'no_pick')::boolean = true) AND ((e.payload->>'refined_ms')::bigint >= 0)))" "$file" || fail "a per-search query does not pick the rows of the otherwise event by its keys"
grep -qF "AND NOT EXISTS (SELECT 1 FROM search_events p WHERE p.search_id = e.search_id AND p.user_id = e.user_id AND NOT p.synced_from_prod AND p.occurred_at < \$1::timestamptz AND ((p.event_type = 'pick_made' AND TRUE) OR (p.event_type = 'search_left' AND ((p.payload->>'no_pick')::boolean = true) AND ((p.payload->>'refined_ms')::bigint >= 0))))" "$file" || fail "a per-search query counts a search again in a later window instead of leaving out one with an earlier qualifying row"
grep -qF "ORDER BY e.user_id, e.search_id, (e.event_type = 'pick_made') DESC, e.occurred_at, e.id) e" "$file" || fail "a per-search query does not let the earliest end row win over the otherwise row"
grep -qF "count(*) FILTER (WHERE e.event_type = 'pick_made' AND ((e.payload->>'position')::bigint <= 0)) AS good_0" "$file" || fail "a per-search good count is not limited to the end event"

module=$work/module
mkdir -p "$module/core"
cp "$file" "$module/core/"
printf 'module slocheck\n\ngo 1.22\n' >"$module/go.mod"
printf 'package core\n\nfunc Count() int { return len(SLOSpecs()) + len(SLOQueries()) + len(SLOAlerts()) }\n' >"$module/core/count.go"
(cd "$module" && go vet ./...) || fail "the generated Go does not compile"

synth=$work/synth.json
node "$script" --synth "$root" >"$synth" 2>"$work/synth.err" || fail "--synth failed on a valid tree: $(cat "$work/synth.err")"
node "$script" --synth "$root" | cmp -s - "$synth" || fail "--synth is not deterministic"
shape=$(node "$PWD/__tests__/synthShape.mjs" "$synth") || fail "the synthetic journeys are wrong: $shape"

root=$(tree)
mutate "$root/spec/slo/play.yaml" "altune.app/end: audio_audible" $'altune.app/end: audio_audible\n    altune.app/pending: the end is sent only after sign-in'
expect 0 "an SLO held with a reason is generated" "wrote $generated" "$root"
held=$(node "$script" --synth "$root" | node -e '
  const out = JSON.parse(require("node:fs").readFileSync(0, "utf8"));
  const held = out.slos.filter((s) => s.held === true).map((s) => s.name);
  process.stdout.write(held.join(","));
')
[ "$held" = "play-download-fast,play-start-fast" ] || fail "the journeys must mark the SLO held by a reason and the one held by a planned event, got: $held"
grep -qF 'Name: "play-start-fast", Feature: "play", Tier: "headline", Shape: "timed", Target: 0.95, WindowDays: 28, Policy: "default", Events: []string{"play_requested", "audio_audible"}, Pending: []string{"the end is sent only after sign-in"}' "$root/$generated" || fail "a held SLO does not carry its reason in Pending"

root=$(tree)
mutate "$root/spec/slo/play.yaml" "altune.app/end: audio_audible" $'altune.app/end: audio_audible\n    altune.app/pending: " "'
expect 1 "a hold without a reason fails" "altune.app/pending must be the reason" "$root"

root=$(tree)
mutate "$root/spec/slo/play.yaml" "altune.app/end: audio_audible" $'altune.app/end: audio_audible\n    altune.app/platform: ios'
expect 0 "an SLO scoped to a platform is generated" "wrote $generated" "$root"
scoped=$root/$generated
grep -qF "s.platform = 'ios'" "$scoped" || fail "the start of a platform-scoped SLO is not filtered to its platform"
[ "$(grep -c '{ID: "q' "$scoped")" = 9 ] || fail "a platform-scoped SLO must not share a query with an unscoped one"

root=$(tree)
mutate "$root/spec/slo/play.yaml" "altune.app/end: audio_audible" $'altune.app/end: audio_audible\n    altune.app/platform: desktop'
expect 1 "a platform that no client reports fails" "altune.app/platform must be one of web, ios" "$root"

root=$(tree)
mutate "$root/spec/slo/play.yaml" "endWithinMs: 1000" $'endWithinMs: 1000\n'"${indent}bogusMax: 3"
expect 1 "an unknown key fails, naming it and the fields tried" "play-start-fast: good.bogusMax: no field bogus or bogus_max on audio_audible or play_requested" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "notOutcome: error" "count: 3"
expect 1 "a numeric key without an operator fails with the rename" "the numeric field count needs an operator in the key; rename it countMax" "$root"

root=$(tree)
mutate "$root/spec/slo/play.yaml" "endWithinMs: 1000" "endWithinMs: 9999999"
expect 1 "a value over the field maximum fails" "elapsed_ms must be from 0 to 600000" "$root"

root=$(tree)
mutate "$root/spec/slo/play.yaml" "altune.app/end: audio_audible" "altune.app/end: audio_audibel"
expect 1 "an annotation that is not a catalog event fails" 'must name an event in the catalog exactly, got "audio_audibel"' "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "altune.app/end: results_shown" "altune.app/end: user_action"
expect 1 "a legacy event fails" "user_action, which is legacy and not measured" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "notOutcome: error" "notOutcome: nope"
expect 1 "an enum value outside the catalog fails" "outcome must be one of ok, o'k, empty, error" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "notOutcome: error" "notOutcome: [error, empty]"
expect 0 "an enum list after not is none of its values" "wrote $generated" "$root"
grep -qF "(e.payload->>'outcome' NOT IN ('error', 'empty'))" "$root/$generated" || fail "notOutcome with a list does not read as NOT IN"
synth=$(node "$script" --synth "$root" | node -e '
  const all = JSON.parse(require("node:fs").readFileSync(0, "utf8")).slos;
  const slo = all.find((s) => s.name === "search-results-ok");
  const outcomes = (j) => j.map((e) => e.payload?.outcome).filter((v) => v !== undefined);
  console.log(JSON.stringify([outcomes(slo.good), outcomes(slo.bad)]));
')
grep -qE '^\[\["(ok|o'"'"'k)"\],\["(error|empty)"\]\]$' <<<"$synth" || fail "the journeys of a not list do not keep the good outside it and the bad inside it: $synth"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "notOutcome: error" "outcome: [ok, empty]"
expect 0 "an enum list is any of its values" "wrote $generated" "$root"
grep -qF "(e.payload->>'outcome' IN ('ok', 'empty'))" "$root/$generated" || fail "an outcome list does not read as IN"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "notOutcome: error" "notOutcome: [error, nope]"
expect 1 "a list value outside the catalog fails" "outcome must be one of ok, o'k, empty, error" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "notOutcome: error" "notOutcome: []"
expect 1 "an empty list fails" "a list needs at least one value" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "notOutcome: error" "notOutcome: [error, error]"
expect 1 "a list that names a value twice fails" "a list names each value once" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "notOutcome: error" "countMax: [1, 2]"
expect 1 "a list on a field that is not an enum fails" "only an enum field takes a list" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "notOutcome: error" "item: abc"
expect 1 "a field that holds an id cannot be compared" "item is of type id; only boolean, integer, number and enum fields can be compared" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "notStatus: 429" "notStatus: 99"
expect 1 "a route status outside HTTP fails" "good.notStatus: must be an HTTP status from 100 to 599" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "notStatus: 429" $'notStatus: 429\n'"${indent}bogus: 1"
expect 1 "a route key that is not a route rule fails" "a route SLO takes notStatus or notRejectReason besides its route" "$root"

root=$(tree)
total_route=$'        total:\n          metricSource:\n            metricSourceRef: api-routes\n            spec:\n'"${indent}route: POST /auth/v1/token"
mutate "$root/spec/slo/search.yaml" "$total_route" "$total_route"$'\n'"${indent}notStatus: 429"
expect 1 "a route SLO's total takes only the route" "total.notStatus: the total of a route SLO counts every request on the route, so it takes only a route" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "notStatus: 429" "notRejectReason: Expired"
expect 1 "a reject reason that is not lower snake case fails" "must be a reject reason in lower snake case" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "route: POST /auth/v1/token" "route: GET /other"
expect 1 "a route SLO whose good and total name different routes fails" "good and total must name the same route" "$root"

root=$(tree)
mutate "$root/spec/slo/play.yaml" "metricSourceRef: client-events" "metricSourceRef: client-event"
expect 1 "a metricSourceRef that is not a known source fails" "metricSourceRef must be client-events or api-routes" "$root"

root=$(tree)
mutate "$root/spec/slo/play.yaml" "altune.app/start: play_requested" "altune.app/start: audio_audible"
expect 1 "a pair that names one event twice fails" "a timed pair needs two events" "$root"

root=$(tree)
mutate "$root/spec/slo/_global.yaml" 'altune.app/min-bad: "3"' 'altune.app/min-bad: "x"'
expect 1 "an alert condition without its floor fails" "needs a positive threshold, lookbackWindow, alertAfter and the min-total and min-bad annotations" "$root"

root=$(tree)
mutate "$root/spec/slo/play.yaml" "service: play" "service: [play"
expect 1 "invalid YAML fails" "cannot be read as YAML" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "name: search-results-ok" "name: play-start-fast"
expect 1 "a name used twice fails" "the name is used twice" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "alertPolicyRef: default" "alertPolicyRef: other"
expect 1 "an alert policy that does not exist fails" 'alertPolicyRef "other" is not an AlertPolicy' "$root"

root=$(tree)
mutate "$root/spec/slo/play.yaml" "endWithinMs: 1000" $'endWithinMs: 1000\n'"${indent}bogusMax: 3"
mutate "$root/spec/slo/search.yaml" "notOutcome: error" "notOutcome: nope"
out=$(node "$script" "$root" 2>&1) || true
[ "$(grep -c 'no field\|must be one of' <<<"$out")" = 2 ] || fail "two broken SLOs were not both reported: $out"

root=$(tree)
rm -r "$root/spec/slo"
expect 1 "a missing SLO directory fails" "spec/slo: is missing" "$root"

root=$(tree)
rm "$root/spec/events/catalog.json"
expect 1 "a missing catalog fails" "spec/events/catalog.json: is missing" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" 'count: "1-5"' 'count: "5-1"'
expect 1 "a range that starts above its end fails" "the range starts above its end" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "countMax: 4" "countMin: 50"
expect 1 "generation fails when no value satisfies the predicates" "no value of count satisfies its predicates" "$root"
expect 1 "--synth fails when no value satisfies the predicates" "no value of count satisfies its predicates" --synth "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "notOutcome: error" "journey: results"
expect 1 "generation fails when an instance SLO has no bad instance" "search-results-ok: good has no predicate beyond total" "$root"
expect 1 "--synth fails when no bad instance exists" "search-results-ok: good has no predicate beyond total" --synth "$root"

root=$(tree)
mutate "$root/spec/events/catalog.json" '"meaning": "A search result list reached the screen.",' '"meaning": "A search result list reached the screen.", "session": { "none_when": { "field": "outcome", "values": ["ok", "empty"] } },'
conditional=$work/conditional.json
node "$script" --synth "$root" >"$conditional" 2>"$work/conditional.err" || fail "--synth failed on a conditional session: $(cat "$work/conditional.err")"
tables=$(node -e '
  const out = JSON.parse(require("node:fs").readFileSync(process.argv[1], "utf8"));
  const slo = out.slos.find((s) => s.name === "search-results-ok");
  const row = (e) => [e.table, e.payload.outcome].join(" ");
  process.stdout.write([row(slo.good[0]), row(slo.bad[0])].join(" "));
' "$conditional")
[ "$tables" = "open_client_events ok client_events error" ] || fail "an event whose payload meets its none_when goes to the open table and one that does not stays signed in, got: $tables"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "altune.app/per: search_id" "altune.app/per: user_id"
expect 1 "a per-search SLO on another key fails" "annotation altune.app/per must be search_id" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "altune.app/per: search_id" $'altune.app/per: search_id\n    altune.app/start: suggest_requested'
expect 1 "a per-search SLO with a start fails" "takes no altune.app/start" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "altune.app/otherwise: search_left" "altune.app/otherwise: search_lft"
expect 1 "an otherwise event that is not in the catalog fails" 'annotation altune.app/otherwise must name an event in the catalog exactly, got "search_lft"' "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "altune.app/otherwise: search_left" "altune.app/otherwise: play_requested"
expect 1 "an otherwise event of the operational channel fails" "altune.app/otherwise play_requested must be a discovery event" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "altune.app/otherwise: search_left" "altune.app/otherwise: pick_made"
expect 1 "an otherwise event equal to the end fails" "altune.app/otherwise and altune.app/end must name two events" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "    altune.app/per: search_id"$'\n' ""
expect 1 "an otherwise event without per fails" "annotation altune.app/per must be search_id" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" $'\n              otherwise:\n                noPick: true\n                refinedMsMin: 0' ""
expect 1 "a per-search SLO without otherwise keys fails" "total.otherwise must name the keys" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "noPick: true" "noPick: nope"
expect 1 "an otherwise key that is not a field of its event fails" "total.otherwise.noPick: no_pick" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "noPick: true" "bogusMax: 3"
expect 1 "an otherwise key that names no field fails" "total.otherwise.bogusMax: no field bogus or bogus_max on search_left" "$root"

root=$(tree)
mutate "$root/spec/slo/search.yaml" "              positionMax: 0" $'              positionMax: 0\n              otherwise:\n                noPick: true'
expect 1 "otherwise on good fails" "good: otherwise belongs on total" "$root"

expect 2 "an unknown option is a usage error" "usage:" --nope
expect 2 "two roots are a usage error" "usage:" "$root" "$root"

if [ "$failures" -gt 0 ]; then
  echo "genslo.test.sh: $failures failure(s)"
  exit 1
fi
echo "genslo.test.sh: ok"
