package searchtest

import (
	"altune/go-api/internal/search/internal/adapters/memory"
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/search/internal/ports"
	"altune/go-api/internal/search/internal/service"
	"altune/go-api/internal/shared/background"
	"altune/go-api/internal/shared/clock"
)

type artistContentParts struct {
	identities ports.IdentityStore
	anchor     ports.MusicBrainzDiscographyAnchor
	events     ports.EventStore
	tracker    *background.Tracker
	breaker    *service.CircuitBreaker
	tracklists map[domain.ProviderName]ports.AlbumContentProvider
}

type ArtistContentPart func(*artistContentParts)

func ArtistTracklists(tracklists map[domain.ProviderName]ports.AlbumContentProvider) ArtistContentPart {
	return func(p *artistContentParts) { p.tracklists = tracklists }
}

func ArtistIdentities(store ports.IdentityStore) ArtistContentPart {
	return func(p *artistContentParts) { p.identities = store }
}

func ArtistAnchor(anchor ports.MusicBrainzDiscographyAnchor) ArtistContentPart {
	return func(p *artistContentParts) { p.anchor = anchor }
}

func ArtistEvents(store ports.EventStore, tracker *background.Tracker) ArtistContentPart {
	return func(p *artistContentParts) { p.events, p.tracker = store, tracker }
}

func ArtistBreaker(breaker *service.CircuitBreaker) ArtistContentPart {
	return func(p *artistContentParts) { p.breaker = breaker }
}

func NewArtistContent(t memory.TB, providers map[domain.ProviderName]ports.ArtistContentProvider, parts ...ArtistContentPart) *service.GetArtistContentService {
	t.Helper()
	p := artistContentParts{breaker: service.NewCircuitBreaker(clock.Now), tracklists: map[domain.ProviderName]ports.AlbumContentProvider{}}
	for _, part := range parts {
		part(&p)
	}
	svc, err := service.NewGetArtistContentService(providers, p.tracklists, p.identity(t), p.anchoring(t), p.observer(t), p.breaker)
	if err != nil {
		t.Fatalf("artistpage.NewGetArtistContentService: %v", err)
	}
	return svc
}

func (p artistContentParts) identity(t memory.TB) service.ArtistIdentity {
	t.Helper()
	if p.identities == nil {
		return service.SeedPathIdentity{}
	}
	store, err := service.NewStoreIdentity(p.identities)
	if err != nil {
		t.Fatalf("artistpage.NewStoreIdentity: %v", err)
	}
	return store
}

func (p artistContentParts) anchoring(t memory.TB) service.Anchoring {
	t.Helper()
	if p.anchor == nil {
		return service.NoAnchoring{}
	}
	musicBrainz, err := service.NewMusicBrainzAnchoring(p.anchor, p.breaker)
	if err != nil {
		t.Fatalf("artistpage.NewMusicBrainzAnchoring: %v", err)
	}
	return musicBrainz
}

func (p artistContentParts) observer(t memory.TB) service.DiscographyObserver {
	t.Helper()
	if p.events == nil {
		return service.NoDiscographyObserver{}
	}
	telemetry, err := service.NewDiscographyTelemetry(p.events, p.tracker, clock.Now)
	if err != nil {
		t.Fatalf("artistpage.NewDiscographyTelemetry: %v", err)
	}
	return telemetry
}

type albumTracksParts struct {
	featured service.DeezerFeaturedLookup
	fallback ports.SearchProvider
	breaker  *service.CircuitBreaker
}

type AlbumTracksPart func(*albumTracksParts)

func AlbumFeatured(lookup service.DeezerFeaturedLookup) AlbumTracksPart {
	return func(p *albumTracksParts) { p.featured = lookup }
}

func AlbumFallbackSearcher(searcher ports.SearchProvider) AlbumTracksPart {
	return func(p *albumTracksParts) { p.fallback = searcher }
}

func AlbumBreaker(breaker *service.CircuitBreaker) AlbumTracksPart {
	return func(p *albumTracksParts) { p.breaker = breaker }
}

func NewAlbumTracks(t memory.TB, providers map[domain.ProviderName]ports.AlbumContentProvider, parts ...AlbumTracksPart) *service.GetAlbumTracksService {
	t.Helper()
	p := albumTracksParts{breaker: service.NewCircuitBreaker(clock.Now)}
	for _, part := range parts {
		part(&p)
	}
	svc, err := service.NewGetAlbumTracksService(providers, p.featuredEnrichment(t), p.albumFallback(t), p.breaker)
	if err != nil {
		t.Fatalf("artistpage.NewGetAlbumTracksService: %v", err)
	}
	return svc
}

func (p albumTracksParts) featuredEnrichment(t memory.TB) service.FeaturedEnrichment {
	t.Helper()
	if p.featured == nil {
		return service.NoFeaturedEnrichment{}
	}
	deezer, err := service.NewDeezerFeaturedEnrichment(p.featured, p.breaker)
	if err != nil {
		t.Fatalf("artistpage.NewDeezerFeaturedEnrichment: %v", err)
	}
	return deezer
}

func (p albumTracksParts) albumFallback(t memory.TB) service.AlbumFallback {
	t.Helper()
	if p.fallback == nil {
		return service.NoAlbumFallback{}
	}
	search, err := service.NewSearchAlbumFallback(p.fallback, p.breaker)
	if err != nil {
		t.Fatalf("artistpage.NewSearchAlbumFallback: %v", err)
	}
	return search
}

func NewFeaturedResolver(t memory.TB, mb service.MBFeaturedSearcher, deezer service.DeezerFeaturedLookup) *service.FeaturedArtistResolver {
	t.Helper()
	resolver, err := service.NewFeaturedArtistResolver(mb, deezer)
	if err != nil {
		t.Fatalf("artistpage.NewFeaturedArtistResolver: %v", err)
	}
	return resolver
}
