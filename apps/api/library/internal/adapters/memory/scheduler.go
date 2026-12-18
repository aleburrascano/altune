package memory

import (
	"altune/api/library/internal/domain"
	"altune/api/library/internal/ports"
	"altune/api/shared/ids"
	"context"
)

type Scheduler struct {
	TrackIds []domain.TrackId
	Err      error
}

var _ ports.AcquisitionScheduler = (*Scheduler)(nil)

func (s *Scheduler) Schedule(_ context.Context, _ ids.UserId, trackId domain.TrackId) error {
	s.TrackIds = append(s.TrackIds, trackId)
	return s.Err
}
