package memory

import (
	"altune/api/search/internal/core"
	"context"
	"sync/atomic"
)

type CountingAlbumTracksProvider struct {
	TracksByAlbum map[string][]core.SearchResult
	Calls         atomic.Int64
}

func (p *CountingAlbumTracksProvider) GetAlbumTracks(_ context.Context, _ core.Provider, albumID string) ([]core.SearchResult, error) {
	p.Calls.Add(1)
	return p.TracksByAlbum[albumID], nil
}
