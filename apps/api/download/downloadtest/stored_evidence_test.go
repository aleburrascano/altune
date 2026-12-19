package downloadtest_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/core"
	"testing"
	"time"
)

func TestStoredEvidenceWithProgress_IsReadBackByTheRealCodec(t *testing.T) {
	acquired := core.AcquisitionEvidence{Grade: core.GradeB, SourceKind: core.OfficialAudio, SourceFormatID: "18", SourceKbps: 96}
	progress := downloadtest.UpgradeProgress{Tries: 2, TriedAt: time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC), LastOutcome: "no_better_source", InPlaceGeneration: 4}

	raw := downloadtest.StoredEvidenceWithProgress(acquired, progress)

	inPlace, err := evidence.NewCodec().DecodeInPlace(raw)
	if want := (core.InPlaceEvidence{Grade: core.GradeB, SourceKind: core.OfficialAudio, InPlaceGeneration: 4, SourceFormatID: "18", SourceKbps: 96}); err != nil || inPlace != want {
		t.Errorf("DecodeInPlace = %+v, %v, want %+v", inPlace, err, want)
	}
	history, err := evidence.NewCodec().UpgradeHistory(raw)
	if want := (core.UpgradeHistory{Tried: true, Tries: 2, LastOutcome: "no_better_source"}); err != nil || history != want {
		t.Errorf("UpgradeHistory = %+v, %v, want %+v", history, err, want)
	}
}
