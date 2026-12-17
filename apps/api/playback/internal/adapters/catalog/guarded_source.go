package catalog

import (
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/resilience"
	"context"
	"errors"
	"fmt"
	"time"
)

var _ ports.TrackSource = (*GuardedSource)(nil)

var ErrInvalidTimeout = errors.New("the lookup timeout must be positive")

type GuardedSource struct {
	next    ports.TrackSource
	breaker *enrichmentBreaker
	metrics ports.EnrichmentMetrics
	timeout time.Duration
}

type GuardedSourceDeps struct {
	Tracks        ports.TrackSource
	Metrics       ports.EnrichmentMetrics
	Clock         clock.Func
	LookupTimeout time.Duration
}

func NewGuardedSource(d GuardedSourceDeps) (*GuardedSource, error) {
	switch {
	case d.Tracks == nil:
		return nil, fmt.Errorf("NewGuardedSource: the track source: %w", ports.ErrCollaboratorRequired)
	case d.Metrics == nil:
		return nil, fmt.Errorf("NewGuardedSource: the enrichment metrics: %w", ports.ErrCollaboratorRequired)
	case d.Clock == nil:
		return nil, fmt.Errorf("NewGuardedSource: the clock: %w", ports.ErrCollaboratorRequired)
	case d.LookupTimeout <= 0:
		return nil, fmt.Errorf("NewGuardedSource: %w", ErrInvalidTimeout)
	}
	return &GuardedSource{next: d.Tracks, breaker: newEnrichmentBreaker(d.Metrics, d.Clock), metrics: d.Metrics, timeout: d.LookupTimeout}, nil
}

func MustNewGuardedSource(d GuardedSourceDeps) *GuardedSource {
	g, err := NewGuardedSource(d)
	if err != nil {
		panic(err)
	}
	return g
}

func (g *GuardedSource) NowPlayingTrack(ctx context.Context, userId ids.UserId, id ids.TrackId) (*ports.NowPlayingTrack, error) {
	admitted, admission := g.breaker.allow(ctx)
	if !admitted {
		g.metrics.EnrichmentBreakerRejected()
		return nil, domain.ErrEnrichmentUnavailable
	}
	defer g.breaker.release(admission)

	callCtx, cancel := context.WithTimeout(ctx, g.timeout)
	defer cancel()

	track, err := g.next.NowPlayingTrack(callCtx, userId, id)
	if errors.Is(err, domain.ErrNowPlayingTrackNotFound) {
		g.breaker.recordSuccess(ctx, admission)
		return nil, domain.ErrNowPlayingTrackNotFound
	}
	if err != nil {
		g.recordLookupFailure(ctx, admission, err)
		return nil, err
	}
	g.breaker.recordSuccess(ctx, admission)
	return track, nil
}

func (g *GuardedSource) recordLookupFailure(ctx context.Context, admission resilience.CircuitAdmission, err error) {
	if ctx.Err() != nil {
		return
	}
	if isDependencyFailure(err) {
		g.breaker.recordFailure(ctx, admission)
	}
	g.metrics.EnrichmentFailed()
	if errors.Is(err, context.DeadlineExceeded) {
		g.metrics.NowPlayingLookupTimedOut()
	}
}

func isDependencyFailure(err error) bool {
	return errors.Is(err, domain.ErrTrackSourceUnavailable) || errors.Is(err, context.DeadlineExceeded)
}
