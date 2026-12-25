package contracttest

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/shared/redact"
	"context"
	"errors"
	"maps"
	"math"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"pgregory.net/rapid"
)

const ContractRoutePrefix core.RowName = "contract-route"

const (
	contractSecondAdd   = 10 * time.Minute
	contractTwoHours    = 2 * time.Hour
	contractWindowStart = 40 * time.Minute
	contractWindowEnd   = 90 * time.Minute
)

var contractHour = time.Date(2001, 3, 1, 10, 0, 0, 0, time.UTC)

func hourAt(sinceContractHour time.Duration) core.Hour {
	return core.HourOf(contractHour.Add(sinceContractHour))
}

type ReadableOutcomeStore interface {
	ports.OutcomeStore
	Stored(ctx context.Context, row core.RowName, hour core.Hour) (core.OutcomeDelta, error)
}

func OutcomeStoreContract(t *testing.T, newStore func(t *testing.T) ReadableOutcomeStore) {
	t.Helper()
	contracts := map[string]func(*testing.T, ReadableOutcomeStore){
		"two adds to the same hour add up":                 contractAddsAdd,
		"counts cover the hours from since to until only":  contractCountsCoverTheRange,
		"a status and a reason are told apart":             contractBadByStatusAndReason,
		"a route nothing was added for counts zero":        contractUnknownRoute,
		"a window starting inside an hour reads that hour": contractSinceInsideAnHour,
		"a window ending inside an hour reads that hour":   contractUntilInsideAnHour,
		"every status class counts toward the total":       contractEveryClassCounts,
		"one add writes each delta into its own hour":      contractEachDeltaKeepsItsHour,
		"the milliseconds of two adds add up":              contractSumsAdd,
		"latency buckets merge label by label":             contractBucketsMerge,
		"a cancelled call writes nothing and says so":      contractCancelledCall,
		"an add of no row is done without asking":          contractAddOfNoRow,
		"a route the table cannot hold is refused":         contractRouteBounds,
		"a refused add leaves stored rows as they were":    contractARefusedAddLeavesTheStoredRows,
		"one route and hour twice in one add is refused":   contractOneRowTwiceInOneAdd,
		"a count past the column's range is refused":       contractCountPastTheRange,
		"a refusal names its route so the log keeps it":    contractRefusalNamesItsRoute,
		"any adds add up inside any window":                contractDrawnAddsAndWindows,
	}
	for name, contract := range contracts {
		t.Run(name, func(t *testing.T) { contract(t, newStore(t)) })
	}
}

const (
	contractRequestMs     = 5
	contractRequestBucket = "5"
	contractRouteChars    = 200
)

type traffic struct {
	ok       uint64
	rejected uint64
	reasons  map[string]uint64
}

func (tr traffic) at(route core.RowName, hour core.Hour) core.OutcomeDelta {
	requests := tr.ok + tr.rejected
	return core.OutcomeDelta{
		Hour: hour, Row: route, Count2xx: tr.ok, Count4xx: tr.rejected, SumMs: contractRequestMs * requests,
		Buckets: map[string]uint64{contractRequestBucket: requests}, Reasons: tr.reasons,
	}
}

func addOrFail(t *testing.T, s ports.OutcomeStore, deltas ...core.OutcomeDelta) {
	t.Helper()
	if err := s.Add(t.Context(), deltas); err != nil {
		t.Fatalf("Add: %v", err)
	}
}

func QueryOrFail(t *testing.T, f core.OutcomeFilter) core.OutcomeQuery {
	t.Helper()
	q, err := core.ParseOutcomeQuery(f)
	if err != nil {
		t.Fatalf("ParseOutcomeQuery(%+v): %v", f, err)
	}
	return q
}

func countsOrFail(t *testing.T, s ports.OutcomeStore, f core.OutcomeFilter) core.OutcomeCounts {
	t.Helper()
	got, err := s.Counts(t.Context(), QueryOrFail(t, f))
	if err != nil {
		t.Fatalf("Counts: %v", err)
	}
	return got
}

func storedInContractHourOrFail(t *testing.T, s ReadableOutcomeStore, route core.RowName) core.OutcomeDelta {
	t.Helper()
	got, err := s.Stored(t.Context(), route, hourAt(0))
	if err != nil {
		t.Fatalf("Stored: %v", err)
	}
	return got
}

