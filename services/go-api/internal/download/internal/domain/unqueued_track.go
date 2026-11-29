package domain

import (
	"altune/go-api/internal/shared/ids"
	"time"
)

const (
	UnqueuedGrace = 2 * time.Minute

	UnqueuedBatch = 100
)

type UnqueuedTrack struct {
	TrackID ids.TrackId
	UserID  ids.UserId
}
