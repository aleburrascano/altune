package leaderfromdatabase

import (
	"altune/api/platform/leader"
	"altune/api/shared/database"
	"context"
	"fmt"
)

type lockStore struct {
	locks *database.AdvisoryLocks
}

func NewLockStore(locks *database.AdvisoryLocks) leader.LockStore {
	return lockStore{locks: locks}
}

func (s lockStore) Acquire(ctx context.Context, key int64) (leader.LockSession, error) {
	session, err := s.locks.Acquire(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("lock store: %w", err)
	}
	return session, nil
}
