package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/service"
	"altune/api/search/searchtest"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

type timingOutContentProvider struct{}

func (timingOutContentProvider) fail() ([]domain.SearchResult, error) {
	return nil, &url.Error{Op: "Get", URL: "https://upstream.example/x", Err: context.DeadlineExceeded}
}

func (p timingOutContentProvider) GetAlbumTracks(context.Context, domain.Provider, string) ([]domain.SearchResult, error) {
	return p.fail()
}

func (p timingOutContentProvider) GetArtistTopTracks(context.Context, domain.Provider, string) ([]domain.SearchResult, error) {
	return p.fail()
}

func (p timingOutContentProvider) GetArtistAlbums(context.Context, domain.Provider, string) ([]domain.SearchResult, error) {
	return p.fail()
}

func (p timingOutContentProvider) GetRelatedTracks(context.Context, domain.Provider, string) ([]domain.SearchResult, error) {
	return p.fail()
}

func errorContractRouter(t *testing.T) chi.Router {
	t.Helper()
	breaker := service.NewCircuitBreaker(clock.Now)
	for i := 0; ; i++ {
		adm, ok := breaker.AllowRequest(t.Context(), domain.ProviderSoundCloud)
		if !ok {
			break
		}
		if i > 100 {
			t.Fatal("circuit breaker never opened for soundcloud")
		}
		breaker.RecordFailure(t.Context(), domain.ProviderSoundCloud, adm)
	}
	timingOut := timingOutContentProvider{}
	healthy := stubContentProvider{provider: domain.ProviderSoundCloud}
	h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{
		Album: searchtest.NewAlbumTracks(t, map[domain.Provider]ports.AlbumContentProvider{
			domain.ProviderITunes: timingOut, domain.ProviderSoundCloud: healthy,
		}, searchtest.AlbumBreaker(breaker)),
		Artist: searchtest.NewArtistContent(t, map[domain.Provider]ports.ArtistContentProvider{
			domain.ProviderITunes: timingOut, domain.ProviderSoundCloud: healthy,
		}, searchtest.ArtistBreaker(breaker)),
		Related: memory.NewRelatedTracksWithBreaker(t, map[string]ports.RelatedTracksProvider{
			domain.ProviderITunes.String(): timingOut, domain.ProviderSoundCloud.String(): healthy,
		}, breaker),
	}), clock.Now)
	router := chi.NewRouter()
	router.Use(discAsTestUser)
	router.Mount("/discovery", h.Routes())
	return router
}

type contentFailure struct {
	HTTP int
	Code string
}

func (f contentFailure) String() string {
	return fmt.Sprintf("HTTP %d code=%q", f.HTTP, f.Code)
}

var contentErrorCauses = []struct {
	cause    string
	provider string
	want     contentFailure
}{
	{
		cause: "upstream timeout", provider: "itunes",
		want: contentFailure{HTTP: http.StatusGatewayTimeout, Code: "discovery.provider_timeout"},
	},
	{
		cause: "circuit open", provider: "soundcloud",
		want: contentFailure{HTTP: http.StatusServiceUnavailable, Code: "discovery.provider_circuit_open"},
	},
	{
		cause: "provider not configured", provider: "spotify",
		want: contentFailure{HTTP: http.StatusNotFound, Code: "discovery.content_unserved"},
	},
}

var contentErrorEndpoints = []struct {
	name string
	path string
}{
	{name: "album tracks", path: "/discovery/albums/%s/id-1/tracks"},
	{name: "artist top tracks", path: "/discovery/artists/%s/id-1/top-tracks"},
	{name: "artist albums", path: "/discovery/artists/%s/id-1/albums"},
	{name: "related tracks", path: "/discovery/tracks/%s/id-1/related"},
	{name: "artist content", path: "/discovery/artists/%s/id-1/content"},
}

func decodeContentFailure(t *testing.T, rec *httptest.ResponseRecorder) contentFailure {
	t.Helper()
	if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Errorf("failed fetch Content-Type = %q, want application/problem+json", got)
	}
	var problem struct {
		Status int    `json:"status"`
		Code   string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &problem); err != nil {
		t.Fatalf("decode %s: %v", rec.Body.String(), err)
	}
	if problem.Status != rec.Code {
		t.Errorf("problem status = %d, want the response status %d", problem.Status, rec.Code)
	}
	return contentFailure{HTTP: rec.Code, Code: problem.Code}
}

type throttledError struct{}

func (throttledError) Error() string { return "upstream said 429" }

func (throttledError) RateLimited() bool { return true }

func (throttledError) ServerFailure() bool { return false }

type scriptedArtistProvider struct {
	tracksErr, albumsErr error
}

func (p scriptedArtistProvider) answer(kind domain.ResultKind, id string, err error) ([]domain.SearchResult, error) {
	var partial *domain.PartialResultError
	if err != nil && !errors.As(err, &partial) {
		return nil, err
	}
	return []domain.SearchResult{memory.NewResult(
		kind,
		"Real Song",
		memory.WithSources([]domain.ProviderLink{{Provider: domain.ProviderDeezer, ExternalID: domain.ProviderExternalID(id)}}),
		memory.WithExtras(domain.Extras{}),
	)}, err
}

func (p scriptedArtistProvider) GetArtistTopTracks(_ context.Context, _ domain.Provider, id string) ([]domain.SearchResult, error) {
	return p.answer(domain.ResultKindTrack, id, p.tracksErr)
}

