package clocktest

import (
	"context"
	"sync"
	"time"
)

type timeoutContext struct {
	deadline  time.Time
	value     func(key any) any
	parentErr func() error
	done      chan struct{}
	setCause  context.CancelCauseFunc

	mu  sync.Mutex
	err error
}

var _ context.Context = (*timeoutContext)(nil)

func (c *timeoutContext) Deadline() (time.Time, bool) { return c.deadline, true }

func (c *timeoutContext) Done() <-chan struct{} { return c.done }

func (c *timeoutContext) Value(key any) any { return c.value(key) }

func (c *timeoutContext) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil {
		return c.err
	}
	return c.parentErr()
}

func (c *timeoutContext) end(err, cause error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil {
		return
	}
	c.err = err
	c.setCause(cause)
	close(c.done)
}
