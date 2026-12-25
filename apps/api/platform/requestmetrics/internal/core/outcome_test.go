package core_test

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/shared/background"
	"altune/api/shared/redact"
	"errors"
	"maps"
	"math"
	"math/bits"
	"slices"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"
)

func TestNewOutcomeCounts_RefusesMoreBadThanTotal(t *testing.T) {
	cases := map[string]struct {
		total, bad uint64
		ok         bool
		good       uint64
	}{
		"bad within the total":   {total: 10, bad: 3, ok: true, good: 7},
		"bad equal to the total": {total: 5, bad: 5, ok: true, good: 0},
		"bad above the total":    {total: 2, bad: 5},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := core.NewOutcomeCounts(c.total, c.bad)

			if c.ok && (err != nil || got.Total() != c.total || got.Good() != c.good) {
				t.Errorf("NewOutcomeCounts(%d, %d) = %+v with %d good, %v, want them kept with %d good", c.total, c.bad, got, got.Good(), err, c.good)
			}
			if !c.ok && !errors.Is(err, core.ErrOutcomeUnreadable) {
				t.Errorf("NewOutcomeCounts(%d, %d) = %+v, error %v, want ErrOutcomeUnreadable", c.total, c.bad, got, err)
			}
		})
	}
}

func TestOutcomeCounts_GoodNeverExceedsTheTotalAndAddsUpWithBad(t *testing.T) {
	rapid.Check(t, func(r *rapid.T) {
		total, bad := rapid.Uint64().Draw(r, "total"), rapid.Uint64().Draw(r, "bad")

		counts, err := core.NewOutcomeCounts(total, bad)
		if err != nil && bad <= total {
			r.Fatalf("NewOutcomeCounts(%d, %d) = %v, want counts", total, bad, err)
		}
		if err != nil {
			return
		}
		good := counts.Good()

		if good > counts.Total() {
			r.Fatalf("Good of %+v = %d, above the total", counts, good)
		}
		if good+bad != counts.Total() {
			r.Fatalf("Good of %+v = %d, want it and the %d bad to add up to the total", counts, good, bad)
		}
	})
}

func TestOutcomeDelta_MergeIntoARowWithNoMapsKeepsEveryCount(t *testing.T) {
	var into core.OutcomeDelta
	from := core.OutcomeDelta{Count2xx: 1, Buckets: map[string]uint64{"5": 1}, Reasons: map[string]uint64{"expired": 1}}

	var err error
	panicked := background.Try("merge", func() { err = into.Merge(from) })

	if panicked != nil || err != nil || into.Count2xx != 1 || into.Buckets["5"] != 1 || into.Reasons["expired"] != 1 {
		t.Errorf("Merge into a row with no maps = panic %v, error %v and %+v, want 1 2xx, 1 in bucket 5 and 1 expired", panicked, err, into)
	}
}

func TestHourOf_IsTheStartOfTheUTCHourTheInstantFallsIn(t *testing.T) {
	zones := []*time.Location{time.UTC, time.FixedZone("UTC+5:30", 5*3600+1800), time.FixedZone("UTC-9:45", -(9*3600 + 2700))}
	rapid.Check(t, func(r *rapid.T) {
		at := time.Unix(rapid.Int64Range(0, 4102444800).Draw(r, "seconds"), rapid.Int64Range(0, 999999999).Draw(r, "nanos")).
			In(rapid.SampledFrom(zones).Draw(r, "zone"))

		hour := core.HourOf(at).Start()

		minute, second, nano := hour.Minute(), hour.Second(), hour.Nanosecond()
		if hour.Location() != time.UTC || minute != 0 || second != 0 || nano != 0 || hour.After(at) || !at.Before(hour.Add(time.Hour)) {
			r.Fatalf("HourOf(%s) = %s, want the UTC instant on the hour at or before it, less than an hour before", at, hour)
		}
	})
}

