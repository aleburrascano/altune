package contracttest_test

import (
	"altune/api/overseer/internal/core"
	"testing"
)

func TestSourceDownSnapshotsCarryAClassifiedReason(t *testing.T) {
	valid := map[string]bool{
		core.ReasonAuth:      true,
		core.ReasonThrottled: true,
		core.ReasonDegraded:  true,
		core.ReasonDown:      true,
	}
	for _, b := range realBuckets(t) {
		snap := b.Snapshot()
		if snap.State != core.StateSourceDown {
			continue
		}
		if !valid[snap.Reason] {
			t.Errorf("bucket %q is source_down with reason %q, want one of auth/throttled/degraded/down", b.Meta().ID, snap.Reason)
		}
	}
}
