package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

var errLockNotHeld = errors.New("the session does not hold the lock")

type LockKey int64

type AdvisoryLocks struct{ pool *pgxpool.Pool }

func NewAdvisoryLocks(pool *pgxpool.Pool) *AdvisoryLocks { return &AdvisoryLocks{pool: pool} }

func (l *AdvisoryLocks) Acquire(ctx context.Context, key LockKey) (*advisorySession, error) {
	conn, err := l.pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("acquire a connection for the advisory lock: %w", err)
	}
	return &advisorySession{conn: conn, key: key}, nil
}

type advisorySession struct {
	conn *pgxpool.Conn
	key  LockKey
}

func (s *advisorySession) TryLock(ctx context.Context) (bool, error) {
	var won bool
	err := s.conn.QueryRow(ctx, "select pg_try_advisory_lock($1)", int64(s.key)).Scan(&won)
	if err != nil {
		return won, fmt.Errorf("try advisory lock %d: %w", s.key, err)
	}
	return won, nil
}

func (s *advisorySession) Ping(ctx context.Context) error {
	if err := s.conn.Ping(ctx); err != nil {
		return fmt.Errorf("ping the lock connection: %w", err)
	}
	return nil
}

func (s *advisorySession) CheckHeld(ctx context.Context) error {
	var held bool
	err := s.conn.QueryRow(ctx, `
		select exists (select 1 from pg_locks
		where locktype = 'advisory' and granted and pid = pg_backend_pid() and objsubid = 1
		  and ((classid::bigint << 32) | objid::bigint) = $1)`, int64(s.key)).Scan(&held)
	if err != nil {
		return fmt.Errorf("check advisory lock %d: %w", s.key, err)
	}
	if !held {
		return fmt.Errorf("check advisory lock %d: %w", s.key, errLockNotHeld)
	}
	return nil
}

func (s *advisorySession) Unlock(ctx context.Context) error {
	var unlocked bool
	if err := s.conn.QueryRow(ctx, "select pg_advisory_unlock($1)", int64(s.key)).Scan(&unlocked); err != nil {
		return fmt.Errorf("advisory unlock %d: %w", s.key, err)
	}
	if !unlocked {
		return fmt.Errorf("advisory unlock %d: %w", s.key, errLockNotHeld)
	}
	return nil
}

func (s *advisorySession) Release() { s.conn.Release() }

func (s *advisorySession) Discard(ctx context.Context) error {
	if err := s.conn.Hijack().Close(ctx); err != nil {
		return fmt.Errorf("close the lock connection: %w", err)
	}
	return nil
}
