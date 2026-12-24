package contracttest

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"errors"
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

func recordedInPlace(t *testing.T, e AcquisitionEvidenceUnderTest, id ids.TrackId, record core.InPlaceRecord, verdicts *memory.InPlaceVerdicts) bool {
	t.Helper()
	recorded, err := e.RecordInPlaceVerdict(t.Context(), id, record, verdicts)
	if err != nil {
		t.Fatalf("RecordInPlaceVerdict: %v", err)
	}
	return recorded
}

func contractAnInPlaceVerdictWritesTheGradeTheRuleGivesAndKeepsTheRest(t *testing.T, e AcquisitionEvidenceUnderTest) {
	id := e.NewTrack(t)
	stored := everyEvidenceField()
	stored.Grade = core.GradeC
	stagedEvidence(t, e, id, stored)
	verdicts := &memory.InPlaceVerdicts{}

	recorded := recordedInPlace(t, e, id, core.InPlaceRecord{AudioRef: "ref", Verdict: "soft", Score: 0.9, Grade: "B"}, verdicts)

	want := stored
	want.Verdict, want.FingerprintScore, want.Grade = "soft", 0.9, core.GradeB
	if got := evidenceOf(t, e, id); !recorded || !reflect.DeepEqual(got, want) {
		t.Errorf("recorded %v, evidence %+v, want recorded and %+v", recorded, got, want)
	}
	if !reflect.DeepEqual(verdicts.Locked, []core.AudioRef{"ref"}) || !reflect.DeepEqual(verdicts.Mirrored, []core.Grade{core.GradeB}) {
		t.Errorf("library locked %v and mirrored grades %v, want the checked file locked and B mirrored", verdicts.Locked, verdicts.Mirrored)
	}
}

func contractAVerdictThatMayNotLowerKeepsTheGradeAndMirrorsNone(t *testing.T, e AcquisitionEvidenceUnderTest) {
	id := e.NewTrack(t)
	stagedEvidence(t, e, id, core.AcquisitionEvidence{Grade: core.GradeA, FingerprintScore: 0.5})
	verdicts := &memory.InPlaceVerdicts{}

	recordedInPlace(t, e, id, core.InPlaceRecord{AudioRef: "ref", Verdict: "soft", Grade: "B"}, verdicts)

	want := core.AcquisitionEvidence{Grade: core.GradeA, FingerprintScore: 0.5, Verdict: "soft"}
	if got := evidenceOf(t, e, id); !reflect.DeepEqual(got, want) || !reflect.DeepEqual(verdicts.Mirrored, []core.Grade{""}) {
		t.Errorf("evidence %+v, mirrored %v, want %+v and no grade mirrored", got, verdicts.Mirrored, want)
	}
}

func contractAVerdictMayLowerTheGrade(t *testing.T, e AcquisitionEvidenceUnderTest) {
	id := e.NewTrack(t)
	stagedEvidence(t, e, id, core.AcquisitionEvidence{Grade: core.GradeA})

	recordedInPlace(t, e, id, core.InPlaceRecord{AudioRef: "ref", Verdict: "hard", Grade: "F", MayLower: true}, &memory.InPlaceVerdicts{})

	if got := evidenceOf(t, e, id).Grade; got != core.GradeF {
		t.Errorf("grade after a lowering verdict = %q, want F", got)
	}
}

func contractAnUngradedTrackIsGradedByAVerdictAboveD(t *testing.T, e AcquisitionEvidenceUnderTest) {
	id := e.NewTrack(t)
	verdicts := &memory.InPlaceVerdicts{}

	recordedInPlace(t, e, id, core.InPlaceRecord{AudioRef: "ref", Verdict: "hard", Score: 0.8, Grade: "C"}, verdicts)

	want := core.AcquisitionEvidence{Verdict: "hard", FingerprintScore: 0.8, Grade: core.GradeC}
	if got := evidenceOf(t, e, id); !reflect.DeepEqual(got, want) || !reflect.DeepEqual(verdicts.Mirrored, []core.Grade{core.GradeC}) {
		t.Errorf("evidence %+v, mirrored %v, want %+v and C mirrored", got, verdicts.Mirrored, want)
	}
}

