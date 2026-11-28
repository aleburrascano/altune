package handler

import (
	"altune/go-api/internal/shared/apispec"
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
	r.Route("/tracks", func(r chi.Router) {
		r.Mount("/", rt.tracks.Routes())
	})
	rt.stream.RecoverRoute(r)
	rt.audioURLs.Routes(r)
	r.Mount("/library", rt.library.Routes())
	r.Mount("/playlists", rt.playlists.Routes())
}

func (rt Routes) LongLived(r chi.Router) {
	rt.stream.StreamRoute(r)
}

func (h *TrackHandler) Routes() chi.Router {
	r := chi.NewRouter()
	apispec.Get(r, "/", h.handleListTracks, apispec.Query[libraryPageQuery](), apispec.Status(http.StatusOK))
	apispec.Post(r.With(h.writeLimiter), "/", h.handleCreateTrack, apispec.Status(http.StatusCreated), apispec.Status(http.StatusOK))
	apispec.Get(r, "/{trackId}/status", h.handleGetTrackStatus, apispec.Status(http.StatusOK))
	apispec.Patch(r, "/{trackId}/track-number", h.handleSetTrackNumber, apispec.Status(http.StatusNoContent))
	apispec.Delete(r, "/{trackId}", h.handleDeleteTrack, apispec.Status(http.StatusNoContent))
	h.featuredArtist.Routes(r)
	return r
}

func (h *FeaturedArtistHandler) Routes(r chi.Router) {
	apispec.Get(r, "/featuring", h.handleListFeaturing, apispec.Query[featuringQuery](), apispec.Status(http.StatusOK))
	apispec.Post(r, "/featured-backfill", h.handleBackfillFeatured, apispec.Query[backfillQuery](), apispec.Status(http.StatusOK))
}

func (h *LibraryHandler) Routes() chi.Router {
	r := chi.NewRouter()
	apispec.Get(r, "/albums", h.handleAlbums, apispec.Query[libraryPageQuery](), apispec.Status(http.StatusOK))
	apispec.Get(r, "/artists", h.handleArtists, apispec.Query[libraryPageQuery](), apispec.Status(http.StatusOK))
	return r
}

func (h *PlaylistHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Group(func(r chi.Router) {
		r.Use(h.writeLimiter)
		apispec.Post(r, "/", h.handleCreate, apispec.Status(http.StatusCreated), apispec.Status(http.StatusOK))
		apispec.Post(r, "/{playlistId}/tracks", h.handleAddTrack, apispec.Status(http.StatusNoContent))
		apispec.Post(r, "/{playlistId}/tracks/batch", h.handleAddTracks, apispec.Status(http.StatusOK))
	})
	apispec.Get(r, "/", h.handleList, apispec.Status(http.StatusOK))
	apispec.Get(r, "/{playlistId}", h.handleGet, apispec.Status(http.StatusOK))
	apispec.Patch(r, "/{playlistId}", h.handleRename, apispec.Status(http.StatusOK))
	apispec.Delete(r, "/{playlistId}", h.handleDelete, apispec.Status(http.StatusNoContent))
	apispec.Delete(r, "/{playlistId}/tracks/{trackId}", h.handleRemoveTrack, apispec.Status(http.StatusNoContent))
	apispec.Delete(r, "/{playlistId}/tracks", h.handleRemoveTracks, apispec.Status(http.StatusOK))
	apispec.Patch(r, "/{playlistId}/tracks/reorder", h.handleReorder, apispec.Status(http.StatusNoContent))
	return r
}

func (h *AudioURLHandler) Routes(r chi.Router) {
	apispec.Post(r.With(h.limiter), "/audio-urls", h.HandleResolve, apispec.Status(http.StatusOK))
}

func (h *StreamHandler) Routes(r chi.Router) {
	h.StreamRoute(r)
	h.RecoverRoute(r)
}

func (h *StreamHandler) StreamRoute(r chi.Router) {
	apispec.Stream(r.With(h.limiter), "/tracks/{trackId}/audio", h.HandleStreamAudio, audioMedia,
		apispec.Status(http.StatusPartialContent))
}

func (h *StreamHandler) RecoverRoute(r chi.Router) {
	apispec.Post(r.With(h.limiter), "/tracks/{trackId}/audio/recover", h.HandleRecover, apispec.Status(http.StatusAccepted))
}
