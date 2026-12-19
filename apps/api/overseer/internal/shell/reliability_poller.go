package shell

import (
	"altune/api/overseer/internal/core"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"context"
	"sync/atomic"
	"time"
)

type reachChecker interface {
	Health(ctx context.Context) (core.Health, error)
}

type reachPoller struct {
	checker   reachChecker
	interval  time.Duration
	outcome   atomic.Int32
	samples   *core.RingStore
	series    core.Series
	now       clock.Func
	newTicker clock.TickerFunc
}

type reachOutcome int32

const (
	outcomeConnecting reachOutcome = iota
	outcomeUp
	outcomeDegraded
	outcomeDown
)

func (o reachOutcome) status() core.Status {
	switch o {
	case outcomeUp, outcomeDegraded:
		return core.StatusUp
	case outcomeDown:
		return core.StatusDown
	case outcomeConnecting:
		return core.StatusConnecting
	default:
		return core.StatusConnecting
	}
}

func (o reachOutcome) reason() string {
	if o == outcomeDegraded {
		return core.ReasonDegraded
	}
	return ""
}

func (o reachOutcome) String() string {
	if o == outcomeDegraded {
		return core.ReasonDegraded
	}
	return o.status().String()
}

func newReachPoller(checker reachChecker, interval time.Duration, now clock.Func, newTicker clock.TickerFunc) *reachPoller {
	if interval <= 0 {
		interval = defaultPollInterval
	}
	p := &reachPoller{
		checker:   checker,
		interval:  interval,
		samples:   core.NewRingStore(pollCapacity),
		series:    core.DiscardSeries{},
		now:       now,
		newTicker: newTicker,
	}
	p.outcome.Store(int32(outcomeConnecting))
	return p
}

func (p *reachPoller) useSeries(s core.Series) { p.series = s }

func (p *reachPoller) ring() *core.RingStore { return p.samples }

func (p *reachPoller) snapshot() []core.Signal { return p.samples.Snapshot() }

func (p *reachPoller) run(ctx context.Context) {
	p.safePollOnce(ctx)
	ticks, stop := p.newTicker(p.interval)
	defer stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			p.safePollOnce(ctx)
		}
	}
}

func (p *reachPoller) safePollOnce(ctx context.Context) {
	_ = background.SafeRun(ctx, "reliability: reachability probe panicked", func() { p.pollOnce(ctx) })
}

func (p *reachPoller) pollOnce(ctx context.Context) {
	started := p.now()
	h, err := p.checker.Health(ctx)
	finished := p.now()
	outcome := outcomeDown
	switch {
	case err == nil && h.OK():
		outcome = outcomeUp
	case err == nil && h.Degraded():
		outcome = outcomeDegraded
	}
	p.outcome.Store(int32(outcome))
	status := outcome.status()
	p.samples.Add(core.Signal{At: finished.UTC(), Kind: "reach", Text: status.String()})
	p.recordUp(ctx, status, finished)
	if err == nil {
		p.recordLatency(ctx, finished, finished.Sub(started))
	}
}

func (p *reachPoller) currentOutcome() reachOutcome {
	return reachOutcome(p.outcome.Load())
}

func (p *reachPoller) recordUp(ctx context.Context, status core.Status, at time.Time) {
	up := 0.0
	if status == core.StatusUp {
		up = 1
	}
	p.series.Record(ctx, reliabilityBucketID, seriesUp, core.Point{At: at, Value: up})
}

func (p *reachPoller) recordLatency(ctx context.Context, at time.Time, latency time.Duration) {
	p.series.Record(ctx, reliabilityBucketID, seriesLatencyMS, core.Point{At: at, Value: float64(latency.Microseconds()) / 1000})
}
