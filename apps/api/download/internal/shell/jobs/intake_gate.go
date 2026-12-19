package jobs

import (
	"sync"
	"sync/atomic"
)

type intakeGate struct {
	closed    atomic.Bool
	paused    atomic.Bool
	stop      chan struct{}
	closeOnce sync.Once
	mu        sync.RWMutex
}

func newIntakeGate() *intakeGate {
	return &intakeGate{stop: make(chan struct{})}
}

func (g *intakeGate) close() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.closed.Store(true)
	g.closeOnce.Do(func() { close(g.stop) })
}