func contractAddsAdd(t *testing.T, s ReadableOutcomeStore) {
	route := ContractRoutePrefix + "-add"
	addOrFail(t, s, traffic{ok: 8, rejected: 2, reasons: map[string]uint64{"expired": 2}}.at(route, hourAt(0)))
	addOrFail(t, s, traffic{ok: 4, rejected: 1, reasons: map[string]uint64{"expired": 1, "revoked": 0}}.at(route, hourAt(contractSecondAdd)))

	got := countsOrFail(t, s, core.OutcomeFilter{Row: route, Bad: core.BadRejectReason("expired"), Since: contractHour, Until: contractHour.Add(time.Hour)})

	if got.Total() != 15 || got.Good() != 12 {
		t.Errorf("counts after two adds = %+v, want 15 total and 12 good, the 3 expired left out", got)
	}
}

func contractCountsCoverTheRange(t *testing.T, s ReadableOutcomeStore) {
	route := ContractRoutePrefix + "-range"
	for i := range 3 {
		addOrFail(t, s, traffic{ok: 10}.at(route, hourAt(time.Duration(i)*time.Hour)))
	}

	got := countsOrFail(t, s, core.OutcomeFilter{Row: route, Bad: core.BadRejectReason("expired"), Since: contractHour.Add(time.Hour), Until: contractHour.Add(contractTwoHours)})

	if got.Total() != 10 {
		t.Errorf("total of the one hour asked for = %d, want 10", got.Total())
	}
}

func contractBadByStatusAndReason(t *testing.T, s ReadableOutcomeStore) {
	route := ContractRoutePrefix + "-bad"
	addOrFail(t, s, traffic{ok: 7, rejected: 3, reasons: map[string]uint64{"status_429": 2, "expired": 1}}.at(route, hourAt(0)))
	window := core.OutcomeFilter{Row: route, Since: contractHour, Until: contractHour.Add(time.Hour)}

	byStatus := window
	byStatus.Bad = core.BadStatus(429)
	byReason := window
	byReason.Bad = core.BadRejectReason("expired")

	if got := countsOrFail(t, s, byStatus); got.Good() != 8 || got.Total() != 10 {
		t.Errorf("not status 429 = %+v, want 8 good of 10, the 2 bad left out", got)
	}
	if got := countsOrFail(t, s, byReason); got.Good() != 9 || got.Total() != 10 {
		t.Errorf("not reason expired = %+v, want 9 good of 10, the 1 bad left out", got)
	}
}

func contractUnknownRoute(t *testing.T, s ReadableOutcomeStore) {
	got := countsOrFail(t, s, core.OutcomeFilter{Row: ContractRoutePrefix + "-none", Bad: core.BadStatus(429), Since: contractHour, Until: contractHour.Add(time.Hour)})

	if got != (core.OutcomeCounts{}) {
		t.Errorf("counts of a route never added = %+v, want zero", got)
	}
}

func contractSinceInsideAnHour(t *testing.T, s ReadableOutcomeStore) {
	route := ContractRoutePrefix + "-inside"
	addOrFail(t, s, traffic{ok: 6}.at(route, hourAt(0)))

	got := countsOrFail(t, s, core.OutcomeFilter{Row: route, Bad: core.BadStatus(429), Since: contractHour.Add(contractWindowStart), Until: contractHour.Add(contractWindowEnd)})

	if got.Total() != 6 {
		t.Errorf("total of a window that starts inside the hour = %d, want the whole hour's 6", got.Total())
	}
}

func contractUntilInsideAnHour(t *testing.T, s ReadableOutcomeStore) {
	route := ContractRoutePrefix + "-until-inside"
	addOrFail(t, s, traffic{ok: 6}.at(route, hourAt(0)), traffic{ok: 4}.at(route, hourAt(time.Hour)))

	got := countsOrFail(t, s, core.OutcomeFilter{Row: route, Bad: core.BadStatus(429), Since: contractHour, Until: contractHour.Add(contractWindowEnd)})

	if got.Total() != 10 {
		t.Errorf("total of a window that ends inside the second hour = %d, want both hours' 10", got.Total())
	}
}

func contractEveryClassCounts(t *testing.T, s ReadableOutcomeStore) {
	route := ContractRoutePrefix + "-classes"
	addOrFail(t, s, core.OutcomeDelta{Hour: hourAt(0), Row: route, Count2xx: 1, Count4xx: 2, Count5xx: 4})

	got := countsOrFail(t, s, core.OutcomeFilter{Row: route, Bad: core.BadStatus(500), Since: contractHour, Until: contractHour.Add(time.Hour)})

	if got.Total() != 7 {
		t.Errorf("total of one 2xx, two 4xx and four 5xx = %d, want 7", got.Total())
	}
}

