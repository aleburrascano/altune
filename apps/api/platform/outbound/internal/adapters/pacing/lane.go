package pacing

import (
	"context"
	"errors"
)

var ErrNoSpareCapacity = errors.New("no spare pacing capacity for a background request")

type laneKey struct{}

func Background(ctx context.Context) context.Context {
	return context.WithValue(ctx, laneKey{}, struct{}{})
}

func isBackground(ctx context.Context) bool {
	_, ok := ctx.Value(laneKey{}).(struct{})
	return ok
}

func (l *hostLimiter) takeSpare(ctx context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if !l.limiter.AllowN(l.now(), 1) {
		return ErrNoSpareCapacity
	}
	return nil
}
