package downloadtest_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/core"
	"testing"
)

func TestStoredEvidence_IsReadBackByTheRealReader(t *testing.T) {
	acquired := core.AcquisitionEvidence{Grade: core.GradeB, SourceKind: core.OfficialAudio, SourceFormatID: "18", SourceKbps: 96}

	got := evidence.Read(downloadtest.StoredEvidence(acquired))

	if got.Unreadable != nil || got.Acquisition.Grade != acquired.Grade || got.Acquisition.SourceKbps != acquired.SourceKbps {
		t.Errorf("Read = %+v, want %+v", got, acquired)
	}
}
