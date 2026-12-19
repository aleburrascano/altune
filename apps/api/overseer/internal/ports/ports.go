package ports

import (
	"altune/api/overseer/internal/core"
	"context"
	"time"
)

type Store interface {
	core.Series
	Names(ctx context.Context, bucket string) ([]string, error)
	Minutes(ctx context.Context, bucket, series string, from, to time.Time) ([]core.Minute, error)
	Tail(ctx context.Context, bucket, series string, from, to time.Time, limit int) ([]core.Point, error)
	RunPruner(ctx context.Context)
	Close() error
}

type Signals interface {
	LoadSignals(ctx context.Context, bucket core.BucketID, ring string, limit int) ([]core.Signal, error)
	AppendSignals(ctx context.Context, bucket core.BucketID, ring string, capacity int, fresh []core.Signal)
}

type Database interface {
	Store
	Signals
}

type Server interface {
	Serve() error
	Shutdown(ctx context.Context) error
}
