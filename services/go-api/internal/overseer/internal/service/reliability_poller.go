package service

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/shared/background"
	"altune/go-api/internal/shared/clock"
	"context"
	"sync/atomic"
	"time"
)

type reachChecker interface {
	Health(ctx context.Context) (domain.Health, error)
}

type reachPoller struct {
	checker   reachChecker
	interval  time.Duration
	outcome   atomic.Int32
	samples   *domain.RingStore
	series    domain.Series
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

func (o reachOutcome) status() domain.Status {
	switch o {
	case outcomeUp, outcomeDegraded:
		return domain.StatusUp
	case outcomeDown:
		return domain.StatusDown
	case outcomeConnecting:
		return domain.StatusConnecting
	default:
		return domain.StatusConnecting
	}
}

func (o reachOutcome) reason() string {
	if o == outcomeDegraded {
		return domain.ReasonDegraded
	}
	return ""
}

func (o reachOutcome) String() string {
	if o == outcomeDegraded {
		return domain.ReasonDegraded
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
		samples:   domain.NewRingStore(pollCapacity),
		series:    domain.DiscardSeries{},
		now:       now,
		newTicker: newTicker,
	}
	p.outcome.Store(int32(outcomeConnecting))
	return p
}

func (p *reachPoller) useSeries(s domain.Series) { p.series = s }

func (p *reachPoller) ring() *domain.RingStore { return p.samples }

func (p *reachPoller) snapshot() []domain.Signal { return p.samples.Snapshot() }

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
	p.samples.Add(domain.Signal{At: finished.UTC(), Kind: "reach", Text: status.String()})
	p.recordUp(ctx, status, finished)
	if err == nil {
		p.recordLatency(ctx, finished, finished.Sub(started))
	}
}

func (p *reachPoller) currentOutcome() reachOutcome {
	return reachOutcome(p.outcome.Load())
}

func (p *reachPoller) recordUp(ctx context.Context, status domain.Status, at time.Time) {
	up := 0.0
	if status == domain.StatusUp {
		up = 1
	}
	p.series.Record(ctx, reliabilityBucketID, seriesUp, domain.Point{At: at, Value: up})
}

func (p *reachPoller) recordLatency(ctx context.Context, at time.Time, latency time.Duration) {
	p.series.Record(ctx, reliabilityBucketID, seriesLatencyMS, domain.Point{At: at, Value: float64(latency.Microseconds()) / 1000})
}