func TestOutcomeDelta_IsStorableWhenEveryCountIsAtMostTheLargestStoredCount(t *testing.T) {
	const most, past uint64 = math.MaxInt64, math.MaxInt64 + 1
	cases := map[string]struct {
		delta core.OutcomeDelta
		want  bool
	}{
		"every count at the largest": {core.OutcomeDelta{
			Count2xx: most, Count4xx: most, Count5xx: most, SumMs: most,
			Buckets: map[string]uint64{"5": most}, Reasons: map[string]uint64{"expired": most},
		}, true},
		"a 2xx count past it":      {core.OutcomeDelta{Count2xx: past}, false},
		"a 4xx count past it":      {core.OutcomeDelta{Count4xx: past}, false},
		"a 5xx count past it":      {core.OutcomeDelta{Count5xx: past}, false},
		"a latency sum past it":    {core.OutcomeDelta{SumMs: past}, false},
		"a bucket count past it":   {core.OutcomeDelta{Buckets: map[string]uint64{"5": past}}, false},
		"a reason's count past it": {core.OutcomeDelta{Reasons: map[string]uint64{"expired": past}}, false},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := c.delta.Storable(); got != c.want {
				t.Errorf("Storable of %+v = %t, want %t, against the largest stored count %d", c.delta, got, c.want, most)
			}
		})
	}
}

func TestOutcomeDelta_MergeRefusesASumPastTheLargestStoredCountAndChangesNothing(t *testing.T) {
	const most uint64 = math.MaxInt64
	cases := map[string]struct {
		into, from core.OutcomeDelta
	}{
		"2xx counts":                          {core.OutcomeDelta{Count2xx: most}, core.OutcomeDelta{Count2xx: 1}},
		"4xx counts":                          {core.OutcomeDelta{Count4xx: 1}, core.OutcomeDelta{Count4xx: most}},
		"5xx counts":                          {core.OutcomeDelta{Count5xx: most}, core.OutcomeDelta{Count5xx: most}},
		"latency sums":                        {core.OutcomeDelta{SumMs: most}, core.OutcomeDelta{SumMs: 1}},
		"a bucket's counts":                   {core.OutcomeDelta{Buckets: map[string]uint64{"5": most}}, core.OutcomeDelta{Buckets: map[string]uint64{"5": 1}}},
		"a reason's counts":                   {core.OutcomeDelta{Reasons: map[string]uint64{"expired": most}}, core.OutcomeDelta{Reasons: map[string]uint64{"expired": 1}}},
		"a count past it alone, into nothing": {core.OutcomeDelta{}, core.OutcomeDelta{Count2xx: most + 1}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			before := c.into
			before.Buckets, before.Reasons = maps.Clone(c.into.Buckets), maps.Clone(c.into.Reasons)

			err := c.into.Merge(c.from)

			if !errors.Is(err, core.ErrOutcomeRefused) || !sameCounts(c.into, before) {
				t.Errorf("Merge of %+v into %+v = %v and %+v, want %v and the row unchanged", c.from, before, err, c.into, core.ErrOutcomeRefused)
			}
		})
	}
}

func TestOutcomeDelta_MergeKeepsASumAtTheLargestStoredCount(t *testing.T) {
	const most uint64 = math.MaxInt64
	into := core.OutcomeDelta{Count2xx: most - 1, Reasons: map[string]uint64{"expired": 1}}

	err := into.Merge(core.OutcomeDelta{Count2xx: 1, Reasons: map[string]uint64{"expired": most - 1}})

	if err != nil || into.Count2xx != most || into.Reasons["expired"] != most {
		t.Errorf("Merge to exactly the largest bigint = %v, %d 2xx and %d expired, want no error and %d each", err, into.Count2xx, into.Reasons["expired"], most)
	}
}

func bigintSum(a, b uint64) (uint64, bool) {
	sum, carry := bits.Add64(a, b, 0)
	return sum, carry == 0 && sum <= math.MaxInt64
}

