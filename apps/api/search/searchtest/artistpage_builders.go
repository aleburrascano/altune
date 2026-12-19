package searchtest

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/shared/background"
	"altune/api/shared/clock"
)

type artistContentParts struct {
	identity   shell.ArtistIdentity
	anchor     ports.MusicBrainzDiscographyAnchor
	events     ports.EventStore
	tracker    *background.Tracker
	breaker    *shell.CircuitBreaker
	tracklists map[core.Provider]ports.AlbumContentProvider
	facts      *shell.Facts
	matcher    core.Matcher
}

type ArtistContentPart func(*artistContentParts)

func ArtistTracklists(tracklists map[core.Provider]ports.AlbumContentProvider) ArtistContentPart {
	return func(p *artistContentParts) { p.tracklists = tracklists }
}

func ArtistIdentity(identity shell.ArtistIdentity) ArtistContentPart {
	return func(p *artistContentParts) { p.identity = identity }
}

func ArtistAnchor(anchor ports.MusicBrainzDiscographyAnchor) ArtistContentPart {
	return func(p *artistContentParts) { p.anchor = anchor }
}

func ArtistEvents(store ports.EventStore, tracker *background.Tracker) ArtistContentPart {
	return func(p *artistContentParts) { p.events, p.tracker = store, tracker }
}

func ArtistBreaker(breaker *shell.CircuitBreaker) ArtistContentPart {
	return func(p *artistContentParts) { p.breaker = breaker }
}

func ArtistFacts(facts *shell.Facts) ArtistContentPart {
	return func(p *artistContentParts) { p.facts = facts }
}

func NewArtistContent(t memory.TB, providers map[core.Provider]ports.ArtistContentProvider, parts ...ArtistContentPart) *shell.GetArtistContentService {
	t.Helper()
	p := artistContentParts{identity: shell.SeedPathIdentity{}, breaker: shell.NewCircuitBreaker(clock.Now), tracklists: map[core.Provider]ports.AlbumContentProvider{}, facts: shell.AbsentFacts(), matcher: memory.SyntheticMatcher()}
	for _, part := range parts {
		part(&p)
	}
	svc, err := shell.NewGetArtistContentService(providers, p.tracklists, p.identity, p.anchoring(t), p.observer(t), p.breaker, p.facts, shell.NewModelHolder(p.matcher, core.Votes{}))
	if err != nil {
		t.Fatalf("artistpage.NewGetArtistContentService: %v", err)
	}
	return svc
}

func (p artistContentParts) anchoring(t memory.TB) shell.Anchoring {
	t.Helper()
	if p.anchor == nil {
		return shell.NoAnchoring{}
	}
	musicBrainz, err := shell.NewMusicBrainzAnchoring(p.anchor, p.breaker)
	if err != nil {
		t.Fatalf("artistpage.NewMusicBrainzAnchoring: %v", err)
	}
	return musicBrainz
}

func (p artistContentParts) observer(t memory.TB) shell.DiscographyObserver {
	t.Helper()
	if p.events == nil {
		return shell.NoDiscographyObserver{}
	}
	telemetry, err := shell.NewDiscographyTelemetry(p.events, p.tracker, clock.Now)
	if err != nil {
		t.Fatalf("artistpage.NewDiscographyTelemetry: %v", err)
	}
	return telemetry
}

type albumTracksParts struct {
	featured shell.DeezerFeaturedLookup
	fallback ports.SearchProvider
	breaker  *shell.CircuitBreaker
}

type AlbumTracksPart func(*albumTracksParts)

func AlbumFeatured(lookup shell.DeezerFeaturedLookup) AlbumTracksPart {
	return func(p *albumTracksParts) { p.featured = lookup }
}

func AlbumFallbackSearcher(searcher ports.SearchProvider) AlbumTracksPart {
	return func(p *albumTracksParts) { p.fallback = searcher }
}

func AlbumBreaker(breaker *shell.CircuitBreaker) AlbumTracksPart {
	return func(p *albumTracksParts) { p.breaker = breaker }
}

func NewAlbumTracks(t memory.TB, providers map[core.Provider]ports.AlbumContentProvider, parts ...AlbumTracksPart) *shell.GetAlbumTracksService {
	t.Helper()
	p := albumTracksParts{breaker: shell.NewCircuitBreaker(clock.Now)}
	for _, part := range parts {
		part(&p)
	}
	svc, err := shell.NewGetAlbumTracksService(providers, p.featuredEnrichment(t), p.albumFallback(t), p.breaker)
	if err != nil {
		t.Fatalf("artistpage.NewGetAlbumTracksService: %v", err)
	}
	return svc
}

func (p albumTracksParts) featuredEnrichment(t memory.TB) shell.FeaturedEnrichment {
	t.Helper()
	if p.featured == nil {
		return shell.NoFeaturedEnrichment{}
	}
	deezer, err := shell.NewDeezerFeaturedEnrichment(p.featured, p.breaker)
	if err != nil {
		t.Fatalf("artistpage.NewDeezerFeaturedEnrichment: %v", err)
	}
	return deezer
}

func (p albumTracksParts) albumFallback(t memory.TB) shell.AlbumFallback {
	t.Helper()
	if p.fallback == nil {
		return shell.NoAlbumFallback{}
	}
	search, err := shell.NewSearchAlbumFallback(p.fallback, p.breaker)
	if err != nil {
		t.Fatalf("artistpage.NewSearchAlbumFallback: %v", err)
	}
	return search
}

func NewFeaturedResolver(t memory.TB, mb shell.MBFeaturedSearcher, deezer shell.DeezerFeaturedLookup) *shell.FeaturedArtistResolver {
	t.Helper()
	resolver, err := shell.NewFeaturedArtistResolver(mb, deezer)
	if err != nil {
		t.Fatalf("artistpage.NewFeaturedArtistResolver: %v", err)
	}
	return resolver
}
