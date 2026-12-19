package libraryfromdownload

import (
	"altune/api/download"
	"altune/api/library"
	"altune/api/shared/ids"
	"context"
	"fmt"
)

type DownloadScheduler interface {
	Schedule(ctx context.Context, userId ids.UserId, trackId ids.TrackId) (download.ScheduleOutcome, error)
}

type acquisitionScheduler struct {
	downloads DownloadScheduler
}

func NewAcquisitionScheduler(downloads DownloadScheduler) library.AcquisitionScheduler {
	return acquisitionScheduler{downloads: downloads}
}

func (s acquisitionScheduler) Schedule(ctx context.Context, userId ids.UserId, trackId ids.TrackId) error {
	outcome, err := s.downloads.Schedule(ctx, userId, trackId)
	if err != nil {
		return fmt.Errorf("ask download: %w", err)
	}
	switch outcome {
	case download.ScheduleAccepted, download.ScheduleTrackMissing:
		return nil
	case download.ScheduleJobInFlight, download.ScheduleShuttingDown, download.SchedulePaused:
	}
	return fmt.Errorf("schedule the download of track %s: %s", trackId, outcome)
}