func TestOutcomeDelta_MergeKeepsAnySumUpToTheLargestBigintAndRefusesAnySumPastIt(t *testing.T) {
	const most uint64 = math.MaxInt64
	count := rapid.OneOf(rapid.Uint64(), rapid.Uint64Range(most-1<<20, most+1<<20), rapid.Uint64Range(0, 1<<20))
	rapid.Check(t, func(r *rapid.T) {
		into2xx, from2xx := count.Draw(r, "into 2xx"), count.Draw(r, "from 2xx")
		intoExpired, fromExpired := count.Draw(r, "into expired"), count.Draw(r, "from expired")
		into := core.OutcomeDelta{Count2xx: into2xx, Reasons: map[string]uint64{"expired": intoExpired}}
		from := core.OutcomeDelta{Count2xx: from2xx, Reasons: map[string]uint64{"expired": fromExpired}}

		err := into.Merge(from)

		sum2xx, fits2xx := bigintSum(into2xx, from2xx)
		sumExpired, fitsExpired := bigintSum(intoExpired, fromExpired)
		if fits2xx && fitsExpired && (err != nil || into.Count2xx != sum2xx || into.Reasons["expired"] != sumExpired) {
			r.Fatalf("Merge of %d 2xx and %d expired into %d and %d = %v, %d and %d; want each sum kept, %d and %d, as neither passes %d",
				from2xx, fromExpired, into2xx, intoExpired, err, into.Count2xx, into.Reasons["expired"], sum2xx, sumExpired, most)
		}
		if (!fits2xx || !fitsExpired) && (!errors.Is(err, core.ErrOutcomeRefused) || into.Count2xx != into2xx || into.Reasons["expired"] != intoExpired) {
			r.Fatalf("Merge of %d 2xx and %d expired into %d and %d = %v, %d and %d; want ErrOutcomeRefused and the row unchanged, as a sum passes %d",
				from2xx, fromExpired, into2xx, intoExpired, err, into.Count2xx, into.Reasons["expired"], most)
		}
	})
}

func TestHoursOf_IsTheEarliestAndTheLatestHourInAnyOrder(t *testing.T) {
	hour := func(h int) core.Hour { return core.HourOf(time.Date(2026, 12, 11, h, 0, 0, 0, time.UTC)) }
	cases := map[string]struct {
		hours       []int
		first, last int
	}{
		"one row":               {[]int{4}, 4, 4},
		"the latest first":      {[]int{9, 3, 5}, 3, 9},
		"the earliest last":     {[]int{5, 9, 3}, 3, 9},
		"one hour on many rows": {[]int{7, 7, 7}, 7, 7},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var deltas []core.OutcomeDelta
			for _, h := range c.hours {
				deltas = append(deltas, core.OutcomeDelta{Hour: hour(h), Row: "GET /r"})
			}

			first, last := core.HoursOf(deltas)

			if first != hour(c.first) || last != hour(c.last) {
				t.Errorf("HoursOf rows at hours %v = %s to %s, want %s to %s", c.hours, first, last, hour(c.first), hour(c.last))
			}
		})
	}
}

func TestHoursOf_IsTheEarliestAndTheLatestOfAnyHoursInAnyOrder(t *testing.T) {
	start := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	rapid.Check(t, func(r *rapid.T) {
		hours := rapid.SliceOfN(rapid.IntRange(0, 38*24), 1, 50).Draw(r, "hours after the start")
		deltas := make([]core.OutcomeDelta, 0, len(hours))
		for _, h := range hours {
			deltas = append(deltas, core.OutcomeDelta{Hour: core.HourOf(start.Add(time.Duration(h) * time.Hour)), Row: "GET /r"})
		}

		first, last := core.HoursOf(deltas)

		wantFirst, wantLast := start.Add(time.Duration(slices.Min(hours))*time.Hour), start.Add(time.Duration(slices.Max(hours))*time.Hour)
		if !first.Start().Equal(wantFirst) || !last.Start().Equal(wantLast) {
			r.Fatalf("HoursOf rows %v hours after %s = %s to %s, want %s to %s", hours, start, first, last, wantFirst, wantLast)
		}
	})
}

