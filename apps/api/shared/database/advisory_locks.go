package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

var errLockNotHeld = errors.New("the session did not hold the lock")

type AdvisoryLocks struct{ pool *pgxpool.Pool }

func NewAdvisoryLocks(pool *pgxpool.Pool) *AdvisoryLocks { return &AdvisoryLocks{pool: pool} }

func (l *AdvisoryLocks) Acquire(ctx context.Context) (*advisorySession, error) {
	conn, err := l.pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("acquire a connection for the advisory lock: %w", err)
	}
	return &advisorySession{conn: conn}, nil
}

type advisorySession struct{ conn *pgxpool.Conn }

func (s *advisorySession) TryAdvisoryLock(ctx context.Context, key int64) (bool, error) {
	var won bool
	err := s.conn.QueryRow(ctx, "select pg_try_advisory_lock($1)", key).Scan(&won)
	if err != nil {
		return won, fmt.Errorf("try advisory lock %d: %w", key, err)
	}
	return won, nil
}

func (s *advisorySession) Ping(ctx context.Context) error {
	if err := s.conn.Ping(ctx); err != nil {
		return fmt.Errorf("ping the lock connection: %w", err)
	}
	return nil
}

func (s *advisorySession) AdvisoryUnlock(ctx context.Context, key int64) error {
	var unlocked bool
	if err := s.conn.QueryRow(ctx, "select pg_advisory_unlock($1)", key).Scan(&unlocked); err != nil {
		return fmt.Errorf("advisory unlock %d: %w", key, err)
	}
	if !unlocked {
		return fmt.Errorf("advisory unlock %d: %w", key, errLockNotHeld)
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
