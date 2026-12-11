package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/domain"
	"altune/api/shared/apierror"
	"slices"
	"testing"
)

func TestWireEnums_EveryDomainValueHasAWireName(t *testing.T) {
	kinds := []string{
		string(handler.ResultKindNameUnknown), string(handler.ResultKindNameArtist), string(handler.ResultKindNameAlbum),
		string(handler.ResultKindNameTrack), string(handler.ResultKindNamePlaylist),
	}
	for kind := domain.ResultKindUnknown; kind <= domain.ResultKindPlaylist; kind++ {
		if !slices.Contains(kinds, kind.String()) {
			t.Errorf("result kind %d writes %q, which no ResultKindName holds", kind, kind.String())
		}
	}

	confidences := []string{
		string(handler.ConfidenceNameLow), string(handler.ConfidenceNameMedium), string(handler.ConfidenceNameHigh),
	}
	for c := domain.ConfidenceLow; c <= domain.ConfidenceHigh; c++ {
		if !slices.Contains(confidences, c.String()) {
			t.Errorf("confidence %d writes %q, which no ConfidenceName holds", c, c.String())
		}
	}

	statuses := []string{
		string(handler.ProviderStatusNameOK), string(handler.ProviderStatusNameTimeout), string(handler.ProviderStatusNameError),
		string(handler.ProviderStatusNameRateLimited), string(handler.ProviderStatusNameCircuitOpen), string(handler.ProviderStatusNamePending),
	}
	for s := domain.ProviderStatusOK; s <= domain.ProviderStatusPending; s++ {
		if !slices.Contains(statuses, s.String()) {
			t.Errorf("provider status %d writes %q, which no ProviderStatusName holds", s, s.String())
		}
	}

	tiers := []string{
		string(handler.ResolutionTierNameNone), string(handler.ResolutionTierNameISRC), string(handler.ResolutionTierNameUPC),
		string(handler.ResolutionTierNameMBID), string(handler.ResolutionTierNameBridge),
	}
	for tier := domain.EntityResolutionNone; tier <= domain.EntityResolutionBridge; tier++ {
		if !slices.Contains(tiers, tier.String()) {
			t.Errorf("resolution tier %d writes %q, which no ResolutionTierName holds", tier, tier.String())
		}
	}
}

func TestWireEnums_EveryContentFetchCodeIsAnErrorCodeOfTheCatalog(t *testing.T) {
	codes := []apierror.Code{
		apierror.CodeDiscoveryContentUnserved, apierror.CodeDiscoveryProviderTimeout, apierror.CodeDiscoveryProviderRateLimited,
		apierror.CodeDiscoveryProviderCircuitOpen, apierror.CodeDiscoveryProviderError,
	}
	legacy := []handler.ContentFetchCode{
		handler.ContentFetchCodeUnserved, handler.ContentFetchCodeTimeout, handler.ContentFetchCodeRateLimited,
		handler.ContentFetchCodeCircuitOpen, handler.ContentFetchCodeError,
	}
	current := []handler.ContentFetchCode{
		handler.ContentFetchCodeSearchUnserved, handler.ContentFetchCodeSearchTimeout, handler.ContentFetchCodeSearchRateLimited,
		handler.ContentFetchCodeSearchCircuitOpen, handler.ContentFetchCodeSearchError,
	}
	for i, code := range codes {
		if string(legacy[i]) != code.In(apierror.SpellingLegacy) {
			t.Errorf("ContentFetchCode %q does not match the legacy spelling %q of the catalog code", legacy[i], code.In(apierror.SpellingLegacy))
		}
		if string(current[i]) != code.In(apierror.SpellingCurrent) {
			t.Errorf("ContentFetchCode %q does not match the current spelling %q of the catalog code", current[i], code.In(apierror.SpellingCurrent))
		}
	}
}