func contractEachDeltaKeepsItsHour(t *testing.T, s ReadableOutcomeStore) {
	route := ContractRoutePrefix + "-hours"
	addOrFail(t, s, traffic{ok: 3}.at(route, hourAt(0)), traffic{ok: 5}.at(route, hourAt(time.Hour)))

	inEarly := countsOrFail(t, s, core.OutcomeFilter{Row: route, Bad: core.BadStatus(429), Since: contractHour, Until: contractHour.Add(time.Hour)})
	inLate := countsOrFail(t, s, core.OutcomeFilter{Row: route, Bad: core.BadStatus(429), Since: contractHour.Add(time.Hour), Until: contractHour.Add(contractTwoHours)})

	if inEarly.Total() != 3 || inLate.Total() != 5 {
		t.Errorf("totals of the two hours = %d and %d, want 3 and 5: each delta in its own hour", inEarly.Total(), inLate.Total())
	}
}

func contractSumsAdd(t *testing.T, s ReadableOutcomeStore) {
	route := ContractRoutePrefix + "-sum"
	addOrFail(t, s, core.OutcomeDelta{Hour: hourAt(0), Row: route, Count2xx: 2, SumMs: 30})
	addOrFail(t, s, core.OutcomeDelta{Hour: hourAt(contractSecondAdd), Row: route, Count4xx: 1, SumMs: 12})

	got := storedInContractHourOrFail(t, s, route)

	if got.SumMs != 42 {
		t.Errorf("sum_ms after adds of 30 and 12 ms = %d, want 42", got.SumMs)
	}
}

func contractBucketsMerge(t *testing.T, s ReadableOutcomeStore) {
	route := ContractRoutePrefix + "-buckets"
	addOrFail(t, s, core.OutcomeDelta{Hour: hourAt(0), Row: route, Count2xx: 12, Buckets: map[string]uint64{"5": 10, "50": 2}})
	addOrFail(t, s, core.OutcomeDelta{Hour: hourAt(contractSecondAdd), Row: route, Count2xx: 4, Buckets: map[string]uint64{"5": 3, "+Inf": 1}})

	got := storedInContractHourOrFail(t, s, route)

	want := map[string]uint64{"5": 13, "50": 2, "+Inf": 1}
	if !maps.Equal(got.Buckets, want) {
		t.Errorf("latency_buckets after two adds = %v, want %v: each label adds up, and a label of one add alone is kept", got.Buckets, want)
	}
}

func contractCancelledCall(t *testing.T, s ReadableOutcomeStore) {
	route := ContractRoutePrefix + "-cancelled"
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()

	addErr := s.Add(cancelled, []core.OutcomeDelta{traffic{ok: 4}.at(route, hourAt(0))})
	_, countsErr := s.Counts(cancelled, QueryOrFail(t, core.OutcomeFilter{Row: route, Bad: core.BadStatus(500), Since: contractHour, Until: contractHour.Add(time.Hour)}))

	for call, err := range map[string]error{"Add": addErr, "Counts": countsErr} {
		if !errors.Is(err, context.Canceled) || errors.Is(err, core.ErrOutcomeStoreUnavailable) {
			t.Errorf("%s on a cancelled call = %v, want the caller's cancel and no outage", call, err)
		}
	}
	if got := storedInContractHourOrFail(t, s, route); got.Count2xx != 0 {
		t.Errorf("2xx stored by a cancelled Add = %d, want 0", got.Count2xx)
	}
}

func contractAddOfNoRow(t *testing.T, s ReadableOutcomeStore) {
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()

	for name, deltas := range map[string][]core.OutcomeDelta{"nil": nil, "an empty batch": {}} {
		if err := s.Add(cancelled, deltas); err != nil {
			t.Errorf("Add of %s on a cancelled call = %v, want nil: with nothing to write the store is not asked", name, err)
		}
	}
}

func contractRouteOf(characters int, filler string) core.RowName {
	head := ContractRoutePrefix + "-"
	return head + core.RowName(strings.Repeat(filler, characters-len(head)))
}

