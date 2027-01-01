package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/favorite"
	apierror "altune/api/shared/apierror"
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
)

const favoritesPath = "/search/favorites"

const damnBody = `{"kind":"album","title":"DAMN.","subtitle":"Kendrick Lamar"}`

type erroringFavoritesRepo struct{ err error }

func (r erroringFavoritesRepo) Add(context.Context, ids.UserId, favorite.Favorite) (favorite.Favorite, error) {
	return favorite.Favorite{}, r.err
}

func (r erroringFavoritesRepo) Remove(context.Context, ids.UserId, core.ResultKind, string) error {
	return r.err
}

func (r erroringFavoritesRepo) ListForUser(context.Context, ids.UserId) ([]favorite.Favorite, error) {
	return nil, r.err
}

func failingFavorites(t *testing.T, err error) searchPaths {
	t.Helper()
	return newSearchPathsWith(t, pathsSetup{favorites: erroringFavoritesRepo{err: err}})
}

func storedFavorites(t *testing.T) searchPaths {
	t.Helper()
	return newSearchPathsWith(t, pathsSetup{favorites: &memory.FavoritesRepo{}})
}

func TestFavorites_EachFailureIsLoggedOnceByTheBoundary(t *testing.T) {
	for _, tc := range []struct {
		name       string
		err        error
		wantStatus int
		wantLoud   []string
	}{
		{name: "a store failure is one error record", err: errors.New("favorites store down"), wantStatus: http.StatusInternalServerError, wantLoud: []string{"request.failed"}},
		{name: "a full list is a rejection, not an error", err: favorite.ErrFavoritesFull, wantStatus: http.StatusConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ring := captureLogs(t)

			rec := discServe(t, failingFavorites(t, tc.err).router, http.MethodPut, favoritesPath, strings.NewReader(damnBody))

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

func TestFavorites_ServiceErrorsUseTheTypedContract(t *testing.T) {
	requests := []struct {
		name   string
		method string
		body   string
	}{
		{name: "list", method: http.MethodGet},
		{name: "add", method: http.MethodPut, body: damnBody},
		{name: "remove", method: http.MethodDelete, body: damnBody},
	}
	errs := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"invalid", fmt.Errorf("add favorite: %w", apierror.NewError(apierror.CodeDiscoveryInvalidFavorite, "favorite is invalid")), http.StatusBadRequest, "discovery.invalid_favorite"},
		{"conflict", apierror.NewError(apierror.CodeDiscoveryFavoritesFull, "favorites are full"), http.StatusConflict, "discovery.favorites_full"},
		{"unavailable", apierror.NewError(apierror.CodeServiceUnavailable, "favorites paused"), http.StatusServiceUnavailable, "service.unavailable"},
		{"unclassified", errors.New("boom"), http.StatusInternalServerError, "internal"},
	}
	for _, req := range requests {
		for _, e := range errs {
			t.Run(req.name+" "+e.name, func(t *testing.T) {
				var body io.Reader
				if req.body != "" {
					body = strings.NewReader(req.body)
				}

				rec := discServe(t, failingFavorites(t, e.err).router, req.method, favoritesPath, body)

				assertErrorCode(t, rec, e.wantStatus, e.wantCode)
			})
		}
	}
}

func TestFavorites_WritesShareOneBudget(t *testing.T) {
	p := newSearchPathsWith(t, pathsSetup{limits: handler.DiscoveryRateLimits{Favorites: handler.RequestLimit{Max: 2, Window: time.Hour}}})

	discAssertStatus(t, discServe(t, p.router, http.MethodPut, favoritesPath, strings.NewReader(damnBody)), http.StatusOK)
	discAssertStatus(t, discServe(t, p.router, http.MethodDelete, favoritesPath, strings.NewReader(damnBody)), http.StatusNoContent)

	assertRateLimited(t, discServe(t, p.router, http.MethodPut, favoritesPath, strings.NewReader(damnBody)))
	assertRateLimited(t, discServe(t, p.router, http.MethodDelete, favoritesPath, strings.NewReader(damnBody)))
}

func TestFavorites_TheDefaultBudgetAdmitsItsMaxThenRefuses(t *testing.T) {
	frozen := time.Unix(1_700_000_000, 0)
	p := newSearchPathsWith(t, pathsSetup{limits: handler.DefaultDiscoveryRateLimits, now: func() time.Time { return frozen }})

	for i := range handler.DefaultDiscoveryRateLimits.Favorites.Max {
		if rec := discServe(t, p.router, http.MethodPut, favoritesPath, strings.NewReader(damnBody)); rec.Code != http.StatusOK {
			t.Fatalf("request %d of %d = %d inside the budget", i+1, handler.DefaultDiscoveryRateLimits.Favorites.Max, rec.Code)
		}
	}

	assertRateLimited(t, discServe(t, p.router, http.MethodPut, favoritesPath, strings.NewReader(damnBody)))
}

func TestFavorites_AnInvalidFavoriteIsATyped400(t *testing.T) {
	p := newSearchPaths(t)
	for name, body := range map[string]string{
		"empty normalized key": `{"kind":"artist","title":"!!!"}`,
		"oversize title":       `{"kind":"album","title":"` + strings.Repeat("a", 201) + `"}`,
		"non-https image":      `{"kind":"album","title":"DAMN.","image_url":"http://img.example/a.jpg"}`,
		"unknown kind":         `{"kind":"bogus","title":"DAMN."}`,
	} {
		t.Run(name, func(t *testing.T) {
			rec := discServe(t, p.router, http.MethodPut, favoritesPath, strings.NewReader(body))

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %s)", rec.Code, rec.Body)
			}
		})
	}
}

