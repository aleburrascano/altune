package pacing

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

var (
	ErrNoSpareCapacity  = errors.New("no spare pacing capacity for a background request")
	ErrBackgroundHalted = fmt.Errorf("%w: the host refused with 403 or 429 and no live request has succeeded since", ErrNoSpareCapacity)
)

type laneKey struct{}

type strictKey struct{}

func Background(ctx context.Context) context.Context {
	return context.WithValue(ctx, laneKey{}, struct{}{})
}

func Strict(ctx context.Context) context.Context {
	return context.WithValue(ctx, strictKey{}, struct{}{})
}

func isBackground(ctx context.Context) bool {
	_, ok := ctx.Value(laneKey{}).(struct{})
	return ok
}

func NeverRetried(ctx context.Context) bool {
	_, strict := ctx.Value(strictKey{}).(struct{})
	return strict || isBackground(ctx)
}

func throttled(status int) bool {
	return status == http.StatusForbidden || status == http.StatusTooManyRequests
}

func (l *hostLimiter) takeSpare(ctx context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if l.backgroundHalted {
		return ErrBackgroundHalted
	}
	now := l.now()
	if l.limiter.TokensAt(now) < float64(l.limiter.Burst()) || !l.limiter.AllowN(now, 1) {
		return ErrNoSpareCapacity
	}
	return nil
}

func (l *hostLimiter) observe(ctx context.Context, status int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	switch {
	case throttled(status):
		l.backgroundHalted = true
	case status < http.StatusBadRequest && !isBackground(ctx):
		l.backgroundHalted = false
	}
}
