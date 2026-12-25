package core_test

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/shared/background"
	"errors"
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

	panicked := background.Try("merge", func() { into.Merge(from) })

	if panicked != nil || into.Count2xx != 1 || into.Buckets["5"] != 1 || into.Reasons["expired"] != 1 {
		t.Errorf("Merge into a row with no maps = panic %v and %+v, want 1 2xx, 1 in bucket 5 and 1 expired", panicked, into)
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
