package history

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
	"time"
)

const ClearAction = "clear_search_history"

type Clearer struct {
	repo ports.HistoryEraser
	now  clock.Func
}

func NewClearer(repo ports.HistoryEraser, now clock.Func) (*Clearer, error) {
	if repo == nil {
		return nil, core.ErrHistoryCollaboratorRequired
	}
	if now == nil {
		return nil, core.ErrHistoryClockRequired
	}
	return &Clearer{repo: repo, now: now}, nil
}

func MustNewClearer(repo ports.HistoryEraser, now clock.Func) *Clearer {
	s, err := NewClearer(repo, now)
	if err != nil {
		panic(err)
	}
	return s
}

func (s *Clearer) Clear(ctx context.Context, userId ids.UserId) error {
	if err := s.repo.EraseSearchTextForUser(ctx, userId); err != nil {
		return fmt.Errorf("clear search history: %w", err)
	}
	auditCleared(ctx, s.now())
	return nil
}

func auditCleared(ctx context.Context, at time.Time) {
	slog.InfoContext(ctx, "discovery.search_history_cleared",
		slog.String("action", ClearAction),
		logging.CorrelationAttr(ctx),
		slog.Time("at", at.UTC()),
	)
}