func contractAPreviewVerdictDropsTheStoredScore(t *testing.T, e AcquisitionEvidenceUnderTest) {
	id := e.NewTrack(t)
	stagedEvidence(t, e, id, core.AcquisitionEvidence{Verdict: "hard", FingerprintScore: 0.7, Grade: core.GradeB})

	recordedInPlace(t, e, id, core.InPlaceRecord{AudioRef: "ref", Verdict: "preview"}, &memory.InPlaceVerdicts{})

	want := core.AcquisitionEvidence{Verdict: "preview", Grade: core.GradeB}
	if got := evidenceOf(t, e, id); !reflect.DeepEqual(got, want) {
		t.Errorf("evidence after a preview = %+v, want the score dropped: %+v", got, want)
	}
}

func contractAnEmptyVerdictKeepsTheStoredVerdictAndScore(t *testing.T, e AcquisitionEvidenceUnderTest) {
	id := e.NewTrack(t)
	stored := core.AcquisitionEvidence{Verdict: "hard", FingerprintScore: 0.7, Grade: core.GradeB}
	stagedEvidence(t, e, id, stored)

	recordedInPlace(t, e, id, core.InPlaceRecord{AudioRef: "ref", Generation: 3}, &memory.InPlaceVerdicts{})

	if got := evidenceOf(t, e, id); !reflect.DeepEqual(got, stored) {
		t.Errorf("evidence after a verdict with no finding = %+v, want it unchanged: %+v", got, stored)
	}
}

func contractAVerdictOnAFileThatChangedWritesNothing(t *testing.T, e AcquisitionEvidenceUnderTest) {
	id := e.NewTrack(t)
	stored := core.AcquisitionEvidence{Grade: core.GradeC}
	stagedEvidence(t, e, id, stored)
	verdicts := &memory.InPlaceVerdicts{FileChanged: true}

	recorded := recordedInPlace(t, e, id, core.InPlaceRecord{AudioRef: "old", Verdict: "hard", Grade: "A"}, verdicts)

	if got := evidenceOf(t, e, id); recorded || !reflect.DeepEqual(got, stored) || len(verdicts.Mirrored) != 0 {
		t.Errorf("recorded %v, evidence %+v, mirrored %v, want nothing recorded, mirrored or changed", recorded, got, verdicts.Mirrored)
	}
}

func contractAFailingMirrorWritesNoVerdict(t *testing.T, e AcquisitionEvidenceUnderTest) {
	id := e.NewTrack(t)
	stored := core.AcquisitionEvidence{Grade: core.GradeC}
	stagedEvidence(t, e, id, stored)
	verdicts := &memory.InPlaceVerdicts{MirrorFails: errors.New("library refused")}

	recorded, err := e.RecordInPlaceVerdict(t.Context(), id, core.InPlaceRecord{AudioRef: "ref", Verdict: "hard", Grade: "A"}, verdicts)

	if got := evidenceOf(t, e, id); !errors.Is(err, verdicts.MirrorFails) || recorded || !reflect.DeepEqual(got, stored) {
		t.Errorf("RecordInPlaceVerdict = %v, %v, evidence %+v, want the library error and the evidence unchanged", recorded, err, got)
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
	{"an in-place verdict writes the grade the rule gives and keeps the rest", contractAnInPlaceVerdictWritesTheGradeTheRuleGivesAndKeepsTheRest},
	{"a verdict that may not lower keeps the grade and mirrors none", contractAVerdictThatMayNotLowerKeepsTheGradeAndMirrorsNone},
	{"a verdict may lower the grade", contractAVerdictMayLowerTheGrade},
	{"an ungraded track is graded by a verdict above D", contractAnUngradedTrackIsGradedByAVerdictAboveD},
	{"a preview verdict drops the stored score", contractAPreviewVerdictDropsTheStoredScore},
	{"an empty verdict keeps the stored verdict and score", contractAnEmptyVerdictKeepsTheStoredVerdictAndScore},
	{"a verdict on a file that changed writes nothing", contractAVerdictOnAFileThatChangedWritesNothing},
	{"a failing mirror writes no verdict", contractAFailingMirrorWritesNoVerdict},
}

func AcquisitionEvidenceContract(t *testing.T, newEvidence func(t *testing.T) AcquisitionEvidenceUnderTest) {
	t.Helper()
	for _, c := range acquisitionEvidenceContractCases {
		t.Run(c.name, func(t *testing.T) { c.run(t, newEvidence(t)) })
	}
}
