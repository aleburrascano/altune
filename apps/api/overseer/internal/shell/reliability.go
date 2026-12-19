package shell

import (
	"altune/api/overseer/internal/core"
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
	AdminHealth(ctx context.Context) (core.OperatorHealth, error)
}

type ReliabilityBucket struct {
	now clock.Func
	core.Inert
	reader  healthReader
	poller  *reachPoller
	history *core.RingStore

	mu          sync.RWMutex
	lastHealth  *core.OperatorHealth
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
		history: core.NewRingStore(reliabilityHistoryCapacity),
		now:     deps.Now,
	}
}

func (b *ReliabilityBucket) Meta() core.Meta {
	return core.Meta{ID: reliabilityBucketID, Title: "Reliability"}
}

func (b *ReliabilityBucket) UseSeries(s core.Series) {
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

func (b *ReliabilityBucket) Rings() map[string]*core.RingStore {
	return map[string]*core.RingStore{"history": b.history, "poll": b.poller.ring()}
}

func (b *ReliabilityBucket) Collect(ctx context.Context) ([]core.Signal, error) {
	health, err := b.reader.AdminHealth(ctx)
	if err != nil {
		b.markAdminStale(err)
		return nil, fmt.Errorf("reliability: admin health unreachable: %w", err)
	}
	b.recordFresh(health)
	return []core.Signal{healthSignal(health, b.now)}, nil
}

func (b *ReliabilityBucket) Store(ctx context.Context, signals []core.Signal) {
	for _, s := range signals {
		b.history.Add(s)
	}
}

type ReliabilityData struct {
	Reachability string
	Health       *core.OperatorHealth
	AdminStale   bool
	History      []core.Signal
	Poll         []core.Signal
}

func (b *ReliabilityBucket) Snapshot() core.Snapshot {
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
	if stale && state == core.StateLive {
		state = core.StateStale
	}
	severity, headline := reliabilityHealth(reach, degraded != "", last, poll)
	return core.Snapshot{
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

func reliabilityHealth(reach core.Status, degraded bool, health *core.OperatorHealth, poll []core.Signal) (core.Severity, string) {
	uptime := uptimeText(poll)
	switch {
	case reach == core.StatusDown:
		return core.SeverityCritical, "go-api unreachable · " + uptime
	case health != nil && !health.Healthy():
		return core.SeverityCritical, "dependency down · " + uptime
	case degraded:
		return core.SeverityWarn, "go-api degraded · " + uptime
	case hasFailedProbe(poll):
		return core.SeverityWarn, "recently flapped · " + uptime
	default:
		return core.SeverityOK, uptime
	}
}

func pollReason(adminReason, degraded string) string {
	switch {
	case adminReason == core.ReasonAuth, adminReason == core.ReasonThrottled:
		return adminReason
	case degraded != "":
		return degraded
	default:
		return adminReason
	}
}

func uptimeText(poll []core.Signal) string {
	if len(poll) == 0 {
		return "no reachability probes yet"
	}
	return fmt.Sprintf("uptime %.1f%%", float64(upProbes(poll))/float64(len(poll))*100)
}

func hasFailedProbe(poll []core.Signal) bool { return upProbes(poll) < len(poll) }

func upProbes(poll []core.Signal) int {
	up := 0
	for _, s := range poll {
		if s.Text == core.StatusUp.String() {
			up++
		}
	}
	return up
}

func reliabilityState(reach core.Status) core.State {
	switch reach {
	case core.StatusDown:
		return core.StateSourceDown
	case core.StatusUp:
		return core.StateLive
	case core.StatusConnecting:
		return core.StateStale
	default:
		return core.StateStale
	}
}

func (b *ReliabilityBucket) recordFresh(h core.OperatorHealth) {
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
	b.adminReason = core.Classify(err)
}

func healthSignal(h core.OperatorHealth, now clock.Func) core.Signal {
	at := h.Detail.CheckedAt
	if at.IsZero() {
		at = now.UTC()
	}
	verdict := "healthy"
	if !h.Healthy() {
		verdict = "degraded"
	}
	return core.Signal{
		At:   at,
		Kind: "health",
		Text: fmt.Sprintf("db=%s redis=%s auth=%s (%s)", h.DB, h.Redis, h.Auth, verdict),
	}
}

type nullClient struct{}

func (nullClient) AdminHealth(context.Context) (core.OperatorHealth, error) {
	return core.OperatorHealth{}, &core.SourceDownError{Op: "GET /observe/health", Err: errReliabilityUnconfigured}
}

func (nullClient) Health(context.Context) (core.Health, error) {
	return core.Health{}, &core.SourceDownError{Op: "GET /health", Err: errReliabilityUnconfigured}
}

func (ReliabilityData) IsBucketData() {}
