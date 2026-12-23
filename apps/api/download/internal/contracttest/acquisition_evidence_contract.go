package contracttest

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"reflect"
	"testing"
	"time"
)

type AcquisitionEvidenceUnderTest interface {
	ports.AcquisitionEvidence
	Commit(t *testing.T, work database.Step) error
	NewTrack(t *testing.T) ids.TrackId
}

func everyEvidenceField() core.AcquisitionEvidence {
	delta := -0.25
	return core.AcquisitionEvidence{
		Verdict: "hard", FingerprintScore: 0.30000000000000004, DurationDeltaSeconds: &delta, Channel: "Artist - Topic",
		Qualifiers: []string{"live", "remix"}, Resolved: true, SourceTitle: "Song", ISRCSource: core.ProofCatalog,
		SourceKind: core.OfficialAudio, PipelineGeneration: 3, Grade: core.GradeA, SourceFormatID: "251", SourceKbps: 128,
		CompletedAt: time.Date(2026, 12, 1, 10, 0, 0, 123_456_000, time.UTC),
	}
}

func evidenceOf(t *testing.T, e AcquisitionEvidenceUnderTest, id ids.TrackId) core.AcquisitionEvidence {
	t.Helper()
	got, err := e.Evidence(t.Context(), id)
	if err != nil {
		t.Fatalf("Evidence: %v", err)
	}
	return got
}

func stagedEvidence(t *testing.T, e AcquisitionEvidenceUnderTest, id ids.TrackId, evidence core.AcquisitionEvidence) {
	t.Helper()
	if err := e.Commit(t, e.Stage(id, evidence)); err != nil {
		t.Fatalf("commit the staged evidence: %v", err)
	}
}

func contractStagedEvidenceReadsBackWhole(t *testing.T, e AcquisitionEvidenceUnderTest) {
	id := e.NewTrack(t)
	want := everyEvidenceField()

	stagedEvidence(t, e, id, want)

	if got := evidenceOf(t, e, id); !reflect.DeepEqual(got, want) {
		t.Errorf("evidence read back = %+v, want %+v", got, want)
	}
}

func contractStagingAgainReplacesEveryField(t *testing.T, e AcquisitionEvidenceUnderTest) {
	id := e.NewTrack(t)
	stagedEvidence(t, e, id, everyEvidenceField())
	want := core.AcquisitionEvidence{Grade: core.GradeC, SourceKind: core.FanUpload}

	stagedEvidence(t, e, id, want)

	if got := evidenceOf(t, e, id); !reflect.DeepEqual(got, want) {
		t.Errorf("evidence after a second stage = %+v, want only %+v", got, want)
	}
}

func contractATrackWithNoEvidenceReadsAsNone(t *testing.T, e AcquisitionEvidenceUnderTest) {
	id := e.NewTrack(t)

	if got := evidenceOf(t, e, id); !reflect.DeepEqual(got, core.AcquisitionEvidence{}) {
		t.Errorf("evidence of a track never staged = %+v, want none", got)
	}
}

func contractAStageThatIsNotCommittedWritesNothing(t *testing.T, e AcquisitionEvidenceUnderTest) {
	id := e.NewTrack(t)

	_ = e.Stage(id, everyEvidenceField())

	if got := evidenceOf(t, e, id); !reflect.DeepEqual(got, core.AcquisitionEvidence{}) {
		t.Errorf("evidence of a stage never run = %+v, want none", got)
	}
}

var acquisitionEvidenceContractCases = []struct {
	name string
	run  func(*testing.T, AcquisitionEvidenceUnderTest)
}{
	{"staged evidence reads back whole", contractStagedEvidenceReadsBackWhole},
	{"staging again replaces every field", contractStagingAgainReplacesEveryField},
	{"a track with no evidence reads as none", contractATrackWithNoEvidenceReadsAsNone},
	{"a stage that is not committed writes nothing", contractAStageThatIsNotCommittedWritesNothing},
}

func AcquisitionEvidenceContract(t *testing.T, newEvidence func(t *testing.T) AcquisitionEvidenceUnderTest) {
	t.Helper()
	for _, c := range acquisitionEvidenceContractCases {
		t.Run(c.name, func(t *testing.T) { c.run(t, newEvidence(t)) })
	}
}
