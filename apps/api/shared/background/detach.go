package background

import (
	"altune/api/shared/clock"
	"context"
	"time"
)

func Detach(ctx context.Context, budget time.Duration) (context.Context, context.CancelFunc) {
	return DetachWith(ctx, clock.NewTimeout, budget)
}

func DetachWith(ctx context.Context, timeout clock.TimeoutFunc, budget time.Duration) (context.Context, context.CancelFunc) {
	return timeout(context.WithoutCancel(ctx), budget, nil)
}

func DetachCancelable(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithCancel(context.WithoutCancel(ctx))
}

func WaitWithin(ctx context.Context, wait func()) bool {
	done := make(chan struct{})
	go func() {
		defer close(done)
		wait()
	}()
	select {
	case <-done:
		return true
	case <-ctx.Done():
		return false
	}
}
