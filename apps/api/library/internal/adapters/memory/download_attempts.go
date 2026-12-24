package memory

import (
	"altune/api/library/internal/core"
	"altune/api/library/internal/ports"
	"context"
)

var _ ports.DownloadAttemptReader = (*DownloadAttempts)(nil)

type DownloadAttempts struct {
	Attempts map[core.TrackId]core.DownloadAttempt

	ErrOnRead error
}

func NewDownloadAttempts() *DownloadAttempts {
	return &DownloadAttempts{Attempts: map[core.TrackId]core.DownloadAttempt{}}
}

func (a *DownloadAttempts) AttemptOf(_ context.Context, trackId core.TrackId) (core.DownloadAttempt, error) {
	return a.Attempts[trackId], a.ErrOnRead
}