func contractRouteBounds(t *testing.T, s ReadableOutcomeStore) {
	cases := map[string]struct {
		route core.RowName
		kept  bool
	}{
		"an empty route is refused":                         {route: "", kept: false},
		"a route of 200 characters is kept":                 {route: contractRouteOf(contractRouteChars, "a"), kept: true},
		"a route of 200 characters in 2 bytes each is kept": {route: contractRouteOf(contractRouteChars, "é"), kept: true},
		"a route of 201 characters is refused":              {route: contractRouteOf(contractRouteChars+1, "a"), kept: false},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			beside := ContractRoutePrefix + "-beside-" + core.RowName(name)

			err := s.Add(t.Context(), []core.OutcomeDelta{traffic{ok: 1}.at(beside, hourAt(0)), traffic{ok: 2}.at(c.route, hourAt(0))})

			besideStored := storedInContractHourOrFail(t, s, beside).Count2xx
			switch {
			case c.kept && (err != nil || besideStored != 1 || storedInContractHourOrFail(t, s, c.route).Count2xx != 2):
				t.Errorf("an add with a route of %d characters = %v, want both deltas stored", utf8.RuneCountInString(string(c.route)), err)
			case !c.kept && (!errors.Is(err, core.ErrOutcomeRefused) || besideStored != 0):
				t.Errorf("an add with a route of %d characters = %v with %d stored beside it, want ErrOutcomeRefused and nothing of the add stored",
					utf8.RuneCountInString(string(c.route)), err, besideStored)
			}
		})
	}
}

func contractARefusedAddLeavesTheStoredRows(t *testing.T, s ReadableOutcomeStore) {
	route := ContractRoutePrefix + "-whole"
	addOrFail(t, s, traffic{ok: 1, reasons: map[string]uint64{"expired": 1}}.at(route, hourAt(0)))

	err := s.Add(t.Context(), []core.OutcomeDelta{
		traffic{ok: 2, reasons: map[string]uint64{"expired": 2}}.at(route, hourAt(0)),
		traffic{ok: 1}.at("", hourAt(0)),
	})

	got := storedInContractHourOrFail(t, s, route)
	if !errors.Is(err, core.ErrOutcomeRefused) || got.Count2xx != 1 || got.Buckets[contractRequestBucket] != 1 || got.Reasons["expired"] != 1 {
		t.Errorf("an add refused for its second delta = %v, and the stored row holds %d 2xx, %d in bucket %s and %d expired; want ErrOutcomeRefused and 1 of each, as before the add",
			err, got.Count2xx, got.Buckets[contractRequestBucket], contractRequestBucket, got.Reasons["expired"])
	}
}

const contractLargestCount = math.MaxInt64

func contractCountPastTheRange(t *testing.T, s ReadableOutcomeStore) {
	cases := map[string]struct {
		before core.OutcomeDelta
		add    core.OutcomeDelta
	}{
		"a count above the largest bigint": {
			add: core.OutcomeDelta{Count2xx: contractLargestCount + 1},
		},
		"a bucket count above the largest bigint": {
			add: core.OutcomeDelta{Count2xx: 1, Buckets: map[string]uint64{contractRequestBucket: contractLargestCount + 1}},
		},
		"a count that passes the largest bigint once added to the stored one": {
			before: core.OutcomeDelta{Count5xx: contractLargestCount},
			add:    core.OutcomeDelta{Count5xx: 1},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			route := ContractRoutePrefix + "-range-" + core.RowName(name)
			before, add := c.before, c.add
			before.Row, before.Hour, add.Row, add.Hour = route, hourAt(0), route, hourAt(0)
			addOrFail(t, s, before)

			err := s.Add(t.Context(), []core.OutcomeDelta{add})

			got := storedInContractHourOrFail(t, s, route)
			if !errors.Is(err, core.ErrOutcomeRefused) || got.Count2xx != before.Count2xx || got.Count5xx != before.Count5xx || got.Buckets[contractRequestBucket] != 0 {
				t.Errorf("an add past the range of a bigint = %v with %+v stored, want ErrOutcomeRefused and the row as it was before: %d 2xx and %d 5xx",
					err, got, before.Count2xx, before.Count5xx)
			}
		})
	}
}

func contractOneRowTwiceInOneAdd(t *testing.T, s ReadableOutcomeStore) {
	route := ContractRoutePrefix + "-twice"

	err := s.Add(t.Context(), []core.OutcomeDelta{traffic{ok: 1}.at(route, hourAt(0)), traffic{ok: 2}.at(route, hourAt(contractSecondAdd))})

	if stored := storedInContractHourOrFail(t, s, route).Count2xx; !errors.Is(err, core.ErrOutcomeRefused) || stored != 0 {
		t.Errorf("an add with two deltas for one route and hour = %v with %d stored, want ErrOutcomeRefused and nothing stored", err, stored)
	}
}

