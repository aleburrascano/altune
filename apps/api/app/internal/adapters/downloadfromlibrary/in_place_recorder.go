package downloadfromlibrary

import (
	"altune/api/download"
	"altune/api/shared/database"
	"altune/api/shared/ids"
)

type VerdictStore interface {
	LockCheckedFile(id ids.TrackId, audioRef string) database.Step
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
