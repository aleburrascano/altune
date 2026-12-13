package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"altune/api/search/searchtest"
	apierror "altune/api/shared/apierror"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

type erroringFavoritesRepo struct{ err error }

func (r erroringFavoritesRepo) Add(context.Context, ids.UserId, domain.Favorite) (domain.Favorite, error) {
	return domain.Favorite{}, r.err
}

func (r erroringFavoritesRepo) Remove(context.Context, ids.UserId, domain.ResultKind, string) error {
	return r.err
}

func (r erroringFavoritesRepo) ListForUser(context.Context, ids.UserId) ([]domain.Favorite, error) {
	return nil, r.err
}

func buildFavoritesRouter(t *testing.T, err error) chi.Router {
	svc := memory.NewFavorites(t, erroringFavoritesRepo{err: err})
	h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{Favorites: svc}), clock.Now)
	r := chi.NewRouter()
	r.Use(discAsTestUser)
	r.Mount("/discovery", h.Routes())
	return r
}

func TestFavoritesEndpoints_EachFailureIsLoggedOnceByTheBoundary(t *testing.T) {
	const favBody = `{"kind":"album","title":"DAMN.","subtitle":"Kendrick Lamar"}`
	for _, tc := range []struct {
		name       string
		err        error
		wantStatus int
		wantLoud   []string
	}{
		{name: "a store failure is one error record", err: errors.New("favorites store down"), wantStatus: http.StatusInternalServerError, wantLoud: []string{"request.failed"}},
		{name: "a full list is a rejection, not an error", err: domain.ErrFavoritesFull, wantStatus: http.StatusConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ring := captureLogs(t)

			rec := discServe(t, buildFavoritesRouter(t, tc.err), http.MethodPut, "/discovery/favorites", strings.NewReader(favBody))

			discAssertStatus(t, rec, tc.wantStatus)
			var loud []string
			for _, r := range ring.Snapshot() {
				if r.Level == "ERROR" || r.Level == "WARN" {
					loud = append(loud, r.Message)
				}
			}
			if !slices.Equal(loud, tc.wantLoud) {
				t.Errorf("warn and error records %v, want %v", loud, tc.wantLoud)
			}
		})
	}
}

func TestFavoritesEndpoints_ServiceErrorsUseTypedContract(t *testing.T) {
	const favBody = `{"kind":"album","title":"DAMN.","subtitle":"Kendrick Lamar"}`
	requests := []struct {
		name   string
		method string
		body   string
	}{
		{name: "list", method: http.MethodGet},
		{name: "add", method: http.MethodPut, body: favBody},
		{name: "remove", method: http.MethodDelete, body: favBody},
	}
	errs := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{
			name:       "invalid",
			err:        fmt.Errorf("add favorite: %w", apierror.NewError(apierror.CodeDiscoveryInvalidFavorite, "favorite is invalid")),
			wantStatus: http.StatusBadRequest,
			wantCode:   "discovery.invalid_favorite",
		},
		{
			name:       "conflict",
			err:        apierror.NewError(apierror.CodeDiscoveryFavoritesFull, "favorites are full"),
			wantStatus: http.StatusConflict,
			wantCode:   "discovery.favorites_full",
		},
		{
			name:       "unavailable",
			err:        apierror.NewError(apierror.CodeDiscoveryProviderCircuitOpen, "favorites paused"),
			wantStatus: http.StatusServiceUnavailable,
			wantCode:   "discovery.provider_circuit_open",
		},
		{
			name:       "unclassified",
			err:        errors.New("boom"),
			wantStatus: http.StatusInternalServerError,
			wantCode:   "internal",
		},
	}

	for _, req := range requests {
		for _, e := range errs {
			t.Run(req.name+" "+e.name, func(t *testing.T) {
				router := buildFavoritesRouter(t, e.err)
				var body io.Reader
				if req.body != "" {
					body = strings.NewReader(req.body)
				}
				rec := discServe(t, router, req.method, "/discovery/favorites", body)
				assertErrorCode(t, rec, e.wantStatus, e.wantCode)
			})
		}
	}
}

func buildFavoritesLimitedRouter(t *testing.T, limits handler.DiscoveryRateLimits) chi.Router {
	h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{
		Favorites:  memory.NewFavorites(t, erroringFavoritesRepo{}),
		RateLimits: limits,
	}), clock.Now)
	r := chi.NewRouter()
	r.Use(discAsTestUser)
	r.Mount("/discovery", h.Routes())
	return r
}

