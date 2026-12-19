package shell

import (
	"altune/api/platform/monitoring/internal/core"
	"altune/api/shared/clock"
	"sync"
)

type RefusalCounter struct {
	mu     sync.Mutex
	counts map[core.RefusalKey]uint64
	now    clock.Func
}

func NewRefusalCounter(now clock.Func) *RefusalCounter {
	if now == nil {
		panic("service.NewRefusalCounter: a clock is required")
	}
	return &RefusalCounter{counts: map[core.RefusalKey]uint64{}, now: now}
}

func (c *RefusalCounter) Record(channel core.RefusalChannel, rawPlatform string, status int) {
	reason, refused := core.RefusalReasonOf(status)
	if !refused {
		return
	}
	key := core.RefusalKey{
		Hour:     core.RefusalHourOf(c.now()),
		Channel:  channel,
		Platform: core.RefusalPlatformOf(rawPlatform),
		Reason:   reason,
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.counts[key]++
}

func (c *RefusalCounter) Drain() []core.RefusalDelta {
	c.mu.Lock()
	taken := c.counts
	c.counts = map[core.RefusalKey]uint64{}
	c.mu.Unlock()
	out := make([]core.RefusalDelta, 0, len(taken))
	for key, n := range taken {
		out = append(out, core.RefusalDelta{Key: key, Count: n})
	}
	return out
}

func (c *RefusalCounter) Restore(deltas []core.RefusalDelta) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, d := range deltas {
		c.counts[d.Key] += d.Count
	}
}
