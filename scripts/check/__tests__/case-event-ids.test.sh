#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/case-event-ids.mjs
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

new_tree() {
  local root=$work/$1
  mkdir -p "$root/spec/cases/telemetry" "$root/spec/cases/account"
  echo "$root"
}

cases() { printf '%s\n' "$3" >"$1/spec/cases/$2.json"; }

expect() {
  local want=$1 desc=$2 root=$3 pattern=$4 out code=0
  out=$(node "$script" "$root" 2>&1) || code=$?
  [ "$code" = "$want" ] || { fail "$desc: want exit $want, got $code: $out"; return; }
  [ -z "$pattern" ] || grep -qF -- "$pattern" <<<"$out" || fail "$desc: output lacks '$pattern': $out"
}

root=$(new_tree distinct)
cases "$root" telemetry/events '{"wire": [{"eventId": "e-1"}, {"eventId": "e-2", "nested": [{"eventId": "e-3"}]}]}'
cases "$root" account/events '{"wire": [{"eventId": "e-200"}]}'
expect 0 "distinct ids in two files pass" "$root" "all 4 event ids"

root=$(new_tree same-file)
cases "$root" telemetry/events '{"wire": [{"eventId": "e-101"}, {"eventId": "e-101"}]}'
expect 1 "an id used twice in one file fails" "$root" "eventId e-101 is used in spec/cases/telemetry/events.json and in spec/cases/telemetry/events.json"

root=$(new_tree two-files)
cases "$root" telemetry/events '{"wire": [{"eventId": "e-101"}]}'
cases "$root" account/events '{"wire": [{"eventId": "e-101"}]}'
expect 1 "an id used in two files fails, naming both" "$root" "spec/cases/account/events.json and in spec/cases/telemetry/events.json"

root=$(new_tree other-keys)
cases "$root" telemetry/events '{"outbox": [{"id": "x"}, {"id": "x"}], "wire": [{"event_id": "e-1"}, {"event_id": "e-1"}]}'
expect 0 "only eventId rows are held unique" "$root" "all 0 event ids"

root=$(new_tree bad-json)
cases "$root" telemetry/events '{not json'
expect 2 "a file that is not JSON could not be checked" "$root" "so nothing was checked"

root=$work/empty
mkdir -p "$root/spec/cases"
expect 2 "a tree with no case files could not be checked" "$root" "nothing to check"

out=$(node "$script" a b 2>&1) && fail "extra arguments pass" || grep -qF "usage:" <<<"$out" || fail "extra arguments lack the usage: $out"

[ "$failures" = 0 ] || { echo "case-event-ids tests: $failures failed"; exit 1; }
echo "case-event-ids tests ok"
