package service

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/shared/background"
	"altune/go-api/internal/shared/clock"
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
	CurrentPeriodSpend(ctx context.Context) (domain.Spend, error)
}

type usageReader interface {
	AdminProviderUsage(ctx context.Context) (domain.ProviderUsage, error)
}

type CostBucket struct {
	now clock.Func
	domain.Inert
	spend      SpendReader
	usage      usageReader
	spendSched *spendScheduler
	start      starter
	series     domain.Series

	mu            sync.RWMutex
	lastSpend     *domain.Spend
	spendStale    bool
	spendUpdated  time.Time
	spendBaseline *domain.Spend
	lastUsage     *domain.ProviderUsage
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
	b := &CostBucket{spend: nullSpendReader{}, usage: usage, series: domain.DiscardSeries{}, now: deps.Now}
	if deps.ConnectSpend != nil {
		b.spend = &lazyReader{build: deps.ConnectSpend}
	}
	b.spendSched = newSpendScheduler(deps.SpendInterval, deps.NewTicker, b.refreshSpend)
	return b
}

func (b *CostBucket) Meta() domain.Meta {
	return domain.Meta{ID: costBucketID, Title: "Cost"}
}

func (b *CostBucket) UseSeries(s domain.Series) {
	b.series = s
}

func (b *CostBucket) KeySeries() string {
	return seriesSpendMonthToDate
}

func (b *CostBucket) Start(ctx context.Context) {
	b.start.start(ctx, "cost: spend scheduler panicked", func() { b.spendSched.run(ctx) })
}

func (b *CostBucket) Collect(ctx context.Context) ([]domain.Signal, error) {
	usage, usageErr := b.usage.AdminProviderUsage(ctx)
	if usageErr != nil {
		b.markUsageStale(usageErr)
	} else {
		b.recordUsage(usage)
		b.recordProviderSeries(ctx, usage)
	}

	if usageErr != nil && b.spendUnreachable() {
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

func (b *CostBucket) Store(context.Context, []domain.Signal) {}

type CostData struct {
	Spend          *domain.Spend
	SpendStale     bool
	SpendUpdatedAt time.Time
	Usage          *domain.ProviderUsage
	UsageStale     bool
}

func (b *CostBucket) Snapshot() domain.Snapshot {
	b.mu.RLock()
	spend, spendStale, spendUpdated := b.lastSpend, b.spendStale, b.spendUpdated
	usage, usageStale, usageUpdated := b.lastUsage, b.usageStale, b.usageUpdated
	usageReason := b.usageReason
	b.mu.RUnlock()

	severity, headline := costHealth(spend, usage)
	return domain.Snapshot{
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

func costState(spend *domain.Spend, spendStale bool, usage *domain.ProviderUsage, usageStale bool) domain.State {
	spendDown := spendStale || spend == nil
	usageDown := usageStale || usage == nil
	switch {
	case spendStale && usageStale:
		return domain.StateSourceDown
	case spendDown || usageDown:
		return domain.StateStale
	default:
		return domain.StateLive
	}
}

func costHealth(spend *domain.Spend, usage *domain.ProviderUsage) (domain.Severity, string) {
	return providerSeverity(usage), costHeadline(spend, usage)
}

func providerSeverity(usage *domain.ProviderUsage) domain.Severity {
	if usage == nil {
		return domain.SeverityOK
	}
	worst := domain.SeverityOK
	for _, outcomes := range *usage {
		if grade := providerGrade(outcomes); grade.Worse(worst) {
			worst = grade
		}
	}
	return worst
}

func providerGrade(o domain.ProviderOutcomes) domain.Severity {
	total := o.Total()
	if total == 0 {
		return domain.SeverityOK
	}
	failures := total - o.OK
	switch {
	case o.OK == 0:
		return domain.SeverityCritical
	case failures > o.OK:
		return domain.SeverityWarn
	default:
		return domain.SeverityOK
	}
}

func costHeadline(spend *domain.Spend, usage *domain.ProviderUsage) string {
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

func spendText(s domain.Spend) string {
	if code := strings.TrimSpace(s.Currency); code != "" {
		return fmt.Sprintf("%.2f %s month-to-date", s.Amount, code)
	}
	return fmt.Sprintf("%.2f month-to-date", s.Amount)
}

func totalCalls(usage *domain.ProviderUsage) int64 {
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

func (b *CostBucket) recordSpend(ctx context.Context, s domain.Spend) {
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

func (b *CostBucket) recordSpendSeries(ctx context.Context, s domain.Spend, baseline *domain.Spend) {
	at := b.now.UTC()
	b.series.Record(ctx, costBucketID, seriesSpendMonthToDate, domain.Point{At: at, Value: s.Amount})
	b.series.Record(ctx, costBucketID, seriesSpendDaily, domain.Point{At: at, Value: spendDailyDelta(s, baseline)})
}

func spendDailyDelta(s domain.Spend, baseline *domain.Spend) float64 {
	if baseline == nil || !s.PeriodStart.Equal(baseline.PeriodStart) {
		return s.Amount
	}
	if delta := s.Amount - baseline.Amount; delta >= 0 {
		return delta
	}
	return 0
}

func sameSpendReading(a, b domain.Spend) bool {
	return a.Amount == b.Amount && a.Currency == b.Currency &&
		a.PeriodStart.Equal(b.PeriodStart) && a.PeriodEnd.Equal(b.PeriodEnd)
}

func (b *CostBucket) recordProviderSeries(ctx context.Context, u domain.ProviderUsage) {
	at := b.now.UTC()
	for provider, outcomes := range u {
		b.series.Record(ctx, costBucketID, providerCallsSeriesStem+provider, domain.Point{At: at, Value: float64(outcomes.Total())})
	}
}

func (b *CostBucket) recordUsage(u domain.ProviderUsage) {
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
	b.usageReason = domain.Classify(err)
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

func (l *lazyReader) CurrentPeriodSpend(ctx context.Context) (domain.Spend, error) {
	client, err := l.ensure()
	if err != nil {
		return domain.Spend{}, &domain.SpendSourceDownError{Err: err}
	}
	spend, err := client.CurrentPeriodSpend(ctx)
	if err != nil {
		return domain.Spend{}, fmt.Errorf("cost current period spend: %w", err)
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

func (nullSpendReader) CurrentPeriodSpend(context.Context) (domain.Spend, error) {
	return domain.Spend{}, &domain.SpendSourceDownError{Err: errCostUnconfigured}
}

type nullUsageReader struct{}

func (nullUsageReader) AdminProviderUsage(context.Context) (domain.ProviderUsage, error) {
	return nil, &domain.SourceDownError{Op: "GET /observe/metrics/live", Err: errUsageUnconfigured}
}
