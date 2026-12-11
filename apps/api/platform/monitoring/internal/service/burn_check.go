package service

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
	"time"
)

const (
	searchSLORoute    = "/v1/discovery/search"
	maxBurnSampleKept = 1024
)

type burnSource struct {
	slo    domain.SLO
	counts func(ctx context.Context, window time.Duration) (domain.WindowCounts, error)
}

type burnCheck struct {
	source burnSource
	policy domain.BurnPolicy
	last   *domain.Alert
}

func sloBurnConditions(requests ports.RequestLatencyReader, client ports.ClientSLIReader, policy domain.BurnPolicy, clk clock.Func) []domain.Condition {
	sources := []burnSource{searchBurnSource(requests, policy, clk)}
	if client != nil {
		sources = append(sources,
			clientBurnSource(domain.PlayAvailabilitySLO, client, clk, domain.ClientSLICounts.Play),
			clientBurnSource(domain.SignInAvailabilitySLO, client, clk, domain.ClientSLICounts.SignIn),
		)
	}
	conditions := make([]domain.Condition, 0, len(sources))
	for _, s := range sources {
		c := &burnCheck{source: s, policy: policy}
		conditions = append(conditions, domain.Condition{Key: s.slo.AlertKey(), Eval: c.eval})
	}
	return conditions
}

func (c *burnCheck) eval(ctx context.Context) *domain.Alert {
	long, err := c.source.counts(ctx, c.policy.Long)
	if err != nil {
		return c.readFailed(ctx, err)
	}
	short, err := c.source.counts(ctx, c.policy.Short)
	if err != nil {
		return c.readFailed(ctx, err)
	}
	c.last = nil
	if !c.policy.Burning(long, short, c.source.slo.Target) {
		return nil
	}
	c.last = burnAlert(c.source.slo, c.policy, long, short)
	return c.last
}

func (c *burnCheck) readFailed(ctx context.Context, err error) *domain.Alert {
	slog.WarnContext(ctx, "slo burn read failed", "key", c.source.slo.AlertKey(), logging.KeyError, err)
	return c.last
}

func burnAlert(slo domain.SLO, policy domain.BurnPolicy, long, short domain.WindowCounts) *domain.Alert {
	return &domain.Alert{
		Title: fmt.Sprintf("altune error budget burning fast: %s", slo.Journey),
		Message: fmt.Sprintf("%s %s is burning its %d-day error budget at %.1fx over %s (%d of %d bad) and %.1fx over %s (%d of %d bad); "+
			"the page threshold is %.1fx for a %.1f%% target",
			slo.Journey, slo.Kind, domain.SLOWindowDays,
			domain.BurnRate(long, slo.Target), policy.Long, long.Bad(), long.Total,
			domain.BurnRate(short, slo.Target), policy.Short, short.Bad(), short.Total,
			policy.EffectiveThreshold(slo.Target), slo.Target*100),
		Severity: domain.SeverityWatch,
	}
}

func clientBurnSource(slo domain.SLO, client ports.ClientSLIReader, clk clock.Func, pick func(domain.ClientSLICounts) (uint64, uint64)) burnSource {
	return burnSource{slo: slo, counts: func(ctx context.Context, window time.Duration) (domain.WindowCounts, error) {
		now := clk().UTC()
		counts, err := client.ClientSLI(ctx, now.Add(-window), now)
		if err != nil {
			return domain.WindowCounts{}, err
		}
		good, total := pick(counts)
		return domain.WindowCounts{Good: good, Total: total}, nil
	}}
}

type searchSample struct {
	at    time.Time
	good  uint64
	total uint64
}

type searchSeries struct {
	requests  ports.RequestLatencyReader
	clock     clock.Func
	retention time.Duration
	samples   []searchSample
}

func searchBurnSource(requests ports.RequestLatencyReader, policy domain.BurnPolicy, clk clock.Func) burnSource {
	series := &searchSeries{requests: requests, clock: clk, retention: policy.SampleRetention()}
	return burnSource{slo: domain.SearchAvailabilitySLO, counts: func(_ context.Context, window time.Duration) (domain.WindowCounts, error) {
		return series.within(window), nil
	}}
}

func (s *searchSeries) within(window time.Duration) domain.WindowCounts {
	now := s.clock()
	current := s.record(now)
	base := s.samples[0]
	for _, sample := range s.samples {
		if now.Sub(sample.at) < window {
			break
		}
		base = sample
	}
	return domain.WindowCounts{Good: current.good - base.good, Total: current.total - base.total}
}

func (s *searchSeries) record(now time.Time) searchSample {
	route := s.requests.RequestLatency().Routes[searchSLORoute]
	classified := route.Status.Count2xx + route.Status.Count4xx + route.Status.Count5xx
	current := searchSample{at: now, good: classified - min(route.Status.Count5xx, classified), total: classified}
	if n := len(s.samples); n > 0 && s.samples[n-1].at.Equal(now) {
		s.samples[n-1] = current
		return current
	}
	s.samples = append(s.samples, current)
	cutoff := now.Add(-s.retention)
	keepFrom := 0
	for i, sample := range s.samples {
		if !sample.at.Before(cutoff) {
			break
		}
		keepFrom = i
	}
	s.samples = s.samples[keepFrom:]
	if len(s.samples) > maxBurnSampleKept {
		s.samples = s.samples[len(s.samples)-maxBurnSampleKept:]
	}
	return current
}