func TestFavoritesRateLimit_WritesShareOneBudgetThenReject(t *testing.T) {
	router := buildFavoritesLimitedRouter(t, handler.DiscoveryRateLimits{
		Favorites: handler.RequestLimit{Max: 2, Window: time.Hour},
	})
	const body = `{"kind":"album","title":"DAMN.","subtitle":"Kendrick Lamar"}`

	discAssertStatus(t, discServe(t, router, http.MethodPut, "/discovery/favorites", strings.NewReader(body)), http.StatusOK)
	discAssertStatus(t, discServe(t, router, http.MethodDelete, "/discovery/favorites", strings.NewReader(body)), http.StatusNoContent)

	assertRateLimited(t, discServe(t, router, http.MethodPut, "/discovery/favorites", strings.NewReader(body)))
	assertRateLimited(t, discServe(t, router, http.MethodDelete, "/discovery/favorites", strings.NewReader(body)))
}

func TestFavoritesRateLimit_DefaultBudgetThenRejects(t *testing.T) {
	router := buildFrozenDefaultLimitsRouter(searchtest.CompleteServices(t, handler.DiscoveryServices{
		Favorites: memory.NewFavorites(t, erroringFavoritesRepo{}),
	}))
	const body = `{"kind":"album","title":"DAMN.","subtitle":"Kendrick Lamar"}`

	for i := range handler.DefaultDiscoveryRateLimits.Favorites.Max {
		rec := discServe(t, router, http.MethodPut, "/discovery/favorites", strings.NewReader(body))
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d of %d = %d inside the budget", i+1, handler.DefaultDiscoveryRateLimits.Favorites.Max, rec.Code)
		}
	}

	assertRateLimited(t, discServe(t, router, http.MethodPut, "/discovery/favorites", strings.NewReader(body)))
}

func TestFavoritesEndpoints_InvalidFavoriteIsATyped400(t *testing.T) {
	router := buildFavoritesLimitedRouter(t, handler.DefaultDiscoveryRateLimits)
	bodies := map[string]string{
		"empty normalized key": `{"kind":"artist","title":"!!!"}`,
		"oversize title":       `{"kind":"album","title":"` + strings.Repeat("a", 201) + `"}`,
		"non-https image":      `{"kind":"album","title":"DAMN.","image_url":"http://img.example/a.jpg"}`,
	}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			rec := discServe(t, router, http.MethodPut, "/discovery/favorites", strings.NewReader(body))
			assertErrorCode(t, rec, http.StatusBadRequest, "discovery.invalid_favorite")
		})
	}
}

func TestFavoritesEndpoints_OversizedBodyIs413TooLarge(t *testing.T) {
	router := buildFavoritesLimitedRouter(t, handler.DefaultDiscoveryRateLimits)
	body := `{"kind":"album","title":"DAMN.","subtitle":"` + strings.Repeat("a", 16384) + `"}`
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		rec := discServe(t, router, method, "/discovery/favorites", strings.NewReader(body))
		assertErrorCode(t, rec, http.StatusRequestEntityTooLarge, "request.too_large")
	}
}

func TestFavoritesEndpoints_UnparseableBodyKeepsTheDiscoveryCode(t *testing.T) {
	router := buildFavoritesLimitedRouter(t, handler.DefaultDiscoveryRateLimits)
	rec := discServe(t, router, http.MethodPut, "/discovery/favorites", strings.NewReader("{not json"))
	assertErrorCode(t, rec, http.StatusBadRequest, "discovery.invalid_body")
}

func buildStoredFavoritesRouter(t *testing.T) chi.Router {
	h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{
		Favorites: memory.NewFavorites(t, &memory.FavoritesRepo{}),
	}), clock.Now)
	r := chi.NewRouter()
	r.Use(discAsTestUser)
	r.Mount("/discovery", h.Routes())
	return r
}

func listedFavorites(t *testing.T, router chi.Router) []map[string]any {
	t.Helper()
	rec := discServe(t, router, http.MethodGet, "/discovery/favorites", nil)
	var body struct {
		Items []map[string]any `json:"items"`
	}
	discDecodeJSON(t, rec, &body)
	return body.Items
}

func putFavorite(t *testing.T, router chi.Router, body string) map[string]any {
	t.Helper()
	rec := discServe(t, router, http.MethodPut, "/discovery/favorites", strings.NewReader(body))
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT = %d, body %s", rec.Code, rec.Body.String())
	}
	var out map[string]any
	discDecodeJSON(t, rec, &out)
	return out
}

func TestFavoritesEndpoints_SourceReadsBackWhenSaved(t *testing.T) {
	router := buildStoredFavoritesRouter(t)
	saved := putFavorite(t, router, `{"kind":"album","title":"DAMN.","subtitle":"Kendrick Lamar","provider":"deezer","external_id":"42"}`)

	items := listedFavorites(t, router)
	if len(items) != 1 || items[0]["provider"] != "deezer" || items[0]["external_id"] != "42" {
		t.Errorf("list = %v, want one favorite with provider deezer and external_id 42", items)
	}
	if saved["provider"] != "deezer" || saved["external_id"] != "42" {
		t.Errorf("PUT response = %v, want the source echoed", saved)
	}
}

