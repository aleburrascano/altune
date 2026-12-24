package handler

import (
	"altune/api/library/internal/core"
	"altune/api/library/internal/shell"
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/logging"
	"altune/api/shared/requestuser"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type TrackHandler struct {
	addTrack       *shell.AddTrackService
	listTracks     *shell.ListTracksService
	getTrackStatus *shell.GetTrackStatusService
	deleteTrack    *shell.DeleteTrackService
	setTrackNumber *shell.SetTrackNumberService
	featuredArtist *FeaturedArtistHandler
	now            clock.Func
	writeLimiter   rateLimitMiddleware
}

func NewTrackHandler(
	addTrack *shell.AddTrackService,
	listTracks *shell.ListTracksService,
	getTrackStatus *shell.GetTrackStatusService,
	deleteTrack *shell.DeleteTrackService,
	setTrackNumber *shell.SetTrackNumberService,
	featuredArtist *FeaturedArtistHandler,
	now clock.Func,
) (*TrackHandler, error) {
	if now == nil {
		return nil, fmt.Errorf("NewTrackHandler: %w", core.ErrHandlerClockRequired)
	}
	h := &TrackHandler{
		addTrack:       addTrack,
		listTracks:     listTracks,
		getTrackStatus: getTrackStatus,
		deleteTrack:    deleteTrack,
		setTrackNumber: setTrackNumber,
		featuredArtist: featuredArtist,
		now:            now,
	}
	h.writeLimiter = newWriteRateLimiter(trackWriteRateLimit, h.now)
	return h, nil
}

func MustNewTrackHandler(
	addTrack *shell.AddTrackService,
	listTracks *shell.ListTracksService,
	getTrackStatus *shell.GetTrackStatusService,
	deleteTrack *shell.DeleteTrackService,
	setTrackNumber *shell.SetTrackNumberService,
	featuredArtist *FeaturedArtistHandler,
	now clock.Func,
) *TrackHandler {
	h, err := NewTrackHandler(addTrack, listTracks, getTrackStatus, deleteTrack, setTrackNumber, featuredArtist, now)
	if err != nil {
		panic(err)
	}
	return h
}

func (h *TrackHandler) handleSetTrackNumber(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)
	trackId, ok := httpserver.PathID(w, r, "trackId", core.ParseTrackId, "invalid track ID")
	if !ok {
		return
	}
	var req SetTrackNumberRequest
	if !httpserver.DecodeJSON(w, r, &req) {
		return
	}
	updated, err := h.setTrackNumber.Execute(r.Context(), userId, trackId, req.TrackNumber)
	if err != nil {
		HandleError(w, r, err)
		return
	}
	event := "track.track_number_set"
	if !updated {
		event = "track.track_number_unchanged"
	}
	slog.InfoContext(r.Context(), event,
		logging.KeyTrackID, trackId.String(),
		"track_number", req.TrackNumber,
	)
	w.WriteHeader(http.StatusNoContent)
}

func catalogSourcesFromRequest(sources []CatalogSourceRequest) []core.CatalogSource {
	out := make([]core.CatalogSource, len(sources))
	for i, s := range sources {
		out[i] = core.CatalogSource{Provider: s.Provider, ExternalID: s.ExternalID}
	}
	return out
}

