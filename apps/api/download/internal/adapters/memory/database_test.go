package memory_test

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/shared/clock"
	"context"
	"testing"
	"time"
)

func TestDatabase_PrunesNothingBecauseItKeepsEveryRow(t *testing.T) {
	outcomes, rejections := memory.NewDatabase(clock.Now).Retention()

	for name, pruner := range map[string]interface {
		Prune(context.Context, time.Time) (int64, error)
	}{"outcomes": outcomes, "rejections": rejections} {
		pruned, err := pruner.Prune(t.Context(), clock.Now())

		if pruned != 0 || err != nil {
			t.Fatalf("%s Prune = %d, %v, want 0 and no error", name, pruned, err)
		}
	}
}

func TestDatabase_HandsOutTheSameUpgradeRecordsEachTime(t *testing.T) {
	db := memory.NewDatabase(clock.Now)

	first, second := db.Upgrades(), db.Upgrades()
	if first != second {
		t.Fatal("Upgrades returned a fresh store on the second call, so a write through one is lost to the other")
	}
}
