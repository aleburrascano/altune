package handler

import (
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/httpserver"
	"net/http"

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

func (h *TrackHandler) Routes() chi.Router {
	r := chi.NewRouter()
	apispec.Get(r, "/", h.handleListTracks, apispec.Query[tracksPageQuery](),
		apispec.Returns[ListTracksResponse](http.StatusOK), readErrors())
	apispec.Post(r.With(h.writeLimiter), "/", h.handleCreateTrack, apispec.Body[CreateTrackRequest](),
		apispec.Returns[TrackResponse](http.StatusCreated), apispec.Returns[TrackResponse](http.StatusOK),
		bodyErrors(apierror.CodeCatalogLibraryFull, apierror.CodeCatalogWriteRateLimited))
	apispec.Get(r, "/{trackId}/status", h.handleGetTrackStatus,
		apispec.Returns[TrackStatusResponse](http.StatusOK), trackErrors())
	apispec.Patch(r, "/{trackId}/track-number", h.handleSetTrackNumber, apispec.Body[SetTrackNumberRequest](),
		apispec.Status(http.StatusNoContent), trackErrors(apierror.CodeRequestInvalid, apierror.CodeRequestTooLarge, apierror.CodeCatalogValidation))
	apispec.Delete(r, "/{trackId}", h.handleDeleteTrack, apispec.Status(http.StatusNoContent),
		trackErrors(apierror.CodeCatalogAudioOrphaned))
	h.featuredArtist.Routes(r)
	return r
}

func (h *FeaturedArtistHandler) Routes(r chi.Router) {
	apispec.Get(r, "/featuring", h.handleListFeaturing, apispec.Query[featuringQuery](),
		apispec.Returns[ListFeaturingResponse](http.StatusOK),
		readErrors(apierror.CodeCatalogFeaturedArtistKeyRequired, apierror.CodeCatalogInvalidDeezerID))
	apispec.Post(r, "/featured-backfill", h.handleBackfillFeatured, apispec.NoBody(), apispec.Query[backfillQuery](),
		apispec.Returns[BackfillFeaturedResponse](http.StatusOK),
		readErrors(apierror.CodeCatalogBackfillInProgress, apierror.CodeCatalogBackfillCoolingDown))
}

func (h *LibraryHandler) Routes() chi.Router {
	r := chi.NewRouter()
	apispec.Get(r, "/albums", h.handleAlbums, apispec.Query[albumsPageQuery](),
		apispec.Returns[ListAlbumsResponse](http.StatusOK), readErrors())
	apispec.Get(r, "/artists", h.handleArtists, apispec.Query[libraryPageQuery](),
		apispec.Returns[ListArtistsResponse](http.StatusOK), readErrors())
	return r
}

func (h *PlaylistHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Group(func(r chi.Router) {
		r.Use(h.writeLimiter)
		apispec.Post(r, "/", h.handleCreate, apispec.Body[CreatePlaylistRequest](),
			apispec.Returns[PlaylistResponse](http.StatusCreated), apispec.Returns[PlaylistResponse](http.StatusOK),
			bodyErrors(apierror.CodeCatalogTooManyPlaylists, apierror.CodeCatalogWriteRateLimited))
		apispec.Post(r, "/{playlistId}/tracks", h.handleAddTrack, apispec.Body[AddTrackToPlaylistRequest](),
			apispec.Status(http.StatusNoContent),
			playlistBodyErrors(apierror.CodeCatalogWriteRateLimited, apierror.CodeCatalogTrackNotFound,
				apierror.CodeCatalogTrackAlreadyInPlaylist, apierror.CodeCatalogPlaylistFull))
		apispec.Post(r, "/{playlistId}/tracks/batch", h.handleAddTracks, apispec.Body[AddTracksToPlaylistRequest](),
			apispec.Returns[AddTracksToPlaylistResponse](http.StatusOK),
			playlistBodyErrors(apierror.CodeCatalogWriteRateLimited, apierror.CodeCatalogTrackIDsRequired,
				apierror.CodeCatalogPlaylistFull))
	})
	apispec.Get(r, "/", h.handleList, apispec.Query[playlistPageQuery](),
		apispec.Returns[ListPlaylistsResponse](http.StatusOK), readErrors())
	apispec.Get(r, "/{playlistId}", h.handleGet,
		apispec.Returns[PlaylistDetailResponse](http.StatusOK), playlistErrors())
	apispec.Patch(r, "/{playlistId}", h.handleRename, apispec.Body[RenamePlaylistRequest](),
		apispec.Returns[PlaylistResponse](http.StatusOK), playlistBodyErrors())
	apispec.Delete(r, "/{playlistId}", h.handleDelete, apispec.Status(http.StatusNoContent), playlistErrors())
	apispec.Delete(r, "/{playlistId}/tracks/{trackId}", h.handleRemoveTrack, apispec.Status(http.StatusNoContent),
		playlistErrors())
	apispec.Delete(r, "/{playlistId}/tracks", h.handleRemoveTracks, apispec.Body[RemoveTracksFromPlaylistRequest](),
		apispec.Returns[RemoveTracksFromPlaylistResponse](http.StatusOK),
		playlistBodyErrors(apierror.CodeCatalogTrackIDsRequired))
	apispec.Patch(r, "/{playlistId}/tracks/reorder", h.handleReorder, apispec.Body[ReorderTracksRequest](),
		apispec.Status(http.StatusNoContent), playlistBodyErrors())
	return r
}

func (h *AudioURLHandler) Routes(r chi.Router) {
	apispec.Post(r.With(h.limiter), "/audio-urls", h.HandleResolve, apispec.Body[resolveAudioURLsRequest](),
		apispec.Returns[resolveAudioURLsResponse](http.StatusOK),
		bodyErrors(apierror.CodeCatalogAudioRateLimited, apierror.CodeCatalogBatchTooLarge, apierror.CodeCatalogInvalidTrackID))
}

func (h *StreamHandler) Routes(r chi.Router) {
	h.StreamRoute(r)
	h.RecoverRoute(r)
}

func audioErrors() apispec.Option {
	return trackErrors(apierror.CodeCatalogAudioRateLimited, apierror.CodeCatalogAudioNotAvailable,
		apierror.CodeCatalogAudioTemporarilyDown, apierror.CodeCatalogAudioOrphaned)
}

func (h *StreamHandler) StreamRoute(r chi.Router) {
	apispec.Stream(r.With(h.limiter), "/tracks/{trackId}/audio", h.HandleStreamAudio, audioMedia,
		apispec.Status(http.StatusPartialContent), audioErrors())
}

func (h *StreamHandler) RecoverRoute(r chi.Router) {
	apispec.Post(r.With(h.limiter), "/tracks/{trackId}/audio/recover", h.HandleRecover,
		apispec.NoBody(), apispec.Status(http.StatusAccepted), audioErrors())
}
