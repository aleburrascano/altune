package handler

import (
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"

	"github.com/go-chi/chi/v5"
)

type Routes struct {
	discovery *DiscoveryHandler
	parts     Parts
}

func NewRoutes(discovery *DiscoveryHandler, parts Parts) Routes {
	return Routes{discovery: discovery, parts: parts}
}

func (rt Routes) Bounded(r chi.Router) {
	r.Mount("/discovery", rt.discovery.Routes())
	rt.parts.History.Mount(r)
	rt.parts.Favorite.Mount(r)
	rt.parts.Event.Mount(r)
	rt.parts.Find.Mount(r)
	rt.parts.Artist.Mount(r)
	rt.parts.Album.Mount(r)
	if rt.parts.Unreleased != nil {
		rt.parts.Unreleased.Mount(r)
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
