package history

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/history"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
	"time"
)

type Recorder struct {
	repo   ports.HistoryWriter
	now    clock.Func
	source ids.Source
}

func NewRecorder(repo ports.HistoryWriter, now clock.Func, source ids.Source) (*Recorder, error) {
	if repo == nil {
		return nil, core.ErrHistoryCollaboratorRequired
	}
	if now == nil {
		return nil, core.ErrHistoryClockRequired
	}
	if source == nil {
		return nil, core.ErrHistoryIDSourceRequired
	}
	return &Recorder{repo: repo, now: now, source: source}, nil
}

func MustNewRecorder(repo ports.HistoryWriter, now clock.Func, source ids.Source) *Recorder {
	s, err := NewRecorder(repo, now, source)
	if err != nil {
		panic(err)
	}
	return s
}

func (s *Recorder) Record(ctx context.Context, userId ids.UserId, raw, norm string, at time.Time) {
	if err := ids.GuardNotSystem(userId); err != nil {
		return
	}
	entry := &history.SearchHistoryEntry{
		ID:         s.source.NewEntityId(),
		UserId:     userId,
		Query:      raw,
		QueryNorm:  norm,
		ExecutedAt: at.UTC(),
	}
	if err := s.repo.Insert(ctx, entry); err != nil {
		slog.WarnContext(ctx, "search.v2.history_persist_failed",
			logging.SearchTextAttr(raw),
			logging.KeyError, logging.ScrubSearchErr(err, raw))
		return
	}
	if err := s.repo.TrimToN(ctx, userId, history.RingSize); err != nil {
		slog.WarnContext(ctx, "search.v2.history_trim_failed",
			logging.KeyError, err)
	}
}

func (s *Recorder) RecordSubmitted(ctx context.Context, userId ids.UserId, raw string) error {
	query, err := history.NewQuery(raw)
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	s.Record(ctx, userId, query.Raw(), query.Norm(), s.now())
	return nil
}
