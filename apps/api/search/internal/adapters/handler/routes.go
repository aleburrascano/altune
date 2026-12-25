package handler

import (
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"

	"github.com/go-chi/chi/v5"
)

type Routes struct {
	discovery  *DiscoveryHandler
	find       *FindHandler
	artist     *ArtistHandler
	album      *AlbumHandler
	unreleased *UnreleasedHandler
}

func NewRoutes(discovery *DiscoveryHandler, find *FindHandler, artist *ArtistHandler, album *AlbumHandler, unreleased *UnreleasedHandler) Routes {
	return Routes{discovery: discovery, find: find, artist: artist, album: album, unreleased: unreleased}
}

func (rt Routes) Bounded(r chi.Router) {
	r.Mount("/discovery", rt.discovery.Routes())
	rt.discovery.SearchRoutes(r)
	rt.find.Mount(r)
	rt.artist.Mount(r)
	rt.album.Mount(r)
	if rt.unreleased != nil {
		rt.unreleased.Mount(r)
	}
}

func (rt Routes) LongLived(chi.Router) {}

const (
	rateSearch          = "search"
	rateSuggest         = "suggest"
	rateSearchHistory   = "search-history"
	rateDiscoveryEvents = "discovery-events"
	rateFavorites       = "favorites"
	rateContent         = "content"
	rateAuthFailure     = "auth-failure-report"
)

func asUser() apispec.Option { return apispec.Auth(apispec.AuthUser) }

const maxEventBodyBytes = 32 << 10

const maxFavoriteBodyBytes = 16 << 10

const maxHistoryBodyBytes = 4 << 10

func discoveryErrors(extra ...apierror.Code) apispec.Option {
	return apispec.Errors(append([]apierror.Code{
		apierror.CodeInternal,
		apierror.CodeDiscoveryRateLimited,
	}, extra...)...)
}

func bodyErrors(extra ...apierror.Code) apispec.Option {
	return discoveryErrors(append([]apierror.Code{
		apierror.CodeDiscoveryInvalidBody,
		apierror.CodeRequestTooLarge,
	}, extra...)...)
}

func contentErrors(extra ...apierror.Code) apispec.Option {
	return discoveryErrors(append([]apierror.Code{
		apierror.CodeDiscoveryInvalidProvider,
		apierror.CodeDiscoveryInvalidParam,
		apierror.CodeDiscoveryContentUnserved,
		apierror.CodeDiscoveryProviderTimeout,
		apierror.CodeDiscoveryProviderRateLimited,
		apierror.CodeDiscoveryProviderCircuitOpen,
		apierror.CodeDiscoveryProviderError,
	}, extra...)...)
}
