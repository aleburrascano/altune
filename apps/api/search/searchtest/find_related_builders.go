package searchtest

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/shared/clock"
)

type FindRelatedPart func(*findRelatedParts)

type findRelatedParts struct {
	sources []func(memory.TB, *shell.CircuitBreaker) shell.LookupSource
	breaker *shell.CircuitBreaker
}

func RelatedLibrary(querier ports.RelationshipQuerier) FindRelatedPart {
	return func(p *findRelatedParts) {
		p.sources = append(p.sources, func(t memory.TB, _ *shell.CircuitBreaker) shell.LookupSource {
			t.Helper()
			source, err := shell.LibraryMatches(querier)
			if err != nil {
				t.Fatalf("related.LibraryMatches: %v", err)
			}
			return source
		})
	}
}

func RelatedAlbumTracks(provider ports.AlbumContentProvider) FindRelatedPart {
	return func(p *findRelatedParts) {
		p.sources = append(p.sources, func(t memory.TB, breaker *shell.CircuitBreaker) shell.LookupSource {
			t.Helper()
			source, err := shell.AlbumTracksSource(provider, breaker)
			if err != nil {
				t.Fatalf("related.AlbumTracksSource: %v", err)
			}
			return source
		})
	}
}

func RelatedArtistAlbums(provider ports.ArtistContentProvider) FindRelatedPart {
	return func(p *findRelatedParts) {
		p.sources = append(p.sources, func(t memory.TB, breaker *shell.CircuitBreaker) shell.LookupSource {
			t.Helper()
			source, err := shell.ArtistAlbumsSource(provider, breaker)
			if err != nil {
				t.Fatalf("related.ArtistAlbumsSource: %v", err)
			}
			return source
		})
	}
}

func RelatedBreaker(breaker *shell.CircuitBreaker) FindRelatedPart {
	return func(p *findRelatedParts) { p.breaker = breaker }
}

func NewFindRelated(t memory.TB, parts ...FindRelatedPart) *shell.FindRelatedService {
	t.Helper()
	p := findRelatedParts{breaker: shell.NewCircuitBreaker(clock.Now)}
	for _, part := range parts {
		part(&p)
	}
	sources := make([]shell.LookupSource, 0, len(p.sources))
	for _, build := range p.sources {
		sources = append(sources, build(t, p.breaker))
	}
	svc, err := shell.NewFindRelatedService(clock.Now, sources...)
	if err != nil {
		t.Fatalf("related.NewFindRelatedService: %v", err)
	}
	return svc
}
