package service

import (
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/ports"
)

type ResumeView struct {
	State                   *domain.QueueState
	CurrentTrack            *ports.NowPlayingTrack
	CurrentTrackUnavailable bool
}