func TestFavorites_AnOversizedBodyIs413AndAnUnparseableOneKeepsItsCode(t *testing.T) {
	p := newSearchPaths(t)
	oversized := `{"kind":"album","title":"DAMN.","subtitle":"` + strings.Repeat("a", 16384) + `"}`

	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		assertErrorCode(t, discServe(t, p.router, method, favoritesPath, strings.NewReader(oversized)), http.StatusRequestEntityTooLarge, "request.too_large")
	}
	assertErrorCode(t, discServe(t, p.router, http.MethodPut, favoritesPath, strings.NewReader("{not json")), http.StatusBadRequest, "discovery.invalid_body")
}

func listedFavorites(t *testing.T, p searchPaths) []map[string]any {
	t.Helper()
	rec := discServe(t, p.router, http.MethodGet, favoritesPath, nil)
	var body struct {
		Items []map[string]any `json:"items"`
	}
	discDecodeJSON(t, rec, &body)
	return body.Items
}

func putFavorite(t *testing.T, p searchPaths, body string) map[string]any {
	t.Helper()
	rec := discServe(t, p.router, http.MethodPut, favoritesPath, strings.NewReader(body))
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT = %d, body %s", rec.Code, rec.Body.String())
	}
	var out map[string]any
	discDecodeJSON(t, rec, &out)
	return out
}

const (
	damnWithSource      = `{"kind":"album","title":"DAMN.","subtitle":"Kendrick Lamar","provider":"youtube","external_id":"MPREb_4pL8gzRtw1p"}`
	damnWithOtherSource = `{"kind":"album","title":"DAMN.","subtitle":"Kendrick Lamar","provider":"youtube","external_id":"MPREb_otherAlbum1"}`
)

func sourceOf(item map[string]any) string {
	return fmt.Sprintf("%v:%v", item["provider"], item["external_id"])
}

func TestFavorites_ASavedSourceReadsBack(t *testing.T) {
	p := storedFavorites(t)

	saved := putFavorite(t, p, damnWithSource)

	items := listedFavorites(t, p)
	if len(items) != 1 || sourceOf(items[0]) != "youtube:MPREb_4pL8gzRtw1p" || sourceOf(saved) != "youtube:MPREb_4pL8gzRtw1p" {
		t.Errorf("list = %v and PUT response %v, want the source echoed and stored", items, saved)
	}
}

func TestFavorites_NoSourceLeavesTheKeysAbsent(t *testing.T) {
	p := storedFavorites(t)

	saved := putFavorite(t, p, damnBody)

	items := listedFavorites(t, p)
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

func TestFavorites_ARefavoriteWithoutASourceKeepsTheStoredOne(t *testing.T) {
	p := storedFavorites(t)
	putFavorite(t, p, damnWithSource)

	again := putFavorite(t, p, damnBody)

	items := listedFavorites(t, p)
	if len(items) != 1 || sourceOf(items[0]) != "youtube:MPREb_4pL8gzRtw1p" || sourceOf(again) != "youtube:MPREb_4pL8gzRtw1p" {
		t.Errorf("list = %v and PUT response %v, want the stored source kept", items, again)
	}
}

func TestFavorites_ARefavoriteWithASourceReplacesIt(t *testing.T) {
	p := storedFavorites(t)
	putFavorite(t, p, damnWithSource)

	putFavorite(t, p, damnWithOtherSource)

	if items := listedFavorites(t, p); len(items) != 1 || sourceOf(items[0]) != "youtube:MPREb_otherAlbum1" {
		t.Errorf("list = %v, want the new source", items)
	}
}

func TestFavorites_ADeleteIgnoresTheSource(t *testing.T) {
	p := storedFavorites(t)
	putFavorite(t, p, damnWithSource)

	rec := discServe(t, p.router, http.MethodDelete, favoritesPath, strings.NewReader(damnWithOtherSource))

	if rec.Code != http.StatusNoContent || len(listedFavorites(t, p)) != 0 {
		t.Errorf("DELETE = %d, want 204 and the favorite gone", rec.Code)
	}
}

func TestFavorites_ABadSourceIsAnInvalidFavorite(t *testing.T) {
	p := storedFavorites(t)
	for name, body := range map[string]string{
		"unknown provider":          `{"kind":"album","title":"x","provider":"nope","external_id":"1"}`,
		"provider without id":       `{"kind":"album","title":"x","provider":"youtube"}`,
		"id without provider":       `{"kind":"album","title":"x","external_id":"1"}`,
		"oversize external id":      `{"kind":"album","title":"x","provider":"youtube","external_id":"` + strings.Repeat("a", 257) + `"}`,
		"external id with NUL byte": `{"kind":"album","title":"x","provider":"youtube","external_id":"a\u0000b"}`,
	} {
		t.Run(name, func(t *testing.T) {
			assertErrorCode(t, discServe(t, p.router, http.MethodPut, favoritesPath, strings.NewReader(body)), http.StatusBadRequest, "discovery.invalid_favorite")
		})
	}
}

func TestFavorites_ListingIsThrottledPerUser(t *testing.T) {
	p := newSearchPathsWith(t, pathsSetup{
		signIn: discAsTokenUser,
		limits: handler.DiscoveryRateLimits{Favorites: handler.RequestLimit{Max: 1, Window: time.Hour}},
	})

	if rec := serveAs(t, p.router, "first", http.MethodGet, favoritesPath); rec.Code == http.StatusTooManyRequests {
		t.Fatal("first request throttled inside the budget")
	}
	assertRateLimited(t, serveAs(t, p.router, "first", http.MethodGet, favoritesPath))
	if rec := serveAs(t, p.router, "other", http.MethodGet, favoritesPath); rec.Code == http.StatusTooManyRequests {
		t.Fatal("second user throttled by the first user's budget")
	}
}
