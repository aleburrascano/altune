package downloadfromlibrary

import (
	"altune/api/download"
	"altune/api/library"
	"altune/api/shared/database"
	"altune/api/shared/ids"
)

type VerdictStore interface {
	LockCheckedFile(id ids.TrackId, audioRef string) database.Step
	InPlaceVerdictStep(id ids.TrackId, audioRef string, v library.InPlaceVerdict) database.Step
}

type InPlaceVerdicts struct {
	verdicts VerdictStore
}

var _ download.InPlaceVerdicts = (*InPlaceVerdicts)(nil)

func NewInPlaceVerdicts(verdicts VerdictStore) *InPlaceVerdicts {
	return &InPlaceVerdicts{verdicts: verdicts}
}

func (r *InPlaceVerdicts) LockCheckedFile(trackID ids.TrackId, audioRef download.AudioRef) database.Step {
	return r.verdicts.LockCheckedFile(trackID, string(audioRef))
}

func (r *InPlaceVerdicts) MirrorInPlaceVerdict(trackID ids.TrackId, record download.InPlaceRecord, grade download.Grade) database.Step {
	return r.verdicts.InPlaceVerdictStep(trackID, string(record.AudioRef), library.InPlaceVerdict{
		Verdict:            record.Verdict,
		Score:              record.Score,
		Grade:              string(grade),
		UserUploadMismatch: record.UserUploadMismatch,
		DropScore:          record.DropsScore(),
	})
}
