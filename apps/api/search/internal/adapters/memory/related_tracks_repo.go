package memory

import (
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"context"
	"sync/atomic"
)

type CountingRelationshipQuerier struct {
	MatchesByUser map[ids.UserId][]ports.RelatedTrackMatch
	Calls         atomic.Int64
}

func (q *CountingRelationshipQuerier) FindRelatedByAlbumArtist(_ context.Context, userId ids.UserId, _, _ string, _ int) ([]ports.RelatedTrackMatch, error) {
	q.Calls.Add(1)
	return q.MatchesByUser[userId], nil
}

func NewRelatedTracks(t TB, providers map[string]ports.RelatedTracksProvider) *shell.GetRelatedTracksService {
	t.Helper()
	return NewRelatedTracksWithBreaker(t, providers, shell.NewCircuitBreaker(clock.Now))
}

func NewRelatedTracksWithBreaker(t TB, providers map[string]ports.RelatedTracksProvider, breaker *shell.CircuitBreaker) *shell.GetRelatedTracksService {
	t.Helper()
	svc, err := shell.NewGetRelatedTracksService(providers, breaker)
	if err != nil {
		t.Fatalf("related.NewGetRelatedTracksService: %v", err)
	}
	return svc
}
