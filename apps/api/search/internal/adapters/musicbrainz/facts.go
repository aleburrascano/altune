package musicbrainz

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"context"
	"fmt"
)

var _ ports.FactFetcher = (*MusicBrainzRecordingFacts)(nil)

type MusicBrainzRecordingFacts struct {
	adapter *MusicBrainzAdapter
}

func NewMusicBrainzRecordingFacts(adapter *MusicBrainzAdapter) *MusicBrainzRecordingFacts {
	return &MusicBrainzRecordingFacts{adapter: adapter}
}

func (f *MusicBrainzRecordingFacts) Fetch(ctx context.Context, ref core.SourceRef) (core.ItemFacts, error) {
	if ref.Provider != core.ProviderMusicBrainz || ref.Kind != core.ResultKindTrack {
		return core.ItemFacts{}, core.ErrNoFactFetcher
	}
	detail, found, err := f.adapter.RecordingDetail(ctx, string(ref.ExternalID))
	if err != nil {
		return core.ItemFacts{}, fmt.Errorf("musicbrainz recording %s detail: %w", ref.ExternalID, err)
	}
	if !found {
		return core.ItemFacts{}, nil
	}
	var isrcs []string
	for _, raw := range detail.ISRCs {
		if isrc := core.ValidISRC(raw); isrc != "" {
			isrcs = append(isrcs, isrc)
		}
	}
	return core.ItemFacts{ISRCs: isrcs}, nil
}
