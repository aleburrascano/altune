package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"errors"
	"slices"
	"testing"
	"time"

	"pgregory.net/rapid"
)

func TestPostgresUpgradeStore_RandomRowsAreSelectedExactlyWhenTheGoSpecificationSaysSo(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)

	rapid.Check(t, func(rt *rapid.T) {
		now := clock.Now()
		tried := rapid.SampledFrom([]time.Duration{0, 10 * time.Minute, 5 * time.Hour}).Draw(rt, "triedAgo")
		row := core.UpgradeRow{
			Ready:                   rapid.Bool().Draw(rt, "ready"),
			HasAudio:                rapid.Bool().Draw(rt, "hasAudio"),
			Grade:                   rapid.SampledFrom([]core.Grade{"", core.GradeF, core.GradeD, core.GradeC, core.GradeB, core.GradeA, core.GradeAUser, core.BestAvailable}).Draw(rt, "grade"),
			SourceFormatID:          rapid.SampledFrom([]core.SourceFormatID{"", "18", "140"}).Draw(rt, "format"),
			SourceKbps:              rapid.SampledFrom([]int{0, 64, 112, 130}).Draw(rt, "kbps"),
			InPlaceGeneration:       rapid.IntRange(0, core.PipelineGeneration).Draw(rt, "inPlaceGeneration"),
			BestAvailableGeneration: rapid.IntRange(0, core.PipelineGeneration).Draw(rt, "bestAvailableGeneration"),
			JobQueued:               rapid.Bool().Draw(rt, "jobQueued"),
		}
		if rapid.Bool().Draw(rt, "hasSourceURL") {
			row.SourceURL = "https://www.youtube.com/watch?v=abcdefghijk"
		}
		if tried > 0 {
			at := now.Add(-tried)
			row.UpgradeTriedAt = &at
		}
		limits := core.UpgradeRules{
			Generation: core.PipelineGeneration, RetryAfter: time.Hour, MaxQueued: 1_000_000, Now: now,
			CheckInPlace:        rapid.Bool().Draw(rt, "checkInPlace"),
			LowBitrateFloorKbps: rapid.SampledFrom([]int{0, 112}).Draw(rt, "floor"),
		}

		id := insertRow(t, pool, row)
		selection := core.UpgradeSelection{
			Generation: limits.Generation, RetryAfter: limits.RetryAfter, MaxQueued: limits.MaxQueued,
			CheckInPlace: limits.CheckInPlace, LowBitrateFloorKbps: limits.LowBitrateFloorKbps,
			Upgradable: contracttest.Rules{}.Upgradable(),
		}
		inSQL := slices.Contains(among(candidatesOf(t, store, selection), id), id)

		if want := core.UpgradeEligible(row, limits); inSQL != want {
			rt.Fatalf("row %+v with %+v: SQL selects = %v, Go specification = %v", row, limits, inSQL, want)
		}
	})
}

func TestPostgresUpgradeStore_ASelectionWithoutUpgradableStatusesIsRefusedNotEmpty(t *testing.T) {
	dbtest.RequireIntegration(t)
	store := persistence.NewPostgresUpgradeStore(dbtest.Pool(t))

	_, err := store.Candidates(t.Context(), core.UpgradeSelection{Limit: 1, Generation: core.PipelineGeneration})

	if !errors.Is(err, persistence.ErrNoUpgradableStatuses) {
		t.Errorf("Candidates = %v, want ErrNoUpgradableStatuses", err)
	}
}
