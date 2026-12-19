package handler

import (
	"altune/api/library/internal/core"
	"altune/api/library/internal/shell"
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/httpserver"
	"altune/api/shared/requestuser"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type FeaturedArtistHandler struct {
	backfillFeatured *shell.FillFeaturedArtistsService
	listFeaturing    *shell.ListFeaturingService
}

func NewFeaturedArtistHandler(
	backfillFeatured *shell.FillFeaturedArtistsService,
	listFeaturing *shell.ListFeaturingService,
) *FeaturedArtistHandler {
	return &FeaturedArtistHandler{
		backfillFeatured: backfillFeatured,
		listFeaturing:    listFeaturing,
	}
}

func (h *FeaturedArtistHandler) handleBackfillFeatured(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)
	_, offset, err := pageBounds(r)
	if err != nil {
		HandleError(w, r, err)
		return
	}
	result, err := h.backfillFeatured.Execute(r.Context(), userId, offset)
	if err != nil {
		HandleError(w, r, withBackfillProgress(err, result))
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, backfillResponse(result))
}

func withBackfillProgress(err error, result *shell.BackfillFeaturedResult) error {
	if result == nil || result.Scanned == 0 {
		return err
	}
	return fmt.Errorf("featured backfill stopped after scanned %d, updated %d, failed %d, next offset %d: %w",
		result.Scanned, result.Updated, result.Failed, result.NextOffset, err)
}

func (h *FeaturedArtistHandler) handleListFeaturing(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)
	fa, err := featuredArtistFromQuery(r)
	if err != nil {
		HandleError(w, r, err)
		return
	}

	tracks, err := h.listFeaturing.Execute(r.Context(), userId, fa)
	if err != nil {
		HandleError(w, r, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, ListFeaturingResponse(httpserver.NewList(tracksToDTO(tracks))))
}

func featuredArtistFromQuery(r *http.Request) (core.FeaturedArtist, error) {
	deezerID, err := parseDeezerID(r)
	if err != nil {
		return core.FeaturedArtist{}, err
	}
	name := httpserver.QueryString(r, "name")
	mbid := httpserver.QueryString(r, "mbid")
	if name == "" && mbid == "" && deezerID == 0 {
		return core.FeaturedArtist{}, core.ErrFeaturedArtistKeyRequired
	}
	return core.FeaturedArtistForQuery(name, core.MBID(mbid), deezerID), nil
}

const maxDeezerID = 1<<53 - 1

func parseDeezerID(r *http.Request) (core.DeezerID, error) {
	id, err := httpserver.ParseQueryInt(r, "deezer_id", 0, 1, maxDeezerID, apierror.CodeCatalogInvalidDeezerID)
	if err != nil {
		return 0, fmt.Errorf("parse deezer_id: %w", err)
	}
	return core.DeezerID(id), nil
}

func (h *FeaturedArtistHandler) Routes(r chi.Router) {
	apispec.Get(r, "/featuring", h.handleListFeaturing, apispec.Query[featuringQuery](), asUser(), unlimited(),
		apispec.Returns[ListFeaturingResponse](http.StatusOK),
		readErrors(apierror.CodeCatalogFeaturedArtistKeyRequired, apierror.CodeCatalogInvalidDeezerID))
	apispec.Post(r, "/featured-backfill", h.handleBackfillFeatured, apispec.NoBody(), apispec.Query[backfillQuery](),
		asUser(), unlimited(), natural(),
		apispec.Returns[BackfillFeaturedResponse](http.StatusOK),
		readErrors(apierror.CodeCatalogBackfillInProgress, apierror.CodeCatalogBackfillCoolingDown))
}
