package history

import (
	"altune/api/overseer/internal/core"
	"altune/api/overseer/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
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

func (unavailable) Record(context.Context, string, string, core.Point) {}

func (unavailable) Query(context.Context, string, string, time.Time, time.Time) ([]core.Point, error) {
	return nil, nil
}

func (unavailable) Names(context.Context, string) ([]string, error) { return nil, nil }

func (unavailable) RunPruner(context.Context) {}

func (unavailable) Close() error { return nil }

func (unavailable) LoadSignals(context.Context, core.BucketID, string, int) ([]core.Signal, error) {
	return nil, nil
}

func (unavailable) AppendSignals(context.Context, core.BucketID, string, int, []core.Signal) {}

func (unavailable) Minutes(context.Context, string, string, time.Time, time.Time) ([]core.Minute, error) {
	return nil, nil
}

func (unavailable) Tail(context.Context, string, string, time.Time, time.Time, int) ([]core.Point, error) {
	return nil, nil
}
