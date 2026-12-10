package handler

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/service"
	"altune/api/shared/clock"
	"altune/api/shared/telemetry"
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

type DiscoveryHandler struct {
	now            clock.Func
	contentLimiter func(http.Handler) http.Handler
	ownership      *ownershipStamp
	search         *searchHandler
	events         *eventHandler
	authFailure    *authFailureHandler
	favorites      *favoritesHandler
	content        *contentHandler
	unreleased     *unreleasedHandler
	enrichment     *enrichmentHandler
}

type DetailEnrichers struct {
	Deezer *service.DeezerEnrichmentService
	Lyrics *service.LyricsService
}

type UnreleasedReader interface {
	Search(ctx context.Context, query string) ([]ports.UnreleasedHit, error)
	Lookup(ctx context.Context, provider domain.Provider, externalID, artistName string, known map[domain.Provider]string) (service.Lookup, error)
	Warm(ctx context.Context, artists []service.ArtistToRefresh)
}

type NoUnreleased struct{}

func (NoUnreleased) Search(context.Context, string) ([]ports.UnreleasedHit, error) {
	return []ports.UnreleasedHit{}, nil
}

func (NoUnreleased) Lookup(context.Context, domain.Provider, string, string, map[domain.Provider]string) (service.Lookup, error) {
	return service.Lookup{}, nil
}

func (NoUnreleased) Warm(context.Context, []service.ArtistToRefresh) {}

type ClientEventSink interface {
	Emit(ctx context.Context, event telemetry.ClientEvent)
}

type NoClientEvents struct{}

func (NoClientEvents) Emit(context.Context, telemetry.ClientEvent) {}

type DiscoveryServices struct {
	Search        *service.SearchService
	History       *service.ListSearchHistoryService
	RecordHistory *service.RecordSearchHistoryService
	ClearHistory  *service.ClearSearchHistoryService
	Album         *service.GetAlbumTracksService
	Artist        *service.GetArtistContentService
	Related       *service.GetRelatedTracksService
	Enrich        Enricher
	Suggest       *service.SuggestService
	Event         *service.RecordEventService
	Favorites     *service.FavoritesService
	Unreleased    UnreleasedReader
	Enrichers     DetailEnrichers
	Ownership     OwnershipStamper
	ClientEvents  ClientEventSink
	RateLimits    DiscoveryRateLimits
}

func (s DiscoveryServices) missing() []string {
	checks := []struct {
		name    string
		missing bool
	}{
		{"search", s.Search == nil},
		{"history", s.History == nil},
		{"record history", s.RecordHistory == nil},
		{"clear history", s.ClearHistory == nil},
		{"album", s.Album == nil},
		{"artist", s.Artist == nil},
		{"related", s.Related == nil},
		{"enrich", s.Enrich == nil},
		{"suggest", s.Suggest == nil},
		{"event", s.Event == nil},
		{"favorites", s.Favorites == nil},
		{"unreleased", s.Unreleased == nil},
		{"deezer enricher", s.Enrichers.Deezer == nil},
		{"lyrics", s.Enrichers.Lyrics == nil},
		{"ownership", s.Ownership == nil},
		{"client events", s.ClientEvents == nil},
		{"rate limits", !s.RateLimits.complete()},
	}
	var names []string
	for _, c := range checks {
		if c.missing {
			names = append(names, c.name)
		}
	}
	return names
}

func MustNewDiscoveryHandler(svcs DiscoveryServices, now clock.Func) *DiscoveryHandler {
	h, err := NewDiscoveryHandler(svcs, now)
	if err != nil {
		panic(err)
	}
	return h
}

func NewDiscoveryHandler(svcs DiscoveryServices, now clock.Func) (*DiscoveryHandler, error) {
	if now == nil {
		return nil, domain.ErrHandlerClockRequired
	}
	if names := svcs.missing(); len(names) > 0 {
		return nil, fmt.Errorf("%w: missing %s", domain.ErrHandlerServiceRequired, strings.Join(names, ", "))
	}
	ownership := &ownershipStamp{stamper: svcs.Ownership}
	h := &DiscoveryHandler{
		now:            now,
		contentLimiter: newUserRateLimiter(svcs.RateLimits.Content, now),
		ownership:      ownership,
		search: &searchHandler{
			searchSvc:       svcs.Search,
			suggestSvc:      svcs.Suggest,
			historySvc:      svcs.History,
			recordHistory:   svcs.RecordHistory,
			clearHistorySvc: svcs.ClearHistory,
			unreleasedSvc:   svcs.Unreleased,
			ownership:       ownership,
			searchLimiter:   newUserRateLimiter(svcs.RateLimits.Search, now),
			suggestLimiter:  newUserRateLimiter(svcs.RateLimits.Suggest, now),
			historyLimiter:  newUserRateLimiter(svcs.RateLimits.History, now),
		},
		events: &eventHandler{
			eventSvc:     svcs.Event,
			clientEvents: svcs.ClientEvents,
			limiter:      newUserRateLimiter(svcs.RateLimits.Events, now),
		},
		authFailure: &authFailureHandler{eventSvc: svcs.Event, now: now},
		favorites: &favoritesHandler{
			favoritesSvc: svcs.Favorites,
			limiter:      newUserRateLimiter(svcs.RateLimits.Favorites, now),
		},
		content: &contentHandler{
			albumSvc:   svcs.Album,
			artistSvc:  svcs.Artist,
			relatedSvc: svcs.Related,
			ownership:  ownership,
		},
		unreleased: &unreleasedHandler{unreleasedSvc: svcs.Unreleased, ownership: ownership},
		enrichment: &enrichmentHandler{enrichSvc: svcs.Enrich, enrichers: svcs.Enrichers},
	}
	return h, nil
}

func (h *DiscoveryHandler) AttachOwnership(stamper OwnershipStamper) error {
	if stamper == nil {
		return domain.ErrOwnershipRequired
	}
	h.ownership.stamper = stamper
	return nil
}

func (h *DiscoveryHandler) Routes() chi.Router {
	r := chi.NewRouter()
	h.search.mount(r)
	h.events.mount(r)
	h.favorites.mount(r)
	r.Group(h.contentRoutes)
	return r
}

func (h *DiscoveryHandler) contentRoutes(r chi.Router) {
	r.Use(h.contentLimiter)
	h.content.mount(r)
	h.unreleased.mount(r)
	h.enrichment.mount(r)
}

func (h *DiscoveryHandler) PublicRoutes(r chi.Router, limit RequestLimit) {
	h.authFailure.mount(r, limit)
}
