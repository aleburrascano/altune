package memory

import (
	"altune/api/library/internal/core"
	"altune/api/library/internal/ports"
	"context"
	"maps"
)

var _ ports.TrackFactsReader = (*TrackFacts)(nil)

type TrackFacts struct {
	Facts map[core.TrackId]core.AcquisitionFacts

	ErrOnRead error
}

func NewTrackFacts() *TrackFacts {
	return &TrackFacts{Facts: map[core.TrackId]core.AcquisitionFacts{}}
}

func (f *TrackFacts) LatestAcquisitionFacts(_ context.Context, trackId core.TrackId) (core.AcquisitionFacts, bool, error) {
	if f.ErrOnRead != nil {
		return core.AcquisitionFacts{}, false, f.ErrOnRead
	}
	facts, found := f.Facts[trackId]
	facts.StageMs = maps.Clone(facts.StageMs)
	return facts, found, nil
}
