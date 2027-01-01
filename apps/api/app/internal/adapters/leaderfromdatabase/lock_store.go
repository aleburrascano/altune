package leaderfromdatabase

import (
	"altune/api/platform/leader"
	"altune/api/shared/database"
	"context"
	"errors"
	"fmt"
)

type lockStore struct {
	locks *database.AdvisoryLocks
}

func NewLockStore(locks *database.AdvisoryLocks) leader.LockStore {
	return lockStore{locks: locks}
}

func (s lockStore) Acquire(ctx context.Context, key leader.LockKey) (leader.LockSession, error) {
	session, err := s.locks.Acquire(ctx, database.LockKey(key))
	if err != nil {
		return nil, storeError(fmt.Errorf("acquire key %d: %w", key, err))
	}
	return lockSession{database: session}, nil
}

type lockSession struct {
	database leader.LockSession
}

func (s lockSession) TryLock(ctx context.Context) (bool, error) {
	won, err := s.database.TryLock(ctx)
	return won, storeError(err)
}

func (s lockSession) CheckHeld(ctx context.Context) error {
	return storeError(s.database.CheckHeld(ctx))
}

func (s lockSession) Unlock(ctx context.Context) error {
	return storeError(s.database.Unlock(ctx))
}

func (s lockSession) Release() { s.database.Release() }

func (s lockSession) Discard(ctx context.Context) error {
	return storeError(s.database.Discard(ctx))
}

func storeError(err error) error {
	if err == nil {
		return nil
	}
	return errors.New("lock store: " + err.Error())
}
