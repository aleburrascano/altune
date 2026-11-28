package contracttest_test

import (
	"altune/go-api/internal/overseer/internal/domain"
	"testing"
)

func TestSourceDownSnapshotsCarryAClassifiedReason(t *testing.T) {
	valid := map[string]bool{
		domain.ReasonAuth:      true,
		domain.ReasonThrottled: true,
		domain.ReasonDegraded:  true,
		domain.ReasonDown:      true,
	}
	for _, b := range realBuckets(t) {
		snap := b.Snapshot()
		if snap.State != domain.StateSourceDown {
			continue
		}
		if !valid[snap.Reason] {
			t.Errorf("bucket %q is source_down with reason %q, want one of auth/throttled/degraded/down", b.Meta().ID, snap.Reason)
		}
	}
}
