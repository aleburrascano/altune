package shell

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/shared/ids"
	"context"
)

type ListSearchHistoryService struct {
	historyRepo ports.HistoryReader
}

func NewListSearchHistoryService(historyRepo ports.HistoryReader) (*ListSearchHistoryService, error) {
	if historyRepo == nil {
		return nil, core.ErrHistoryCollaboratorRequired
	}
	return &ListSearchHistoryService{historyRepo: historyRepo}, nil
}

func (s *ListSearchHistoryService) Execute(ctx context.Context, userId ids.UserId, limit int) ([]*core.SearchHistoryEntry, error) {
	if limit <= 0 {
		limit = 10
	}
	return s.historyRepo.ListDistinctRecent(ctx, userId, limit)
}
