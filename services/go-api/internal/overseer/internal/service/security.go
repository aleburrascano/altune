package service

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/shared/clock"
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

const (
	securityHistoryCapacity = 120
	defaultInterval         = time.Hour

	securityBucketID    = "security"
	seriesFindingsOpen  = "findings_open"
	seriesProbeFailures = "probe_failures"
)

type SecurityBucket struct {
	domain.Inert
	scheduler *scheduler
	history   *domain.RingStore
	series    domain.Series

	mu     sync.RWMutex
	last   *suiteResult
	stale  bool
	reason string

	start starter
}

type prober interface {
	Probe(ctx context.Context, path, rawQuery string) (int, error)
}

type SecurityDeps struct {
	Prober    prober
	Interval  time.Duration
	Now       clock.Func
	NewTicker clock.TickerFunc
}

func NewSecurityBucket(deps SecurityDeps) *SecurityBucket {
	probe := deps.Prober
	if probe == nil {
		probe = nullProber{}
	}
	b := &SecurityBucket{history: domain.NewRingStore(securityHistoryCapacity), series: domain.DiscardSeries{}}
	b.scheduler = newScheduler(probe, defaultSuite(), deps.Interval, deps.Now, deps.NewTicker, b.record)
	return b
}

func (b *SecurityBucket) Meta() domain.Meta {
	return domain.Meta{ID: securityBucketID, Title: "Security"}
}

func (b *SecurityBucket) UseSeries(s domain.Series) {
	b.series = s
}

func (b *SecurityBucket) KeySeries() string {
	return seriesFindingsOpen
}

func (b *SecurityBucket) Rings() map[string]*domain.RingStore {
	return map[string]*domain.RingStore{"history": b.history}
}

func (b *SecurityBucket) Start(ctx context.Context) {
	b.start.start(ctx, "security: scheduler panicked", func() { b.scheduler.run(ctx) })
}

func (b *SecurityBucket) Collect(context.Context) ([]domain.Signal, error) {
	return nil, nil
}

func (b *SecurityBucket) Store(context.Context, []domain.Signal) {}

func (b *SecurityBucket) Snapshot() domain.Snapshot {
	b.mu.RLock()
	last, stale, reason := b.last, b.stale, b.reason
	b.mu.RUnlock()

	payload := suiteData(last)
	payload.History = b.history.Snapshot()
	updated := time.Time{}
	if last != nil {
		updated = last.at
	}
	severity, headline := securityHealth(last)
	return domain.Snapshot{
		ID:        b.Meta().ID,
		Title:     b.Meta().Title,
		State:     domain.StaleState(stale, last != nil),
		Reason:    reason,
		Severity:  severity,
		Headline:  headline,
		UpdatedAt: updated,
		Data:      payload,
	}
}

func (b *SecurityBucket) record(ctx context.Context, res suiteResult) {
	b.recordSeries(ctx, res)
	if !res.reachedAny() {
		b.markStale()
		return
	}
	b.mu.Lock()
	r := res
	b.last, b.stale, b.reason = &r, false, ""
	b.mu.Unlock()
	b.history.Add(summarySignal(res))
}

func (b *SecurityBucket) recordSeries(ctx context.Context, res suiteResult) {
	b.series.Record(ctx, securityBucketID, seriesFindingsOpen, domain.Point{At: res.at, Value: float64(res.failing())})
	b.series.Record(ctx, securityBucketID, seriesProbeFailures, domain.Point{At: res.at, Value: float64(res.unreached())})
}

func (b *SecurityBucket) markStale() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.stale = true
	b.reason = domain.ReasonDown
}

var errSecurityUnconfigured = errors.New("security: go-api not configured")

type nullProber struct{}

func (nullProber) Probe(context.Context, string, string) (int, error) {
	return 0, fmt.Errorf("security: go-api unreachable: %w", errSecurityUnconfigured)
}
