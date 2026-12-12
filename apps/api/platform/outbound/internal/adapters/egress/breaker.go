package egress

import (
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"altune/api/shared/resilience"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

var ErrCircuitOpen = errors.New("outbound circuit open: the service keeps failing")

const (
	breakerThreshold  = 5
	breakerOpenFor    = 30 * time.Second
	breakerProbeLease = 30 * time.Second
)

type breakerTransport struct {
	name    string
	base    http.RoundTripper
	breaker *resilience.CircuitBreaker
}

func NewBreakerTransport(name string, base http.RoundTripper, now clock.Func) http.RoundTripper {
	if base == nil {
		base = DefaultTransport()
	}
	return breakerTransport{name: name, base: base, breaker: resilience.MustNewCircuitBreaker(resilience.CircuitBreakerConfig{
		Threshold:  breakerThreshold,
		OpenFor:    breakerOpenFor,
		ProbeLease: breakerProbeLease,
		Now:        now,
		OnChange:   logBreakerChange(name),
	})}
}

func (t breakerTransport) RetriesRequests() bool { return TransportRetries(t.base) }

func (t breakerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	admission, admitted := t.breaker.Allow(req.Context())
	if !admitted {
		return nil, fmt.Errorf("%w: %s", ErrCircuitOpen, t.name)
	}
	resp, err := t.base.RoundTrip(req)
	switch {
	case errors.Is(err, context.Canceled):
		t.breaker.Release(admission)
	case err != nil || failedStatus(resp):
		t.breaker.Failure(req.Context(), admission)
	default:
		t.breaker.Success(req.Context(), admission)
	}
	return resp, err
}

func failedStatus(resp *http.Response) bool {
	return resp != nil && (resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= http.StatusInternalServerError)
}

func logBreakerChange(name string) func(context.Context, resilience.CircuitChange) {
	return func(ctx context.Context, c resilience.CircuitChange) {
		switch c.Kind {
		case resilience.CircuitTripped:
			slog.WarnContext(ctx, "outbound circuit opened", logging.KeyClient, name, "failures", c.Failures)
		case resilience.CircuitProbing:
			slog.WarnContext(ctx, "outbound circuit half-open", logging.KeyClient, name)
		case resilience.ProbeLeaseExpired:
			slog.WarnContext(ctx, "outbound circuit probe lease expired", logging.KeyClient, name)
		case resilience.CircuitRecovered:
			slog.InfoContext(ctx, "outbound circuit closed", logging.KeyClient, name)
		}
	}
}
