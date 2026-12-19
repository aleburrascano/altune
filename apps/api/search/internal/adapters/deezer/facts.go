package deezer

import (
	"altune/api/search/internal/core"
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

func (f *DeezerAlbumFacts) Fetch(ctx context.Context, ref core.SourceRef) (core.ItemFacts, error) {
	if ref.Provider != core.ProviderDeezer || ref.Kind != core.ResultKindAlbum {
		return core.ItemFacts{}, core.ErrNoFactFetcher
	}
	detail, err := f.adapter.lookupAlbumDetail(ctx, string(ref.ExternalID))
	if err != nil {
		return core.ItemFacts{}, fmt.Errorf("deezer album %s detail: %w", ref.ExternalID, err)
	}
	if upc := core.ValidUPC(detail.UPC); upc != "" {
		return core.ItemFacts{UPCs: []string{upc}}, nil
	}
	return core.ItemFacts{}, nil
}
