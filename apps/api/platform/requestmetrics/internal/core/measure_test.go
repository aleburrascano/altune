package core_test

import (
	"altune/api/platform/requestmetrics/internal/core"
	"testing"
)

func TestBucketLabel_NamesEachBucketByItsUpperBoundInOrderAndTheLastPlusInf(t *testing.T) {
	want := []string{"1", "5", "10", "25", "50", "100", "250", "500", "1000", "2500", "5000", "+Inf"}

	got := make([]string, len(want))
	for i := range got {
		got[i] = core.BucketLabel(i)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Errorf("label of bucket %d = %q, want %q: the labels are %q", i, got[i], want[i], got)
		}
	}
}