func (p scriptedArtistProvider) GetArtistAlbums(_ context.Context, _ domain.Provider, id string) ([]domain.SearchResult, error) {
	return p.answer(domain.ResultKindAlbum, id, p.albumsErr)
}

func TestArtistContent_OutcomeFollowsBothHalves(t *testing.T) {
	partial := &domain.PartialResultError{Page: 2, Err: errors.New("page 2 failed")}
	timeout := &url.Error{Op: "Get", URL: "https://upstream.example/x", Err: context.DeadlineExceeded}
	broken := errors.New("upstream broke")
	cases := []struct {
		name                 string
		tracksErr, albumsErr error
		provider             string
		wantHTTP             int
		wantCode             string
	}{
		{name: "both ok", provider: "deezer", wantHTTP: http.StatusOK},
		{name: "partial halves", tracksErr: partial, albumsErr: partial, provider: "deezer", wantHTTP: http.StatusOK},
		{name: "only tracks failed", tracksErr: timeout, provider: "deezer", wantHTTP: http.StatusOK},
		{name: "only albums failed", albumsErr: broken, provider: "deezer", wantHTTP: http.StatusOK},
		{
			name: "both failed, tracks decide", tracksErr: throttledError{}, albumsErr: broken, provider: "deezer",
			wantHTTP: http.StatusServiceUnavailable, wantCode: "discovery.provider_rate_limited",
		},
		{
			name: "both failed, albums cause ignored", tracksErr: broken, albumsErr: throttledError{}, provider: "deezer",
			wantHTTP: http.StatusBadGateway, wantCode: "discovery.provider_error",
		},
		{name: "both unserved", provider: "spotify", wantHTTP: http.StatusNotFound, wantCode: "discovery.content_unserved"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{
				Artist: searchtest.NewArtistContent(t, map[domain.Provider]ports.ArtistContentProvider{
					domain.ProviderDeezer: scriptedArtistProvider{tracksErr: tc.tracksErr, albumsErr: tc.albumsErr},
				}),
			}), clock.Now)
			router := chi.NewRouter()
			router.Use(discAsTestUser)
			router.Mount("/discovery", h.Routes())

			rec := discServe(t, router, http.MethodGet, "/discovery/artists/"+tc.provider+"/id-1/content", nil)
			var body struct {
				Code string `json:"code"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode %s: %v", rec.Body.String(), err)
			}
			if rec.Code != tc.wantHTTP || body.Code != tc.wantCode {
				t.Errorf("outcome = %d %q, want %d %q (body %s)", rec.Code, body.Code, tc.wantHTTP, tc.wantCode, rec.Body.String())
			}
		})
	}
}

func TestArtistContent_SectionCodeFollowsTheClientSpelling(t *testing.T) {
	const versionHeader = "X-Altune-App-Version"
	spelling, err := httpserver.NewCodeSpelling(versionHeader, "2.3.0")
	if err != nil {
		t.Fatalf("NewCodeSpelling: %v", err)
	}
	timeout := &url.Error{Op: "Get", URL: "https://upstream.example/x", Err: context.DeadlineExceeded}
	cases := []struct {
		name   string
		header string
		want   string
	}{
		{name: "an app below the minimum keeps the old name", header: "0123456789ab/2.2.6", want: "discovery.provider_timeout"},
		{name: "no version header keeps the old name", header: "", want: "discovery.provider_timeout"},
		{name: "an app at the minimum gets the current name", header: "0123456789ab/2.3.0", want: "search.provider_timeout"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := handler.MustNewDiscoveryHandler(searchtest.CompleteServices(t, handler.DiscoveryServices{
				Artist: searchtest.NewArtistContent(t, map[domain.Provider]ports.ArtistContentProvider{
					domain.ProviderDeezer: scriptedArtistProvider{tracksErr: timeout},
				}),
			}), clock.Now)
			router := chi.NewRouter()
			router.Use(spelling.Middleware, discAsTestUser)
			router.Mount("/discovery", h.Routes())

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/discovery/artists/deezer/id-1/content", nil)
			req.Header.Set("Authorization", "Bearer fake-token")
			if tc.header != "" {
				req.Header.Set(versionHeader, tc.header)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			var body struct {
				TopTracks struct {
					Code string `json:"code"`
				} `json:"top_tracks"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode %s: %v", rec.Body.String(), err)
			}
			if rec.Code != http.StatusOK || body.TopTracks.Code != tc.want {
				t.Errorf("got %d %q, want 200 %q (body %s)", rec.Code, body.TopTracks.Code, tc.want, rec.Body.String())
			}
		})
	}
}

func TestContentFetchEndpoints_DistinguishFailureCauses(t *testing.T) {
	for _, ep := range contentErrorEndpoints {
		t.Run(ep.name, func(t *testing.T) {
			router := errorContractRouter(t)
			seen := map[contentFailure]string{}
			for _, c := range contentErrorCauses {
				rec := discServe(t, router, http.MethodGet, fmt.Sprintf(ep.path, c.provider), nil)

				got := decodeContentFailure(t, rec)
				if got != c.want {
					t.Errorf("%s: got %s, want %s (body %s)", c.cause, got, c.want, strings.TrimSpace(rec.Body.String()))
				}
				if other, dup := seen[got]; dup && other != c.cause {
					t.Errorf("%s is indistinguishable from %s: both %s", c.cause, other, got)
				}
				seen[got] = c.cause
			}
		})
	}
}
