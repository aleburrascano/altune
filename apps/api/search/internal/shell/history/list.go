package history

import (
	"altune/api/search/internal/core"
	historycore "altune/api/search/internal/core/history"
	"altune/api/search/internal/ports"
	"altune/api/shared/ids"
	"context"
	"fmt"
)

const defaultListLimit = 10

type Lister struct {
	repo ports.HistoryReader
}

func NewLister(repo ports.HistoryReader) (*Lister, error) {
	if repo == nil {
		return nil, core.ErrHistoryCollaboratorRequired
	}
	return &Lister{repo: repo}, nil
}

func (s *Lister) List(ctx context.Context, userId ids.UserId, limit int) ([]*historycore.SearchHistoryEntry, error) {
	if limit <= 0 {
		limit = defaultListLimit
	}
	entries, err := s.repo.ListDistinctRecent(ctx, userId, limit)
	if err != nil {
		return nil, fmt.Errorf("list search history: %w", err)
	}
	return entries, nil
}
