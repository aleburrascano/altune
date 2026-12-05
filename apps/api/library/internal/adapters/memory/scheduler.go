package memory

import (
	"altune/api/library/internal/domain"
	"altune/api/library/internal/ports"
	"altune/api/shared/ids"
	"context"
)

type Scheduler struct {
	TrackIds   []domain.TrackId
	SourceURLs []string
	Err        error
}

var _ ports.AcquisitionScheduler = (*Scheduler)(nil)

func (s *Scheduler) Schedule(_ context.Context, _ ids.UserId, trackId domain.TrackId, sourceURL string) error {
	s.TrackIds = append(s.TrackIds, trackId)
	s.SourceURLs = append(s.SourceURLs, sourceURL)
	return s.Err
}
