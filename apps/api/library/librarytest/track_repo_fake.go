package librarytest

import (
	"altune/api/library/internal/adapters/memory"
)

type TrackRepo = memory.TrackRepo

var NewTrackRepo = memory.NewTrackRepo
