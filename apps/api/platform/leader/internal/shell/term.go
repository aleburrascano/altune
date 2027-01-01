package shell

import (
	"altune/api/platform/leader/internal/core"
	"context"
	"errors"
	"sync"
)

var errNotLeader = errors.New("leader: this instance is not the leader")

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
	if t.cancels == nil {
		return refused(parent)
	}
	ctx, cancel := context.WithCancelCause(parent)
	id := t.nextID
	t.nextID++
	t.cancels[id] = cancel
	return ctx, func() { t.forget(id); cancel(context.Canceled) }, true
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
	cancel(errNotLeader)
	return ctx, func() { cancel(context.Canceled) }, false
}
