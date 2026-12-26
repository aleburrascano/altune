package handler

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	shellevent "altune/api/search/internal/shell/event"
	shellfavorite "altune/api/search/internal/shell/favorite"
	shellhistory "altune/api/search/internal/shell/history"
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
	history        *HistoryHandler
	events         *EventHandler
	authFailure    *authFailureHandler
	favorites      *FavoriteHandler
	content        *contentHandler
	unreleased     *unreleasedHandler
	enrichment     *enrichmentHandler
}

type DetailEnrichers struct {
	Deezer *shell.DeezerEnrichmentService
}

type UnreleasedReader interface {
	Search(ctx context.Context, query string) ([]ports.UnreleasedHit, error)
	Lookup(ctx context.Context, provider core.Provider, externalID, artistName string, known map[core.Provider]string) (shell.Lookup, error)
	Warm(ctx context.Context, artists []shell.ArtistToRefresh)
}

type NoUnreleased struct{}

func (NoUnreleased) Search(context.Context, string) ([]ports.UnreleasedHit, error) {
	return []ports.UnreleasedHit{}, nil
}

func (NoUnreleased) Lookup(context.Context, core.Provider, string, string, map[core.Provider]string) (shell.Lookup, error) {
	return shell.Lookup{}, nil
}

func (NoUnreleased) Warm(context.Context, []shell.ArtistToRefresh) {}

type ClientEventSink interface {
	Emit(ctx context.Context, event telemetry.ClientEvent)
}

type NoClientEvents struct{}

func (NoClientEvents) Emit(context.Context, telemetry.ClientEvent) {}

type DiscoveryServices struct {
	Search        *shell.SearchService
	History       *shellhistory.Lister
	RecordHistory *shellhistory.Recorder
	ClearHistory  *shellhistory.Clearer
	Album         *shell.GetAlbumTracksService
	Artist        *shell.GetArtistContentService
	Related       *shell.GetRelatedTracksService
	Enrich        Enricher
	Suggest       *shell.SuggestService
	Event         *shellevent.Recorder
	Favorites     *shellfavorite.Service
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
		return nil, core.ErrHandlerClockRequired
	}
	if names := svcs.missing(); len(names) > 0 {
		return nil, fmt.Errorf("%w: missing %s", core.ErrHandlerServiceRequired, strings.Join(names, ", "))
	}
	ownership := &ownershipStamp{stamper: svcs.Ownership}
	h := &DiscoveryHandler{
		now:            now,
		contentLimiter: newUserRateLimiter(svcs.RateLimits.Content, now),
		ownership:      ownership,
		search: &searchHandler{
			searchSvc:      svcs.Search,
			suggestSvc:     svcs.Suggest,
			unreleasedSvc:  svcs.Unreleased,
			ownership:      ownership,
			searchLimiter:  newUserRateLimiter(svcs.RateLimits.Search, now),
			suggestLimiter: newUserRateLimiter(svcs.RateLimits.Suggest, now),
		},
		history: &HistoryHandler{
			svcs:    HistoryServices{List: svcs.History, Record: svcs.RecordHistory, Clear: svcs.ClearHistory},
			limiter: newUserRateLimiter(svcs.RateLimits.History, now),
		},
		events: &EventHandler{
			recorder:     svcs.Event,
			clientEvents: svcs.ClientEvents,
			limiter:      newUserRateLimiter(svcs.RateLimits.Events, now),
		},
		authFailure: &authFailureHandler{eventSvc: svcs.Event, now: now},
		favorites: &FavoriteHandler{
			svc:     svcs.Favorites,
			limiter: newUserRateLimiter(svcs.RateLimits.Favorites, now),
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
		return core.ErrOwnershipRequired
	}
	h.ownership.stamper = stamper
	return nil
}

func (h *DiscoveryHandler) Routes() chi.Router {
	r := chi.NewRouter()
	h.search.mount(r)
	h.history.mount(r, "/search-history")
	h.events.mount(r, "/events")
	h.favorites.mount(r, "/favorites")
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
