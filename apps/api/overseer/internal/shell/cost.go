package shell

import (
	"altune/api/overseer/internal/core"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
)

var errCostUnconfigured = errors.New("cost: OCI usage-api not enabled")

var errUsageUnconfigured = errors.New("cost: go-api not configured")

var ErrCostBothDown = errors.New("cost: oci spend and provider usage both unreachable")

const (
	defaultSpendInterval = time.Hour

	costBucketID            = "cost"
	seriesSpendDaily        = "spend_daily"
	seriesSpendMonthToDate  = "spend_month_to_date"
	providerCallsSeriesStem = "provider_calls:"
)

type SpendReader interface {
	CurrentPeriodSpend(ctx context.Context) (core.Spend, error)
}

type usageReader interface {
	AdminProviderUsage(ctx context.Context) (core.ProviderUsage, error)
}

type CostBucket struct {
	now clock.Func
	core.Inert
	spend      SpendReader
	usage      usageReader
	spendSched *spendScheduler
	start      starter
	series     core.Series

	mu            sync.RWMutex
	lastSpend     *core.Spend
	spendStale    bool
	spendUpdated  time.Time
	spendBaseline *core.Spend
	lastUsage     *core.ProviderUsage
	usageStale    bool
	usageUpdated  time.Time
	usageReason   string
}

type CostDeps struct {
	ConnectSpend  func() (SpendReader, error)
	Usage         usageReader
	SpendInterval time.Duration
	Now           clock.Func
	NewTicker     clock.TickerFunc
}

func NewCostBucket(deps CostDeps) *CostBucket {
	var usage usageReader = nullUsageReader{}
	if deps.Usage != nil {
		usage = deps.Usage
	}
	b := &CostBucket{spend: nullSpendReader{}, usage: usage, series: core.DiscardSeries{}, now: deps.Now}
	if deps.ConnectSpend != nil {
		b.spend = &lazyReader{build: deps.ConnectSpend}
	}
	b.spendSched = newSpendScheduler(deps.SpendInterval, deps.NewTicker, b.refreshSpend)
	return b
}

func (b *CostBucket) Meta() core.Meta {
	return core.Meta{ID: costBucketID, Title: "Cost"}
}

func (b *CostBucket) UseSeries(s core.Series) {
	b.series = s
}

func (b *CostBucket) KeySeries() string {
	return seriesSpendMonthToDate
}

func (b *CostBucket) Start(ctx context.Context) {
	b.start.start(ctx, "cost: spend scheduler panicked", func() { b.spendSched.run(ctx) })
}

func (b *CostBucket) Collect(ctx context.Context) ([]core.Signal, error) {
	usage, usageErr := b.usage.AdminProviderUsage(ctx)
	if usageErr == nil {
		b.recordUsage(usage)
		b.recordProviderSeries(ctx, usage)
		return nil, nil
	}
	b.markUsageStale(usageErr)
	if b.spendUnreachable() {
		return nil, fmt.Errorf("%w: providers=%w (spend half also unreachable)", ErrCostBothDown, usageErr)
	}
	return nil, nil
}

func (b *CostBucket) refreshSpend(ctx context.Context) {
	spend, err := b.spend.CurrentPeriodSpend(ctx)
	if err != nil {
		b.markSpendStale()
		return
	}
	b.recordSpend(ctx, spend)
}

func (b *CostBucket) spendUnreachable() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.spendStale || b.lastSpend == nil
}

func (b *CostBucket) Store(context.Context, []core.Signal) {}

type CostData struct {
	Spend          *core.Spend
	SpendStale     bool
	SpendUpdatedAt time.Time
	Usage          *core.ProviderUsage
	UsageStale     bool
}

func (b *CostBucket) Snapshot() core.Snapshot {
	b.mu.RLock()
	spend, spendStale, spendUpdated := b.lastSpend, b.spendStale, b.spendUpdated
	usage, usageStale, usageUpdated := b.lastUsage, b.usageStale, b.usageUpdated
	usageReason := b.usageReason
	b.mu.RUnlock()

	severity, headline := costHealth(spend, usage)
	return core.Snapshot{
		ID:        b.Meta().ID,
		Title:     b.Meta().Title,
		State:     costState(spend, spendStale, usage, usageStale),
		Reason:    usageReason,
		Severity:  severity,
		Headline:  headline,
		UpdatedAt: laterTime(spendUpdated, usageUpdated),
		Data: CostData{
			Spend:          spend,
			SpendStale:     spendStale,
			SpendUpdatedAt: spendUpdated,
			Usage:          usage,
			UsageStale:     usageStale,
		},
	}
}

