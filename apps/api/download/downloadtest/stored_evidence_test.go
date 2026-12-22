package downloadtest_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/core"
	"testing"
	"time"
)

func TestStoredUpgradeProgress_IsReadBackByTheRealReader(t *testing.T) {
	progress := core.UpgradeProgress{Tries: 2, TriedAt: time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC), LastOutcome: "no_better_source", InPlaceGeneration: 4}

	got, err := evidence.ReadUpgradeProgress(downloadtest.StoredUpgradeProgress(progress))

	if err != nil || got != progress {
		t.Errorf("ReadUpgradeProgress = %+v, %v, want %+v", got, err, progress)
	}
}

func TestStoredEvidence_IsReadBackByTheRealReader(t *testing.T) {
	acquired := core.AcquisitionEvidence{Grade: core.GradeB, SourceKind: core.OfficialAudio, SourceFormatID: "18", SourceKbps: 96}

	got := evidence.Read(downloadtest.StoredEvidence(acquired))

	if got.Unreadable != nil || got.Acquisition.Grade != acquired.Grade || got.Acquisition.SourceKbps != acquired.SourceKbps {
		t.Errorf("Read = %+v, want %+v", got, acquired)
	}
}
