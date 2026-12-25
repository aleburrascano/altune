package core_test

import (
	"altune/api/platform/requestmetrics/internal/core"
	"testing"
)

func TestBucketOfLabel_ReadsEveryLabelBackAsTheBucketThatWroteIt(t *testing.T) {
	for i := range core.NumBuckets {
		label := core.BucketLabel(i)
		if got := core.BucketOfLabel(label); got != i {
			t.Errorf("BucketOfLabel(%q) = %d, want bucket %d, the one that wrote it", label, got, i)
		}
	}
}

func TestBucketLabel_NamesEachBucketByItsUpperBoundInOrderAndTheLastPlusInf(t *testing.T) {
	want := []string{"1", "5", "10", "25", "50", "100", "250", "500", "1000", "2500", "5000", "+Inf"}

	got := make([]string, core.NumBuckets)
	for i := range got {
		got[i] = core.BucketLabel(i)
	}

	if len(got) != len(want) {
		t.Fatalf("labels = %q, want the %d of /observe/latency %q", got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("label of bucket %d = %q, want %q: the labels are %q", i, got[i], want[i], got)
		}
	}
}
