package service

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/shared/clock"
	"sync"
)

type RefusalCounter struct {
	mu     sync.Mutex
	counts map[domain.RefusalKey]uint64
	now    clock.Func
}

func NewRefusalCounter(now clock.Func) *RefusalCounter {
	if now == nil {
		panic("service.NewRefusalCounter: a clock is required")
	}
	return &RefusalCounter{counts: map[domain.RefusalKey]uint64{}, now: now}
}

func (c *RefusalCounter) Record(channel domain.RefusalChannel, rawPlatform string, status int) {
	reason, refused := domain.RefusalReasonOf(status)
	if !refused {
		return
	}
	key := domain.RefusalKey{
		Hour:     domain.RefusalHourOf(c.now()),
		Channel:  channel,
		Platform: domain.RefusalPlatformOf(rawPlatform),
		Reason:   reason,
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.counts[key]++
}

func (c *RefusalCounter) Drain() []domain.RefusalDelta {
	c.mu.Lock()
	taken := c.counts
	c.counts = map[domain.RefusalKey]uint64{}
	c.mu.Unlock()
	out := make([]domain.RefusalDelta, 0, len(taken))
	for key, n := range taken {
		out = append(out, domain.RefusalDelta{Key: key, Count: n})
	}
	return out
}

func (c *RefusalCounter) Restore(deltas []domain.RefusalDelta) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, d := range deltas {
		c.counts[d.Key] += d.Count
	}
}
