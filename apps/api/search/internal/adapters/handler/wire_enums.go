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

type AuthFailureReason string

const (
	AuthFailureReasonInvalidCredentials AuthFailureReason = "invalid_credentials"
	AuthFailureReasonEmailNotConfirmed  AuthFailureReason = "email_not_confirmed"
	AuthFailureReasonNetwork            AuthFailureReason = "network"
	AuthFailureReasonTooManyAttempts    AuthFailureReason = "too_many_attempts"
	AuthFailureReasonUnknown            AuthFailureReason = "unknown"
)
