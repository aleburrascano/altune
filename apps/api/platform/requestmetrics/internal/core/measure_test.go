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
