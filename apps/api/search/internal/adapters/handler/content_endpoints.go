package handler

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/service"
	apierror "altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/background"
	"altune/api/shared/httpserver"
	"altune/api/shared/parallel"
	"altune/api/shared/requestuser"
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type contentHandler struct {
	albumSvc   *service.GetAlbumTracksService
	artistSvc  *service.GetArtistContentService
	relatedSvc *service.GetRelatedTracksService
	ownership  *ownershipStamp
}

func contentFetchToDTO(resp *service.ContentFetchResponse, spelling apierror.Spelling) ContentFetchResponseDTO {
	items := make([]SearchResultDTO, len(resp.Items))
	for i, r := range resp.Items {
		items[i] = searchResultToDTO(r)
	}
	return ContentFetchResponseDTO{
		Provider: resp.ProviderName,
		Status:   providerStatusToWire(resp.Status),
		Items:    items,
		Partial:  resp.Partial,
		Code:     codeOf(contentFetchFailure(resp), spelling),
	}
}

func contentFetchFailure(resp *service.ContentFetchResponse) *apierror.CodedError {
	if resp.Unserved {
		return errContentUnserved
	}
	switch resp.Status {
	case domain.ProviderStatusOK:
		return nil
	case domain.ProviderStatusTimeout:
		return apierror.NewError(apierror.CodeDiscoveryProviderTimeout, "")
	case domain.ProviderStatusRateLimited:
		return apierror.NewError(apierror.CodeDiscoveryProviderRateLimited, "")
	case domain.ProviderStatusCircuitOpen:
		return apierror.NewError(apierror.CodeDiscoveryProviderCircuitOpen, "")
	case domain.ProviderStatusError, domain.ProviderStatusPending:
		return apierror.NewError(apierror.CodeDiscoveryProviderError, "")
	}
	return apierror.NewError(apierror.CodeDiscoveryProviderError, "")
}

func codeOf(failure *apierror.CodedError, spelling apierror.Spelling) ContentFetchCode {
	if failure == nil {
		return ""
	}
	return ContentFetchCode(failure.Code().In(spelling))
}

func failContentFetch(w http.ResponseWriter, r *http.Request, err error, operation, provider, externalID string) {
	httpserver.HandleServiceError(w, r, fmt.Errorf("%s for %s %q: %w", operation, provider, externalID, err))
}

func withProvider(
	w http.ResponseWriter,
	r *http.Request,
	call func(ctx context.Context, pn domain.Provider, provider, externalID string),
) {
	provider := httpserver.URLParam(r, "provider")
	pn, parseErr := domain.ParseSearchProvider(provider)
	if parseErr != nil {
		httpserver.HandleServiceError(w, r, apierror.NewError(apierror.CodeDiscoveryInvalidProvider, "unknown provider"))
		return
	}
	externalID, ok := externalIDParam(w, r)
	if !ok {
		return
	}
	call(r.Context(), pn, provider, externalID)
}

const (
	maxAlbumTracks = 250

	topTracksDefaultLimit      = 5
	topTracksMaxLimit          = 50
	artistAlbumsDefaultLimit   = 50
	artistAlbumsMaxLimit       = 100
	relatedTracksDefaultLimit  = 20
	relatedTracksMaxLimit      = 50
	artistContentTracksDefault = 5
	artistContentTracksMax     = 50
	artistContentAlbumsDefault = 100
	artistContentAlbumsMax     = 200
)

