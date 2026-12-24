package libraryfromdownload

import (
	"altune/api/download"
	"altune/api/library"
	"altune/api/shared/ids"
	"context"
	"fmt"
)

type AttemptFinder interface {
	AttemptOf(ctx context.Context, trackID ids.TrackId) (download.Attempt, error)
}

type downloadAttempts struct{ found AttemptFinder }

func NewDownloadAttempts(found AttemptFinder) library.DownloadAttemptReader {
	return downloadAttempts{found: found}
}

func (a downloadAttempts) AttemptOf(ctx context.Context, trackId ids.TrackId) (library.DownloadAttempt, error) {
	attempt, err := a.found.AttemptOf(ctx, trackId)
	if err != nil {
		return library.DownloadAttempt{}, fmt.Errorf("ask download: %w", err)
	}
	return library.DownloadAttempt{Number: attempt.Number, IsRunning: attempt.IsRunning}, nil
}