func (h *TrackHandler) handleListTracks(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	query, err := libraryQuery(r)
	if err != nil {
		HandleError(w, r, err)
		return
	}

	result, err := h.listTracks.Execute(r.Context(), userId, query)
	if err != nil {
		HandleError(w, r, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, ListTracksResponse{
		Items:   tracksToDTO(result.Tracks),
		Total:   result.Total,
		Limit:   result.Limit,
		Offset:  query.Offset,
		HasMore: result.HasMore,
	})
}

func (h *TrackHandler) handleCreateTrack(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	var req CreateTrackRequest
	if !httpserver.DecodeJSON(w, r, &req) {
		return
	}

	album := ""
	if req.Album != nil {
		album = *req.Album
	}

	duration, err := core.OptionalTrackLength(req.DurationSeconds)
	if err != nil {
		HandleError(w, r, err)
		return
	}

	input := shell.AddTrackInput{
		IdempotencyKey:  httpserver.IdempotencyKey(r),
		Title:           req.Title,
		Artist:          req.Artist,
		Album:           album,
		Duration:        duration,
		ArtworkURL:      req.ArtworkURL,
		Year:            req.Year,
		Genre:           req.Genre,
		ISRC:            req.ISRC,
		AlbumArtist:     req.AlbumArtist,
		TrackNumber:     req.TrackNumber,
		FeaturedArtists: domainFeaturedFromDTOs(req.FeaturedArtists),
		SourceURL:       req.SourceURL,
		CatalogMBID:     req.MBID,
		CatalogExplicit: req.Explicit,
		CatalogSources:  catalogSourcesFromRequest(req.Sources),
	}

	result, err := h.addTrack.Execute(r.Context(), userId, input)
	if err != nil {
		HandleError(w, r, err)
		return
	}

	status := http.StatusOK
	switch {
	case result.Created:
		status = http.StatusCreated
		slog.InfoContext(r.Context(), "track.saved",
			logging.KeyTrackID, result.Track.ID().String(),
			"title", result.Track.Title(),
			"artist", result.Track.Artist(),
			"album", result.Track.Album(),
		)
	default:
		slog.InfoContext(r.Context(), "track.dedup_hit",
			logging.KeyTrackID, result.Track.ID().String(),
			"title", result.Track.Title(),
			logging.KeyStatus, result.Track.DownloadStatus().String(),
		)
	}

	httpserver.WriteJSON(w, status, TrackToDTO(result.Track))
}

func (h *TrackHandler) handleGetTrackStatus(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	trackId, ok := httpserver.PathID(w, r, "trackId", core.ParseTrackId, "invalid track ID")
	if !ok {
		return
	}

	attempt, attemptErr := h.getTrackStatus.Attempt(r.Context(), trackId)
	track, err := h.getTrackStatus.Execute(r.Context(), userId, trackId)
	if err != nil {
		HandleError(w, r, err)
		return
	}
	if attemptErr != nil {
		slog.WarnContext(r.Context(), "library.status_attempt_unavailable", logging.KeyError, attemptErr)
	}

	response := TrackStatusResponse{
		Attempt:        attempt.Number,
		IsRunning:      attempt.IsRunning,
		ID:             track.ID().UUID(),
		DownloadStatus: track.DownloadStatus().Wire(),
		FailureReason:  track.FailureReason(),
	}
	facts, found, err := h.getTrackStatus.Facts(r.Context(), trackId)
	switch {
	case err != nil:
		slog.WarnContext(r.Context(), "library.status_facts_unavailable", logging.KeyError, err)
	case found:
		response.ServerFacts = acquisitionFactsToDTO(facts)
	}
	httpserver.WriteJSON(w, http.StatusOK, response)
}

func (h *TrackHandler) handleDeleteTrack(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	trackId, ok := httpserver.PathID(w, r, "trackId", core.ParseTrackId, "invalid track ID")
	if !ok {
		return
	}

	err := h.deleteTrack.Execute(r.Context(), userId, trackId)
	if err != nil {
		HandleError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *TrackHandler) Routes() chi.Router {
	r := chi.NewRouter()
	apispec.Get(r, "/", h.handleListTracks, apispec.Query[tracksPageQuery](), asUser(), unlimited(),
		apispec.Returns[ListTracksResponse](http.StatusOK), readErrors())
	apispec.Post(r.With(h.writeLimiter), "/", h.handleCreateTrack, apispec.Body[CreateTrackRequest](),
		asUser(), apispec.Rate(rateTrackWrite), natural(),
		apispec.Returns[TrackResponse](http.StatusCreated), apispec.Returns[TrackResponse](http.StatusOK),
		bodyErrors(apierror.CodeCatalogLibraryFull, apierror.CodeCatalogWriteRateLimited))
	apispec.Get(r, "/{trackId}/status", h.handleGetTrackStatus, asUser(), unlimited(),
		apispec.Returns[TrackStatusResponse](http.StatusOK), trackErrors())
	apispec.Patch(r, "/{trackId}/track-number", h.handleSetTrackNumber, apispec.Body[SetTrackNumberRequest](),
		asUser(), unlimited(), natural(),
		apispec.Status(http.StatusNoContent), trackErrors(apierror.CodeRequestInvalid, apierror.CodeRequestTooLarge, apierror.CodeCatalogValidation))
	apispec.Delete(r, "/{trackId}", h.handleDeleteTrack, asUser(), unlimited(), natural(), apispec.Status(http.StatusNoContent),
		trackErrors(apierror.CodeCatalogAudioOrphaned))
	h.featuredArtist.Routes(r)
	return r
}
