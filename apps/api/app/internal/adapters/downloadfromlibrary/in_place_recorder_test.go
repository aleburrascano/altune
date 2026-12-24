package downloadfromlibrary_test

import (
	"altune/api/app/internal/adapters/downloadfromlibrary"
	"altune/api/library"
	"altune/api/shared/database"
	"altune/api/shared/ids"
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
