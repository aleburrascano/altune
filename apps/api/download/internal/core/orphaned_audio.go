package core

import (
	"altune/api/shared/ids"
	"time"
)

type OrphanedAudio struct {
	AudioRef  AudioRef
	UserId    ids.UserId
	TrackId   ids.TrackId
	NotBefore time.Time
}
