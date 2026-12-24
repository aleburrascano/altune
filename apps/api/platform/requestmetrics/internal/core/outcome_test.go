package core_test

import (
	"altune/api/platform/requestmetrics/internal/core"
	"testing"

	"pgregory.net/rapid"
)

func TestOutcomeCounts_GoodIsWhatIsNotBad(t *testing.T) {
	cases := map[string]struct {
		counts core.OutcomeCounts
		want   uint64
	}{
		"bad within the total leaves the rest good": {counts: core.OutcomeCounts{Total: 10, Bad: 3}, want: 7},
		"bad above the total leaves nothing good":   {counts: core.OutcomeCounts{Total: 2, Bad: 5}, want: 0},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := c.counts.Good(); got != c.want {
				t.Errorf("Good of %+v = %d, want %d", c.counts, got, c.want)
			}
		})
	}
}

func TestOutcomeCounts_GoodNeverExceedsTheTotalAndAddsUpWithBad(t *testing.T) {
	rapid.Check(t, func(r *rapid.T) {
		counts := core.OutcomeCounts{Total: rapid.Uint64().Draw(r, "total"), Bad: rapid.Uint64().Draw(r, "bad")}

		good := counts.Good()

		if good > counts.Total {
			r.Fatalf("Good of %+v = %d, above the total", counts, good)
		}
		if counts.Bad <= counts.Total && good+counts.Bad != counts.Total {
			r.Fatalf("Good of %+v = %d, want good and bad to add up to the total", counts, good)
		}
	})
}
