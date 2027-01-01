package shell

import (
	"altune/api/platform/leader/internal/core"
	"sync"
)

type electionCounters struct {
	mu     sync.Mutex
	counts core.Counters
}

func (c *electionCounters) add(event func(*core.Counters)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	event(&c.counts)
}

func (c *electionCounters) read() core.Counters {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.counts
}

func attempt(c *core.Counters)      { c.Attempts++ }
func win(c *core.Counters)          { c.Wins++ }
func contention(c *core.Counters)   { c.Contended++ }
func acquireError(c *core.Counters) { c.Failures++ }
func termEnd(c *core.Counters)      { c.TermEnds++ }
func holdLoss(c *core.Counters)     { c.HoldsLost++ }
