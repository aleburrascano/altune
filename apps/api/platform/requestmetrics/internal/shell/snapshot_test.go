package shell_test

import (
	"altune/api/platform/requestmetrics/internal/shell"
	"testing"
	"time"

	"pgregory.net/rapid"
)

var bucketBoundsMs = []int64{1, 5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000}

func bucketOf(ms int64) int {
	for i, bound := range bucketBoundsMs {
		if ms <= bound {
			return i
		}
	}
	return len(bucketBoundsMs)
}

func TestSnapshot_EveryRequestLandsInOneBucketAndTheSumAddsItsMilliseconds(t *testing.T) {
	rapid.Check(t, func(r *rapid.T) {
		reg := shell.New(fixedNow)
		wantBuckets := make([]uint64, len(bucketBoundsMs)+1)
		var wantSum uint64
		durations := rapid.SliceOfN(rapid.Int64Range(-50, 20000), 1, 200).Draw(r, "milliseconds")
		for _, ms := range durations {
			reg.Observe("/r", time.Duration(ms)*time.Millisecond, 200)
			counted := max(ms, 0)
			wantSum += uint64(counted)
			wantBuckets[bucketOf(counted)]++
		}

		got := reg.Snapshot().Routes["/r"]

		if got.Count != uint64(len(durations)) || got.SumMs != wantSum {
			r.Fatalf("count, sum_ms = %d, %d, want %d, %d", got.Count, got.SumMs, len(durations), wantSum)
		}
		if len(got.Buckets) != len(wantBuckets) {
			r.Fatalf("buckets = %+v, want %d", got.Buckets, len(wantBuckets))
		}
		for i, want := range wantBuckets {
			if got.Buckets[i].Count != want {
				r.Fatalf("bucket le %s = %d, want %d of %v", got.Buckets[i].LeMs, got.Buckets[i].Count, want, durations)
			}
		}
	})
}
