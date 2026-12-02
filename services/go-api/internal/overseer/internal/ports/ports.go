package ports

import (
	"altune/go-api/internal/overseer/internal/domain"
	"context"
	"time"
)

type Store interface {
	domain.Series
	Names(ctx context.Context, bucket string) ([]string, error)
	Minutes(ctx context.Context, bucket, series string, from, to time.Time) ([]domain.Minute, error)
	Tail(ctx context.Context, bucket, series string, from, to time.Time, limit int) ([]domain.Point, error)
	RunPruner(ctx context.Context)
	Close() error
}

type Signals interface {
	LoadSignals(ctx context.Context, bucket domain.BucketID, ring string, limit int) ([]domain.Signal, error)
	AppendSignals(ctx context.Context, bucket domain.BucketID, ring string, capacity int, fresh []domain.Signal)
}

type Database interface {
	Store
	Signals
}

type Server interface {
	Serve() error
	Shutdown(ctx context.Context) error
}
