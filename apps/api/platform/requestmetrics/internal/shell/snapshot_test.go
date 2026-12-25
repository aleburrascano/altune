package shell_test

import (
	"altune/api/platform/requestmetrics/internal/shell"
	"testing"
	"time"

	"pgregory.net/rapid"
)

var leBoundsMs = []int64{1, 5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000}

func atMost(durations []int64, bound int64) uint64 {
	var n uint64
	for _, ms := range durations {
		if max(ms, 0) <= bound {
			n++
		}
	}
	return n
}

func onAndNextToABound() *rapid.Generator[int64] {
	return rapid.Custom(func(r *rapid.T) int64 {
		return rapid.SampledFrom(leBoundsMs).Draw(r, "bound") + rapid.Int64Range(-1, 1).Draw(r, "off by")
	})
}

func TestSnapshot_EveryRequestLandsInOneBucketAndTheSumAddsItsMilliseconds(t *testing.T) {
	rapid.Check(t, func(r *rapid.T) {
		reg := shell.New(fixedNow)
		var wantSum uint64
		durations := rapid.SliceOfN(rapid.OneOf(rapid.Int64Range(-50, 20000), onAndNextToABound()), 1, 200).Draw(r, "milliseconds")
		for _, ms := range durations {
			record(reg, "/r", time.Duration(ms)*time.Millisecond, 200)
			wantSum += uint64(max(ms, 0))
		}

		got := reg.Snapshot().Routes["/r"]

		if got.Count != uint64(len(durations)) || got.SumMs != wantSum {
			r.Fatalf("count, sum_ms = %d, %d, want %d, %d", got.Count, got.SumMs, len(durations), wantSum)
		}
		if len(got.Buckets) != len(leBoundsMs)+1 {
			r.Fatalf("buckets = %+v, want %d", got.Buckets, len(leBoundsMs)+1)
		}
		var cumulative uint64
		for i, b := range got.Buckets {
			cumulative += b.Count
			want := uint64(len(durations))
			if i < len(leBoundsMs) {
				want = atMost(durations, leBoundsMs[i])
			}
			if cumulative != want {
				r.Fatalf("buckets up to le %s hold %d, want %d: the requests of at most that many ms, of %v", b.LeMs, cumulative, want, durations)
			}
		}
	})
}
