package core_test

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/shared/background"
	"altune/api/shared/redact"
	"errors"
	"maps"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"
)

func countsOrFail(t *testing.T, total, bad uint64) core.OutcomeCounts {
	t.Helper()
	counts, err := core.NewOutcomeCounts(total, bad)
	if err != nil {
		t.Fatalf("NewOutcomeCounts(%d, %d): %v", total, bad, err)
	}
	return counts
}

func TestOutcomeCounts_GoodIsWhatIsNotBad(t *testing.T) {
	cases := map[string]struct {
		total, bad uint64
		want       uint64
	}{
		"bad within the total leaves the rest good": {total: 10, bad: 3, want: 7},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := countsOrFail(t, c.total, c.bad).Good(); got != c.want {
				t.Errorf("Good of %d with %d bad = %d, want %d", c.total, c.bad, got, c.want)
			}
		})
	}
}

func TestNewOutcomeCounts_RefusesMoreBadThanTotal(t *testing.T) {
	cases := map[string]struct {
		total, bad uint64
		ok         bool
	}{
		"bad within the total":   {total: 10, bad: 3, ok: true},
		"bad equal to the total": {total: 5, bad: 5, ok: true},
		"bad above the total":    {total: 2, bad: 5},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := core.NewOutcomeCounts(c.total, c.bad)

			if c.ok && (err != nil || got.Total() != c.total || got.Bad() != c.bad) {
				t.Errorf("NewOutcomeCounts(%d, %d) = %+v, %v, want them kept", c.total, c.bad, got, err)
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
		if counts.Bad() <= counts.Total() && good+counts.Bad() != counts.Total() {
			r.Fatalf("Good of %+v = %d, want good and bad to add up to the total", counts, good)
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
		"a reason to leave out is answered":   {filter: core.OutcomeFilter{Row: "r", Bad: core.BadReason("expired"), Since: since, Until: until}, ok: true},
		"a window of no time is answered":     {filter: core.OutcomeFilter{Row: "r", Bad: core.BadStatus(429), Since: since, Until: since}, ok: true},
		"neither a status nor a reason":       {filter: core.OutcomeFilter{Row: "r", Since: since, Until: until}},
		"an empty reason":                     {filter: core.OutcomeFilter{Row: "r", Bad: core.BadReason(""), Since: since, Until: until}},
		"no row":                              {filter: core.OutcomeFilter{Bad: core.BadStatus(429), Since: since, Until: until}},
		"no start":                            {filter: core.OutcomeFilter{Row: "r", Bad: core.BadStatus(429), Until: until}},
		"no end":                              {filter: core.OutcomeFilter{Row: "r", Bad: core.BadStatus(429), Since: since}},
		"an end before the start":             {filter: core.OutcomeFilter{Row: "r", Bad: core.BadStatus(429), Since: until, Until: since}},
		"a status that is not a rejected one": {filter: core.OutcomeFilter{Row: "r", Bad: core.BadStatus(200), Since: since, Until: until}},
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
