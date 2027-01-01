package ports

import (
	"altune/api/platform/leader/internal/core"
	"context"
)

type LockStore interface {
	Acquire(ctx context.Context, key core.LockKey) (LockSession, error)
}

type LockSession interface {
	TryLock(ctx context.Context) (bool, error)
	Ping(ctx context.Context) error
	CheckHeld(ctx context.Context) error
	Unlock(ctx context.Context) error
	Release()
	Discard(ctx context.Context) error
}