func TestByHourThenRow_OrdersRowsByHourThenByRowName(t *testing.T) {
	at := func(h int, row core.RowName) core.OutcomeDelta {
		return core.OutcomeDelta{Hour: core.HourOf(time.Date(2026, 12, 11, h, 0, 0, 0, time.UTC)), Row: row}
	}
	deltas := []core.OutcomeDelta{at(2, "GET /a"), at(1, "POST /b"), at(1, "GET /c"), at(2, "DELETE /z"), at(1, "GET /a")}

	slices.SortFunc(deltas, core.ByHourThenRow)

	var got []string
	for _, d := range deltas {
		got = append(got, d.Hour.String()[11:13]+" "+string(d.Row))
	}
	want := []string{"01 GET /a", "01 GET /c", "01 POST /b", "02 DELETE /z", "02 GET /a"}
	if !slices.Equal(got, want) {
		t.Errorf("rows sorted by ByHourThenRow = %q, want %q", got, want)
	}
}

func outcomeDelta() *rapid.Generator[core.OutcomeDelta] {
	labels := []string{"1", "5", "250", "+Inf"}
	reasons := []string{"expired", "status_404", "other"}
	counts := rapid.MapOfN(rapid.SampledFrom(labels), rapid.Uint64Range(0, 1<<40), 0, len(labels))
	return rapid.Custom(func(r *rapid.T) core.OutcomeDelta {
		return core.OutcomeDelta{
			Count2xx: rapid.Uint64Range(0, 1<<40).Draw(r, "2xx"),
			Count4xx: rapid.Uint64Range(0, 1<<40).Draw(r, "4xx"),
			Count5xx: rapid.Uint64Range(0, 1<<40).Draw(r, "5xx"),
			SumMs:    rapid.Uint64Range(0, 1<<40).Draw(r, "sum"),
			Buckets:  counts.Draw(r, "buckets"),
			Reasons:  rapid.MapOfN(rapid.SampledFrom(reasons), rapid.Uint64Range(0, 1<<40), 0, len(reasons)).Draw(r, "reasons"),
		}
	})
}

func merged(r *rapid.T, deltas ...core.OutcomeDelta) core.OutcomeDelta {
	var into core.OutcomeDelta
	for _, d := range deltas {
		if err := into.Merge(d); err != nil {
			r.Fatalf("merge %+v into %+v: %v", d, into, err)
		}
	}
	return into
}

func sameCounts(a, b core.OutcomeDelta) bool {
	nonZero := func(m map[string]uint64) map[string]uint64 {
		kept := map[string]uint64{}
		for k, n := range m {
			if n != 0 {
				kept[k] = n
			}
		}
		return kept
	}
	return a.Count2xx == b.Count2xx && a.Count4xx == b.Count4xx && a.Count5xx == b.Count5xx && a.SumMs == b.SumMs &&
		maps.Equal(nonZero(a.Buckets), nonZero(b.Buckets)) && maps.Equal(nonZero(a.Reasons), nonZero(b.Reasons))
}

func TestOutcomeDelta_MergeAddsEveryCountInAnyOrderAndGrouping(t *testing.T) {
	rapid.Check(t, func(r *rapid.T) {
		a, b, c := outcomeDelta().Draw(r, "a"), outcomeDelta().Draw(r, "b"), outcomeDelta().Draw(r, "c")

		ab, ba := merged(r, a, b), merged(r, b, a)
		left, right := merged(r, merged(r, a, b), c), merged(r, a, merged(r, b, c))

		if !sameCounts(ab, ba) || !sameCounts(left, right) {
			r.Fatalf("a+b = %+v and b+a = %+v, (a+b)+c = %+v and a+(b+c) = %+v, want each pair the same", ab, ba, left, right)
		}
		if ab.Count2xx != a.Count2xx+b.Count2xx || ab.SumMs != a.SumMs+b.SumMs || ab.Buckets["5"] != a.Buckets["5"]+b.Buckets["5"] || ab.Reasons["expired"] != a.Reasons["expired"]+b.Reasons["expired"] {
			r.Fatalf("a+b = %+v of a = %+v and b = %+v, want each count the sum of the two", ab, a, b)
		}
	})
}

