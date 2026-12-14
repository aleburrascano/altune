package deezer

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"context"
	"fmt"
)

var _ ports.FactFetcher = (*DeezerAlbumFacts)(nil)

type DeezerAlbumFacts struct {
	adapter *DeezerAdapter
}

func NewDeezerAlbumFacts(adapter *DeezerAdapter) *DeezerAlbumFacts {
	return &DeezerAlbumFacts{adapter: adapter}
}

func (f *DeezerAlbumFacts) Fetch(ctx context.Context, ref domain.SourceRef) (domain.ItemFacts, error) {
	if ref.Provider != domain.ProviderDeezer || ref.Kind != domain.ResultKindAlbum {
		return domain.ItemFacts{}, domain.ErrNoFactFetcher
	}
	detail, err := f.adapter.lookupAlbumDetail(ctx, string(ref.ExternalID))
	if err != nil {
		return domain.ItemFacts{}, fmt.Errorf("deezer album %s detail: %w", ref.ExternalID, err)
	}
	if upc := domain.ValidUPC(detail.UPC); upc != "" {
		return domain.ItemFacts{UPCs: []string{upc}}, nil
	}
	return domain.ItemFacts{}, nil
}
