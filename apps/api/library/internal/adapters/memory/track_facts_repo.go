package memory

import (
	"altune/api/library/internal/domain"
	"altune/api/library/internal/ports"
	"context"
	"maps"
)

var _ ports.TrackFactsReader = (*TrackFacts)(nil)

type TrackFacts struct {
	Facts map[domain.TrackId]domain.AcquisitionFacts

	ErrOnRead error
}

func NewTrackFacts() *TrackFacts {
	return &TrackFacts{Facts: map[domain.TrackId]domain.AcquisitionFacts{}}
}

func (f *TrackFacts) LatestAcquisitionFacts(_ context.Context, trackId domain.TrackId) (domain.AcquisitionFacts, bool, error) {
	if f.ErrOnRead != nil {
		return domain.AcquisitionFacts{}, false, f.ErrOnRead
	}
	facts, found := f.Facts[trackId]
	facts.StageMs = maps.Clone(facts.StageMs)
	return facts, found, nil
}
