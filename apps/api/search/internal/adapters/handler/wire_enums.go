package handler

import (
	"altune/api/search/internal/core"
)

type ResultKindName string

const (
	ResultKindNameUnknown  ResultKindName = "unknown"
	ResultKindNameArtist   ResultKindName = "artist"
	ResultKindNameAlbum    ResultKindName = "album"
	ResultKindNameTrack    ResultKindName = "track"
	ResultKindNamePlaylist ResultKindName = "playlist"
)

func resultKindToWire(kind core.ResultKind) ResultKindName {
	return ResultKindName(kind.String())
}

type ArtistSectionKind string

const (
	ArtistSectionKindTopSongs     ArtistSectionKind = "top_songs"
	ArtistSectionKindAlbums       ArtistSectionKind = "albums"
	ArtistSectionKindEPs          ArtistSectionKind = "eps"
	ArtistSectionKindSingles      ArtistSectionKind = "singles"
	ArtistSectionKindLive         ArtistSectionKind = "live"
	ArtistSectionKindCompilations ArtistSectionKind = "compilations"
	ArtistSectionKindAppearsOn    ArtistSectionKind = "appears_on"
	ArtistSectionKindFansAlsoLike ArtistSectionKind = "fans_also_like"
)

type AlbumReleaseType string

const (
	AlbumReleaseTypeAlbum       AlbumReleaseType = "album"
	AlbumReleaseTypeEP          AlbumReleaseType = "ep"
	AlbumReleaseTypeSingle      AlbumReleaseType = "single"
	AlbumReleaseTypeLive        AlbumReleaseType = "live"
	AlbumReleaseTypeCompilation AlbumReleaseType = "compilation"
)

type ConfidenceName string

const (
	ConfidenceNameLow    ConfidenceName = "low"
	ConfidenceNameMedium ConfidenceName = "medium"
	ConfidenceNameHigh   ConfidenceName = "high"
)

func confidenceToWire(confidence core.Confidence) ConfidenceName {
	return ConfidenceName(confidence.String())
}

type ProviderStatusName string

const (
	ProviderStatusNameOK          ProviderStatusName = "ok"
	ProviderStatusNameTimeout     ProviderStatusName = "timeout"
	ProviderStatusNameError       ProviderStatusName = "error"
	ProviderStatusNameRateLimited ProviderStatusName = "rate_limited"
	ProviderStatusNameCircuitOpen ProviderStatusName = "circuit_open"
	ProviderStatusNamePending     ProviderStatusName = "pending"
)

func providerStatusToWire(status core.ProviderStatus) ProviderStatusName {
	return ProviderStatusName(status.String())
}

type ResolutionTierName string

const (
	ResolutionTierNameNone   ResolutionTierName = "none"
	ResolutionTierNameISRC   ResolutionTierName = "isrc"
	ResolutionTierNameUPC    ResolutionTierName = "upc"
	ResolutionTierNameMBID   ResolutionTierName = "mbid"
	ResolutionTierNameBridge ResolutionTierName = "bridge"
)

type FeaturedRoleName string

const FeaturedRoleNameFeatured FeaturedRoleName = "featured"

type ExtrasSourceName string

const ExtrasSourceNameLibrary ExtrasSourceName = "library"

type ContentFetchCode string

const (
	ContentFetchCodeUnserved    ContentFetchCode = "discovery.content_unserved"
	ContentFetchCodeTimeout     ContentFetchCode = "discovery.provider_timeout"
	ContentFetchCodeRateLimited ContentFetchCode = "discovery.provider_rate_limited"
	ContentFetchCodeCircuitOpen ContentFetchCode = "discovery.provider_circuit_open"
	ContentFetchCodeError       ContentFetchCode = "discovery.provider_error"

	ContentFetchCodeSearchUnserved    ContentFetchCode = "search.content_unserved"
	ContentFetchCodeSearchTimeout     ContentFetchCode = "search.provider_timeout"
	ContentFetchCodeSearchRateLimited ContentFetchCode = "search.provider_rate_limited"
	ContentFetchCodeSearchCircuitOpen ContentFetchCode = "search.provider_circuit_open"
	ContentFetchCodeSearchError       ContentFetchCode = "search.provider_error"
)

type AuthFailureReason string

const (
	AuthFailureReasonInvalidCredentials AuthFailureReason = "invalid_credentials"
	AuthFailureReasonEmailNotConfirmed  AuthFailureReason = "email_not_confirmed"
	AuthFailureReasonNetwork            AuthFailureReason = "network"
	AuthFailureReasonTooManyAttempts    AuthFailureReason = "too_many_attempts"
	AuthFailureReasonUnknown            AuthFailureReason = "unknown"
)