func (h *contentHandler) handleAlbumTracks(w http.ResponseWriter, r *http.Request) {
	withProvider(w, r,
		func(ctx context.Context, pn domain.Provider, provider, externalID string) {
			limit, ok := parseLimit(w, r, "limit", maxAlbumTracks, maxAlbumTracks)
			if !ok {
				return
			}
			albumTitle, ok := textParam(w, r, "title")
			if !ok {
				return
			}
			albumArtist, ok := textParam(w, r, "artist")
			if !ok {
				return
			}
			albumMBID, ok := mbidParam(w, r)
			if !ok {
				return
			}

			resp, err := h.albumSvc.ExecuteRequest(ctx, service.AlbumTracksRequest{
				Provider:              pn,
				ExternalID:            externalID,
				Title:                 albumTitle,
				Artist:                albumArtist,
				MusicBrainzExternalID: albumMBID,
				Limit:                 limit,
				Known:                 knownIDsParam(r),
			})
			if err != nil {
				failContentFetch(w, r, err, "get album tracks", provider, externalID)
				return
			}

			if failure := contentFetchFailure(resp); failure != nil {
				httpserver.HandleServiceError(w, r, fmt.Errorf("album tracks for %s %q: %w", provider, externalID, failure))
				return
			}
			dto := contentFetchToDTO(resp, httpserver.SpellingOf(ctx))
			h.ownership.enrichAlbumOwnership(ctx, requestuser.UserID(r), albumTrackItems(albumTitle, dto.Items))
			httpserver.WriteJSON(w, http.StatusOK, dto)
		})
}

func (h *contentHandler) handleArtistTopTracks(w http.ResponseWriter, r *http.Request) {
	withProvider(w, r,
		func(ctx context.Context, pn domain.Provider, provider, externalID string) {
			limit, ok := parseLimit(w, r, "limit", topTracksDefaultLimit, topTracksMaxLimit)
			if !ok {
				return
			}
			known := knownIDsParam(r)

			resp, err := h.artistSvc.GetTopTracks(ctx, pn, externalID, known, limit)
			if err != nil {
				failContentFetch(w, r, err, "get artist top tracks", provider, externalID)
				return
			}

			h.writeContentFetch(w, r, resp)
		})
}

func (h *contentHandler) handleArtistAlbums(w http.ResponseWriter, r *http.Request) {
	withProvider(w, r,
		func(ctx context.Context, pn domain.Provider, provider, externalID string) {
			limit, ok := parseLimit(w, r, "limit", artistAlbumsDefaultLimit, artistAlbumsMaxLimit)
			if !ok {
				return
			}
			known := knownIDsParam(r)

			resp, err := h.artistSvc.GetAlbums(ctx, pn, externalID, known, limit)
			if err != nil {
				failContentFetch(w, r, err, "get artist albums", provider, externalID)
				return
			}

			h.writeContentFetch(w, r, resp)
		})
}

func (h *contentHandler) handleRelatedTracks(w http.ResponseWriter, r *http.Request) {
	withProvider(w, r,
		func(ctx context.Context, pn domain.Provider, provider, externalID string) {
			limit, ok := parseLimit(w, r, "limit", relatedTracksDefaultLimit, relatedTracksMaxLimit)
			if !ok {
				return
			}

			resp, err := h.relatedSvc.Execute(ctx, pn, externalID, limit)
			if err != nil {
				failContentFetch(w, r, err, "get related tracks", provider, externalID)
				return
			}

			h.writeContentFetch(w, r, resp)
		})
}

func artistContentFailure(tracks, albums *service.ContentFetchResponse) *apierror.CodedError {
	tracksFailure, albumsFailure := contentFetchFailure(tracks), contentFetchFailure(albums)
	if tracksFailure == nil || albumsFailure == nil {
		return nil
	}
	if tracks.Unserved && !albums.Unserved {
		return albumsFailure
	}
	return tracksFailure
}

func (h *contentHandler) fetchTopTracksAndAlbums(
	ctx context.Context, pn domain.Provider, externalID string, known map[domain.Provider]string, tracksLimit, albumsLimit int,
) (tracksResp, albumsResp *service.ContentFetchResponse, tracksErr, albumsErr error) {
	g := parallel.New("artist_content.fetch", 2)
	g.Go(ctx, func() {
		tracksResp, tracksErr = fetchContentPart(ctx, "artist_content.top_tracks_panic", func() (*service.ContentFetchResponse, error) {
			return h.artistSvc.GetTopTracks(ctx, pn, externalID, known, tracksLimit)
		})
	})
	g.Go(ctx, func() {
		albumsResp, albumsErr = fetchContentPart(ctx, "artist_content.albums_panic", func() (*service.ContentFetchResponse, error) {
			return h.artistSvc.GetAlbums(ctx, pn, externalID, known, albumsLimit)
		})
	})
	_ = g.Wait()
	return tracksResp, albumsResp, tracksErr, albumsErr
}

