package memory

import (
	"altune/api/search/internal/domain"
	"context"
)

type FakeRelatedProvider struct {
	Results []domain.SearchResult
	Err     error
}

func (f *FakeRelatedProvider) GetRelatedTracks(_ context.Context, _ domain.Provider, _ string) ([]domain.SearchResult, error) {
	return f.Results, f.Err
}