func TestParseOutcomeQuery_ARefusalNamesItsRouteSoTheLogKeepsIt(t *testing.T) {
	const route = "/v1/tracks/{trackId}"
	since := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	refusals := map[string]core.OutcomeFilter{
		"an end before the start names its route":             {Row: "GET " + route, Bad: core.BadStatus(429), Since: since.Add(time.Hour), Until: since},
		"no end names its route":                              {Row: "GET " + route, Bad: core.BadStatus(429), Since: since},
		"neither a status nor a reason names its route":       {Row: "GET " + route, Since: since, Until: since.Add(time.Hour)},
		"a status that is not a rejected one names its route": {Row: "GET " + route, Bad: core.BadStatus(200), Since: since, Until: since.Add(time.Hour)},
	}
	for name, f := range refusals {
		t.Run(name, func(t *testing.T) {
			_, err := core.ParseOutcomeQuery(f)

			if logged := redact.LogError(err); !strings.Contains(logged, route) {
				t.Errorf("ParseOutcomeQuery of %s logs %q, want the route %q kept by the log's redaction", f.Row, logged, route)
			}
		})
	}
}

func TestParseOutcomeQuery_RefusesAFilterThatCannotBeAnswered(t *testing.T) {
	since := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	until := since.Add(time.Hour)
	cases := map[string]struct {
		filter core.OutcomeFilter
		ok     bool
	}{
		"a status to leave out is answered":   {filter: core.OutcomeFilter{Row: "r", Bad: core.BadStatus(429), Since: since, Until: until}, ok: true},
		"a reason to leave out is answered":   {filter: core.OutcomeFilter{Row: "r", Bad: core.BadRejectReason("expired"), Since: since, Until: until}, ok: true},
		"a window of no time is answered":     {filter: core.OutcomeFilter{Row: "r", Bad: core.BadStatus(429), Since: since, Until: since}, ok: true},
		"neither a status nor a reason":       {filter: core.OutcomeFilter{Row: "r", Since: since, Until: until}},
		"an empty reason":                     {filter: core.OutcomeFilter{Row: "r", Bad: core.BadRejectReason(""), Since: since, Until: until}},
		"no row":                              {filter: core.OutcomeFilter{Bad: core.BadStatus(429), Since: since, Until: until}},
		"no start":                            {filter: core.OutcomeFilter{Row: "r", Bad: core.BadStatus(429), Until: until}},
		"no end":                              {filter: core.OutcomeFilter{Row: "r", Bad: core.BadStatus(429), Since: since}},
		"an end before the start":             {filter: core.OutcomeFilter{Row: "r", Bad: core.BadStatus(429), Since: until, Until: since}},
		"a status that is not a rejected one": {filter: core.OutcomeFilter{Row: "r", Bad: core.BadStatus(200), Since: since, Until: until}},
		"a reason spelled as a status's":      {filter: core.OutcomeFilter{Row: "r", Bad: core.BadRejectReason("status_503"), Since: since, Until: until}},
		"a reason spelled as the overflow's":  {filter: core.OutcomeFilter{Row: "r", Bad: core.BadRejectReason("other"), Since: since, Until: until}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := core.ParseOutcomeQuery(c.filter)

			if c.ok && err != nil {
				t.Errorf("ParseOutcomeQuery(%+v) = %v, want it answered", c.filter, err)
			}
			if !c.ok && !errors.Is(err, core.ErrInvalidOutcomeQuery) {
				t.Errorf("ParseOutcomeQuery(%+v) = error %v, want ErrInvalidOutcomeQuery", c.filter, err)
			}
		})
	}
}
