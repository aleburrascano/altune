package downloadfromlibrary_test

import (
	"altune/api/app/internal/adapters/downloadfromlibrary"
	"altune/api/download"
	"altune/api/library"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"reflect"
	"testing"
)

type fakeVerdicts struct {
	lockedID  ids.TrackId
	lockedRef string
	gotID     ids.TrackId
	gotRef    string
	got       library.InPlaceVerdict
}

func (f *fakeVerdicts) LockCheckedFile(id ids.TrackId, audioRef string) database.Step {
	f.lockedID, f.lockedRef = id, audioRef
	return database.StepOf(database.NoTxWork)
}

func (f *fakeVerdicts) InPlaceVerdictStep(id ids.TrackId, audioRef string, v library.InPlaceVerdict) database.Step {
	f.gotID, f.gotRef, f.got = id, audioRef, v
	return database.StepOf(database.NoTxWork)
}

func TestInPlaceVerdicts_LocksTheCheckedFileOfTheTrack(t *testing.T) {
	verdicts := &fakeVerdicts{}
	trackID := ids.NewTrackId()

	_ = downloadfromlibrary.NewInPlaceVerdicts(verdicts).LockCheckedFile(trackID, "ref")

	if verdicts.lockedID != trackID || verdicts.lockedRef != "ref" {
		t.Errorf("library locked track %v ref %q, want %v and ref", verdicts.lockedID, verdicts.lockedRef, trackID)
	}
}

func TestInPlaceVerdicts_MirrorsEveryFactTheLibraryStoresWithDownloadsGrade(t *testing.T) {
	verdicts := &fakeVerdicts{}
	trackID := ids.NewTrackId()

	_ = downloadfromlibrary.NewInPlaceVerdicts(verdicts).MirrorInPlaceVerdict(trackID, download.InPlaceRecord{
		AudioRef: "ref", Generation: 4, Verdict: "hard", Basis: "acoustid", Score: 0.97, BitErrorRate: 0.12,
		Grade: "A", UserUploadMismatch: true, MayLower: true,
	}, "B")

	want := library.InPlaceVerdict{Verdict: "hard", Score: 0.97, Grade: "B", UserUploadMismatch: true}
	if verdicts.gotID != trackID || verdicts.gotRef != "ref" || verdicts.got != want {
		t.Errorf("library got track %v, ref %q and %+v; want %v, ref and %+v", verdicts.gotID, verdicts.gotRef, verdicts.got, trackID, want)
	}
	for i := 0; i < reflect.TypeOf(want).NumField(); i++ {
		if name := reflect.TypeOf(want).Field(i).Name; name != "DropScore" && reflect.ValueOf(want).Field(i).IsZero() {
			t.Errorf("the test leaves %s empty, so it cannot show the field arrives", name)
		}
	}
}

func TestInPlaceVerdicts_APreviewVerdictDropsTheScore(t *testing.T) {
	verdicts := &fakeVerdicts{}

	_ = downloadfromlibrary.NewInPlaceVerdicts(verdicts).MirrorInPlaceVerdict(ids.NewTrackId(),
		download.InPlaceRecord{AudioRef: "ref", Verdict: "preview", Score: 0.4}, "")

	if !verdicts.got.DropScore {
		t.Errorf("library got %+v, want DropScore for a preview", verdicts.got)
	}
}
