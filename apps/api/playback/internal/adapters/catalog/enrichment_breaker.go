package catalog

import (
	"altune/api/playback/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/resilience"
	"context"
	"log/slog"
	"time"
)

const (
	enrichmentFailureThreshold = 5
	enrichmentOpenDuration     = 30 * time.Second
	enrichmentProbeLease       = 30 * time.Second
)

func newEnrichmentBreaker(metrics ports.EnrichmentMetrics, now clock.Func) *resilience.CircuitBreaker {
	return resilience.MustNewCircuitBreaker(resilience.CircuitBreakerConfig{
		Threshold:  enrichmentFailureThreshold,
		OpenFor:    enrichmentOpenDuration,
		ProbeLease: enrichmentProbeLease,
		Now:        now,
		OnChange:   observeEnrichmentBreaker(metrics),
	})
}

func observeEnrichmentBreaker(metrics ports.EnrichmentMetrics) func(context.Context, resilience.CircuitChange) {
	return func(ctx context.Context, c resilience.CircuitChange) {
		switch c.Kind {
		case resilience.CircuitTripped:
			metrics.EnrichmentBreakerOpened()
			slog.WarnContext(ctx, "now-playing enrichment breaker opened (catalog failing)", "failures", c.Failures)
		case resilience.CircuitProbing:
			slog.WarnContext(ctx, "now-playing enrichment breaker half-open (probing catalog recovery)")
		case resilience.ProbeLeaseExpired:
			slog.WarnContext(ctx, "now-playing enrichment breaker probe lease expired (re-probing)")
		case resilience.CircuitRecovered:
			metrics.EnrichmentBreakerClosed()
			slog.InfoContext(ctx, "now-playing enrichment breaker closed (catalog recovered)")
		}
	}
}
