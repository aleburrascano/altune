package background

import (
	"context"
	"sync"
	"sync/atomic"
)

type Background struct {
	mu      sync.Mutex
	current *run
	started bool
	stopped bool

	paused atomic.Bool
}

type run struct {
	cancel context.CancelFunc
	done   chan struct{}
}

func (b *Background) Pause() { b.paused.Store(true) }

func (b *Background) Resume() { b.paused.Store(false) }

func (b *Background) Paused() bool { return b.paused.Load() }

func (b *Background) Spawn(ctx context.Context, loop func(context.Context)) {
	loopCtx, cancel := context.WithCancel(ctx)
	claimed := b.claim(cancel)
	if claimed == nil {
		cancel()
		return
	}
	go func() {
		defer close(claimed.done)
		loop(loopCtx)
	}()
}

func (b *Background) claim(cancel context.CancelFunc) *run {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.stopped || b.started {
		return nil
	}
	b.started = true
	b.current = &run{cancel: cancel, done: make(chan struct{})}
	return b.current
}

func (b *Background) Shutdown(ctx context.Context) {
	b.ShutdownWithin(ctx)
}

func (b *Background) ShutdownWithin(ctx context.Context) (exited bool) {
	current := b.stop()
	if current == nil {
		return true
	}
	current.cancel()
	select {
	case <-current.done:
		return true
	case <-ctx.Done():
		return false
	}
}

func (b *Background) stop() *run {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.stopped = true
	return b.current
}
