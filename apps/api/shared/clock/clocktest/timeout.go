package clocktest

import (
	"context"
	"sync"
	"time"
)

type timeoutContext struct {
	deadline     time.Time
	value        func(key any) any
	parentEnding func() ending
	afterDone    func(f func()) func() bool
	setCause     context.CancelCauseFunc
	done         chan struct{}

	mu        sync.Mutex
	ended     ending
	onEnd     map[int]func()
	nextOnEnd int
}

type ending struct {
	err   error
	cause error
}

var _ context.Context = (*timeoutContext)(nil)

func (c *timeoutContext) Deadline() (time.Time, bool) { return c.deadline, true }

func (c *timeoutContext) Done() <-chan struct{} {
	c.endWithParent()
	return c.done
}

func (c *timeoutContext) Value(key any) any { return c.value(key) }

func (c *timeoutContext) Err() error {
	c.endWithParent()
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ended.err
}

func (c *timeoutContext) AfterFunc(f func()) func() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ended.err != nil {
		return c.afterDone(f)
	}
	key := c.nextOnEnd
	c.nextOnEnd++
	c.onEnd[key] = f
	return func() bool { return c.forget(key) }
}

func (c *timeoutContext) forget(key int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, pending := c.onEnd[key]
	delete(c.onEnd, key)
	return pending
}

func (c *timeoutContext) endWithParent() { c.end(ending{}) }

func (c *timeoutContext) end(own ending) {
	for _, tell := range c.settle(own) {
		tell()
	}
}

func (c *timeoutContext) settle(own ending) map[int]func() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ended.err != nil {
		return nil
	}
	if parent := c.parentEnding(); parent.err != nil {
		own = parent
	}
	if own.err == nil {
		return nil
	}
	c.ended = own
	c.setCause(own.cause)
	close(c.done)
	children := c.onEnd
	c.onEnd = map[int]func(){}
	return children
}