func laterTime(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func costState(spend *core.Spend, spendStale bool, usage *core.ProviderUsage, usageStale bool) core.State {
	spendDown := spendStale || spend == nil
	usageDown := usageStale || usage == nil
	switch {
	case spendStale && usageStale:
		return core.StateSourceDown
	case spendDown || usageDown:
		return core.StateStale
	default:
		return core.StateLive
	}
}

func costHealth(spend *core.Spend, usage *core.ProviderUsage) (core.Severity, string) {
	return providerSeverity(usage), costHeadline(spend, usage)
}

func providerSeverity(usage *core.ProviderUsage) core.Severity {
	if usage == nil {
		return core.SeverityOK
	}
	worst := core.SeverityOK
	for _, outcomes := range *usage {
		if grade := providerGrade(outcomes); grade.Worse(worst) {
			worst = grade
		}
	}
	return worst
}

func providerGrade(o core.ProviderOutcomes) core.Severity {
	total := o.Total()
	if total == 0 {
		return core.SeverityOK
	}
	failures := total - o.OK
	switch {
	case o.OK == 0:
		return core.SeverityCritical
	case failures > o.OK:
		return core.SeverityWarn
	default:
		return core.SeverityOK
	}
}

func costHeadline(spend *core.Spend, usage *core.ProviderUsage) string {
	parts := make([]string, 0, 2)
	if spend != nil {
		parts = append(parts, spendText(*spend))
	}
	if calls := totalCalls(usage); calls > 0 {
		parts = append(parts, fmt.Sprintf("%d provider calls", calls))
	}
	if len(parts) == 0 {
		return "no spend or provider usage yet"
	}
	return strings.Join(parts, " · ")
}

func spendText(s core.Spend) string {
	if code := strings.TrimSpace(s.Currency); code != "" {
		return fmt.Sprintf("%.2f %s month-to-date", s.Amount, code)
	}
	return fmt.Sprintf("%.2f month-to-date", s.Amount)
}

func totalCalls(usage *core.ProviderUsage) int64 {
	if usage == nil {
		return 0
	}
	var total int64
	for _, outcomes := range *usage {
		next := total + outcomes.Total()
		if next < total {
			return math.MaxInt64
		}
		total = next
	}
	return total
}

func (b *CostBucket) recordSpend(ctx context.Context, s core.Spend) {
	b.mu.Lock()
	baseline := b.spendBaseline
	unchanged := baseline != nil && sameSpendReading(*baseline, s)
	b.lastSpend = &s
	b.spendStale = false
	b.spendUpdated = b.now.UTC()
	b.spendBaseline = &s
	b.mu.Unlock()

	if unchanged {
		return
	}
	b.recordSpendSeries(ctx, s, baseline)
}

func (b *CostBucket) recordSpendSeries(ctx context.Context, s core.Spend, baseline *core.Spend) {
	at := b.now.UTC()
	b.series.Record(ctx, costBucketID, seriesSpendMonthToDate, core.Point{At: at, Value: s.Amount})
	b.series.Record(ctx, costBucketID, seriesSpendDaily, core.Point{At: at, Value: spendDailyDelta(s, baseline)})
}

func spendDailyDelta(s core.Spend, baseline *core.Spend) float64 {
	if baseline == nil || !s.PeriodStart.Equal(baseline.PeriodStart) {
		return s.Amount
	}
	if delta := s.Amount - baseline.Amount; delta >= 0 {
		return delta
	}
	return 0
}

func sameSpendReading(a, b core.Spend) bool {
	return a.Amount == b.Amount && a.Currency == b.Currency &&
		a.PeriodStart.Equal(b.PeriodStart) && a.PeriodEnd.Equal(b.PeriodEnd)
}

func (b *CostBucket) recordProviderSeries(ctx context.Context, u core.ProviderUsage) {
	at := b.now.UTC()
	for provider, outcomes := range u {
		b.series.Record(ctx, costBucketID, providerCallsSeriesStem+provider, core.Point{At: at, Value: float64(outcomes.Total())})
	}
}

func (b *CostBucket) recordUsage(u core.ProviderUsage) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lastUsage = &u
	b.usageStale = false
	b.usageReason = ""
	b.usageUpdated = b.now.UTC()
}

func (b *CostBucket) markSpendStale() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.spendStale = true
}

func (b *CostBucket) markUsageStale(err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.usageStale = true
	b.usageReason = core.Classify(err)
}

type spendScheduler struct {
	interval  time.Duration
	newTicker clock.TickerFunc
	refresh   func(context.Context)
}

func newSpendScheduler(interval time.Duration, newTicker clock.TickerFunc, refresh func(context.Context)) *spendScheduler {
	if interval <= 0 {
		interval = defaultSpendInterval
	}
	return &spendScheduler{interval: interval, newTicker: newTicker, refresh: refresh}
}

func (s *spendScheduler) run(ctx context.Context) {
	s.safeRefreshOnce(ctx)
	ticks, stop := s.newTicker(s.interval)
	defer stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			s.safeRefreshOnce(ctx)
		}
	}
}

func (s *spendScheduler) safeRefreshOnce(ctx context.Context) {
	_ = background.SafeRun(ctx, "cost: spend refresh panicked", func() { s.refresh(ctx) })
}

type lazyReader struct {
	build func() (SpendReader, error)

	mu     sync.Mutex
	client SpendReader
}

func (l *lazyReader) CurrentPeriodSpend(ctx context.Context) (core.Spend, error) {
	client, err := l.ensure()
	if err != nil {
		return core.Spend{}, &core.SpendSourceDownError{Err: err}
	}
	spend, err := client.CurrentPeriodSpend(ctx)
	if err != nil {
		return core.Spend{}, fmt.Errorf("cost current period spend: %w", err)
	}
	return spend, nil
}

func (l *lazyReader) ensure() (SpendReader, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.client != nil {
		return l.client, nil
	}
	client, err := l.build()
	if err != nil {
		return nil, err
	}
	l.client = client
	return client, nil
}

type nullSpendReader struct{}

func (nullSpendReader) CurrentPeriodSpend(context.Context) (core.Spend, error) {
	return core.Spend{}, &core.SpendSourceDownError{Err: errCostUnconfigured}
}

type nullUsageReader struct{}

func (nullUsageReader) AdminProviderUsage(context.Context) (core.ProviderUsage, error) {
	return nil, &core.SourceDownError{Op: "GET /observe/metrics/live", Err: errUsageUnconfigured}
}

func (CostData) IsBucketData() {}
