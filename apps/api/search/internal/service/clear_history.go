package service

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
	"time"
)

const ClearSearchHistoryAction = "clear_search_history"

type ClearSearchHistoryService struct {
	historyRepo ports.HistoryEraser
	now         clock.Func
}

func NewClearSearchHistoryService(historyRepo ports.HistoryEraser, now clock.Func) (*ClearSearchHistoryService, error) {
	if historyRepo == nil {
		return nil, domain.ErrHistoryCollaboratorRequired
	}
	if now == nil {
		return nil, domain.ErrHistoryClockRequired
	}
	return &ClearSearchHistoryService{historyRepo: historyRepo, now: now}, nil
}

func MustNewClearSearchHistoryService(historyRepo ports.HistoryEraser, now clock.Func) *ClearSearchHistoryService {
	s, err := NewClearSearchHistoryService(historyRepo, now)
	if err != nil {
		panic(err)
	}
	return s
}

func (s *ClearSearchHistoryService) Execute(ctx context.Context, userId ids.UserId) error {
	if err := s.historyRepo.EraseSearchTextForUser(ctx, userId); err != nil {
		return fmt.Errorf("clear search history: %w", err)
	}
	auditHistoryCleared(ctx, userId, s.now())
	return nil
}

func auditHistoryCleared(ctx context.Context, userId ids.UserId, at time.Time) {
	slog.InfoContext(ctx, "discovery.search_history_cleared",
		slog.String("action", ClearSearchHistoryAction),
		logging.CorrelationAttr(ctx),
		slog.Time("at", at.UTC()),
	)
}
