package ports

import "context"

type LockStore interface {
	Acquire(ctx context.Context, key int64) (LockSession, error)
}

type LockSession interface {
	TryLock(ctx context.Context) (bool, error)
	Ping(ctx context.Context) error
	Unlock(ctx context.Context) error
	Release()
	Discard(ctx context.Context) error
}