const contractLoggedRoute = "/v1/contract-route/{id}"

func contractRefusalNamesItsRoute(t *testing.T, s ReadableOutcomeStore) {
	row := core.RowName("GET " + contractLoggedRoute)
	refusals := map[string][]core.OutcomeDelta{
		"one route and hour twice":       {traffic{ok: 1}.at(row, hourAt(0)), traffic{ok: 2}.at(row, hourAt(contractSecondAdd))},
		"a count past a bigint range":    {{Hour: hourAt(0), Row: row, Count2xx: contractLargestCount + 1}},
		"a row name past 200 characters": {traffic{ok: 1}.at(row+core.RowName(strings.Repeat("x", 200)), hourAt(0))},
	}
	for name, deltas := range refusals {
		t.Run(name, func(t *testing.T) {
			err := s.Add(t.Context(), deltas)

			if logged := redact.LogError(err); !errors.Is(err, core.ErrOutcomeRefused) || !strings.Contains(logged, contractLoggedRoute) {
				t.Errorf("a refused add of %.40s logs %q, want ErrOutcomeRefused and the route %q kept by the log's redaction", deltas[0].Row, logged, contractLoggedRoute)
			}
		})
	}
}

const contractDrawnHours = 6

type drawnAdds struct {
	deltas       [][]core.OutcomeDelta
	since, until time.Time
}

func drawAdds(r *rapid.T, route core.RowName) drawnAdds {
	var drawn drawnAdds
	for range rapid.IntRange(1, 4).Draw(r, "adds") {
		var add []core.OutcomeDelta
		for _, h := range rapid.SliceOfNDistinct(rapid.IntRange(0, contractDrawnHours-1), 1, contractDrawnHours, rapid.ID[int]).Draw(r, "hours") {
			rejected := rapid.Uint64Range(0, 1000).Draw(r, "rejected")
			tr := traffic{ok: rapid.Uint64Range(0, 1000).Draw(r, "ok"), rejected: rejected, reasons: map[string]uint64{"expired": rapid.Uint64Range(0, rejected).Draw(r, "expired")}}
			add = append(add, tr.at(route, hourAt(time.Duration(h)*time.Hour)))
		}
		drawn.deltas = append(drawn.deltas, add)
	}
	minutes := contractDrawnHours * 60
	drawn.since = contractHour.Add(time.Duration(rapid.IntRange(0, minutes).Draw(r, "since minute")) * time.Minute)
	drawn.until = drawn.since.Add(time.Duration(rapid.IntRange(0, minutes).Draw(r, "minutes counted")) * time.Minute)
	return drawn
}

func (d drawnAdds) want() (total, bad uint64) {
	firstHour := d.since.Truncate(time.Hour)
	for _, add := range d.deltas {
		for _, delta := range add {
			if !delta.Hour.Start().Before(firstHour) && delta.Hour.Start().Before(d.until) {
				total += delta.Count2xx + delta.Count4xx + delta.Count5xx
				bad += delta.Reasons["expired"]
			}
		}
	}
	return total, bad
}

func contractDrawnAddsAndWindows(t *testing.T, s ReadableOutcomeStore) {
	draws := 0
	rapid.Check(t, func(r *rapid.T) {
		draws++
		route := ContractRoutePrefix + core.RowName("-drawn-"+strconv.Itoa(draws))
		drawn := drawAdds(r, route)
		for _, add := range drawn.deltas {
			if err := s.Add(t.Context(), add); err != nil {
				r.Fatalf("Add of %d rows: %v", len(add), err)
			}
		}

		got, err := s.Counts(t.Context(), QueryOrFail(t, core.OutcomeFilter{Row: route, Bad: core.BadRejectReason("expired"), Since: drawn.since, Until: drawn.until}))

		total, bad := drawn.want()
		if err != nil || got.Total() != total || got.Good() != total-bad {
			r.Fatalf("counts of %d adds from %s to %s = %+v, %v; want %d in all and %d expired: every hour from the one since falls in to before until",
				len(drawn.deltas), drawn.since, drawn.until, got, err, total, bad)
		}
	})
}
