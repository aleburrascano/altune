package core_test

import (
	"altune/api/download/internal/core"
	"altune/api/shared/music"
	"slices"
	"testing"
)

func TestGradeOf_WeighsTheFingerprintThenTheLengthThenTheSource(t *testing.T) {
	cases := []struct {
		name        string
		fingerprint core.FingerprintResult
		provenance  music.DownloadProvenance
		kind        core.SourceKind
		want        core.Grade
	}{
		{"fingerprint matches an art track", core.FingerprintMatches, music.ProvenanceVerified, core.OfficialAudio, core.GradeA},
		{"fingerprint matches an official video", core.FingerprintMatches, music.ProvenanceVerified, core.OfficialVideo, core.GradeA},
		{"fingerprint matches a label upload", core.FingerprintMatches, music.ProvenanceVerified, core.LabelUpload, core.GradeA},
		{"fingerprint matches a fan upload", core.FingerprintMatches, music.ProvenanceVerified, core.FanUpload, core.GradeB},
		{"fingerprint matches the user's own upload", core.FingerprintMatches, music.ProvenanceVerified, core.UserUpload, core.GradeB},
		{"fingerprint approximates an art track", core.FingerprintApproximates, music.ProvenanceVerified, core.OfficialAudio, core.GradeB},
		{"length only", core.FingerprintSilent, music.ProvenanceCorroborated, core.OfficialAudio, core.GradeC},
		{"best effort", core.FingerprintSilent, music.ProvenanceBestEffort, core.OfficialAudio, core.GradeD},
		{"no evidence", core.FingerprintSilent, music.ProvenanceBestEffort, "", core.GradeD},
		{"fingerprint finds a different song but proves nothing", core.FingerprintUnsupported, music.ProvenanceCorroborated, core.OfficialAudio, core.GradeD},
		{"fingerprint proves another version or song", core.FingerprintContradicts, music.ProvenanceVerified, core.OfficialAudio, core.GradeF},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := core.GradeOf(tc.fingerprint, tc.provenance, tc.kind); got != tc.want {
				t.Errorf("Of = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestOf_GradesSortBestToWorstSoAQueryCanOrderWorstFirst(t *testing.T) {
	if core.GradeA >= core.GradeB || core.GradeB >= core.GradeC || core.GradeC >= core.GradeD || core.GradeD >= core.GradeF {
		t.Fatal("grades must sort best to worst as text")
	}
}

func TestBestAvailable_IsNotOnTheLadderTheGradesAreOrderedBy(t *testing.T) {
	for _, g := range []core.Grade{core.GradeA, core.GradeB, core.GradeC, core.GradeD, core.GradeF} {
		if g == core.BestAvailable {
			t.Errorf("%q must differ from every ladder grade", g)
		}
	}
	if core.BestAvailable <= core.GradeF {
		t.Error("best_available must not sort among the grades A..F")
	}
}

func TestWorstFirst_ListsEveryRankedGradeWorstToBestAndIsACopy(t *testing.T) {
	want := []core.Grade{core.GradeF, core.GradeD, core.GradeC, core.GradeB, core.GradeA, core.GradeAUser}
	got := core.WorstFirst()
	if !slices.Equal(got, want) {
		t.Fatalf("WorstFirst() = %v, want %v", got, want)
	}
	got[0] = core.GradeA
	if again := core.WorstFirst(); again[0] != core.GradeF {
		t.Errorf("WorstFirst()[0] = %q after a caller changed its copy, want %q", again[0], core.GradeF)
	}
}

func TestGrade_IsVerifiedOnlyForAAUserAndB(t *testing.T) {
	verified := map[core.Grade]bool{
		core.GradeA: true, core.GradeAUser: true, core.GradeB: true,
		core.GradeC: false, core.GradeD: false, core.GradeF: false,
		core.BestAvailable: false,
	}
	for grade, want := range verified {
		if got := grade.IsVerified(); got != want {
			t.Errorf("%q.IsVerified() = %v, want %v", grade, got, want)
		}
	}
}
