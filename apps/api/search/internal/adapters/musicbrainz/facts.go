package musicbrainz

import (
	"altune/api/search/internal/domain"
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

func (f *MusicBrainzRecordingFacts) Fetch(ctx context.Context, ref domain.SourceRef) (domain.ItemFacts, error) {
	if ref.Provider != domain.ProviderMusicBrainz || ref.Kind != domain.ResultKindTrack {
		return domain.ItemFacts{}, domain.ErrNoFactFetcher
	}
	detail, found, err := f.adapter.RecordingDetail(ctx, string(ref.ExternalID))
	if err != nil {
		return domain.ItemFacts{}, fmt.Errorf("musicbrainz recording %s detail: %w", ref.ExternalID, err)
	}
	if !found {
		return domain.ItemFacts{}, nil
	}
	var isrcs []string
	for _, raw := range detail.ISRCs {
		if isrc := domain.ValidISRC(raw); isrc != "" {
			isrcs = append(isrcs, isrc)
		}
	}
	return domain.ItemFacts{ISRCs: isrcs}, nil
}