func TestFavoritesEndpoints_NoSourceLeavesTheKeysAbsent(t *testing.T) {
	router := buildStoredFavoritesRouter(t)
	saved := putFavorite(t, router, `{"kind":"album","title":"DAMN.","subtitle":"Kendrick Lamar"}`)

	items := listedFavorites(t, router)
	if len(items) != 1 {
		t.Fatalf("list = %v, want one favorite", items)
	}
	for _, got := range []map[string]any{items[0], saved} {
		for _, key := range []string{"provider", "external_id"} {
			if _, present := got[key]; present {
				t.Errorf("%v carries %q, want it absent", got, key)
			}
		}
	}
}

func TestFavoritesEndpoints_RefavoriteWithoutSourceKeepsTheStoredOne(t *testing.T) {
	router := buildStoredFavoritesRouter(t)
	putFavorite(t, router, `{"kind":"album","title":"DAMN.","subtitle":"Kendrick Lamar","provider":"deezer","external_id":"42"}`)
	putFavorite(t, router, `{"kind":"album","title":"DAMN.","subtitle":"Kendrick Lamar"}`)

	items := listedFavorites(t, router)
	if len(items) != 1 || items[0]["provider"] != "deezer" || items[0]["external_id"] != "42" {
		t.Errorf("list = %v, want the stored source kept", items)
	}
}

func TestFavoritesEndpoints_RefavoriteWithoutSourceResponseCarriesTheStoredOne(t *testing.T) {
	router := buildStoredFavoritesRouter(t)
	putFavorite(t, router, `{"kind":"album","title":"DAMN.","subtitle":"Kendrick Lamar","provider":"deezer","external_id":"42"}`)

	again := putFavorite(t, router, `{"kind":"album","title":"DAMN.","subtitle":"Kendrick Lamar"}`)

	if again["provider"] != "deezer" || again["external_id"] != "42" {
		t.Errorf("PUT response = %v, want the stored source", again)
	}
}

func TestFavoritesEndpoints_RefavoriteWithASourceReplacesIt(t *testing.T) {
	router := buildStoredFavoritesRouter(t)
	putFavorite(t, router, `{"kind":"album","title":"DAMN.","subtitle":"Kendrick Lamar","provider":"deezer","external_id":"42"}`)
	putFavorite(t, router, `{"kind":"album","title":"DAMN.","subtitle":"Kendrick Lamar","provider":"itunes","external_id":"99"}`)

	items := listedFavorites(t, router)
	if len(items) != 1 || items[0]["provider"] != "itunes" || items[0]["external_id"] != "99" {
		t.Errorf("list = %v, want the new source", items)
	}
}

func TestFavoritesEndpoints_DeleteIgnoresTheSource(t *testing.T) {
	router := buildStoredFavoritesRouter(t)
	putFavorite(t, router, `{"kind":"album","title":"DAMN.","subtitle":"Kendrick Lamar","provider":"deezer","external_id":"42"}`)

	rec := discServe(t, router, http.MethodDelete, "/discovery/favorites",
		strings.NewReader(`{"kind":"album","title":"DAMN.","subtitle":"Kendrick Lamar","provider":"itunes","external_id":"other"}`))

	if rec.Code != http.StatusNoContent || len(listedFavorites(t, router)) != 0 {
		t.Errorf("DELETE = %d, want 204 and the favorite gone", rec.Code)
	}
}

func TestFavoritesEndpoints_BadSourceIsA400(t *testing.T) {
	router := buildStoredFavoritesRouter(t)
	cases := map[string]struct{ body, code string }{
		"unknown provider":          {`{"kind":"album","title":"x","provider":"nope","external_id":"1"}`, "discovery.invalid_favorite"},
		"provider without id":       {`{"kind":"album","title":"x","provider":"deezer"}`, "discovery.invalid_favorite"},
		"id without provider":       {`{"kind":"album","title":"x","external_id":"1"}`, "discovery.invalid_favorite"},
		"oversize external id":      {`{"kind":"album","title":"x","provider":"deezer","external_id":"` + strings.Repeat("a", 257) + `"}`, "discovery.invalid_favorite"},
		"external id with NUL byte": {`{"kind":"album","title":"x","provider":"deezer","external_id":"a\u0000b"}`, "discovery.invalid_favorite"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rec := discServe(t, router, http.MethodPut, "/discovery/favorites", strings.NewReader(tc.body))
			assertErrorCode(t, rec, http.StatusBadRequest, tc.code)
		})
	}
}
