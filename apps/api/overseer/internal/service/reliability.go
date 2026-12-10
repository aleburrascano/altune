package service

import (
	"altune/api/overseer/internal/domain"
	"altune/api/shared/clock"
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

const (
	reliabilityHistoryCapacity = 120
	pollCapacity               = 120
	defaultPollInterval        = 30 * time.Second

	reliabilityBucketID = "reliability"
	seriesUp            = "up"
	seriesLatencyMS     = "latency_ms"
)

var errReliabilityUnconfigured = errors.New("reliability: go-api not configured")

type healthReader interface {
	AdminHealth(ctx context.Context) (domain.OperatorHealth, error)
}

type ReliabilityBucket struct {
	now clock.Func
	domain.Inert
	reader  healthReader
	poller  *reachPoller
	history *domain.RingStore

	mu          sync.RWMutex
	lastHealth  *domain.OperatorHealth
	adminStale  bool
	adminReason string

	start starter
}

type ReliabilityDeps struct {
	Reader    healthReader
	Checker   reachChecker
	Interval  time.Duration
	Now       clock.Func
	NewTicker clock.TickerFunc
}

func NewReliabilityBucket(deps ReliabilityDeps) *ReliabilityBucket {
	var reader healthReader = nullClient{}
	if deps.Reader != nil {
		reader = deps.Reader
	}
	var checker reachChecker = nullClient{}
	if deps.Checker != nil {
		checker = deps.Checker
	}
	return &ReliabilityBucket{
		reader:  reader,
		poller:  newReachPoller(checker, deps.Interval, deps.Now, deps.NewTicker),
		history: domain.NewRingStore(reliabilityHistoryCapacity),
		now:     deps.Now,
	}
}

func (b *ReliabilityBucket) Meta() domain.Meta {
	return domain.Meta{ID: reliabilityBucketID, Title: "Reliability"}
}

func (b *ReliabilityBucket) UseSeries(s domain.Series) {
	b.poller.useSeries(s)
}

func (b *ReliabilityBucket) KeySeries() string {
	return seriesLatencyMS
}

func (b *ReliabilityBucket) Start(ctx context.Context) {
	b.start.start(ctx, "reliability: poller panicked", func() { b.poller.run(ctx) })
}

func (b *ReliabilityBucket) Wait() {
	b.start.wait()
}

func (b *ReliabilityBucket) Rings() map[string]*domain.RingStore {
	return map[string]*domain.RingStore{"history": b.history, "poll": b.poller.ring()}
}

func (b *ReliabilityBucket) Collect(ctx context.Context) ([]domain.Signal, error) {
	health, err := b.reader.AdminHealth(ctx)
	if err != nil {
		b.markAdminStale(err)
		return nil, fmt.Errorf("reliability: admin health unreachable: %w", err)
	}
	b.recordFresh(health)
	return []domain.Signal{healthSignal(health, b.now)}, nil
}

func (b *ReliabilityBucket) Store(ctx context.Context, signals []domain.Signal) {
	for _, s := range signals {
		b.history.Add(s)
	}
}

type ReliabilityData struct {
	Reachability string
	Health       *domain.OperatorHealth
	AdminStale   bool
	History      []domain.Signal
	Poll         []domain.Signal
}

func (b *ReliabilityBucket) Snapshot() domain.Snapshot {
	b.mu.RLock()
	last := b.lastHealth
	stale := b.adminStale
	reason := b.adminReason
	b.mu.RUnlock()

	outcome := b.poller.currentOutcome()
	reach := outcome.status()
	degraded := outcome.reason()
	reason = pollReason(reason, degraded)
	updated := time.Time{}
	if last != nil {
		updated = last.Detail.CheckedAt
	}
	poll := b.poller.snapshot()
	state := reliabilityState(reach)
	if stale && state == domain.StateLive {
		state = domain.StateStale
	}
	severity, headline := reliabilityHealth(reach, degraded != "", last, poll)
	return domain.Snapshot{
		ID:        b.Meta().ID,
		Title:     b.Meta().Title,
		State:     state,
		Reason:    reason,
		Severity:  severity,
		Headline:  headline,
		UpdatedAt: updated,
		Data: ReliabilityData{
			Reachability: outcome.String(),
			Health:       last,
			AdminStale:   stale,
			History:      b.history.Snapshot(),
			Poll:         poll,
		},
	}
}

func reliabilityHealth(reach domain.Status, degraded bool, health *domain.OperatorHealth, poll []domain.Signal) (domain.Severity, string) {
	uptime := uptimeText(poll)
	switch {
	case reach == domain.StatusDown:
		return domain.SeverityCritical, "go-api unreachable · " + uptime
	case health != nil && !health.Healthy():
		return domain.SeverityCritical, "dependency down · " + uptime
	case degraded:
		return domain.SeverityWarn, "go-api degraded · " + uptime
	case hasFailedProbe(poll):
		return domain.SeverityWarn, "recently flapped · " + uptime
	default:
		return domain.SeverityOK, uptime
	}
}

func pollReason(adminReason, degraded string) string {
	switch {
	case adminReason == domain.ReasonAuth, adminReason == domain.ReasonThrottled:
		return adminReason
	case degraded != "":
		return degraded
	default:
		return adminReason
	}
}

func uptimeText(poll []domain.Signal) string {
	if len(poll) == 0 {
		return "no reachability probes yet"
	}
	return fmt.Sprintf("uptime %.1f%%", float64(upProbes(poll))/float64(len(poll))*100)
}

func hasFailedProbe(poll []domain.Signal) bool { return upProbes(poll) < len(poll) }

func upProbes(poll []domain.Signal) int {
	up := 0
	for _, s := range poll {
		if s.Text == domain.StatusUp.String() {
			up++
		}
	}
	return up
}

func reliabilityState(reach domain.Status) domain.State {
	switch reach {
	case domain.StatusDown:
		return domain.StateSourceDown
	case domain.StatusUp:
		return domain.StateLive
	case domain.StatusConnecting:
		return domain.StateStale
	default:
		return domain.StateStale
	}
}

func (b *ReliabilityBucket) recordFresh(h domain.OperatorHealth) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lastHealth = &h
	b.adminStale = false
	b.adminReason = ""
}

func (b *ReliabilityBucket) markAdminStale(err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.adminStale = true
	b.adminReason = domain.Classify(err)
}

func healthSignal(h domain.OperatorHealth, now clock.Func) domain.Signal {
	at := h.Detail.CheckedAt
	if at.IsZero() {
		at = now.UTC()
	}
	verdict := "healthy"
	if !h.Healthy() {
		verdict = "degraded"
	}
	return domain.Signal{
		At:   at,
		Kind: "health",
		Text: fmt.Sprintf("db=%s redis=%s auth=%s (%s)", h.DB, h.Redis, h.Auth, verdict),
	}
}

type nullClient struct{}

func (nullClient) AdminHealth(context.Context) (domain.OperatorHealth, error) {
	return domain.OperatorHealth{}, &domain.SourceDownError{Op: "GET /observe/health", Err: errReliabilityUnconfigured}
}

func (nullClient) Health(context.Context) (domain.Health, error) {
	return domain.Health{}, &domain.SourceDownError{Op: "GET /health", Err: errReliabilityUnconfigured}
}

func (ReliabilityData) IsBucketData() {}