func fetchContentPart(
	ctx context.Context, panicEvent string, fetch func() (*service.ContentFetchResponse, error),
) (resp *service.ContentFetchResponse, err error) {
	if panicked := background.SafeRun(ctx, panicEvent, func() { resp, err = fetch() }); panicked != nil {
		return nil, fmt.Errorf("run background task: %w", panicked)
	}
	return resp, err
}

func (h *contentHandler) handleArtistContent(w http.ResponseWriter, r *http.Request) {
	withProvider(w, r,
		func(ctx context.Context, pn domain.Provider, provider, externalID string) {
			known := knownIDsParam(r)
			tracksLimit, ok := parseLimit(w, r, "tracks_limit", artistContentTracksDefault, artistContentTracksMax)
			if !ok {
				return
			}
			albumsLimit, ok := parseLimit(w, r, "albums_limit", artistContentAlbumsDefault, artistContentAlbumsMax)
			if !ok {
				return
			}

			tracksResp, albumsResp, tracksErr, albumsErr := h.fetchTopTracksAndAlbums(
				ctx, pn, externalID, known, tracksLimit, albumsLimit)
			if tracksErr != nil || albumsErr != nil {
				failContentFetch(w, r, errors.Join(tracksErr, albumsErr), "get artist content", provider, externalID)
				return
			}
			if failure := artistContentFailure(tracksResp, albumsResp); failure != nil {
				httpserver.HandleServiceError(w, r, fmt.Errorf("artist content for %s %q: %w", provider, externalID, failure))
				return
			}

			spelling := httpserver.SpellingOf(ctx)
			dto := ArtistContentResponseDTO{
				TopTracks: contentFetchToDTO(tracksResp, spelling),
				Albums:    contentFetchToDTO(albumsResp, spelling),
			}
			h.ownership.stampOwnership(ctx, requestuser.UserID(r), ownableItems(dto.TopTracks.Items))
			httpserver.WriteJSON(w, http.StatusOK, dto)
		})
}

func (h *contentHandler) writeContentFetch(
	w http.ResponseWriter,
	r *http.Request,
	resp *service.ContentFetchResponse,
) {
	if failure := contentFetchFailure(resp); failure != nil {
		httpserver.HandleServiceError(w, r, fmt.Errorf("%s content: %w", resp.ProviderName, failure))
		return
	}
	dto := contentFetchToDTO(resp, httpserver.SpellingOf(r.Context()))
	h.ownership.stampOwnership(r.Context(), requestuser.UserID(r), ownableItems(dto.Items))
	httpserver.WriteJSON(w, http.StatusOK, dto)
}

func (h *contentHandler) mount(r chi.Router) {
	tracks := apispec.Returns[ContentFetchResponseDTO](http.StatusOK)
	user, rate := asUser(), apispec.Rate(rateContent)
	apispec.Get(r, "/albums/{provider}/{externalId}/tracks", h.handleAlbumTracks, apispec.Query[albumTracksQuery](), user, rate, tracks, contentErrors())
	apispec.Get(r, "/artists/{provider}/{externalId}/content", h.handleArtistContent, apispec.Query[artistContentQuery](), user, rate,
		apispec.Returns[ArtistContentResponseDTO](http.StatusOK), contentErrors())
	apispec.Get(r, "/artists/{provider}/{externalId}/top-tracks", h.handleArtistTopTracks, apispec.Query[topTracksQuery](), user, rate, tracks, contentErrors())
	apispec.Get(r, "/artists/{provider}/{externalId}/albums", h.handleArtistAlbums, apispec.Query[artistAlbumsQuery](), user, rate, tracks, contentErrors())
	apispec.Get(r, "/tracks/{provider}/{externalId}/related", h.handleRelatedTracks, apispec.Query[relatedTracksQuery](), user, rate, tracks, contentErrors())
}
