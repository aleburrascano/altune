package history

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/overseer/internal/ports"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/logging"
	"context"
	"log/slog"
	"time"
)

func Open(ctx context.Context, path string, now clock.Func, newTicker clock.TickerFunc, settings Settings) ports.Database {
	store, err := OpenStore(ctx, path, now, newTicker, settings)
	if err != nil {
		slog.ErrorContext(ctx, "history: unavailable", logging.KeyPath, path, logging.KeyError, err)
		return unavailable{}
	}
	return store
}

type unavailable struct{}

func (unavailable) Record(context.Context, string, string, domain.Point) {}

func (unavailable) Query(context.Context, string, string, time.Time, time.Time) ([]domain.Point, error) {
	return nil, nil
}

func (unavailable) Names(context.Context, string) ([]string, error) { return nil, nil }

func (unavailable) RunPruner(context.Context) {}

func (unavailable) Close() error { return nil }

func (unavailable) LoadSignals(context.Context, domain.BucketID, string, int) ([]domain.Signal, error) {
	return nil, nil
}

func (unavailable) AppendSignals(context.Context, domain.BucketID, string, int, []domain.Signal) {}

func (unavailable) Minutes(context.Context, string, string, time.Time, time.Time) ([]domain.Minute, error) {
	return nil, nil
}

func (unavailable) Tail(context.Context, string, string, time.Time, time.Time, int) ([]domain.Point, error) {
	return nil, nil
}
