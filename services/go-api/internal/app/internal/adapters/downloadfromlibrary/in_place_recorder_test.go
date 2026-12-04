package downloadfromlibrary_test

import (
	"altune/go-api/internal/app/internal/adapters/downloadfromlibrary"
	"altune/go-api/internal/download"
	"altune/go-api/internal/download/downloadtest"
	"altune/go-api/internal/library"
	"altune/go-api/internal/library/librarytest"
	"altune/go-api/internal/shared/ids"
	"context"
	"errors"
	"reflect"
	"testing"
)

type fakeVerdicts struct {
	recorded bool
	err      error
	gotID    ids.TrackId
	gotRef   string
	got      library.InPlaceVerdict
}

func (f *fakeVerdicts) RecordInPlaceVerdict(_ context.Context, id ids.TrackId, audioRef string, v library.InPlaceVerdict) (bool, error) {
	f.gotID, f.gotRef, f.got = id, audioRef, v
	return f.recorded, f.err
}

func TestInPlaceVerdicts_HandsTheRecordToTheLibraryAndReturnsWhetherItWasRecorded(t *testing.T) {
	verdicts := &fakeVerdicts{recorded: true}

	recorded, err := downloadfromlibrary.NewInPlaceVerdicts(verdicts).RecordInPlaceVerdict(t.Context(), ids.NewTrackId(),
		download.InPlaceRecord{AudioRef: "ref", Verdict: "hard", Grade: "A", Basis: "acoustid", Score: 0.97, MayLower: true})

	if err != nil || !recorded {
		t.Fatalf("RecordInPlaceVerdict = %v, %v, want recorded", recorded, err)
	}
	if verdicts.gotRef != "ref" || verdicts.got.Verdict != "hard" || verdicts.got.Score != 0.97 {
		t.Errorf("library got ref %q and verdict %+v, want the record's fields", verdicts.gotRef, verdicts.got)
	}
}

func TestInPlaceVerdicts_CarriesEveryFactTheLibraryStores(t *testing.T) {
	verdicts := &fakeVerdicts{recorded: true}
	trackID := ids.NewTrackId()

	_, err := downloadfromlibrary.NewInPlaceVerdicts(verdicts).RecordInPlaceVerdict(t.Context(), trackID, download.InPlaceRecord{
		AudioRef: "ref", Generation: 4, Verdict: "hard", Basis: "acoustid", Score: 0.97, BitErrorRate: 0.12,
		Grade: "B", UserUploadMismatch: true, MayLower: true,
	})

	want := library.InPlaceVerdict{Verdict: "hard", Score: 0.97, Grade: "B", UserUploadMismatch: true, MayLower: true}
	if err != nil || verdicts.gotID != trackID || verdicts.gotRef != "ref" || verdicts.got != want {
		t.Errorf("library got track %v, ref %q and %+v, err %v; want %v, ref and %+v", verdicts.gotID, verdicts.gotRef, verdicts.got, err, trackID, want)
	}
	for i := 0; i < reflect.TypeOf(want).NumField(); i++ {
		if name := reflect.TypeOf(want).Field(i).Name; name != "DropScore" && reflect.ValueOf(want).Field(i).IsZero() {
			t.Errorf("the test leaves %s empty, so it cannot show the field arrives", name)
		}
	}
}

func TestInPlaceVerdicts_APreviewVerdictDropsTheScore(t *testing.T) {
	verdicts := &fakeVerdicts{recorded: true}

	_, err := downloadfromlibrary.NewInPlaceVerdicts(verdicts).RecordInPlaceVerdict(t.Context(), ids.NewTrackId(),
		download.InPlaceRecord{AudioRef: "ref", Verdict: "preview", Score: 0.4})

	if err != nil || !verdicts.got.DropScore {
		t.Errorf("library got %+v, err %v; want DropScore for a preview", verdicts.got, err)
	}
}

func TestInPlaceVerdicts_AFileThatChangedMeanwhileIsReportedNotRecorded(t *testing.T) {
	recorded, err := downloadfromlibrary.NewInPlaceVerdicts(&fakeVerdicts{recorded: false}).
		RecordInPlaceVerdict(t.Context(), ids.NewTrackId(), download.InPlaceRecord{AudioRef: "old"})

	if err != nil || recorded {
		t.Errorf("RecordInPlaceVerdict = %v, %v, want not recorded and no error", recorded, err)
	}
}

func TestInPlaceVerdicts_ALibraryErrorIsReturned(t *testing.T) {
	verdicts := &fakeVerdicts{err: errors.New("library down")}

	_, err := downloadfromlibrary.NewInPlaceVerdicts(verdicts).RecordInPlaceVerdict(t.Context(), ids.NewTrackId(), download.InPlaceRecord{})

	if !errors.Is(err, verdicts.err) {
		t.Errorf("RecordInPlaceVerdict = %v, want the library error", err)
	}
}

type gradeCase struct {
	wire  string
	grade downloadtest.Grade
}

func knownGradeCases() []gradeCase {
	grades := append(downloadtest.WorstFirst(), downloadtest.BestAvailable)
	cases := make([]gradeCase, 0, len(grades))
	for _, g := range grades {
		cases = append(cases, gradeCase{wire: string(g), grade: g})
	}
	return cases
}

func storedGradeCases() []gradeCase {
	return append([]gradeCase{{wire: "", grade: downloadtest.Ungraded}}, knownGradeCases()...)
}

func proposedGradeCases() []gradeCase {
	return append([]gradeCase{{wire: ""}}, knownGradeCases()...)
}

func TestInPlaceVerdicts_LibraryRaisesAGradeExactlyWhenDownloadBeatsIt(t *testing.T) {
	t.Parallel()

	for _, stored := range storedGradeCases() {
		for _, proposed := range proposedGradeCases() {
			got := librarytest.ResolveEvidenceGrade(stored.wire, proposed.wire, false)
			raised := got != ""
			wantRaise := proposed.grade.Beats(stored.grade)

			if raised != wantRaise || (raised && got != proposed.wire) {
				t.Errorf("stored %q, proposed %q: library kept or raised to %q, download raises = %v",
					stored.wire, proposed.wire, got, wantRaise)
			}
		}
	}
}

func TestInPlaceVerdicts_TheStoredGradeIsTheGradeDownloadKeeps(t *testing.T) {
	t.Parallel()

	for _, mayLower := range []bool{false, true} {
		for _, stored := range storedGradeCases() {
			for _, proposed := range proposedGradeCases() {
				got := librarytest.ResolveEvidenceGrade(stored.wire, proposed.wire, mayLower)
				libraryAfter := stored.grade
				if got != "" {
					libraryAfter = downloadtest.Grade(got)
				}
				downloadAfter := downloadtest.GradeAfterInPlace(stored.grade, download.InPlaceRecord{Grade: proposed.wire, MayLower: mayLower})

				if libraryAfter != downloadAfter {
					t.Errorf("stored %q, proposed %q, mayLower %v: library stores %q, download keeps %q",
						stored.wire, proposed.wire, mayLower, libraryAfter, downloadAfter)
				}
			}
		}
	}
}
