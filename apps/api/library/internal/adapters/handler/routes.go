package handler

import (
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/httpserver"

	"github.com/go-chi/chi/v5"
)

const audioMedia = "audio/*"

type Routes struct {
	tracks    *TrackHandler
	library   *LibraryHandler
	playlists *PlaylistHandler
	stream    *StreamHandler
	audioURLs *AudioURLHandler
}

func NewRoutes(tracks *TrackHandler, library *LibraryHandler, playlists *PlaylistHandler, stream *StreamHandler, audioURLs *AudioURLHandler) Routes {
	return Routes{tracks: tracks, library: library, playlists: playlists, stream: stream, audioURLs: audioURLs}
}

func (rt Routes) Bounded(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(httpserver.UnavailableAs(apierror.CodeCatalogTemporarilyDown))
		r.Route("/tracks", func(r chi.Router) {
			r.Mount("/", rt.tracks.Routes())
		})
		rt.stream.RecoverRoute(r)
		rt.audioURLs.Routes(r)
		r.Mount("/library", rt.library.Routes())
		r.Mount("/playlists", rt.playlists.Routes())
	})
}

func (rt Routes) LongLived(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(httpserver.UnavailableAs(apierror.CodeCatalogTemporarilyDown))
		rt.stream.StreamRoute(r)
	})
}

func readErrors(extra ...apierror.Code) apispec.Option {
	return apispec.Errors(append([]apierror.Code{
		apierror.CodeInternal,
		apierror.CodeCatalogValidation,
		apierror.CodeCatalogTemporarilyDown,
	}, extra...)...)
}

func trackErrors(extra ...apierror.Code) apispec.Option {
	return apispec.Errors(append([]apierror.Code{
		apierror.CodeInternal,
		apierror.CodeRequestInvalidID,
		apierror.CodeCatalogTrackNotFound,
		apierror.CodeCatalogTemporarilyDown,
	}, extra...)...)
}

func bodyErrors(extra ...apierror.Code) apispec.Option {
	return apispec.Errors(append([]apierror.Code{
		apierror.CodeInternal,
		apierror.CodeRequestInvalid,
		apierror.CodeRequestTooLarge,
		apierror.CodeCatalogValidation,
		apierror.CodeCatalogTemporarilyDown,
	}, extra...)...)
}

func playlistErrors(extra ...apierror.Code) apispec.Option {
	return apispec.Errors(append([]apierror.Code{
		apierror.CodeInternal,
		apierror.CodeRequestInvalidID,
		apierror.CodeCatalogPlaylistNotFound,
		apierror.CodeCatalogTemporarilyDown,
	}, extra...)...)
}

func playlistBodyErrors(extra ...apierror.Code) apispec.Option {
	return playlistErrors(append([]apierror.Code{
		apierror.CodeRequestInvalid,
		apierror.CodeRequestTooLarge,
		apierror.CodeCatalogValidation,
	}, extra...)...)
}

func audioErrors() apispec.Option {
	return trackErrors(apierror.CodeCatalogAudioRateLimited, apierror.CodeCatalogAudioNotAvailable,
		apierror.CodeCatalogAudioTemporarilyDown, apierror.CodeCatalogAudioOrphaned)
}
