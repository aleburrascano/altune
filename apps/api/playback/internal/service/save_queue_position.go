package service

import (
	"altune/api/playback/internal/domain"
)

type SaveQueuePositionInput struct {
	CurrentIdx     int
	CurrentTrackId domain.TrackID
	PositionMs     int64
}
