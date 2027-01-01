package shell

import (
	"altune/api/platform/leader/internal/core"
	"context"
	"sync"
)

type contextID uint64

type term struct {
	mu      sync.Mutex
	nextID  contextID
	cancels map[contextID]context.CancelCauseFunc
}

func newTerm() *term {
	return &term{cancels: make(map[contextID]context.CancelCauseFunc)}
}

func (t *term) issue(parent context.Context) (ctx context.Context, release context.CancelFunc, ok bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	ctx, cancel := context.WithCancelCause(parent)
	id := t.nextID
	t.nextID++
	t.cancels[id] = cancel
	stopForgetting := context.AfterFunc(ctx, func() { t.forget(id) })
	return ctx, func() { stopForgetting(); cancel(context.Canceled); t.forget(id) }, true
}

func (t *term) forget(id contextID) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.cancels, id)
}

func (t *term) end() {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, cancel := range t.cancels {
		cancel(core.ErrLeadershipLost)
	}
	t.cancels = nil
}

func refused(parent context.Context) (ctx context.Context, release context.CancelFunc, ok bool) {
	ctx, cancel := context.WithCancelCause(parent)
	cancel(core.ErrNotLeader)
	return ctx, func() { cancel(context.Canceled) }, false
}
