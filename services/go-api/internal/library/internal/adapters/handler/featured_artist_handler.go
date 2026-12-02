package handler

import (
	"altune/go-api/internal/library/internal/domain"
	"altune/go-api/internal/library/internal/service"
	"altune/go-api/internal/shared/httpserver"
	"altune/go-api/internal/shared/requestuser"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

type FeaturedArtistHandler struct {
	backfillFeatured *service.FillFeaturedArtistsService
	listFeaturing    *service.ListFeaturingService
}

func NewFeaturedArtistHandler(
	backfillFeatured *service.FillFeaturedArtistsService,
	listFeaturing *service.ListFeaturingService,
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

func withBackfillProgress(err error, result *service.BackfillFeaturedResult) error {
	if result == nil || result.Scanned == 0 {
		return err
	}
	return fmt.Errorf("featured backfill stopped after scanned %d, updated %d, failed %d, next offset %d: %w",
		result.Scanned, result.Updated, result.Failed, result.NextOffset, err)
}

func (h *FeaturedArtistHandler) handleListFeaturing(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)
	fa, err := featuredArtistFromQuery(r.URL.Query())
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

func featuredArtistFromQuery(q url.Values) (domain.FeaturedArtist, error) {
	deezerID, err := parseDeezerID(q.Get("deezer_id"))
	if err != nil {
		return domain.FeaturedArtist{}, err
	}
	name := q.Get("name")
	mbid := q.Get("mbid")
	if name == "" && mbid == "" && deezerID == 0 {
		return domain.FeaturedArtist{}, domain.ErrFeaturedArtistKeyRequired
	}
	return domain.FeaturedArtistForQuery(name, domain.MBID(mbid), deezerID), nil
}

func parseDeezerID(raw string) (domain.DeezerID, error) {
	if raw == "" {
		return 0, nil
	}
	deezerID, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || deezerID <= 0 {
		return 0, domain.ErrInvalidDeezerID
	}
	return domain.DeezerID(deezerID), nil
}
