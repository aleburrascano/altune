package handler

import (
	"altune/api/library/internal/core"
	"altune/api/library/internal/shell"
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/httpserver"
	"altune/api/shared/music"
	"altune/api/shared/requestuser"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

type LibraryHandler struct {
	lenses *shell.LibraryViewService
}

func NewLibraryHandler(lenses *shell.LibraryViewService) *LibraryHandler {
	return &LibraryHandler{lenses: lenses}
}

func libraryQuery(r *http.Request) (core.LibraryQuery, error) {
	sort, err := core.ParseLibrarySort(httpserver.QueryString(r, "sort"))
	if err != nil {
		return core.LibraryQuery{}, fmt.Errorf("parse library sort: %w", err)
	}
	search, err := librarySearchTerm(httpserver.QueryString(r, "q"))
	if err != nil {
		return core.LibraryQuery{}, err
	}
	limit, offset, err := pageBounds(r)
	if err != nil {
		return core.LibraryQuery{}, err
	}
	albumKey, err := identityKeyParam(r, "album_key")
	if err != nil {
		return core.LibraryQuery{}, err
	}
	artistKey, err := identityKeyParam(r, "artist_key")
	if err != nil {
		return core.LibraryQuery{}, err
	}
	return core.LibraryQuery{
		Search:    search,
		AlbumKey:  albumKey,
		ArtistKey: artistKey,
		Sort:      sort,
		Limit:     limit,
		Offset:    offset,
	}, nil
}

func identityKeyParam(r *http.Request, name string) (string, error) {
	key := strings.TrimSpace(httpserver.QueryString(r, name))
	if err := core.ValidateText(key, name); err != nil {
		return "", fmt.Errorf("validate text: %w", err)
	}
	if len(key) > core.MaxLibrarySearchLength {
		return "", core.NewValidationError(name + " exceeds " + strconv.Itoa(core.MaxLibrarySearchLength) + " characters")
	}
	return key, nil
}

func librarySearchTerm(raw string) (string, error) {
	search := strings.TrimSpace(raw)
	if err := core.ValidateText(search, "search term"); err != nil {
		return "", fmt.Errorf("validate text: %w", err)
	}
	if len(search) > core.MaxLibrarySearchLength {
		return "", core.NewValidationError(
			"search term exceeds " + strconv.Itoa(core.MaxLibrarySearchLength) + " characters")
	}
	return search, nil
}

func pageBounds(r *http.Request) (limit, offset int, err error) {
	limit, err = optionalIntParam(r, "limit", 0, core.MaxLibraryPageSize)
	if err != nil {
		return 0, 0, err
	}
	offset, err = optionalIntParam(r, "offset", 0, math.MaxInt32)
	if err != nil {
		return 0, 0, err
	}
	return limit, offset, nil
}

func optionalIntParam(r *http.Request, name string, lo, hi int) (int, error) {
	n, err := httpserver.ParseQueryInt(r, name, 0, lo, hi, apierror.CodeCatalogValidation)
	if err != nil {
		return 0, fmt.Errorf("parse query int %q: %w", name, err)
	}
	return n, nil
}

func formatAddedAt(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func (h *LibraryHandler) handleAlbums(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)
	query, err := libraryQuery(r)
	if err != nil {
		HandleError(w, r, err)
		return
	}

	albums, err := h.lenses.Albums(r.Context(), userId, query)
	if err != nil {
		HandleError(w, r, err)
		return
	}

	items := httpserver.MapSlice(albums, func(a core.AlbumGroup) AlbumGroupDTO {
		return AlbumGroupDTO{
			Key:               a.Key,
			IdentityKey:       music.AlbumIdentityKey(a.Album, a.Artist),
			Album:             a.Album,
			Artist:            a.Artist,
			ArtworkURL:        a.ArtworkURL,
			Year:              a.Year,
			TrackCount:        a.TrackCount,
			MostRecentAddedAt: formatAddedAt(a.MostRecentAddedAt),
		}
	})
	httpserver.WriteJSON(w, http.StatusOK, ListAlbumsResponse(httpserver.NewList(items)))
}

func (h *LibraryHandler) handleArtists(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)
	query, err := libraryQuery(r)
	if err != nil {
		HandleError(w, r, err)
		return
	}

	artists, err := h.lenses.Artists(r.Context(), userId, query)
	if err != nil {
		HandleError(w, r, err)
		return
	}

	items := httpserver.MapSlice(artists, func(a core.ArtistGroup) ArtistGroupDTO {
		return ArtistGroupDTO{
			Key:               a.Key,
			IdentityKey:       music.ArtistIdentityKey(a.Artist),
			Artist:            a.Artist,
			ArtworkURL:        a.ArtworkURL,
			TrackCount:        a.TrackCount,
			MostRecentAddedAt: formatAddedAt(a.MostRecentAddedAt),
		}
	})
	httpserver.WriteJSON(w, http.StatusOK, ListArtistsResponse(httpserver.NewList(items)))
}

func (h *LibraryHandler) Routes() chi.Router {
	r := chi.NewRouter()
	apispec.Get(r, "/albums", h.handleAlbums, apispec.Query[albumsPageQuery](), asUser(), unlimited(),
		apispec.Returns[ListAlbumsResponse](http.StatusOK), readErrors())
	apispec.Get(r, "/artists", h.handleArtists, apispec.Query[libraryPageQuery](), asUser(), unlimited(),
		apispec.Returns[ListArtistsResponse](http.StatusOK), readErrors())
	return r
}
